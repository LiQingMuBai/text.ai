// Package store persists agents, visitors, conversations and messages in a
// single SQLite file. It is the only package that talks SQL.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/masion/textai/internal/model"

	_ "modernc.org/sqlite" // pure-Go sqlite driver, keeps the binary cgo-free
)

// ErrNotFound is returned when a requested row does not exist.
var ErrNotFound = errors.New("store: not found")

// memSeq names in-memory databases so distinct stores never share one.
var memSeq atomic.Uint64

// Store wraps the SQLite handle.
type Store struct {
	db *sql.DB
}

// Open creates the database file (and its parent directory) when missing and
// applies the schema.
func Open(ctx context.Context, path string) (*Store, error) {
	if path != ":memory:" {
		if dir := filepath.Dir(path); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create database directory: %w", err)
			}
		}
	}

	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", path)
	if path == ":memory:" {
		// An in-memory database is shared between every connection of the same
		// name, so we derive a unique name per Store. Without it concurrent
		// stores would silently share one database and leak state between them.
		dsn = fmt.Sprintf("file:memdb%d?mode=memory&cache=shared&_pragma=journal_mode(MEMORY)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", memSeq.Add(1))
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(time.Hour)

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

// Close releases the database handle.
func (s *Store) Close() error { return s.db.Close() }

const schema = `
CREATE TABLE IF NOT EXISTS agents (
    id             TEXT PRIMARY KEY,
    username       TEXT NOT NULL UNIQUE,
    password_hash  TEXT NOT NULL,
    display_name   TEXT NOT NULL,
    role           TEXT NOT NULL DEFAULT 'agent',
    status         TEXT NOT NULL DEFAULT 'offline',
    max_concurrent INTEGER NOT NULL DEFAULT 100,
    created_at     TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sites (
    key        TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    config     TEXT NOT NULL DEFAULT '{}',
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS visitors (
    id         TEXT PRIMARY KEY,
    site_key   TEXT NOT NULL,
    name       TEXT NOT NULL DEFAULT '',
    channel    TEXT NOT NULL DEFAULT 'web',
    meta       TEXT NOT NULL DEFAULT '{}',
    first_seen TEXT NOT NULL,
    last_seen  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS conversations (
    id             TEXT PRIMARY KEY,
    site_key       TEXT NOT NULL,
    visitor_id     TEXT NOT NULL,
    agent_id       TEXT NOT NULL DEFAULT '',
    channel        TEXT NOT NULL DEFAULT 'web',
    status         TEXT NOT NULL DEFAULT 'queued',
    unread_agent   INTEGER NOT NULL DEFAULT 0,
    unread_visitor INTEGER NOT NULL DEFAULT 0,
    created_at     TEXT NOT NULL,
    updated_at     TEXT NOT NULL,
    last_message_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_conv_status  ON conversations(status, created_at);
CREATE INDEX IF NOT EXISTS idx_conv_visitor ON conversations(visitor_id, status);
CREATE INDEX IF NOT EXISTS idx_conv_agent   ON conversations(agent_id, status);

CREATE TABLE IF NOT EXISTS messages (
    id              TEXT PRIMARY KEY,
    conversation_id TEXT NOT NULL,
    sender_type     TEXT NOT NULL,
    sender_id       TEXT NOT NULL DEFAULT '',
    sender_name     TEXT NOT NULL DEFAULT '',
    content_type    TEXT NOT NULL DEFAULT 'text',
    content         TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'sent',
    client_msg_id   TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_msg_conv ON messages(conversation_id, created_at);
CREATE INDEX IF NOT EXISTS idx_msg_client ON messages(conversation_id, client_msg_id);

CREATE TABLE IF NOT EXISTS ratings (
    id              TEXT PRIMARY KEY,
    conversation_id TEXT NOT NULL,
    score           INTEGER NOT NULL,
    comment         TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_rating_conv ON ratings(conversation_id);
CREATE INDEX IF NOT EXISTS idx_rating_created ON ratings(created_at);

CREATE TABLE IF NOT EXISTS audit_log (
    id         TEXT PRIMARY KEY,
    actor_id   TEXT NOT NULL DEFAULT '',
    actor_name TEXT NOT NULL DEFAULT '',
    action     TEXT NOT NULL,
    target     TEXT NOT NULL DEFAULT '',
    detail     TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_log(created_at);
`

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("apply schema: %w", err)
	}
	// Columns added after the first release: SQLite has no "ADD COLUMN IF NOT
	// EXISTS", so the statement is attempted and a duplicate-column error is
	// treated as success.
	for _, stmt := range []string{
		`ALTER TABLE visitors ADD COLUMN channel TEXT NOT NULL DEFAULT 'web'`,
		`ALTER TABLE conversations ADD COLUMN channel TEXT NOT NULL DEFAULT 'web'`,
	} {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			return fmt.Errorf("migrate column: %w", err)
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Agents
// ---------------------------------------------------------------------------

// CreateAgent inserts an agent together with its password hash.
func (s *Store) CreateAgent(ctx context.Context, a model.Agent, passwordHash string) error {
	_, err := s.db.ExecContext(ctx, `
        INSERT INTO agents (id, username, password_hash, display_name, role, status, max_concurrent, created_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.Username, passwordHash, a.DisplayName, a.Role, a.Status, a.MaxConcurrent, fmtTime(a.CreatedAt))
	if err != nil {
		return fmt.Errorf("insert agent: %w", err)
	}
	return nil
}

// AgentCount returns the number of registered agents.
func (s *Store) AgentCount(ctx context.Context) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM agents`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count agents: %w", err)
	}
	return n, nil
}

// AgentByUsername loads an agent and its password hash.
func (s *Store) AgentByUsername(ctx context.Context, username string) (model.Agent, string, error) {
	row := s.db.QueryRowContext(ctx, `
        SELECT id, username, password_hash, display_name, role, status, max_concurrent, created_at
        FROM agents WHERE username = ?`, username)
	return scanAgentWithHash(row)
}

// Agent loads a single agent by id.
func (s *Store) Agent(ctx context.Context, agentID string) (model.Agent, error) {
	row := s.db.QueryRowContext(ctx, `
        SELECT id, username, '', display_name, role, status, max_concurrent, created_at
        FROM agents WHERE id = ?`, agentID)
	a, _, err := scanAgentWithHash(row)
	return a, err
}

// Agents lists every agent ordered by creation time.
func (s *Store) Agents(ctx context.Context) ([]model.Agent, error) {
	rows, err := s.db.QueryContext(ctx, `
        SELECT id, username, '', display_name, role, status, max_concurrent, created_at
        FROM agents ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list agents: %w", err)
	}
	defer rows.Close()

	var out []model.Agent
	for rows.Next() {
		a, _, err := scanAgentWithHash(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// SetAgentStatus updates the presence flag of an agent.
func (s *Store) SetAgentStatus(ctx context.Context, agentID, status string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE agents SET status = ? WHERE id = ?`, status, agentID)
	if err != nil {
		return fmt.Errorf("update agent status: %w", err)
	}
	return nil
}

// ResetAgentStatuses forces every agent back to offline. Called on boot so a
// crash never leaves ghost sessions behind.
func (s *Store) ResetAgentStatuses(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `UPDATE agents SET status = ?`, model.StatusOffline)
	if err != nil {
		return fmt.Errorf("reset agent statuses: %w", err)
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanAgentWithHash(row scanner) (model.Agent, string, error) {
	var (
		a    model.Agent
		hash string
		ts   string
	)
	err := row.Scan(&a.ID, &a.Username, &hash, &a.DisplayName, &a.Role, &a.Status, &a.MaxConcurrent, &ts)
	if errors.Is(err, sql.ErrNoRows) {
		return a, "", ErrNotFound
	}
	if err != nil {
		return a, "", fmt.Errorf("scan agent: %w", err)
	}
	a.CreatedAt = parseTime(ts)
	return a, hash, nil
}

// ---------------------------------------------------------------------------
// Sites
// ---------------------------------------------------------------------------

// EnsureSite creates the site row when it does not exist yet.
func (s *Store) EnsureSite(ctx context.Context, key, name string) error {
	_, err := s.db.ExecContext(ctx, `
        INSERT INTO sites (key, name, config, created_at) VALUES (?, ?, '{}', ?)
        ON CONFLICT(key) DO NOTHING`, key, name, fmtTime(time.Now().UTC()))
	if err != nil {
		return fmt.Errorf("ensure site: %w", err)
	}
	return nil
}

// SiteConfig returns the raw JSON widget configuration of a site.
func (s *Store) SiteConfig(ctx context.Context, key string) (string, bool, error) {
	var cfg string
	err := s.db.QueryRowContext(ctx, `SELECT config FROM sites WHERE key = ?`, key).Scan(&cfg)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("get site config: %w", err)
	}
	return cfg, true, nil
}

// SetSiteConfig persists the raw JSON widget configuration of a site.
func (s *Store) SetSiteConfig(ctx context.Context, key, cfg string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sites SET config = ? WHERE key = ?`, cfg, key)
	if err != nil {
		return fmt.Errorf("set site config: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Visitors
// ---------------------------------------------------------------------------

// UpsertVisitor inserts a visitor or refreshes its last-seen timestamp.
func (s *Store) UpsertVisitor(ctx context.Context, v model.Visitor) error {
	meta, err := json.Marshal(v.Meta)
	if err != nil {
		return fmt.Errorf("marshal visitor meta: %w", err)
	}
	channel := v.Channel
	if channel == "" {
		channel = model.ChannelWeb
	}
	_, err = s.db.ExecContext(ctx, `
        INSERT INTO visitors (id, site_key, name, channel, meta, first_seen, last_seen)
        VALUES (?, ?, ?, ?, ?, ?, ?)
        ON CONFLICT(id) DO UPDATE SET
            name = CASE WHEN excluded.name <> '' THEN excluded.name ELSE visitors.name END,
            channel = CASE WHEN excluded.channel <> '' THEN excluded.channel ELSE visitors.channel END,
            meta = excluded.meta,
            last_seen = excluded.last_seen`,
		v.ID, v.SiteKey, v.Name, channel, string(meta), fmtTime(v.FirstSeen), fmtTime(v.LastSeen))
	if err != nil {
		return fmt.Errorf("upsert visitor: %w", err)
	}
	return nil
}

// Visitor loads a visitor by id.
func (s *Store) Visitor(ctx context.Context, id string) (model.Visitor, error) {
	var (
		v       model.Visitor
		meta    string
		channel string
		first   string
		last    string
	)
	err := s.db.QueryRowContext(ctx, `
        SELECT id, site_key, name, channel, meta, first_seen, last_seen FROM visitors WHERE id = ?`, id).
		Scan(&v.ID, &v.SiteKey, &v.Name, &channel, &meta, &first, &last)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	if err != nil {
		return v, fmt.Errorf("get visitor: %w", err)
	}
	_ = json.Unmarshal([]byte(meta), &v.Meta)
	v.Channel = channel
	v.FirstSeen = parseTime(first)
	v.LastSeen = parseTime(last)
	return v, nil
}

// ---------------------------------------------------------------------------
// Conversations
// ---------------------------------------------------------------------------

// CreateConversation inserts a conversation row.
func (s *Store) CreateConversation(ctx context.Context, c model.Conversation) error {
	channel := c.Channel
	if channel == "" {
		channel = model.ChannelWeb
	}
	_, err := s.db.ExecContext(ctx, `
        INSERT INTO conversations (id, site_key, visitor_id, agent_id, channel, status, unread_agent, unread_visitor, created_at, updated_at, last_message_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.SiteKey, c.VisitorID, c.AgentID, channel, c.Status, c.UnreadAgent, c.UnreadVisitor,
		fmtTime(c.CreatedAt), fmtTime(c.UpdatedAt), fmtNullableTime(c.LastMessageAt))
	if err != nil {
		return fmt.Errorf("insert conversation: %w", err)
	}
	return nil
}

const conversationSelect = `
SELECT c.id, c.site_key, c.visitor_id, c.agent_id, c.channel, c.status, c.unread_agent, c.unread_visitor,
       c.created_at, c.updated_at, c.last_message_at,
       COALESCE(v.name, ''), COALESCE(a.display_name, ''),
       COALESCE((SELECT m.content FROM messages m WHERE m.conversation_id = c.id ORDER BY m.created_at DESC LIMIT 1), ''),
       COALESCE((SELECT m.content_type FROM messages m WHERE m.conversation_id = c.id ORDER BY m.created_at DESC LIMIT 1), '')
FROM conversations c
LEFT JOIN visitors v ON v.id = c.visitor_id
LEFT JOIN agents   a ON a.id = c.agent_id`

func (s *Store) scanConversation(row scanner) (model.Conversation, error) {
	var (
		c        model.Conversation
		created  string
		updated  string
		lastMsg  sql.NullString
		lastBody string
		lastType string
	)
	err := row.Scan(&c.ID, &c.SiteKey, &c.VisitorID, &c.AgentID, &c.Channel, &c.Status, &c.UnreadAgent, &c.UnreadVisitor,
		&created, &updated, &lastMsg, &c.VisitorName, &c.AgentName, &lastBody, &lastType)
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrNotFound
	}
	if err != nil {
		return c, fmt.Errorf("scan conversation: %w", err)
	}
	c.CreatedAt = parseTime(created)
	c.UpdatedAt = parseTime(updated)
	if lastMsg.Valid && lastMsg.String != "" {
		t := parseTime(lastMsg.String)
		c.LastMessageAt = &t
	}
	c.LastMessage = lastBody
	c.LastMessageType = lastType
	return c, nil
}

// Conversation loads a conversation by id.
func (s *Store) Conversation(ctx context.Context, id string) (model.Conversation, error) {
	return s.scanConversation(s.db.QueryRowContext(ctx, conversationSelect+` WHERE c.id = ?`, id))
}

// ActiveConversationForVisitor returns the newest non-closed conversation of a
// visitor, if any.
func (s *Store) ActiveConversationForVisitor(ctx context.Context, visitorID string) (model.Conversation, error) {
	return s.scanConversation(s.db.QueryRowContext(ctx,
		conversationSelect+` WHERE c.visitor_id = ? AND c.status <> ? ORDER BY c.created_at DESC LIMIT 1`,
		visitorID, model.ConvClosed))
}

// ConversationFilter narrows the back-office conversation list.
type ConversationFilter struct {
	Status  string
	AgentID string
	Search  string
	Limit   int
}

// Conversations lists conversations ordered by activity.
func (s *Store) Conversations(ctx context.Context, f ConversationFilter) ([]model.Conversation, error) {
	query := conversationSelect + ` WHERE 1 = 1`
	args := []any{}

	switch f.Status {
	case model.ConvOpen:
		query += ` AND c.status = ?`
		args = append(args, model.ConvOpen)
	case model.ConvQueued:
		query += ` AND c.status = ?`
		args = append(args, model.ConvQueued)
	case model.ConvClosed:
		query += ` AND c.status = ?`
		args = append(args, model.ConvClosed)
	default:
		query += ` AND c.status <> ?`
		args = append(args, model.ConvClosed)
	}
	if f.AgentID != "" {
		query += ` AND c.agent_id = ?`
		args = append(args, f.AgentID)
	}
	if f.Search != "" {
		query += ` AND (v.name LIKE ? ESCAPE '\' OR c.visitor_id LIKE ? ESCAPE '\' OR c.id LIKE ? ESCAPE '\')`
		like := "%" + LikeEscape(f.Search) + "%"
		args = append(args, like, like, like)
	}

	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	query += ` ORDER BY COALESCE(c.last_message_at, c.created_at) DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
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

// Queue lists waiting conversations, oldest first.
func (s *Store) Queue(ctx context.Context) ([]model.Conversation, error) {
	rows, err := s.db.QueryContext(ctx, conversationSelect+` WHERE c.status = ? ORDER BY c.created_at ASC`, model.ConvQueued)
	if err != nil {
		return nil, fmt.Errorf("list queue: %w", err)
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

// StaleQueuedConversations lists waiting conversations whose last activity is
// older than `before`, oldest first. `last_message_at` falls back to
// `created_at` so a visitor that never wrote a word is still covered.
func (s *Store) StaleQueuedConversations(ctx context.Context, before time.Time, limit int) ([]model.Conversation, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx,
		conversationSelect+` WHERE c.status = ? AND COALESCE(c.last_message_at, c.created_at) < ? ORDER BY c.created_at ASC LIMIT ?`,
		model.ConvQueued, fmtTime(before), limit)
	if err != nil {
		return nil, fmt.Errorf("list stale queue: %w", err)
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

// CloseStaleQueued closes a conversation only while it is still waiting and its
// activity predates `before`. It reports whether a row was actually closed, so
// a conversation claimed by an agent in the meantime is left untouched.
func (s *Store) CloseStaleQueued(ctx context.Context, convID string, before time.Time) (bool, error) {
	res, err := s.db.ExecContext(ctx, `
        UPDATE conversations SET status = ?, updated_at = ?
        WHERE id = ? AND status = ? AND COALESCE(last_message_at, created_at) < ?`,
		model.ConvClosed, fmtTime(time.Now().UTC()), convID, model.ConvQueued, fmtTime(before))
	if err != nil {
		return false, fmt.Errorf("close stale conversation: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("close stale conversation: %w", err)
	}
	return n > 0, nil
}

// AssignAgent sets the owner of a conversation and opens it.
func (s *Store) AssignAgent(ctx context.Context, convID, agentID string) error {
	_, err := s.db.ExecContext(ctx, `
        UPDATE conversations SET agent_id = ?, status = ?, updated_at = ? WHERE id = ?`,
		agentID, model.ConvOpen, fmtTime(time.Now().UTC()), convID)
	if err != nil {
		return fmt.Errorf("assign conversation: %w", err)
	}
	return nil
}

// Requeue clears the owner and pushes a conversation back to the waiting queue.
func (s *Store) Requeue(ctx context.Context, convID string) error {
	_, err := s.db.ExecContext(ctx, `
        UPDATE conversations SET agent_id = '', status = ?, updated_at = ? WHERE id = ?`,
		model.ConvQueued, fmtTime(time.Now().UTC()), convID)
	if err != nil {
		return fmt.Errorf("requeue conversation: %w", err)
	}
	return nil
}

// CloseConversation marks a conversation as finished.
func (s *Store) CloseConversation(ctx context.Context, convID string) error {
	_, err := s.db.ExecContext(ctx, `
        UPDATE conversations SET status = ?, updated_at = ? WHERE id = ?`,
		model.ConvClosed, fmtTime(time.Now().UTC()), convID)
	if err != nil {
		return fmt.Errorf("close conversation: %w", err)
	}
	return nil
}

// OpenLoadPerAgent returns the number of open conversations owned by each agent.
func (s *Store) OpenLoadPerAgent(ctx context.Context) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `
        SELECT agent_id, COUNT(*) FROM conversations
        WHERE status = ? AND agent_id <> '' GROUP BY agent_id`, model.ConvOpen)
	if err != nil {
		return nil, fmt.Errorf("count open per agent: %w", err)
	}
	defer rows.Close()

	out := map[string]int{}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, fmt.Errorf("scan open load: %w", err)
		}
		out[id] = n
	}
	return out, rows.Err()
}

// ConversationStatusCounts aggregates conversations by status.
func (s *Store) ConversationStatusCounts(ctx context.Context) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM conversations GROUP BY status`)
	if err != nil {
		return nil, fmt.Errorf("count conversations: %w", err)
	}
	defer rows.Close()

	out := map[string]int{}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, fmt.Errorf("scan conversation count: %w", err)
		}
		out[status] = n
	}
	return out, rows.Err()
}

// BumpUnread increments the unread counter of one side of a conversation and
// refreshes its activity timestamps.
func (s *Store) BumpUnread(ctx context.Context, convID, side string, at time.Time) error {
	column := "unread_agent"
	if side == model.SenderVisitor {
		column = "unread_visitor"
	} else {
		column = "unread_agent"
	}
	query := fmt.Sprintf(`
        UPDATE conversations SET %s = %s + 1, updated_at = ?, last_message_at = ? WHERE id = ?`, column, column)
	if _, err := s.db.ExecContext(ctx, query, fmtTime(at), fmtTime(at), convID); err != nil {
		return fmt.Errorf("bump unread: %w", err)
	}
	return nil
}

// ClearUnread resets the unread counter for the given side.
func (s *Store) ClearUnread(ctx context.Context, convID, side string) error {
	column := "unread_agent"
	if side == model.SenderVisitor {
		column = "unread_visitor"
	}
	query := fmt.Sprintf(`UPDATE conversations SET %s = 0 WHERE id = ?`, column)
	if _, err := s.db.ExecContext(ctx, query, convID); err != nil {
		return fmt.Errorf("clear unread: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Messages
// ---------------------------------------------------------------------------

// CreateMessage persists a message and touches its conversation in one go.
func (s *Store) CreateMessage(ctx context.Context, m model.Message) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin message tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
        INSERT INTO messages (id, conversation_id, sender_type, sender_id, sender_name, content_type, content, status, client_msg_id, created_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.ConversationID, m.SenderType, m.SenderID, m.SenderName, m.ContentType, m.Content, m.Status, m.ClientMsgID, fmtTime(m.CreatedAt)); err != nil {
		return fmt.Errorf("insert message: %w", err)
	}

	column := "unread_agent"
	if m.SenderType == model.SenderVisitor {
		column = "unread_agent"
	} else if m.SenderType == model.SenderAgent {
		column = "unread_visitor"
	}
	update := fmt.Sprintf(`
        UPDATE conversations SET last_message_at = ?, updated_at = ?, %s = %s + 1 WHERE id = ?`, column, column)
	if m.SenderType == model.SenderSystem {
		update = `UPDATE conversations SET last_message_at = ?, updated_at = ? WHERE id = ?`
		if _, err := tx.ExecContext(ctx, update, fmtTime(m.CreatedAt), fmtTime(m.CreatedAt), m.ConversationID); err != nil {
			return fmt.Errorf("touch conversation: %w", err)
		}
	} else if _, err := tx.ExecContext(ctx, update, fmtTime(m.CreatedAt), fmtTime(m.CreatedAt), m.ConversationID); err != nil {
		return fmt.Errorf("touch conversation: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit message tx: %w", err)
	}
	return nil
}

// Message loads a single message by its id.
func (s *Store) Message(ctx context.Context, messageID string) (model.Message, error) {
	row := s.db.QueryRowContext(ctx, `
        SELECT id, conversation_id, sender_type, sender_id, sender_name, content_type, content, status, client_msg_id, created_at
        FROM messages WHERE id = ?`, messageID)
	m, err := scanMessage(row)
	if errors.Is(err, sql.ErrNoRows) {
		return m, ErrNotFound
	}
	return m, err
}

// Messages returns the newest `limit` messages of a conversation, oldest first.
// `before` paginates backwards when non-zero.
func (s *Store) Messages(ctx context.Context, convID string, before time.Time, limit int) ([]model.Message, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	query := `SELECT id, conversation_id, sender_type, sender_id, sender_name, content_type, content, status, client_msg_id, created_at
              FROM messages WHERE conversation_id = ?`
	args := []any{convID}
	if !before.IsZero() {
		query += ` AND created_at < ?`
		args = append(args, fmtTime(before))
	}
	query += ` ORDER BY created_at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()

	var reversed []model.Message
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		reversed = append(reversed, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]model.Message, len(reversed))
	for i, m := range reversed {
		out[len(reversed)-1-i] = m
	}
	return out, nil
}

// SearchMessages looks for a keyword in message bodies, newest first. The
// keyword is escaped here so callers may pass user input verbatim.
func (s *Store) SearchMessages(ctx context.Context, keyword, visitorID string, limit int) ([]model.Message, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	query := `
        SELECT m.id, m.conversation_id, m.sender_type, m.sender_id, m.sender_name, m.content_type, m.content, m.status, m.client_msg_id, m.created_at
        FROM messages m
        JOIN conversations c ON c.id = m.conversation_id
        WHERE m.content LIKE ? ESCAPE '\'`
	args := []any{"%" + LikeEscape(keyword) + "%"}
	if visitorID != "" {
		query += ` AND c.visitor_id = ?`
		args = append(args, visitorID)
	}
	query += ` ORDER BY m.created_at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search messages: %w", err)
	}
	defer rows.Close()

	var out []model.Message
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// MarkReadUpTo promotes every message sent by `senderType` before `upTo` to
// the `read` state and clears the matching unread counter.
func (s *Store) MarkReadUpTo(ctx context.Context, convID, senderType string, upTo time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin read tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
        UPDATE messages SET status = ? WHERE conversation_id = ? AND sender_type = ? AND status <> ? AND created_at <= ?`,
		model.MsgRead, convID, senderType, model.MsgRead, fmtTime(upTo)); err != nil {
		return fmt.Errorf("mark messages read: %w", err)
	}

	column := "unread_agent"
	if senderType == model.SenderVisitor {
		column = "unread_agent"
	} else if senderType == model.SenderAgent {
		column = "unread_visitor"
	}
	update := fmt.Sprintf(`UPDATE conversations SET %s = 0 WHERE id = ?`, column)
	if _, err := tx.ExecContext(ctx, update, convID); err != nil {
		return fmt.Errorf("reset unread: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit read tx: %w", err)
	}
	return nil
}

// DeleteMessage removes a message and repairs the conversation's activity
// stamp, so the inbox preview and its ordering never point at a withdrawn
// entry. The message body preview is derived live from the transcript and
// therefore heals on its own.
func (s *Store) DeleteMessage(ctx context.Context, convID, messageID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin recall tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE id = ? AND conversation_id = ?`, messageID, convID)
	if err != nil {
		return fmt.Errorf("delete message: %w", err)
	}
	if affected, err := result.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}

	if _, err := tx.ExecContext(ctx, `
        UPDATE conversations
        SET last_message_at = (SELECT MAX(created_at) FROM messages WHERE conversation_id = ?)
        WHERE id = ?`, convID, convID); err != nil {
		return fmt.Errorf("touch conversation: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit recall tx: %w", err)
	}
	return nil
}

func scanMessage(row scanner) (model.Message, error) {
	var (
		m       model.Message
		created string
	)
	if err := row.Scan(&m.ID, &m.ConversationID, &m.SenderType, &m.SenderID, &m.SenderName,
		&m.ContentType, &m.Content, &m.Status, &m.ClientMsgID, &created); err != nil {
		return m, fmt.Errorf("scan message: %w", err)
	}
	m.CreatedAt = parseTime(created)
	return m, nil
}

// ---------------------------------------------------------------------------
// Time helpers
// ---------------------------------------------------------------------------

func fmtTime(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func fmtNullableTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return fmtTime(*t)
}

func parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// LikeEscape escapes wildcards so user input can be used inside a LIKE clause.
func LikeEscape(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "%", "\\%")
	return strings.ReplaceAll(s, "_", "\\_")
}
