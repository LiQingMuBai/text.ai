package api

import (
	"strconv"
	"testing"
)

// TestNormalizeFAQTree covers the follow-up chain rules: well-formed parents
// survive, while self-references, cycles, unknown ids and over-deep chains are
// flattened to the top level instead of leaving the widget with a dead link.
func TestNormalizeFAQTree(t *testing.T) {
	entry := func(id, parent string) FAQItem {
		return FAQItem{ID: id, Question: "q-" + id, Answer: "a-" + id, Parent: parent}
	}

	t.Run("keeps a valid chain", func(t *testing.T) {
		got := normalizeFAQs([]FAQItem{entry("a", ""), entry("b", "a"), entry("c", "b")})
		if len(got) != 3 || got[1].Parent != "a" || got[2].Parent != "b" {
			t.Fatalf("normalizeFAQs = %+v", got)
		}
	})

	t.Run("assigns missing ids", func(t *testing.T) {
		got := normalizeFAQs([]FAQItem{
			{Question: "one", Answer: "1"},
			{Question: "two", Answer: "2", Parent: "f1"},
		})
		if len(got) != 2 || got[0].ID != "f1" || got[1].Parent != "f1" {
			t.Fatalf("normalizeFAQs = %+v", got)
		}
	})

	t.Run("flattens unusable parents", func(t *testing.T) {
		got := normalizeFAQs([]FAQItem{
			entry("a", "a"),             // self reference
			entry("b", "missing"),       // unknown id
			entry("c", "d"),             // part of a cycle
			entry("d", "c"),             // part of a cycle
			{Question: "", Answer: "x"}, // dropped
			entry("e", ""),
		})
		want := []FAQItem{entry("a", ""), entry("b", ""), entry("c", ""), entry("d", "c"), entry("e", "")}
		if len(got) != len(want) {
			t.Fatalf("normalizeFAQs = %+v, want %+v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("entry %d = %+v, want %+v", i, got[i], want[i])
			}
		}
	})

	t.Run("caps depth", func(t *testing.T) {
		// One chain longer than the allowed depth: f1 -> f2 -> ... -> fN.
		items := []FAQItem{entry("f1", "")}
		for i := 2; i <= maxFAQDepth+2; i++ {
			items = append(items, entry("f"+strconv.Itoa(i), "f"+strconv.Itoa(i-1)))
		}
		got := normalizeFAQs(items)
		if len(got) != len(items) {
			t.Fatalf("normalizeFAQs dropped entries: %+v", got)
		}
		// The first maxFAQDepth entries form a legal chain. The one after that
		// would sit too deep, so it is promoted to a top-level question; the
		// entry following it then hangs off that promoted question, which keeps
		// the tree walkable without exceeding the depth limit.
		want := make([]string, len(got))
		for i := range want {
			want[i] = "f" + strconv.Itoa(i)
		}
		want[0] = ""
		want[maxFAQDepth] = ""
		for i, parent := range want {
			if got[i].Parent != parent {
				t.Fatalf("entry %d (%s) parent = %q, want %q", i, got[i].ID, got[i].Parent, parent)
			}
		}
	})

	t.Run("caps width", func(t *testing.T) {
		items := make([]FAQItem, 0, maxFAQItems+5)
		for i := 0; i < maxFAQItems+5; i++ {
			items = append(items, FAQItem{Question: "q", Answer: "a"})
		}
		if got := len(normalizeFAQs(items)); got != maxFAQItems {
			t.Fatalf("normalizeFAQs kept %d entries, want %d", got, maxFAQItems)
		}
	})
}
