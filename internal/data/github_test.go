package data

import "testing"

func TestBuildCoarseQueriesIncludesWatchedAuthors(t *testing.T) {
	queries := buildCoarseQueries([]string{"alice", "bob"})

	expected := map[string]bool{
		"type:pr state:open review-requested:@me": true,
		"type:pr state:open author:@me":           true,
		"type:pr state:open reviewed-by:@me":      true,
		"type:pr state:open author:alice":         true,
		"type:pr state:open author:bob":           true,
	}

	if len(queries) != len(expected) {
		t.Fatalf("query count mismatch: got %d want %d", len(queries), len(expected))
	}

	for _, query := range queries {
		if !expected[query] {
			t.Fatalf("unexpected query %q", query)
		}
	}
}

func TestBuildCoarseQueriesDeduplicatesWatchedAuthors(t *testing.T) {
	queries := buildCoarseQueries([]string{"alice", "alice"})

	count := 0
	for _, query := range queries {
		if query == "type:pr state:open author:alice" {
			count++
		}
	}

	if count != 1 {
		t.Fatalf("author query dedupe mismatch: got %d want 1", count)
	}
}
