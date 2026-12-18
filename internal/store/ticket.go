package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/masion/textai/internal/model"
)

// ticketSelect resolves the display names of the assignee, creator and visitor
// with a left join (so a deleted agent leaves an empty name rather than hiding
// the row) and counts the thread entries in a scalar subquery.
const ticketSelect = `
SELECT t.id, t.subject, t.description, t.status, t.priority, t.category,
       t.assignee_id, t.creator_id, t.visitor_id, t.conversation_id,
       t.created_at, t.updated_at, t.resolved_at,
       COALESCE(a.display_name, ''), COALESCE(cr.display_name, ''), COALESCE(v.name, ''),
       (SELECT COUNT(*) FROM ticket_messages m WHERE m.ticket_id = t.id)
FROM tickets t
LEFT JOIN agents   a  ON a.id  = t.assignee_id
LEFT JOIN agents   cr ON cr.id = t.creator_id
LEFT JOIN visitors v  ON v.id  = t.visitor_id`

// CreateTicket inserts a ticket.
func (s *Store) CreateTicket(ctx context.Context, t model.Ticket) error {
	_, err := s.db.ExecContext(ctx, `
        INSERT INTO tickets (id, subject, description, status, priority, category,
            assignee_id, creator_id, visitor_id, conversation_id,
            created_at, updated_at, resolved_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Subject, t.Description, t.Status, t.Priority, t.Category,
		t.AssigneeID, t.CreatorID, t.VisitorID, t.ConversationID,
		fmtTime(t.CreatedAt), fmtTime(t.UpdatedAt), fmtNullableTime(t.ResolvedAt))
	if err != nil {
		return fmt.Errorf("insert ticket: %w", err)
	}
	return nil
}

// UpdateTicket writes back every mutable column of a ticket. The caller loads
// the ticket, applies the change and passes the result, so partial updates are
// composed in the service layer rather than in SQL.
func (s *Store) UpdateTicket(ctx context.Context, t model.Ticket) error {
	res, err := s.db.ExecContext(ctx, `
        UPDATE tickets SET subject = ?, description = ?, status = ?, priority = ?, category = ?,
            assignee_id = ?, visitor_id = ?, resolved_at = ?, updated_at = ?
        WHERE id = ?`,
		t.Subject, t.Description, t.Status, t.Priority, t.Category,
		t.AssigneeID, t.VisitorID, fmtNullableTime(t.ResolvedAt), fmtTime(t.UpdatedAt), t.ID)
	if err != nil {
		return fmt.Errorf("update ticket: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteTicket removes a ticket together with its thread. The two deletes run
// in one transaction so a crash can never strand orphaned messages.
func (s *Store) DeleteTicket(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete ticket: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `DELETE FROM tickets WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete ticket: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM ticket_messages WHERE ticket_id = ?`, id); err != nil {
		return fmt.Errorf("delete ticket messages: %w", err)
	}
	return tx.Commit()
}

// Tickets lists tickets matching the filter, most recently updated first.
func (s *Store) Tickets(ctx context.Context, f model.TicketFilter) ([]model.Ticket, error) {
	query := ticketSelect + ` WHERE 1 = 1`
	args := []any{}

	if f.Status != "" {
		query += ` AND t.status = ?`
		args = append(args, f.Status)
	}
	if f.Priority != "" {
		query += ` AND t.priority = ?`
		args = append(args, f.Priority)
	}
	if f.AssigneeID != "" {
		query += ` AND t.assignee_id = ?`
		args = append(args, f.AssigneeID)
	}
	if f.Search != "" {
		query += ` AND (t.subject LIKE ? ESCAPE '\' OR t.description LIKE ? ESCAPE '\' OR t.id LIKE ? ESCAPE '\')`
		like := "%" + LikeEscape(f.Search) + "%"
		args = append(args, like, like, like)
	}

	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	query += ` ORDER BY t.updated_at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list tickets: %w", err)
	}
	defer rows.Close()

	var out []model.Ticket
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Ticket loads a single ticket by id.
func (s *Store) Ticket(ctx context.Context, id string) (model.Ticket, error) {
	return scanTicket(s.db.QueryRowContext(ctx, ticketSelect+` WHERE t.id = ?`, id))
}

// TicketStatusCounts returns the number of tickets in each status, for the
// console's counters.
func (s *Store) TicketStatusCounts(ctx context.Context) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM tickets GROUP BY status`)
	if err != nil {
		return nil, fmt.Errorf("count tickets: %w", err)
	}
	defer rows.Close()

	counts := map[string]int{}
	for rows.Next() {
		var (
			status string
			n      int
		)
		if err := rows.Scan(&status, &n); err != nil {
			return nil, err
		}
		counts[status] = n
	}
	return counts, rows.Err()
}

// CreateTicketMessage appends a reply or note to a ticket and bumps the
// ticket's updated_at so the list re-sorts the thread to the top.
func (s *Store) CreateTicketMessage(ctx context.Context, m model.TicketMessage) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin ticket message: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
        INSERT INTO ticket_messages (id, ticket_id, author_id, author_name, body, internal, created_at)
        VALUES (?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.TicketID, m.AuthorID, m.AuthorName, m.Body, boolToInt(m.Internal), fmtTime(m.CreatedAt)); err != nil {
		return fmt.Errorf("insert ticket message: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE tickets SET updated_at = ? WHERE id = ?`,
		fmtTime(m.CreatedAt), m.TicketID); err != nil {
		return fmt.Errorf("touch ticket: %w", err)
	}
	return tx.Commit()
}

// TicketMessages lists a ticket's thread in chronological order.
func (s *Store) TicketMessages(ctx context.Context, ticketID string) ([]model.TicketMessage, error) {
	rows, err := s.db.QueryContext(ctx, `
        SELECT id, ticket_id, author_id, author_name, body, internal, created_at
        FROM ticket_messages WHERE ticket_id = ? ORDER BY created_at ASC, id ASC`, ticketID)
	if err != nil {
		return nil, fmt.Errorf("list ticket messages: %w", err)
	}
	defer rows.Close()

	var out []model.TicketMessage
	for rows.Next() {
		var (
			m        model.TicketMessage
			internal int
			created  string
		)
		if err := rows.Scan(&m.ID, &m.TicketID, &m.AuthorID, &m.AuthorName, &m.Body, &internal, &created); err != nil {
			return nil, fmt.Errorf("scan ticket message: %w", err)
		}
		m.Internal = internal != 0
		m.CreatedAt = parseTime(created)
		out = append(out, m)
	}
	return out, rows.Err()
}

func scanTicket(row scanner) (model.Ticket, error) {
	var (
		t        model.Ticket
		created  string
		updated  string
		resolved sql.NullString
	)
	err := row.Scan(&t.ID, &t.Subject, &t.Description, &t.Status, &t.Priority, &t.Category,
		&t.AssigneeID, &t.CreatorID, &t.VisitorID, &t.ConversationID,
		&created, &updated, &resolved,
		&t.AssigneeName, &t.CreatorName, &t.VisitorName, &t.MessageCount)
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNotFound
	}
	if err != nil {
		return t, fmt.Errorf("scan ticket: %w", err)
	}
	t.CreatedAt = parseTime(created)
	t.UpdatedAt = parseTime(updated)
	if resolved.Valid && resolved.String != "" {
		ts := parseTime(resolved.String)
		t.ResolvedAt = &ts
	}
	return t, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
