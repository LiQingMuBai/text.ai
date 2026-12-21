package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/masion/textai/internal/model"
)

// UpdateAgent changes the mutable profile of an agent.
func (s *Store) UpdateAgent(ctx context.Context, agentID, displayName, role string, maxConcurrent int) error {
	_, err := s.db.ExecContext(ctx, `
        UPDATE agents SET display_name = ?, role = ?, max_concurrent = ? WHERE id = ?`,
		displayName, role, maxConcurrent, agentID)
	if err != nil {
		return fmt.Errorf("update agent: %w", err)
	}
	return nil
}

// SetAgentPassword replaces the password hash of an agent.
func (s *Store) SetAgentPassword(ctx context.Context, agentID, passwordHash string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE agents SET password_hash = ? WHERE id = ?`, passwordHash, agentID)
	if err != nil {
		return fmt.Errorf("set agent password: %w", err)
	}
	return nil
}

// SetAgentTOTP stores the account's authenticator secret. An empty secret
// unbinds the account, returning it to the arithmetic captcha.
func (s *Store) SetAgentTOTP(ctx context.Context, agentID, secret string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE agents SET totp_secret = ? WHERE id = ?`, secret, agentID)
	if err != nil {
		return fmt.Errorf("set agent totp: %w", err)
	}
	return nil
}

// AgentTOTPSecret reads the account's authenticator secret, returning an empty
// string when none is bound.
func (s *Store) AgentTOTPSecret(ctx context.Context, agentID string) (string, error) {
	var secret string
	err := s.db.QueryRowContext(ctx, `SELECT totp_secret FROM agents WHERE id = ?`, agentID).Scan(&secret)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get agent totp: %w", err)
	}
	return secret, nil
}

// DeleteAgent removes an agent row. Its conversations are expected to have been
// requeued by the caller beforehand, so no dangling owner is left behind.
func (s *Store) DeleteAgent(ctx context.Context, agentID string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM agents WHERE id = ?`, agentID)
	if err != nil {
		return fmt.Errorf("delete agent: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// CountAdmins counts how many administrators exist, so the last one can never
// be demoted or deleted.
func (s *Store) CountAdmins(ctx context.Context) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM agents WHERE role = 'admin'`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count admins: %w", err)
	}
	return n, nil
}

// CountSeats counts the operator accounts that consume a company seat, i.e.
// every account other than the company's own administrators.
func (s *Store) CountSeats(ctx context.Context) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM agents WHERE role <> 'admin'`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count seats: %w", err)
	}
	return n, nil
}

// InsertAudit appends one entry to the audit trail.
func (s *Store) InsertAudit(ctx context.Context, e model.AuditEntry) error {
	_, err := s.db.ExecContext(ctx, `
        INSERT INTO audit_log (id, actor_id, actor_name, action, target, detail, created_at)
        VALUES (?, ?, ?, ?, ?, ?, ?)`,
		e.ID, e.ActorID, e.ActorName, e.Action, e.Target, e.Detail, fmtTime(e.CreatedAt))
	if err != nil {
		return fmt.Errorf("insert audit: %w", err)
	}
	return nil
}

// AuditEntries lists the newest audit entries, newest first.
func (s *Store) AuditEntries(ctx context.Context, limit int) ([]model.AuditEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
        SELECT id, actor_id, actor_name, action, target, detail, created_at
        FROM audit_log ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("list audit: %w", err)
	}
	defer rows.Close()

	var out []model.AuditEntry
	for rows.Next() {
		var (
			e       model.AuditEntry
			created string
		)
		if err := rows.Scan(&e.ID, &e.ActorID, &e.ActorName, &e.Action, &e.Target, &e.Detail, &created); err != nil {
			return nil, fmt.Errorf("scan audit: %w", err)
		}
		e.CreatedAt = parseTime(created)
		out = append(out, e)
	}
	return out, rows.Err()
}
