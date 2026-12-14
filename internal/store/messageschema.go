package store

import (
	"context"
	"fmt"
	"strings"
)

// requiredMessageColumns are the columns this package writes to the messages
// table. A company database that already holds a table of that name is only
// accepted when it carries every one of them, so an unrelated table that
// happens to be called "messages" is refused instead of silently corrupted.
var requiredMessageColumns = []string{
	"id", "conversation_id", "sender_type", "sender_id", "sender_name",
	"content_type", "content", "status", "client_msg_id", "created_at",
}

// VerifyMessagesSchema checks that the messages table is usable: it exists and
// holds every column this package relies on. It is run against a company's own
// database before that database is attached, so a mismatch is caught at
// configuration time rather than on the first message that fails to store.
func (s *Store) VerifyMessagesSchema(ctx context.Context) error {
	have, err := s.messageColumns(ctx)
	if err != nil {
		return err
	}
	if len(have) == 0 {
		return fmt.Errorf("store: no messages table found in the configured database")
	}
	var missing []string
	for _, name := range requiredMessageColumns {
		if !have[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("store: messages table is missing columns: %s", strings.Join(missing, ", "))
	}
	return nil
}

// messageColumns returns the column names of the messages table, keyed for a
// set-membership check. Each dialect reports its schema differently, so the
// statement is chosen here rather than shared.
func (s *Store) messageColumns(ctx context.Context) (map[string]bool, error) {
	var query string
	switch s.db.dialect {
	case dialectSQLite:
		query = `SELECT name FROM pragma_table_info('messages')`
	case dialectPostgres:
		query = `SELECT column_name FROM information_schema.columns WHERE table_name = 'messages'`
	case dialectMySQL:
		query = `SELECT column_name FROM information_schema.columns WHERE table_name = 'messages' AND table_schema = DATABASE()`
	default:
		return nil, fmt.Errorf("store: cannot inspect schema of dialect %q", s.db.dialect)
	}

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("inspect messages schema: %w", err)
	}
	defer rows.Close()

	have := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan message column: %w", err)
		}
		have[strings.ToLower(name)] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read message columns: %w", err)
	}
	return have, nil
}
