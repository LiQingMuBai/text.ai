// Package store persists agents, visitors, conversations and messages. It is
// the only package that talks SQL.
//
// A deployment runs on either SQLite (the default: one file next to the binary,
// nothing to install) or PostgreSQL (a real server, one database per company).
// Statements are written once with `?` placeholders and rewritten to the `$1`,
// `$2` … form on the way to postgres, so no query exists in two dialects.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/masion/textai/internal/model"

	_ "github.com/go-sql-driver/mysql" // mysql driver, used only by message backends, "mysql"
	_ "github.com/jackc/pgx/v5/stdlib" // postgres driver, registered as "pgx"
	_ "modernc.org/sqlite"             // pure-Go sqlite driver, keeps the binary cgo-free
)

// ErrNotFound is returned when a requested row does not exist.
var ErrNotFound = errors.New("store: not found")

// Driver names accepted by Options.Driver.
const (
	// DriverSQLite keeps everything in one local file.
	DriverSQLite = "sqlite"
	// DriverPostgres keeps everything in a PostgreSQL server.
	DriverPostgres = "postgres"
	// DriverMySQL is only ever a message backend: a company may keep its chat
	// transcripts in MySQL while every other table stays in the main database.
	DriverMySQL = "mysql"
)

// dialect identifies the SQL a connection speaks. Statements in this package
// are written once with `?` placeholders; only PostgreSQL needs them reworded.
type dialect string

const (
	dialectSQLite   dialect = "sqlite"
	dialectPostgres dialect = "postgres"
	dialectMySQL    dialect = "mysql"
)

// memSeq names in-memory databases so distinct stores never share one.
var memSeq atomic.Uint64

// Options describes the database a Store is opened on.
type Options struct {
	// Driver is DriverSQLite (the default when empty) or DriverPostgres.
	Driver string
	// DSN is the SQLite file path, the literal ":memory:" for a throw-away
	// SQLite database, or a PostgreSQL connection string.
	DSN string
	// MaxOpenConns caps the connection pool. Zero picks the driver default.
	MaxOpenConns int
	// SkipPing defers the connectivity check from open time to the first
	// statement. It is used when attaching a company's message backend at
	// startup: the process must come up even when that server is down, so the
	// send path (not the boot path) reports the failure.
	SkipPing bool
}

// Store wraps the database handle.
type Store struct {
	db *db
	// messages, when set, is the database that holds the messages table. A
	// company may keep its chat transcripts in its own PostgreSQL or MySQL
	// server while every other table stays here; a nil pointer means messages
	// live in this same database. It is an atomic pointer so a company can
	// switch its message database while the service is running.
	messages atomic.Pointer[Store]
}

// AttachMessages routes message storage to an external database. Passing nil
// restores the default, where messages live in this store. The swap is atomic,
// so it is safe to call while requests are in flight.
func (s *Store) AttachMessages(ms *Store) { s.messages.Store(ms) }

// messageBackend returns the database holding messages: the attached one when a
// company configured its own, otherwise this store.
func (s *Store) messageBackend() *Store {
	if ms := s.messages.Load(); ms != nil {
		return ms
	}
	return s
}

// execer is what *db and *tx have in common, so a statement can run either on
// the pool or inside a transaction.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// db is *sql.DB plus the placeholder rewrite a dialect may need. Every
// statement in this package runs through it, which is what lets the SQL itself
// stay dialect neutral.
type db struct {
	*sql.DB
	dialect dialect
}

func (d *db) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return d.DB.ExecContext(ctx, fixQuery(d.dialect, query), args...)
}

func (d *db) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return d.DB.QueryContext(ctx, fixQuery(d.dialect, query), args...)
}

func (d *db) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return d.DB.QueryRowContext(ctx, fixQuery(d.dialect, query), args...)
}

func (d *db) BeginTx(ctx context.Context, opts *sql.TxOptions) (*tx, error) {
	inner, err := d.DB.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &tx{Tx: inner, dialect: d.dialect}, nil
}

// tx is *sql.Tx with the same placeholder rewrite as db.
type tx struct {
	*sql.Tx
	dialect dialect
}

func (t *tx) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return t.Tx.ExecContext(ctx, fixQuery(t.dialect, query), args...)
}

func (t *tx) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return t.Tx.QueryContext(ctx, fixQuery(t.dialect, query), args...)
}

func (t *tx) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return t.Tx.QueryRowContext(ctx, fixQuery(t.dialect, query), args...)
}

// fixQuery adapts a statement to the dialect it is about to run on. Only
// PostgreSQL numbers its placeholders, so SQLite and MySQL pass a `?` through
// unchanged.
func fixQuery(d dialect, query string) string {
	if d == dialectPostgres {
		return rebind(query)
	}
	return query
}

// Open opens the database described by opts and applies the full schema. It
// accepts the drivers a whole deployment runs on; MySQL only ever appears as an
// external message backend, so it is handled by OpenMessages instead.
func Open(ctx context.Context, opts Options) (*Store, error) {
	switch opts.Driver {
	case "", DriverSQLite:
		return openWithSchema(ctx, opts, dialectSQLite)
	case DriverPostgres:
		return openWithSchema(ctx, opts, dialectPostgres)
	default:
		return nil, fmt.Errorf("store: unknown driver %q", opts.Driver)
	}
}

// OpenMessages opens a database that holds nothing but the messages table. It
// is how a company's own PostgreSQL or MySQL server becomes this store's
// message backend, so unlike Open it also accepts MySQL.
func OpenMessages(ctx context.Context, opts Options) (*Store, error) {
	var d dialect
	switch opts.Driver {
	case "", DriverSQLite:
		d = dialectSQLite
	case DriverPostgres:
		d = dialectPostgres
	case DriverMySQL:
		d = dialectMySQL
	default:
		return nil, fmt.Errorf("store: unknown driver %q", opts.Driver)
	}

	raw, err := openConnection(ctx, opts, d)
	if err != nil {
		return nil, err
	}
	s := &Store{db: &db{DB: raw, dialect: d}}
	for _, stmt := range messagesStatements(d) {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			_ = raw.Close()
			return nil, fmt.Errorf("apply messages schema: %w", err)
		}
	}
	return s, nil
}

// openWithSchema opens the main database and applies the whole schema.
func openWithSchema(ctx context.Context, opts Options, d dialect) (*Store, error) {
	raw, err := openConnection(ctx, opts, d)
	if err != nil {
		return nil, err
	}
	s := &Store{db: &db{DB: raw, dialect: d}}
	if err := s.migrate(ctx); err != nil {
		_ = raw.Close()
		return nil, err
	}
	return s, nil
}

// openConnection dials the server for a dialect, sets the pool limits and makes
// sure the connection works. It touches no schema.
func openConnection(ctx context.Context, opts Options, d dialect) (*sql.DB, error) {
	var (
		raw *sql.DB
		err error
	)
	switch d {
	case dialectSQLite:
		raw, err = openSQLiteConn(opts)
	case dialectPostgres:
		if opts.DSN == "" {
			return nil, errors.New("store: postgres driver needs a DSN")
		}
		raw, err = sql.Open("pgx", opts.DSN)
	case dialectMySQL:
		if opts.DSN == "" {
			return nil, errors.New("store: mysql driver needs a DSN")
		}
		raw, err = sql.Open("mysql", opts.DSN)
	default:
		return nil, fmt.Errorf("store: unknown dialect %q", d)
	}
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", d, err)
	}

	// One company owns one database, so the pool stays deliberately small: a
	// platform hosting many companies holds one pool per company.
	maxOpen, maxIdle := 10, 2
	if d == dialectSQLite {
		maxOpen, maxIdle = 8, 4
	}
	if opts.MaxOpenConns > 0 {
		maxOpen = opts.MaxOpenConns
	}
	raw.SetMaxOpenConns(maxOpen)
	raw.SetMaxIdleConns(maxIdle)
	raw.SetConnMaxLifetime(time.Hour)

	if err := raw.PingContext(ctx); err != nil {
		if !opts.SkipPing {
			_ = raw.Close()
			return nil, fmt.Errorf("ping %s: %w", d, err)
		}
	}
	return raw, nil
}

// openSQLiteConn builds the DSN for a SQLite database, creating the file's
// parent directory when needed, and hands back an unpinged pool.
func openSQLiteConn(opts Options) (*sql.DB, error) {
	path := opts.DSN
	if path == "" {
		path = ":memory:"
	}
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
	return sql.Open("sqlite", dsn)
}

// Close releases the database handle.
func (s *Store) Close() error { return s.db.Close() }

// Ping verifies that the database is reachable. It is used to report the live
// status of a company's message backend to the console.
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// messagesSchema is the DDL of the messages table and the indexes that back
// history lookups, written for SQLite and PostgreSQL. It is applied as part of
// the main schema and, on its own, when a company attaches its own database.
var messagesSchema = []string{
	`CREATE TABLE IF NOT EXISTS messages (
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
)`,
	`CREATE INDEX IF NOT EXISTS idx_msg_conv ON messages(conversation_id, created_at)`,
	`CREATE INDEX IF NOT EXISTS idx_msg_client ON messages(conversation_id, client_msg_id)`,
}

// messagesStatements returns the DDL that creates the messages table in the
// given dialect. MySQL has no "CREATE INDEX IF NOT EXISTS", so there the
// indexes are declared inside the table, which "CREATE TABLE IF NOT EXISTS"
// keeps idempotent. The text columns also get bounded types there, because
// MySQL cannot put a TEXT column in a primary key.
func messagesStatements(d dialect) []string {
	if d != dialectMySQL {
		return messagesSchema
	}
	return []string{`CREATE TABLE IF NOT EXISTS messages (
    id              VARCHAR(64)  NOT NULL PRIMARY KEY,
    conversation_id VARCHAR(64)  NOT NULL,
    sender_type     VARCHAR(16)  NOT NULL,
    sender_id       VARCHAR(64)  NOT NULL DEFAULT '',
    sender_name     VARCHAR(191) NOT NULL DEFAULT '',
    content_type    VARCHAR(16)  NOT NULL DEFAULT 'text',
    content         MEDIUMTEXT   NOT NULL,
    status          VARCHAR(16)  NOT NULL DEFAULT 'sent',
    client_msg_id   VARCHAR(64)  NOT NULL DEFAULT '',
    created_at      VARCHAR(40)  NOT NULL,
    KEY idx_msg_conv (conversation_id, created_at),
    KEY idx_msg_client (conversation_id, client_msg_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`}
}

// schemaStatements is the DDL of every table, one statement per element. Both
// backends apply it statement by statement: SQLite does not mind either way and
// PostgreSQL refuses several statements in a single call.
var schemaStatements = append([]string{
	`CREATE TABLE IF NOT EXISTS agents (
    id             TEXT PRIMARY KEY,
    username       TEXT NOT NULL UNIQUE,
    password_hash  TEXT NOT NULL,
    display_name   TEXT NOT NULL,
    role           TEXT NOT NULL DEFAULT 'agent',
    status         TEXT NOT NULL DEFAULT 'offline',
    max_concurrent INTEGER NOT NULL DEFAULT 100,
    created_at     TEXT NOT NULL
)`,
	`CREATE TABLE IF NOT EXISTS sites (
    key        TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    config     TEXT NOT NULL DEFAULT '{}',
    created_at TEXT NOT NULL
)`,
	`CREATE TABLE IF NOT EXISTS visitors (
    id         TEXT PRIMARY KEY,
    site_key   TEXT NOT NULL,
    name       TEXT NOT NULL DEFAULT '',
    channel    TEXT NOT NULL DEFAULT 'web',
    meta       TEXT NOT NULL DEFAULT '{}',
    note           TEXT NOT NULL DEFAULT '',
    note_updated_by TEXT NOT NULL DEFAULT '',
    note_updated_at TEXT,
    first_seen TEXT NOT NULL,
    last_seen  TEXT NOT NULL
)`,
	`CREATE TABLE IF NOT EXISTS conversations (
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
    last_message_at      TEXT,
    last_message_preview TEXT NOT NULL DEFAULT '',
    last_message_type    TEXT NOT NULL DEFAULT 'text'
)`,
	`CREATE INDEX IF NOT EXISTS idx_conv_status  ON conversations(status, created_at)`,
	`CREATE INDEX IF NOT EXISTS idx_conv_visitor ON conversations(visitor_id, status)`,
	`CREATE INDEX IF NOT EXISTS idx_conv_agent   ON conversations(agent_id, status)`,
	`CREATE TABLE IF NOT EXISTS ratings (
    id              TEXT PRIMARY KEY,
    conversation_id TEXT NOT NULL,
    score           INTEGER NOT NULL,
    comment         TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL
)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_rating_conv ON ratings(conversation_id)`,
	`CREATE INDEX IF NOT EXISTS idx_rating_created ON ratings(created_at)`,
	`CREATE TABLE IF NOT EXISTS audit_log (
    id         TEXT PRIMARY KEY,
    actor_id   TEXT NOT NULL DEFAULT '',
    actor_name TEXT NOT NULL DEFAULT '',
    action     TEXT NOT NULL,
    target     TEXT NOT NULL DEFAULT '',
    detail     TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
)`,
	`CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_log(created_at)`,
	`CREATE TABLE IF NOT EXISTS settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
)`,
}, messagesSchema...)

// columnsAddedLater are the columns that appeared after the first release and
// therefore are missing from databases created by it. The whole definition
// (name, type, default) travels with each entry, so columns with different
// defaults are handled without special cases.
var columnsAddedLater = []struct{ table, definition string }{
	{"visitors", `channel TEXT NOT NULL DEFAULT 'web'`},
	{"visitors", `note TEXT NOT NULL DEFAULT ''`},
	{"visitors", `note_updated_by TEXT NOT NULL DEFAULT ''`},
	{"visitors", `note_updated_at TEXT`},
	{"conversations", `channel TEXT NOT NULL DEFAULT 'web'`},
	{"conversations", `last_message_preview TEXT NOT NULL DEFAULT ''`},
	{"conversations", `last_message_type TEXT NOT NULL DEFAULT 'text'`},
}

func (s *Store) migrate(ctx context.Context) error {
	for _, stmt := range schemaStatements {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("apply schema: %w", err)
		}
	}

	// PostgreSQL can add a column conditionally; SQLite has no "ADD COLUMN IF
	// NOT EXISTS", so there the statement is attempted and a duplicate-column
	// error is treated as success.
	for _, c := range columnsAddedLater {
		stmt := fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s`, c.table, c.definition)
		if s.db.dialect == dialectPostgres {
			stmt = fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS %s`, c.table, c.definition)
		}
		if _, err := s.db.ExecContext(ctx, stmt); err != nil && !isDuplicateColumn(err) {
			return fmt.Errorf("migrate column: %w", err)
		}
	}
	return nil
}

// isDuplicateColumn reports SQLite's "column already exists" error, which is
// how a repeated ADD COLUMN is tolerated there.
func isDuplicateColumn(err error) bool {
	return err != nil && strings.Contains(err.Error(), "duplicate column")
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
		v         model.Visitor
		meta      string
		channel   string
		first     string
		last      string
		noteAt    sql.NullString
	)
	err := s.db.QueryRowContext(ctx, `
        SELECT id, site_key, name, channel, meta, first_seen, last_seen, note, note_updated_by, note_updated_at
        FROM visitors WHERE id = ?`, id).
		Scan(&v.ID, &v.SiteKey, &v.Name, &channel, &meta, &first, &last, &v.Note, &v.NoteUpdatedBy, &noteAt)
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
	if noteAt.Valid && noteAt.String != "" {
		t := parseTime(noteAt.String)
		v.NoteUpdatedAt = &t
	}
	return v, nil
}

// SetVisitorNote records the private remark an agent keeps about a visitor. The
// author's display name and the update time travel with the text so the console
// can show who last edited the note and when.
func (s *Store) SetVisitorNote(ctx context.Context, visitorID, note, author string) error {
	res, err := s.db.ExecContext(ctx, `
        UPDATE visitors SET note = ?, note_updated_by = ?, note_updated_at = ? WHERE id = ?`,
		note, author, fmtTime(time.Now().UTC()), visitorID)
	if err != nil {
		return fmt.Errorf("set visitor note: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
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

// conversationSelect reads a conversation with everything a console row needs.
// The inbox preview comes from the conversation's own columns rather than from
// the transcript, so this query keeps working when messages live in a separate
// database that this one cannot join against.
const conversationSelect = `
SELECT c.id, c.site_key, c.visitor_id, c.agent_id, c.channel, c.status, c.unread_agent, c.unread_visitor,
       c.created_at, c.updated_at, c.last_message_at,
       COALESCE(v.name, ''), COALESCE(v.note, ''), COALESCE(a.display_name, ''),
       c.last_message_preview, c.last_message_type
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
		&created, &updated, &lastMsg, &c.VisitorName, &c.VisitorNote, &c.AgentName, &lastBody, &lastType)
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

// CreateMessage persists a message and refreshes the conversation's counters
// and preview. When messages live beside every other table the two halves share
// one transaction; when a company keeps its messages in its own database they
// run in sequence, because the two servers cannot share a transaction.
func (s *Store) CreateMessage(ctx context.Context, m model.Message) error {
	backend := s.messageBackend()
	if backend == s {
		// Default deployment: one database, so the insert and the derived
		// conversation state either both land or neither does.
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin message tx: %w", err)
		}
		defer func() { _ = tx.Rollback() }()

		if err := insertMessage(ctx, tx, m); err != nil {
			return err
		}
		if err := touchConversation(ctx, tx, m); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit message tx: %w", err)
		}
		return nil
	}

	// The company's own database is the source of truth for messages: a failed
	// write fails the send, and nothing is stored here, because a message the
	// customer cannot find in their own database has not really been kept.
	if err := insertMessage(ctx, backend.db, m); err != nil {
		return err
	}
	// Counters and preview stay here. They are a derived view that the next
	// message or a reload can recompute, so a hiccup updating them must not
	// turn a stored message into a failed send.
	if err := touchConversation(ctx, s.db, m); err != nil {
		slog.Error("message stored but conversation state was not updated",
			"conversation", m.ConversationID, "error", err)
	}
	return nil
}

// insertMessage writes one row into messages. It takes an execer rather than
// reaching for a connection itself so it can run on the pool or inside a
// transaction, and against whichever database holds messages.
func insertMessage(ctx context.Context, ex execer, m model.Message) error {
	if _, err := ex.ExecContext(ctx, `
        INSERT INTO messages (id, conversation_id, sender_type, sender_id, sender_name, content_type, content, status, client_msg_id, created_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.ConversationID, m.SenderType, m.SenderID, m.SenderName, m.ContentType, m.Content, m.Status, m.ClientMsgID, fmtTime(m.CreatedAt)); err != nil {
		return fmt.Errorf("insert message: %w", err)
	}
	return nil
}

// touchConversation refreshes the derived conversation state after a message:
// its activity timestamps, the inbox preview, and the unread counter of the
// side the message was sent to. A system message moves the timestamps and the
// preview but bumps no counter.
func touchConversation(ctx context.Context, ex execer, m model.Message) error {
	at := fmtTime(m.CreatedAt)
	if m.SenderType == model.SenderSystem {
		if _, err := ex.ExecContext(ctx, `
            UPDATE conversations
            SET last_message_at = ?, updated_at = ?, last_message_preview = ?, last_message_type = ?
            WHERE id = ?`, at, at, m.Content, m.ContentType, m.ConversationID); err != nil {
			return fmt.Errorf("touch conversation: %w", err)
		}
		return nil
	}
	column := unreadCounterFor(m.SenderType)
	query := fmt.Sprintf(`
        UPDATE conversations
        SET last_message_at = ?, updated_at = ?, last_message_preview = ?, last_message_type = ?, %s = %s + 1
        WHERE id = ?`, column, column)
	if _, err := ex.ExecContext(ctx, query, at, at, m.Content, m.ContentType, m.ConversationID); err != nil {
		return fmt.Errorf("touch conversation: %w", err)
	}
	return nil
}

// unreadCounterFor names the unread counter that tracks messages sent by the
// given sender: an agent's reply is unread for the visitor and vice versa, and
// anything else is treated as agent-side traffic.
func unreadCounterFor(senderType string) string {
	if senderType == model.SenderAgent {
		return "unread_visitor"
	}
	return "unread_agent"
}

// Message loads a single message by its id.
func (s *Store) Message(ctx context.Context, messageID string) (model.Message, error) {
	return s.messageBackend().messageByID(ctx, messageID)
}

// messageByID reads one message from this store's messages table.
func (s *Store) messageByID(ctx context.Context, messageID string) (model.Message, error) {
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
	return s.messageBackend().messagesOf(ctx, convID, before, limit)
}

// messagesOf reads a page of a conversation's history from this store's
// messages table.
func (s *Store) messagesOf(ctx context.Context, convID string, before time.Time, limit int) ([]model.Message, error) {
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
// keyword is escaped here so callers may pass user input verbatim. A visitor
// filter is resolved to conversation ids in this database first, because the
// database holding messages may be the customer's own and cannot be joined to
// conversations.
func (s *Store) SearchMessages(ctx context.Context, keyword, visitorID string, limit int) ([]model.Message, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var convIDs []string
	if visitorID != "" {
		ids, err := s.conversationIDsOfVisitor(ctx, visitorID)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			return nil, nil
		}
		convIDs = ids
	}
	return s.messageBackend().searchMessages(ctx, keyword, convIDs, limit)
}

// searchMessages scans this store's own messages table for a keyword, optionally
// restricted to a set of conversations (nil means every conversation). It is a
// pure message primitive: it reads nothing else, so it runs just as well against
// a customer's database.
func (s *Store) searchMessages(ctx context.Context, keyword string, convIDs []string, limit int) ([]model.Message, error) {
	query := `
        SELECT id, conversation_id, sender_type, sender_id, sender_name, content_type, content, status, client_msg_id, created_at
        FROM messages
        WHERE content LIKE ? ESCAPE '\'`
	args := []any{"%" + LikeEscape(keyword) + "%"}
	if convIDs != nil {
		query += ` AND conversation_id IN (` + placeholders(len(convIDs)) + `)`
		for _, id := range convIDs {
			args = append(args, id)
		}
	}
	query += ` ORDER BY created_at DESC LIMIT ?`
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

// countMessagesInConversations counts this store's messages that belong to any
// of the given conversations. The ids are batched to stay within a backend's
// placeholder limit, and the batches simply add up.
func (s *Store) countMessagesInConversations(ctx context.Context, convIDs []string) (int, error) {
	total := 0
	err := forEachChunk(convIDs, func(batch []string) error {
		args := make([]any, 0, len(batch))
		for _, id := range batch {
			args = append(args, id)
		}
		var n int
		if err := s.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM messages WHERE conversation_id IN (`+placeholders(len(batch))+`)`, args...).Scan(&n); err != nil {
			return fmt.Errorf("count messages: %w", err)
		}
		total += n
		return nil
	})
	if err != nil {
		return 0, err
	}
	return total, nil
}

// placeholders renders the `?, ?, ?` run that fills an IN clause. Callers pass a
// positive count, which the chunking helper guarantees.
func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat("?,", n-1) + "?"
}

// forEachChunk hands fn successive batches of ids. A report over a busy window
// can name more conversations than a backend allows placeholders in a single
// statement; batching keeps each statement small. Order is irrelevant for the
// callers, which accumulate into maps or totals.
func forEachChunk(ids []string, fn func(batch []string) error) error {
	const size = 500
	for start := 0; start < len(ids); start += size {
		end := start + size
		if end > len(ids) {
			end = len(ids)
		}
		if err := fn(ids[start:end]); err != nil {
			return err
		}
	}
	return nil
}

// MarkReadUpTo promotes every message sent by `senderType` before `upTo` to
// the `read` state and clears the matching unread counter.
func (s *Store) MarkReadUpTo(ctx context.Context, convID, senderType string, upTo time.Time) error {
	backend := s.messageBackend()
	if _, err := backend.db.ExecContext(ctx, `
        UPDATE messages SET status = ? WHERE conversation_id = ? AND sender_type = ? AND status <> ? AND created_at <= ?`,
		model.MsgRead, convID, senderType, model.MsgRead, fmtTime(upTo)); err != nil {
		return fmt.Errorf("mark messages read: %w", err)
	}

	// The unread counter lives here and is derived state: once the messages are
	// marked read, a failure to reset the counter must not fail the call.
	column := unreadCounterFor(senderType)
	if _, err := s.db.ExecContext(ctx, fmt.Sprintf(`UPDATE conversations SET %s = 0 WHERE id = ?`, column), convID); err != nil {
		slog.Error("messages marked read but the unread counter was not reset",
			"conversation", convID, "error", err)
	}
	return nil
}

// DeleteMessage removes a message and repairs the conversation's activity
// stamp and inbox preview, so neither the ordering nor the preview ever points
// at a withdrawn entry. The preview is no longer read live from the transcript,
// so it is recomputed here from the newest message left.
func (s *Store) DeleteMessage(ctx context.Context, convID, messageID string) error {
	backend := s.messageBackend()
	removed, err := backend.deleteMessage(ctx, convID, messageID)
	if err != nil {
		return err
	}
	if !removed {
		return ErrNotFound
	}

	last, ok, err := backend.lastMessageOf(ctx, convID)
	if err != nil {
		return err
	}
	var lastAt any
	preview, contentType := "", "text"
	if ok {
		lastAt = fmtTime(last.CreatedAt)
		preview, contentType = last.Content, last.ContentType
	}
	if _, err := s.db.ExecContext(ctx, `
        UPDATE conversations
        SET last_message_at = ?, last_message_preview = ?, last_message_type = ?
        WHERE id = ?`, lastAt, preview, contentType, convID); err != nil {
		return fmt.Errorf("touch conversation: %w", err)
	}
	return nil
}

// deleteMessage removes one message from this store's messages table and
// reports whether a row was actually there.
func (s *Store) deleteMessage(ctx context.Context, convID, messageID string) (bool, error) {
	result, err := s.db.ExecContext(ctx, `DELETE FROM messages WHERE id = ? AND conversation_id = ?`, messageID, convID)
	if err != nil {
		return false, fmt.Errorf("delete message: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("delete message: %w", err)
	}
	return affected > 0, nil
}

// lastMessageOf returns the newest message of a conversation, if any, so the
// conversation preview can be rebuilt after a recall.
func (s *Store) lastMessageOf(ctx context.Context, convID string) (model.Message, bool, error) {
	row := s.db.QueryRowContext(ctx, `
        SELECT id, conversation_id, sender_type, sender_id, sender_name, content_type, content, status, client_msg_id, created_at
        FROM messages WHERE conversation_id = ? ORDER BY created_at DESC LIMIT 1`, convID)
	m, err := scanMessage(row)
	if errors.Is(err, sql.ErrNoRows) {
		return m, false, nil
	}
	if err != nil {
		return m, false, err
	}
	return m, true, nil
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
