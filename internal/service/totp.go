package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/masion/textai/internal/auth"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/store"
	"github.com/masion/textai/internal/totp"
)

// Two-factor sign-in for company console accounts. A fresh account starts on
// the arithmetic captcha; once it binds an authenticator app the login form
// asks for a rolling code instead. The secret is only ever stored after the
// operator proves the device works, so a mis-scanned QR cannot lock anyone out.

// TOTPState reports whether the named account has bound an authenticator app.
// An unknown username reads as "not enrolled": the login gate must not reveal
// which accounts exist.
func (s *Service) TOTPState(ctx context.Context, username string) (bool, error) {
	agent, _, err := s.store.AgentByUsername(ctx, strings.TrimSpace(username))
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return agent.TOTPEnabled, nil
}

// TOTPEnrollment is the one-time provisioning payload handed to an operator
// while binding an authenticator: the secret, the otpauth URI and the QR image
// the console renders. Nothing is persisted until the operator confirms a code.
type TOTPEnrollment struct {
	Secret string `json:"secret"`
	URI    string `json:"uri"`
	QR     string `json:"qr"`
}

// BeginTOTP mints a fresh secret and its QR image for the given account. The
// secret is not persisted here: the caller confirms it with a live code first.
func (s *Service) BeginTOTP(ctx context.Context, agentID string) (TOTPEnrollment, error) {
	agent, err := s.store.Agent(ctx, agentID)
	if err != nil {
		return TOTPEnrollment{}, err
	}
	secret, err := totp.Secret()
	if err != nil {
		return TOTPEnrollment{}, err
	}
	issuer := s.CompanyName()
	if issuer == "" {
		issuer = "TextAI"
	}
	uri := totp.URI(issuer, agent.Username, secret)
	qr, err := totp.QRDataURL(uri)
	if err != nil {
		return TOTPEnrollment{}, err
	}
	return TOTPEnrollment{Secret: secret, URI: uri, QR: qr}, nil
}

// EnableTOTP verifies the operator's live authenticator code against the
// pending secret and, only then, stores it.
func (s *Service) EnableTOTP(ctx context.Context, actor model.Agent, secret, code string) error {
	if !totp.ValidSecret(secret) {
		return fmt.Errorf("invalid secret")
	}
	if !totp.Verify(secret, code, time.Now().UTC()) {
		return ErrTOTP
	}
	if err := s.store.SetAgentTOTP(ctx, actor.ID, secret); err != nil {
		return err
	}
	s.Audit(ctx, actor, "agent.totp_enable", actor.ID, "")
	return nil
}

// DisableTOTP unbinds the account's authenticator. The operator re-proves the
// account password so a hijacked session alone cannot strip the second factor.
func (s *Service) DisableTOTP(ctx context.Context, actor model.Agent, password string) error {
	_, hash, err := s.store.AgentByUsername(ctx, actor.Username)
	if err != nil {
		return err
	}
	if !auth.CheckPassword(hash, password) {
		return fmt.Errorf("invalid password")
	}
	if err := s.store.SetAgentTOTP(ctx, actor.ID, ""); err != nil {
		return err
	}
	s.Audit(ctx, actor, "agent.totp_disable", actor.ID, "")
	return nil
}

// ResetAgentTOTP lets an administrator clear another account's authenticator
// when a device is lost, returning that account to the arithmetic captcha.
func (s *Service) ResetAgentTOTP(ctx context.Context, actor model.Agent, targetID string) error {
	if _, err := s.store.Agent(ctx, targetID); err != nil {
		return err
	}
	if err := s.store.SetAgentTOTP(ctx, targetID, ""); err != nil {
		return err
	}
	s.Audit(ctx, actor, "agent.totp_reset", targetID, "")
	return nil
}
