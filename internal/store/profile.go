package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/masion/textai/internal/model"
)

// ConversationsByVisitor lists every conversation of a visitor, newest first,
// including closed ones, so the console can show the full history.
func (s *Store) ConversationsByVisitor(ctx context.Context, visitorID string, limit int) ([]model.Conversation, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx,
		conversationSelect+` WHERE c.visitor_id = ? ORDER BY c.created_at DESC LIMIT ?`, visitorID, limit)
	if err != nil {
		return nil, fmt.Errorf("list visitor conversations: %w", err)
	}
	defer rows.Close()

	var out []model.Conversation
	for rows.Next() {
		c, err := s.scanConversation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CountMessagesOfVisitor counts every message a visitor has ever sent.
func (s *Store) CountMessagesOfVisitor(ctx context.Context, visitorID string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `
        SELECT COUNT(*) FROM messages m
        JOIN conversations c ON c.id = m.conversation_id
        WHERE c.visitor_id = ?`, visitorID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count visitor messages: %w", err)
	}
	return n, nil
}

// LatestRatingOfVisitor returns the most recent rating left by a visitor, if any.
func (s *Store) LatestRatingOfVisitor(ctx context.Context, visitorID string) (*model.Rating, error) {
	var (
		r       model.Rating
		created string
	)
	err := s.db.QueryRowContext(ctx, `
        SELECT rt.id, rt.conversation_id, rt.score, rt.comment, rt.created_at
        FROM ratings rt
        JOIN conversations c ON c.id = rt.conversation_id
        WHERE c.visitor_id = ?
        ORDER BY rt.created_at DESC LIMIT 1`, visitorID).
		Scan(&r.ID, &r.ConversationID, &r.Score, &r.Comment, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get visitor rating: %w", err)
	}
	r.CreatedAt = parseTime(created)
	return &r, nil
}
