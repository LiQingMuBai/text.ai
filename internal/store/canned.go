package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/masion/textai/internal/model"
)

// CreateCannedReply inserts a reusable response template.
func (s *Store) CreateCannedReply(ctx context.Context, r model.CannedReply) error {
	_, err := s.db.ExecContext(ctx, `
        INSERT INTO canned_replies (id, title, content, keywords, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?)`,
		r.ID, r.Title, r.Content, r.Keywords, fmtTime(r.CreatedAt), fmtTime(r.UpdatedAt))
	if err != nil {
		return fmt.Errorf("insert canned reply: %w", err)
	}
	return nil
}

// UpdateCannedReply changes the title, content and/or keywords of an existing
// template. It returns ErrNotFound when no row matches the id.
func (s *Store) UpdateCannedReply(ctx context.Context, id, title, content, keywords string) error {
	res, err := s.db.ExecContext(ctx, `
        UPDATE canned_replies SET title = ?, content = ?, keywords = ?, updated_at = ? WHERE id = ?`,
		title, content, keywords, fmtTime(time.Now().UTC()), id)
	if err != nil {
		return fmt.Errorf("update canned reply: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteCannedReply removes a template by id. It returns ErrNotFound when no
// row matches.
func (s *Store) DeleteCannedReply(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM canned_replies WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete canned reply: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// CannedReplies lists every template, most recently updated first.
func (s *Store) CannedReplies(ctx context.Context) ([]model.CannedReply, error) {
	rows, err := s.db.QueryContext(ctx, `
        SELECT id, title, content, keywords, created_at, updated_at
        FROM canned_replies ORDER BY updated_at DESC, created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list canned replies: %w", err)
	}
	defer rows.Close()

	var out []model.CannedReply
	for rows.Next() {
		r, err := scanCannedReply(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// CannedReply loads a single template by id.
func (s *Store) CannedReply(ctx context.Context, id string) (model.CannedReply, error) {
	return scanCannedReply(s.db.QueryRowContext(ctx, `
        SELECT id, title, content, keywords, created_at, updated_at
        FROM canned_replies WHERE id = ?`, id))
}

func scanCannedReply(row scanner) (model.CannedReply, error) {
	var (
		r       model.CannedReply
		created string
		updated string
	)
	err := row.Scan(&r.ID, &r.Title, &r.Content, &r.Keywords, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrNotFound
	}
	if err != nil {
		return r, fmt.Errorf("scan canned reply: %w", err)
	}
	r.CreatedAt = parseTime(created)
	r.UpdatedAt = parseTime(updated)
	return r, nil
}
