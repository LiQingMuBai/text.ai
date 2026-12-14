package store

import "testing"

func TestRebind(t *testing.T) {
	cases := []struct {
		name  string
		query string
		want  string
	}{
		{
			name:  "statement without placeholders is untouched",
			query: `SELECT COUNT(*) FROM agents WHERE role = 'admin'`,
			want:  `SELECT COUNT(*) FROM agents WHERE role = 'admin'`,
		},
		{
			name:  "one placeholder",
			query: `SELECT id FROM agents WHERE username = ?`,
			want:  `SELECT id FROM agents WHERE username = $1`,
		},
		{
			name:  "placeholders are numbered in order",
			query: `INSERT INTO agents (id, username, role) VALUES (?, ?, ?)`,
			want:  `INSERT INTO agents (id, username, role) VALUES ($1, $2, $3)`,
		},
		{
			name:  "escape clause keeps its backslash literal",
			query: `WHERE content LIKE ? ESCAPE '\'`,
			want:  `WHERE content LIKE $1 ESCAPE '\'`,
		},
		{
			name:  "question mark inside a string is data",
			query: `SELECT '?' FROM messages WHERE id = ?`,
			want:  `SELECT '?' FROM messages WHERE id = $1`,
		},
		{
			name:  "doubled quote does not end the string",
			query: `SELECT 'it''s ?' FROM messages WHERE id = ?`,
			want:  `SELECT 'it''s ?' FROM messages WHERE id = $1`,
		},
		{
			name:  "quoted identifier",
			query: `SELECT "odd ?" FROM messages WHERE id = ?`,
			want:  `SELECT "odd ?" FROM messages WHERE id = $1`,
		},
		{
			name:  "line comment",
			query: "SELECT 1 -- why ?\nWHERE a = ?",
			want:  "SELECT 1 -- why ?\nWHERE a = $1",
		},
		{
			name:  "block comment",
			query: `SELECT /* ? */ 1 WHERE a = ?`,
			want:  `SELECT /* ? */ 1 WHERE a = $1`,
		},
		{
			name:  "unterminated string is copied to the end",
			query: `SELECT '?`,
			want:  `SELECT '?`,
		},
		{
			name:  "minus and slash operators are not comments",
			query: `SELECT 1 - 1 / 1 WHERE a = ?`,
			want:  `SELECT 1 - 1 / 1 WHERE a = $1`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := rebind(tc.query); got != tc.want {
				t.Fatalf("rebind(%q)\n got %q\nwant %q", tc.query, got, tc.want)
			}
		})
	}
}
