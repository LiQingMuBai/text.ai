package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/masion/textai/internal/model"
)

// SaveRating stores the satisfaction score of a conversation. A second rating
// for the same conversation overwrites the first, so a visitor who re-opens the
// prompt cannot skew the average.
func (s *Store) SaveRating(ctx context.Context, r model.Rating) error {
	d := s.db.dialect
	query := fmt.Sprintf(`
        INSERT INTO ratings (id, conversation_id, score, comment, created_at)
        VALUES (?, ?, ?, ?, ?)
        %s
            score = %s,
            comment = %s,
            created_at = %s`,
		upsertUpdateHead(d, "conversation_id"),
		upsertNew(d, "score"), upsertNew(d, "comment"), upsertNew(d, "created_at"))
	if _, err := s.db.ExecContext(ctx, query,
		r.ID, r.ConversationID, r.Score, r.Comment, fmtTime(r.CreatedAt)); err != nil {
		return fmt.Errorf("save rating: %w", err)
	}
	return nil
}

// RatingForConversation loads the rating of a conversation, if it was rated.
func (s *Store) RatingForConversation(ctx context.Context, convID string) (*model.Rating, error) {
	var (
		r       model.Rating
		created string
	)
	err := s.db.QueryRowContext(ctx, `
        SELECT id, conversation_id, score, comment, created_at FROM ratings WHERE conversation_id = ?`, convID).
		Scan(&r.ID, &r.ConversationID, &r.Score, &r.Comment, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get rating: %w", err)
	}
	r.CreatedAt = parseTime(created)
	return &r, nil
}
