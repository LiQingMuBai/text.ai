package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Setting loads a configuration value. The boolean reports whether the key is
// present, so callers can tell "unset" from "set to the empty string" — the
// message-database settings rely on that distinction.
//
// The settings table only ever lives in the main database: a company's message
// backend (which may be MySQL) holds transcripts, never configuration.
func (s *Store) Setting(ctx context.Context, key string) (string, bool, error) {
	var value string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("get setting: %w", err)
	}
	return value, true, nil
}

// SetSetting stores a configuration value, creating the key or overwriting the
// previous one. The upsert is written with ON CONFLICT, which both SQLite and
// PostgreSQL accept (MySQL is only ever a message backend, so it never runs
// this statement).
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx, `
        INSERT INTO settings (key, value) VALUES (?, ?)
        ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	if err != nil {
		return fmt.Errorf("set setting: %w", err)
	}
	return nil
}

// DeleteSetting removes a configuration value. Removing an absent key is not an
// error: callers use it to clear an optional configuration.
func (s *Store) DeleteSetting(ctx context.Context, key string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, key); err != nil {
		return fmt.Errorf("delete setting: %w", err)
	}
	return nil
}
