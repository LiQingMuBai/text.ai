package store

import (
	"strconv"
	"strings"
)

// rebind rewrites the `?` placeholders this package writes into the `$1`, `$2`
// … form PostgreSQL expects, so one copy of every statement serves both
// backends. A question mark is only a placeholder in code: inside a string
// literal, a quoted identifier or a comment it is plain data and is copied
// through untouched. That matters for the queries here, which search with
// `content LIKE ? ESCAPE '\'`.
func rebind(query string) string {
	out := strings.Builder{}
	// One placeholder becomes two bytes, so a little slack keeps the common
	// case at a single allocation.
	out.Grow(len(query) + 8)

	n := 0
	for i := 0; i < len(query); i++ {
		switch c := query[i]; c {
		case '\'', '"':
			i = copyQuoted(&out, query, i)
		case '-':
			if i+1 < len(query) && query[i+1] == '-' {
				i = copyLineComment(&out, query, i)
				continue
			}
			out.WriteByte(c)
		case '/':
			if i+1 < len(query) && query[i+1] == '*' {
				i = copyBlockComment(&out, query, i)
				continue
			}
			out.WriteByte(c)
		case '?':
			n++
			out.WriteByte('$')
			out.WriteString(strconv.Itoa(n))
		default:
			out.WriteByte(c)
		}
	}
	return out.String()
}

// copyQuoted copies the string literal or quoted identifier that starts at
// `from` and returns the index of its last byte. A doubled quote ('' inside a
// string, "" inside an identifier) is an escaped quote rather than the end.
func copyQuoted(out *strings.Builder, query string, from int) int {
	quote := query[from]
	out.WriteByte(quote)
	for i := from + 1; i < len(query); i++ {
		out.WriteByte(query[i])
		if query[i] != quote {
			continue
		}
		if i+1 < len(query) && query[i+1] == quote {
			out.WriteByte(quote)
			i++
			continue
		}
		return i
	}
	// Unterminated: consume the rest of the query.
	return len(query) - 1
}

// copyLineComment copies a `-- …` comment up to and including its newline.
func copyLineComment(out *strings.Builder, query string, from int) int {
	for i := from; i < len(query); i++ {
		out.WriteByte(query[i])
		if query[i] == '\n' {
			return i
		}
	}
	return len(query) - 1
}

// copyBlockComment copies a `/* … */` comment, closing it when one is present.
func copyBlockComment(out *strings.Builder, query string, from int) int {
	out.WriteString("/*")
	for i := from + 2; i < len(query); i++ {
		if query[i] == '*' && i+1 < len(query) && query[i+1] == '/' {
			out.WriteString("*/")
			return i + 1
		}
		out.WriteByte(query[i])
	}
	return len(query) - 1
}
