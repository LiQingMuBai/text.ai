package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/masion/textai/internal/model"
)

// leadSelect resolves the owner's display name with a left join (so a deleted
// agent leaves an empty name rather than hiding the row) and reads the two JSON
// columns as text.
const leadSelect = `
SELECT l.id, l.site_key, l.visitor_id, l.conversation_id, l.channel,
       l.name, l.email, l.phone, l.company, l.message, l.fields,
       l.score, l.grade, l.status, l.owner_id, l.source,
       l.created_at, l.updated_at,
       COALESCE(a.display_name, '')
FROM leads l
LEFT JOIN agents a ON a.id = l.owner_id`

// CreateLead inserts a captured prospect.
func (s *Store) CreateLead(ctx context.Context, l model.Lead) error {
	fields, err := marshalStringMap(l.Fields)
	if err != nil {
		return fmt.Errorf("encode lead fields: %w", err)
	}
	source, err := marshalStringMap(l.Source)
	if err != nil {
		return fmt.Errorf("encode lead source: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
        INSERT INTO leads (id, site_key, visitor_id, conversation_id, channel,
            name, email, phone, company, message, fields,
            score, grade, status, owner_id, source, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		l.ID, l.SiteKey, l.VisitorID, l.ConversationID, l.Channel,
		l.Name, l.Email, l.Phone, l.Company, l.Message, fields,
		l.Score, l.Grade, l.Status, l.OwnerID, source,
		fmtTime(l.CreatedAt), fmtTime(l.UpdatedAt))
	if err != nil {
		return fmt.Errorf("insert lead: %w", err)
	}
	return nil
}

// UpdateLead writes back every mutable column. The caller loads the lead,
// applies the change and passes the result, so partial updates are composed in
// the service layer rather than in SQL.
func (s *Store) UpdateLead(ctx context.Context, l model.Lead) error {
	fields, err := marshalStringMap(l.Fields)
	if err != nil {
		return fmt.Errorf("encode lead fields: %w", err)
	}
	source, err := marshalStringMap(l.Source)
	if err != nil {
		return fmt.Errorf("encode lead source: %w", err)
	}
	res, err := s.db.ExecContext(ctx, `
        UPDATE leads SET name = ?, email = ?, phone = ?, company = ?, message = ?,
            fields = ?, score = ?, grade = ?, status = ?, owner_id = ?, source = ?, updated_at = ?
        WHERE id = ?`,
		l.Name, l.Email, l.Phone, l.Company, l.Message,
		fields, l.Score, l.Grade, l.Status, l.OwnerID, source, fmtTime(l.UpdatedAt), l.ID)
	if err != nil {
		return fmt.Errorf("update lead: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteLead removes a lead together with its event timeline. The two deletes
// run in one transaction so a crash can never strand orphaned events.
func (s *Store) DeleteLead(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete lead: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `DELETE FROM leads WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete lead: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM lead_events WHERE lead_id = ?`, id); err != nil {
		return fmt.Errorf("delete lead events: %w", err)
	}
	return tx.Commit()
}

// Leads lists leads matching the filter, most recently updated first.
func (s *Store) Leads(ctx context.Context, f model.LeadFilter) ([]model.Lead, error) {
	query := leadSelect + ` WHERE 1 = 1`
	args := []any{}

	if f.Grade != "" {
		query += ` AND l.grade = ?`
		args = append(args, f.Grade)
	}
	if f.Status != "" {
		query += ` AND l.status = ?`
		args = append(args, f.Status)
	}
	if f.OwnerID != "" {
		query += ` AND l.owner_id = ?`
		args = append(args, f.OwnerID)
	}
	if f.Search != "" {
		query += ` AND (l.name LIKE ? ESCAPE '\' OR l.email LIKE ? ESCAPE '\' OR l.phone LIKE ? ESCAPE '\' OR l.company LIKE ? ESCAPE '\' OR l.id LIKE ? ESCAPE '\')`
		like := "%" + LikeEscape(f.Search) + "%"
		args = append(args, like, like, like, like, like)
	}

	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	query += ` ORDER BY l.updated_at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list leads: %w", err)
	}
	defer rows.Close()

	var out []model.Lead
	for rows.Next() {
		l, err := scanLead(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// Lead loads a single lead by id.
func (s *Store) Lead(ctx context.Context, id string) (model.Lead, error) {
	return scanLead(s.db.QueryRowContext(ctx, leadSelect+` WHERE l.id = ?`, id))
}

// LeadByContact finds an existing lead for a site with the same email or phone.
// It is used to merge a repeat submission into the original record instead of
// creating a duplicate. Missing contact details never match.
func (s *Store) LeadByContact(ctx context.Context, siteKey, email, phone string) (model.Lead, error) {
	if email == "" && phone == "" {
		return model.Lead{}, ErrNotFound
	}
	query := leadSelect + ` WHERE l.site_key = ? AND (`
	args := []any{siteKey}
	clauses := []string{}
	if email != "" {
		clauses = append(clauses, `l.email = ?`)
		args = append(args, email)
	}
	if phone != "" {
		clauses = append(clauses, `l.phone = ?`)
		args = append(args, phone)
	}
	query += strings.Join(clauses, " OR ") + `) ORDER BY l.created_at DESC LIMIT 1`
	return scanLead(s.db.QueryRowContext(ctx, query, args...))
}

// LeadCounts returns the number of leads per grade and per status, for the
// console counters.
func (s *Store) LeadCounts(ctx context.Context) (byGrade, byStatus map[string]int, total int, err error) {
	rows, err := s.db.QueryContext(ctx, `SELECT grade, status, COUNT(*) FROM leads GROUP BY grade, status`)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("count leads: %w", err)
	}
	defer rows.Close()

	byGrade = map[string]int{}
	byStatus = map[string]int{}
	for rows.Next() {
		var (
			grade, status string
			n             int
		)
		if err := rows.Scan(&grade, &status, &n); err != nil {
			return nil, nil, 0, err
		}
		byGrade[grade] += n
		byStatus[status] += n
		total += n
	}
	return byGrade, byStatus, total, rows.Err()
}

// CreateLeadEvent appends one entry to a lead's timeline.
func (s *Store) CreateLeadEvent(ctx context.Context, e model.LeadEvent) error {
	_, err := s.db.ExecContext(ctx, `
        INSERT INTO lead_events (id, lead_id, type, detail, actor_id, actor_name, created_at)
        VALUES (?, ?, ?, ?, ?, ?, ?)`,
		e.ID, e.LeadID, e.Type, e.Detail, e.ActorID, e.ActorName, fmtTime(e.CreatedAt))
	if err != nil {
		return fmt.Errorf("insert lead event: %w", err)
	}
	return nil
}

// LeadEvents lists a lead's timeline in chronological order.
func (s *Store) LeadEvents(ctx context.Context, leadID string) ([]model.LeadEvent, error) {
	rows, err := s.db.QueryContext(ctx, `
        SELECT id, lead_id, type, detail, actor_id, actor_name, created_at
        FROM lead_events WHERE lead_id = ? ORDER BY created_at ASC, id ASC`, leadID)
	if err != nil {
		return nil, fmt.Errorf("list lead events: %w", err)
	}
	defer rows.Close()

	var out []model.LeadEvent
	for rows.Next() {
		var (
			e       model.LeadEvent
			created string
		)
		if err := rows.Scan(&e.ID, &e.LeadID, &e.Type, &e.Detail, &e.ActorID, &e.ActorName, &created); err != nil {
			return nil, fmt.Errorf("scan lead event: %w", err)
		}
		e.CreatedAt = parseTime(created)
		out = append(out, e)
	}
	return out, rows.Err()
}

func scanLead(row scanner) (model.Lead, error) {
	var (
		l               model.Lead
		fields, source  string
		created, updated string
	)
	err := row.Scan(&l.ID, &l.SiteKey, &l.VisitorID, &l.ConversationID, &l.Channel,
		&l.Name, &l.Email, &l.Phone, &l.Company, &l.Message, &fields,
		&l.Score, &l.Grade, &l.Status, &l.OwnerID, &source,
		&created, &updated, &l.OwnerName)
	if errors.Is(err, sql.ErrNoRows) {
		return l, ErrNotFound
	}
	if err != nil {
		return l, fmt.Errorf("scan lead: %w", err)
	}
	l.CreatedAt = parseTime(created)
	l.UpdatedAt = parseTime(updated)
	l.Fields = unmarshalStringMap(fields)
	l.Source = unmarshalStringMap(source)
	return l, nil
}

// marshalStringMap encodes an optional map as a JSON object, defaulting to an
// empty object so the NOT NULL columns always hold valid JSON.
func marshalStringMap(m map[string]string) (string, error) {
	if len(m) == 0 {
		return "{}", nil
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// unmarshalStringMap decodes a JSON object, tolerating an empty or malformed
// value by returning nil rather than failing the whole row.
func unmarshalStringMap(raw string) map[string]string {
	if raw == "" || raw == "{}" {
		return nil
	}
	out := map[string]string{}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
