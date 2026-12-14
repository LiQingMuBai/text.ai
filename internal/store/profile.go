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

// CountMessagesOfVisitor counts every message stored against a visitor's
// conversations. The count is run by the message backend, so the visitor's
// conversations are resolved in this database first: they may live in a server
// the backend cannot join to.
func (s *Store) CountMessagesOfVisitor(ctx context.Context, visitorID string) (int, error) {
	convIDs, err := s.conversationIDsOfVisitor(ctx, visitorID)
	if err != nil {
		return 0, err
	}
	if len(convIDs) == 0 {
		return 0, nil
	}
	return s.messageBackend().countMessagesInConversations(ctx, convIDs)
}

// conversationIDsOfVisitor lists the ids of a visitor's conversations. It reads
// only the conversations table, which is what lets a search or a count run
// against a message database that is not the same one.
func (s *Store) conversationIDsOfVisitor(ctx context.Context, visitorID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM conversations WHERE visitor_id = ?`, visitorID)
	if err != nil {
		return nil, fmt.Errorf("list visitor conversations: %w", err)
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan visitor conversation: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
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
