package store

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
)

// TestFixQuery pins the placeholder rule: only PostgreSQL numbers its
// placeholders, everything else passes `?` through untouched.
func TestFixQuery(t *testing.T) {
	query := `SELECT id FROM messages WHERE conversation_id = ? AND content LIKE ? ESCAPE '\'`
	cases := []struct {
		name    string
		dialect dialect
		want    string
	}{
		{
			name:    "sqlite keeps question marks",
			dialect: dialectSQLite,
			want:    `SELECT id FROM messages WHERE conversation_id = ? AND content LIKE ? ESCAPE '\'`,
		},
		{
			name:    "mysql keeps question marks",
			dialect: dialectMySQL,
			want:    `SELECT id FROM messages WHERE conversation_id = ? AND content LIKE ? ESCAPE '\'`,
		},
		{
			name:    "postgres numbers placeholders",
			dialect: dialectPostgres,
			want:    `SELECT id FROM messages WHERE conversation_id = $1 AND content LIKE $2 ESCAPE '\'`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := fixQuery(tc.dialect, query); got != tc.want {
				t.Fatalf("fixQuery(%s)\n got %q\nwant %q", tc.dialect, got, tc.want)
			}
		})
	}
}

// TestQuoteReservedMySQL checks that MySQL's reserved `key` column is quoted,
// while the same word inside a longer identifier, a string literal or an
// already-quoted region is left alone.
func TestQuoteReservedMySQL(t *testing.T) {
	cases := []struct{ in, want string }{
		{
			in:   `SELECT config FROM sites WHERE key = ?`,
			want: "SELECT config FROM sites WHERE `key` = ?",
		},
		{
			in:   `INSERT INTO settings (key, value) VALUES (?, ?)`,
			want: "INSERT INTO settings (`key`, value) VALUES (?, ?)",
		},
		{
			in:   `UPDATE sites SET site_key = ? WHERE key = ?`,
			want: "UPDATE sites SET site_key = ? WHERE `key` = ?",
		},
		{
			in:   "INSERT INTO sites (`key`, name) VALUES (?, ?)",
			want: "INSERT INTO sites (`key`, name) VALUES (?, ?)",
		},
		{
			in:   `SELECT 'key' AS label FROM sites`,
			want: `SELECT 'key' AS label FROM sites`,
		},
		{
			in:   `SELECT monKey FROM t`,
			want: `SELECT monKey FROM t`,
		},
	}
	for _, tc := range cases {
		if got := quoteReservedMySQL(tc.in); got != tc.want {
			t.Fatalf("quoteReservedMySQL(%q)\n got %q\nwant %q", tc.in, got, tc.want)
		}
	}
}

// TestUpsertHelpers pins the two spellings an idempotent INSERT has: the
// excluded.col / table.col form for SQLite/PostgreSQL and the VALUES(col) /
// bare-column form for MySQL.
func TestUpsertHelpers(t *testing.T) {
	for _, d := range []dialect{dialectSQLite, dialectPostgres} {
		if got := upsertNew(d, "meta"); got != "excluded.meta" {
			t.Fatalf("%s: upsertNew = %q", d, got)
		}
		if got := upsertOld(d, "visitors", "name"); got != "visitors.name" {
			t.Fatalf("%s: upsertOld = %q", d, got)
		}
		if got := upsertUpdateHead(d, "id"); got != "ON CONFLICT(id) DO UPDATE SET" {
			t.Fatalf("%s: upsertUpdateHead = %q", d, got)
		}
		if got := upsertIgnoreTail(d, "key"); got != " ON CONFLICT(key) DO NOTHING" {
			t.Fatalf("%s: upsertIgnoreTail = %q", d, got)
		}
	}
	if got := upsertNew(dialectMySQL, "meta"); got != "VALUES(meta)" {
		t.Fatalf("mysql: upsertNew = %q", got)
	}
	if got := upsertOld(dialectMySQL, "visitors", "name"); got != "name" {
		t.Fatalf("mysql: upsertOld = %q", got)
	}
	if got := upsertUpdateHead(dialectMySQL, "id"); got != "ON DUPLICATE KEY UPDATE" {
		t.Fatalf("mysql: upsertUpdateHead = %q", got)
	}
	if got := upsertIgnoreTail(dialectMySQL, "key"); got != "" {
		t.Fatalf("mysql: upsertIgnoreTail must be empty (INSERT IGNORE is used), got %q", got)
	}
}

// TestSchemaStatementsDialects checks that each dialect gets its own core
// schema: MySQL must not carry the unquoted reserved `key`, and neither MySQL
// nor the others should mix their cores up.
func TestSchemaStatementsDialects(t *testing.T) {
	for _, d := range []dialect{dialectSQLite, dialectPostgres} {
		for _, stmt := range schemaStatements(d) {
			if strings.Contains(stmt, "ENGINE=InnoDB") {
				t.Fatalf("%s must not use the MySQL schema", d)
			}
		}
	}
	mysql := schemaStatements(dialectMySQL)
	var hasInnoDB bool
	for _, stmt := range mysql {
		if strings.Contains(stmt, "ENGINE=InnoDB") {
			hasInnoDB = true
		}
		if strings.Contains(stmt, "CREATE INDEX IF NOT EXISTS") {
			t.Fatalf("mysql must not use CREATE INDEX IF NOT EXISTS:\n%s", stmt)
		}
	}
	if !hasInnoDB {
		t.Fatalf("mysql schema is missing its InnoDB tables")
	}
	if len(mysql) <= len(messagesStatements(dialectMySQL)) {
		t.Fatalf("mysql schema should hold the core tables plus messages")
	}
}

// TestMessagesStatements checks the DDL a message backend is created with. The
// MySQL variant cannot use "CREATE INDEX IF NOT EXISTS", so its indexes have to
// live inside the table; the other dialects keep them as separate statements.
func TestMessagesStatements(t *testing.T) {
	for _, d := range []dialect{dialectSQLite, dialectPostgres} {
		got := messagesStatements(d)
		if len(got) != len(messagesSchema) {
			t.Fatalf("%s: got %d statements, want %d", d, len(got), len(messagesSchema))
		}
		for i := range got {
			if got[i] != messagesSchema[i] {
				t.Fatalf("%s: statement %d differs from messagesSchema", d, i)
			}
		}
	}

	mysql := messagesStatements(dialectMySQL)
	if len(mysql) != 1 {
		t.Fatalf("mysql: got %d statements, want 1", len(mysql))
	}
	ddl := mysql[0]
	for _, want := range []string{"ENGINE=InnoDB", "CHARSET=utf8mb4", "KEY idx_msg_conv", "KEY idx_msg_client"} {
		if !strings.Contains(ddl, want) {
			t.Fatalf("mysql DDL is missing %q:\n%s", want, ddl)
		}
	}
	if strings.Contains(ddl, "CREATE INDEX") {
		t.Fatalf("mysql DDL must not use CREATE INDEX:\n%s", ddl)
	}
}

// TestOpenMessagesSQLite proves the messages-only schema is enough to store and
// read a message, which is the shape an attached customer database takes.
func TestOpenMessagesSQLite(t *testing.T) {
	ctx := context.Background()
	// A file rather than ":memory:": the second open has to hit the same
	// database to prove the schema and its indexes are idempotent.
	dsn := t.TempDir() + "/messages.db"
	st, err := OpenMessages(ctx, Options{DSN: dsn})
	if err != nil {
		t.Fatalf("open messages backend: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	// Applying the schema a second time must stay a no-op, so a restart against
	// an existing customer database is safe.
	second, err := OpenMessages(ctx, Options{DSN: dsn})
	if err != nil {
		t.Fatalf("schema must be idempotent: %v", err)
	}
	_ = second.Close()

	m := model.Message{
		ID: id.New("msg"), ConversationID: id.New("cnv"), SenderType: model.SenderVisitor,
		SenderName: "Ada", ContentType: "text", Content: "hello",
		Status: model.MsgSent, ClientMsgID: id.New("cli"), CreatedAt: time.Now().UTC(),
	}
	if err := insertMessage(ctx, st.db, m); err != nil {
		t.Fatalf("insert message: %v", err)
	}
	got, err := st.messageByID(ctx, m.ID)
	if err != nil {
		t.Fatalf("read message back: %v", err)
	}
	if got.ID != m.ID || got.Content != m.Content || !got.CreatedAt.Equal(m.CreatedAt) {
		t.Fatalf("message round-trip: %+v", got)
	}
}

// TestMySQLMessages exercises a real MySQL message backend. It is skipped unless
// TEXTAI_TEST_MYSQL_DSN points at a scratch database.
func TestMySQLMessages(t *testing.T) {
	dsn := os.Getenv("TEXTAI_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("TEXTAI_TEST_MYSQL_DSN is not set; skipping the mysql integration test")
	}

	ctx := context.Background()
	st, err := OpenMessages(ctx, Options{Driver: DriverMySQL, DSN: dsn})
	if err != nil {
		t.Fatalf("open mysql messages backend: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	// A second open must not fail on the already-created table or its indexes.
	if _, err := OpenMessages(ctx, Options{Driver: DriverMySQL, DSN: dsn}); err != nil {
		t.Fatalf("mysql schema must be idempotent: %v", err)
	}

	convID := id.New("cnv")
	m := model.Message{
		ID: id.New("msg"), ConversationID: convID, SenderType: model.SenderVisitor,
		SenderName: "Ada", ContentType: "text", Content: "mysql hello " + convID,
		Status: model.MsgSent, ClientMsgID: id.New("cli"), CreatedAt: time.Now().UTC(),
	}
	if err := insertMessage(ctx, st.db, m); err != nil {
		t.Fatalf("insert message: %v", err)
	}
	got, err := st.messageByID(ctx, m.ID)
	if err != nil {
		t.Fatalf("read message back: %v", err)
	}
	if got.ID != m.ID || got.Content != m.Content {
		t.Fatalf("message round-trip: %+v", got)
	}
}
