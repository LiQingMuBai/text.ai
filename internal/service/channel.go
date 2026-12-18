package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/masion/textai/internal/channel"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/secret"
)

// How often the IMAP poller wakes up and how many unread messages it drains
// per wake-up. A bounded batch keeps one busy mailbox from starving the loop.
const (
	channelPollInterval = 60 * time.Second
	channelFetchLimit   = 20
)

// channelConfigKey namespaces a site's native channel configuration inside the
// settings table, next to the widget and lead configs.
func channelConfigKey(siteKey string) string { return "channel_config:" + siteKey }

// channelSealed holds the encrypted credential blobs of a channel
// configuration. They are stored sealed so a database copy never reveals an
// operator's mail or SMS credentials.
type channelSealed struct {
	SMTPPassword    string `json:"smtpPassword,omitempty"`
	IMAPPassword    string `json:"imapPassword,omitempty"`
	AuthToken       string `json:"authToken,omitempty"`
	AccessKeySecret string `json:"accessKeySecret,omitempty"`
	WebhookSecret   string `json:"webhookSecret,omitempty"`
}

// channelRecord is the on-disk shape of a site's channel configuration: the
// non-secret fields plus the sealed credentials.
type channelRecord struct {
	Email  model.EmailChannelConfig `json:"email"`
	SMS    model.SMSChannelConfig   `json:"sms"`
	Sealed channelSealed            `json:"sealed"`
}

// channelHealth is an in-memory, per-site snapshot of the last channel
// operation. It is intentionally not persisted: it describes this process's
// experience, not the configuration.
type channelHealth struct {
	mu      sync.Mutex
	entries map[string]channelHealthEntry
}

type channelHealthEntry struct {
	emailState   string
	emailDetail  string
	emailChecked time.Time
	smsState     string
	smsDetail    string
	smsChecked   time.Time
}

// DefaultChannelConfig is the state a site starts in: both native channels are
// switched off, so nothing changes until an operator enables one.
func DefaultChannelConfig() model.ChannelConfig {
	return model.ChannelConfig{
		Email: model.EmailChannelConfig{SMTPMode: model.MailModeStartTLS},
		SMS:   model.SMSChannelConfig{Provider: model.SMSProviderTwilio},
	}
}

// credentialKey derives the AES key that protects the stored channel
// credentials from the operator's platform secret.
func (s *Service) credentialKey() []byte { return secret.DeriveKey(secret.Key(s.cfg)) }

// loadChannelRecord reads and decodes a site's channel configuration. An
// unreadable or absent value yields the defaults so a corrupted blob never
// breaks delivery.
func (s *Service) loadChannelRecord(ctx context.Context, siteKey string) channelRecord {
	if siteKey == "" {
		siteKey = s.cfg.DefaultSiteKey
	}
	raw, ok, err := s.store.Setting(ctx, channelConfigKey(siteKey))
	if err != nil || !ok || raw == "" {
		return channelRecordFromConfig(DefaultChannelConfig())
	}
	var rec channelRecord
	if err := json.Unmarshal([]byte(raw), &rec); err != nil {
		return channelRecordFromConfig(DefaultChannelConfig())
	}
	return rec
}

func channelRecordFromConfig(cfg model.ChannelConfig) channelRecord {
	return channelRecord{Email: cfg.Email, SMS: cfg.SMS}
}

// ChannelConfig returns a site's channel configuration for the console. The
// credentials are stripped; the accompanying Has* flags tell the UI whether a
// value is already on file.
func (s *Service) ChannelConfig(ctx context.Context, siteKey string) model.ChannelConfig {
	rec := s.loadChannelRecord(ctx, siteKey)
	out := model.ChannelConfig{Email: rec.Email, SMS: rec.SMS}
	out.Email.SMTPPassword = ""
	out.Email.IMAPPassword = ""
	out.Email.HasSMTPPassword = rec.Sealed.SMTPPassword != ""
	out.Email.HasIMAPPassword = rec.Sealed.IMAPPassword != ""
	out.SMS.AuthToken = ""
	out.SMS.AccessKeySecret = ""
	out.SMS.WebhookSecret = ""
	out.SMS.HasAuthToken = rec.Sealed.AuthToken != ""
	out.SMS.HasAccessKeySecret = rec.Sealed.AccessKeySecret != ""
	out.SMS.HasWebhookSecret = rec.Sealed.WebhookSecret != ""
	return out
}

// SaveChannelConfig validates, encrypts and persists a site's channel
// configuration. A blank credential field means "keep the stored one", so the
// console never has to round-trip a secret it cannot read.
func (s *Service) SaveChannelConfig(ctx context.Context, actor model.Agent, siteKey string, in model.ChannelConfig) (model.ChannelConfig, error) {
	if siteKey == "" {
		siteKey = s.cfg.DefaultSiteKey
	}
	prev := s.loadChannelRecord(ctx, siteKey)
	key := s.credentialKey()

	rec := channelRecord{
		Email: normalizeEmailConfig(in.Email),
		SMS:   normalizeSMSConfig(in.SMS),
	}
	var err error
	if rec.Sealed.SMTPPassword, err = keepOrSeal(key, prev.Sealed.SMTPPassword, in.Email.SMTPPassword); err != nil {
		return model.ChannelConfig{}, err
	}
	if rec.Sealed.IMAPPassword, err = keepOrSeal(key, prev.Sealed.IMAPPassword, in.Email.IMAPPassword); err != nil {
		return model.ChannelConfig{}, err
	}
	if rec.Sealed.AuthToken, err = keepOrSeal(key, prev.Sealed.AuthToken, in.SMS.AuthToken); err != nil {
		return model.ChannelConfig{}, err
	}
	if rec.Sealed.AccessKeySecret, err = keepOrSeal(key, prev.Sealed.AccessKeySecret, in.SMS.AccessKeySecret); err != nil {
		return model.ChannelConfig{}, err
	}
	if rec.Sealed.WebhookSecret, err = keepOrSeal(key, prev.Sealed.WebhookSecret, in.SMS.WebhookSecret); err != nil {
		return model.ChannelConfig{}, err
	}

	raw, err := json.Marshal(rec)
	if err != nil {
		return model.ChannelConfig{}, fmt.Errorf("encode channel config: %w", err)
	}
	if err := s.store.SetSetting(ctx, channelConfigKey(siteKey), string(raw)); err != nil {
		return model.ChannelConfig{}, err
	}
	s.Audit(ctx, actor, "channel.config", siteKey, fmt.Sprintf("email=%t sms=%t", rec.Email.Enabled, rec.SMS.Enabled))
	return s.ChannelConfig(ctx, siteKey), nil
}

// keepOrSeal returns the previously sealed blob when the incoming value is
// blank, and a freshly sealed one otherwise.
func keepOrSeal(key []byte, prev, plain string) (string, error) {
	plain = strings.TrimSpace(plain)
	if plain == "" {
		return prev, nil
	}
	return secret.Seal(key, plain)
}

// openSealed reverses keepOrSeal. An empty blob is reported as an error so a
// caller can tell "not configured" from "decryption failed".
func (s *Service) openSealed(blob string) (string, error) {
	plain, err := secret.Open(s.credentialKey(), blob)
	if err != nil {
		return "", err
	}
	return plain, nil
}

// normalizeEmailConfig clamps a submitted email configuration to the values the
// transport understands.
func normalizeEmailConfig(in model.EmailChannelConfig) model.EmailChannelConfig {
	out := in
	out.FromName = strings.TrimSpace(out.FromName)
	out.FromAddress = strings.TrimSpace(out.FromAddress)
	out.SMTPHost = strings.TrimSpace(out.SMTPHost)
	out.SMTPUser = strings.TrimSpace(out.SMTPUser)
	out.IMAPHost = strings.TrimSpace(out.IMAPHost)
	out.IMAPUser = strings.TrimSpace(out.IMAPUser)
	switch out.SMTPMode {
	case model.MailModePlain, model.MailModeStartTLS, model.MailModeTLS:
	default:
		out.SMTPMode = model.MailModeStartTLS
	}
	if out.SMTPPort < 0 || out.SMTPPort > 65535 {
		out.SMTPPort = 0
	}
	if out.IMAPPort < 0 || out.IMAPPort > 65535 {
		out.IMAPPort = 0
	}
	// The secrets never live on the persisted struct; SaveChannelConfig seals
	// them separately.
	out.SMTPPassword = ""
	out.IMAPPassword = ""
	out.HasSMTPPassword = false
	out.HasIMAPPassword = false
	if !out.Enabled {
		out.IMAPEnabled = false
	}
	return out
}

// normalizeSMSConfig clamps a submitted SMS configuration to the values the
// providers understand.
func normalizeSMSConfig(in model.SMSChannelConfig) model.SMSChannelConfig {
	out := in
	out.AccountSID = strings.TrimSpace(out.AccountSID)
	out.FromNumber = strings.TrimSpace(out.FromNumber)
	out.AccessKeyID = strings.TrimSpace(out.AccessKeyID)
	out.SignName = strings.TrimSpace(out.SignName)
	out.TemplateCode = strings.TrimSpace(out.TemplateCode)
	switch out.Provider {
	case model.SMSProviderTwilio, model.SMSProviderAliyun:
	default:
		out.Provider = model.SMSProviderTwilio
	}
	out.AuthToken = ""
	out.AccessKeySecret = ""
	out.WebhookSecret = ""
	out.HasAuthToken = false
	out.HasAccessKeySecret = false
	out.HasWebhookSecret = false
	return out
}

// ---------------------------------------------------------------------------
// Outbound delivery
// ---------------------------------------------------------------------------

// deliverNative tries to hand an agent reply to the native transport of the
// conversation's channel. It reports whether the native channel owns the
// conversation, which suppresses the bridge fallback even when a single
// delivery fails: an operator who configured native email does not want the
// same reply echoed to a webhook.
func (s *Service) deliverNative(conv model.Conversation, msg model.Message) bool {
	siteKey := conv.SiteKey
	if siteKey == "" {
		siteKey = s.cfg.DefaultSiteKey
	}
	rec := s.loadChannelRecord(context.Background(), siteKey)

	switch conv.Channel {
	case model.ChannelEmail:
		if !rec.Email.Enabled {
			return false
		}
		go s.sendEmailReply(siteKey, rec, conv, msg)
		return true
	case model.ChannelSMS:
		if !rec.SMS.Enabled {
			return false
		}
		go s.sendSMSReply(siteKey, rec, conv, msg)
		return true
	default:
		return false
	}
}

// sendEmailReply delivers one agent reply over SMTP to the visitor's address.
func (s *Service) sendEmailReply(siteKey string, rec channelRecord, conv model.Conversation, msg model.Message) {
	to := s.visitorExternalID(conv.VisitorID)
	if to == "" {
		s.markEmail(siteKey, model.ChannelStateError, "visitor has no email address")
		return
	}
	password, err := s.openSealed(rec.Sealed.SMTPPassword)
	if err != nil {
		s.markEmail(siteKey, model.ChannelStateUnset, "smtp password is not set")
		return
	}
	subject := "客服回复"
	if name := strings.TrimSpace(s.CompanyName()); name != "" {
		subject = name + " · 客服回复"
	}
	if err := channel.SendEmail(rec.Email, password, to, subject, msg.Content); err != nil {
		slog.Warn("native email delivery failed", "conversation", conv.ID, "error", err)
		s.markEmail(siteKey, model.ChannelStateError, err.Error())
		return
	}
	s.markEmail(siteKey, model.ChannelStateOK, "")
}

// sendSMSReply delivers one agent reply over the configured SMS provider.
func (s *Service) sendSMSReply(siteKey string, rec channelRecord, conv model.Conversation, msg model.Message) {
	to := channel.NormalizePhone(s.visitorExternalID(conv.VisitorID))
	if to == "" {
		s.markSMS(siteKey, model.ChannelStateError, "visitor has no phone number")
		return
	}
	secretValue, err := s.smsSecret(rec)
	if err != nil {
		s.markSMS(siteKey, model.ChannelStateUnset, "sms credential is not set")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := channel.SendSMS(ctx, rec.SMS, secretValue, to, msg.Content); err != nil {
		slog.Warn("native sms delivery failed", "conversation", conv.ID, "error", err)
		s.markSMS(siteKey, model.ChannelStateError, err.Error())
		return
	}
	s.markSMS(siteKey, model.ChannelStateOK, "")
}

// smsSecret picks the sealed credential that matches the configured provider.
func (s *Service) smsSecret(rec channelRecord) (string, error) {
	switch rec.SMS.Provider {
	case model.SMSProviderAliyun:
		return s.openSealed(rec.Sealed.AccessKeySecret)
	default:
		return s.openSealed(rec.Sealed.AuthToken)
	}
}

// visitorExternalID resolves the channel identity (an email address or a phone
// number) an inbound channel stored on the visitor.
func (s *Service) visitorExternalID(visitorID string) string {
	v, err := s.store.Visitor(context.Background(), visitorID)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(v.Meta["externalId"])
}

// ---------------------------------------------------------------------------
// Status
// ---------------------------------------------------------------------------

// SMSInboundAuth resolves what the inbound SMS webhook needs to authenticate a
// provider callback: whether the channel is enabled, the provider name, the
// optional shared webhook secret and the credential used to verify the
// provider's own signature (empty when the provider has none).
func (s *Service) SMSInboundAuth(ctx context.Context, siteKey string) (enabled bool, provider, webhookSecret, twilioAuthToken string) {
	rec := s.loadChannelRecord(ctx, siteKey)
	enabled = rec.SMS.Enabled
	provider = rec.SMS.Provider
	webhookSecret, _ = s.openSealed(rec.Sealed.WebhookSecret)
	if provider == model.SMSProviderTwilio {
		twilioAuthToken, _ = s.openSealed(rec.Sealed.AuthToken)
	}
	return enabled, provider, webhookSecret, twilioAuthToken
}

// ChannelStatus reports the current state of a site's native channels for the
// console. The base state comes from the configuration; when the process has
// already tried to use a channel, its last observed outcome takes precedence.
func (s *Service) ChannelStatus(ctx context.Context, siteKey string) model.ChannelStatus {
	rec := s.loadChannelRecord(ctx, siteKey)
	out := model.ChannelStatus{EmailState: model.ChannelStateOff, SMSState: model.ChannelStateOff}

	if rec.Email.Enabled {
		out.EmailState = model.ChannelStateUnset
		out.EmailDetail = "缺少 SMTP 配置"
		if emailSMTPReady(rec) {
			out.EmailState = model.ChannelStateOK
			out.EmailDetail = "已配置"
		}
	}
	if rec.SMS.Enabled {
		out.SMSState = model.ChannelStateUnset
		out.SMSDetail = "缺少服务商配置"
		if smsReady(rec) {
			out.SMSState = model.ChannelStateOK
			out.SMSDetail = "已配置"
		}
	}

	if e, ok := s.channelHealthEntry(siteKey); ok {
		if rec.Email.Enabled && e.emailState != "" {
			out.EmailState = e.emailState
			out.EmailDetail = e.emailDetail
		}
		if !e.emailChecked.IsZero() {
			checked := e.emailChecked
			out.EmailChecked = &checked
		}
		if rec.SMS.Enabled && e.smsState != "" {
			out.SMSState = e.smsState
			out.SMSDetail = e.smsDetail
		}
		if !e.smsChecked.IsZero() {
			checked := e.smsChecked
			out.SMSChecked = &checked
		}
	}
	return out
}

// emailSMTPReady reports whether enough is configured for outbound mail.
func emailSMTPReady(rec channelRecord) bool {
	return strings.TrimSpace(rec.Email.SMTPHost) != "" &&
		strings.TrimSpace(rec.Email.FromAddress) != "" &&
		rec.Sealed.SMTPPassword != ""
}

// smsReady reports whether enough is configured for outbound SMS.
func smsReady(rec channelRecord) bool {
	switch rec.SMS.Provider {
	case model.SMSProviderAliyun:
		return rec.SMS.AccessKeyID != "" && rec.SMS.SignName != "" && rec.SMS.TemplateCode != "" && rec.Sealed.AccessKeySecret != ""
	default:
		return rec.SMS.AccountSID != "" && rec.SMS.FromNumber != "" && rec.Sealed.AuthToken != ""
	}
}

// markEmail records the outcome of the last email operation for a site.
func (s *Service) markEmail(siteKey, state, detail string) {
	s.channelHealth.mu.Lock()
	defer s.channelHealth.mu.Unlock()
	if s.channelHealth.entries == nil {
		s.channelHealth.entries = map[string]channelHealthEntry{}
	}
	e := s.channelHealth.entries[siteKey]
	e.emailState = state
	e.emailDetail = detail
	e.emailChecked = time.Now().UTC()
	s.channelHealth.entries[siteKey] = e
}

// markSMS records the outcome of the last SMS operation for a site.
func (s *Service) markSMS(siteKey, state, detail string) {
	s.channelHealth.mu.Lock()
	defer s.channelHealth.mu.Unlock()
	if s.channelHealth.entries == nil {
		s.channelHealth.entries = map[string]channelHealthEntry{}
	}
	e := s.channelHealth.entries[siteKey]
	e.smsState = state
	e.smsDetail = detail
	e.smsChecked = time.Now().UTC()
	s.channelHealth.entries[siteKey] = e
}

func (s *Service) channelHealthEntry(siteKey string) (channelHealthEntry, bool) {
	s.channelHealth.mu.Lock()
	defer s.channelHealth.mu.Unlock()
	e, ok := s.channelHealth.entries[siteKey]
	return e, ok
}

// ---------------------------------------------------------------------------
// Inbound email polling
// ---------------------------------------------------------------------------

// RunEmailPoller periodically drains the operator's unread mailbox and turns
// each message into a conversation. It runs until ctx is cancelled, which the
// tenant lifecycle does when a company is retired or the process shuts down.
func (s *Service) RunEmailPoller(ctx context.Context) {
	ticker := time.NewTicker(channelPollInterval)
	defer ticker.Stop()
	for {
		s.pollInboxOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// pollInboxOnce performs a single IMAP sweep for the default site. It is a
// no-op unless an enabled email channel also has inbound polling switched on.
func (s *Service) pollInboxOnce(ctx context.Context) {
	siteKey := s.cfg.DefaultSiteKey
	rec := s.loadChannelRecord(ctx, siteKey)
	if !rec.Email.Enabled || !rec.Email.IMAPEnabled {
		return
	}
	password, err := s.openSealed(rec.Sealed.IMAPPassword)
	if err != nil {
		s.markEmail(siteKey, model.ChannelStateUnset, "imap password is not set")
		return
	}
	messages, err := channel.FetchUnseen(rec.Email, password, channelFetchLimit)
	if err != nil {
		slog.Warn("imap poll failed", "error", err)
		s.markEmail(siteKey, model.ChannelStateError, err.Error())
		return
	}
	s.markEmail(siteKey, model.ChannelStateOK, "")
	for _, m := range messages {
		from := strings.TrimSpace(m.From)
		if from == "" {
			continue
		}
		content := strings.TrimSpace(m.Body)
		if content == "" {
			content = strings.TrimSpace(m.Subject)
		}
		if content == "" {
			continue
		}
		if _, _, err := s.InboundChannelMessage(ctx, InboundChannel{
			Channel:    model.ChannelEmail,
			SiteKey:    siteKey,
			ExternalID: from,
			Name:       m.Name,
			Content:    content,
		}); err != nil {
			slog.Warn("inbound email rejected", "from", from, "error", err)
		}
	}
}
