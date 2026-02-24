package data

import (
	"strings"
	"testing"

	"github.com/riley/gh-dash/internal/dashboard"
	"github.com/riley/gh-dash/internal/models"
)

func TestBuildCoarseQueriesIncludesWatchedAuthors(t *testing.T) {
	queries := buildCoarseQueries([]string{"alice", "bob"})

	if len(queries) != 1 {
		t.Fatalf("query count mismatch: got %d want 1", len(queries))
	}

	query := queries[0]
	expectedTerms := []string{
		"review-requested:@me",
		"author:@me",
		"reviewed-by:@me",
		"author:alice",
		"author:bob",
	}

	for _, term := range expectedTerms {
		if !strings.Contains(query, term) {
			t.Fatalf("query %q does not contain %q", query, term)
		}
	}
}

func TestBuildCoarseQueriesDeduplicatesWatchedAuthors(t *testing.T) {
	queries := buildCoarseQueries([]string{"alice", "alice"})

	if len(queries) != 1 {
		t.Fatalf("query count mismatch: got %d want 1", len(queries))
	}

	if strings.Count(queries[0], "author:alice") != 1 {
		t.Fatalf("author query dedupe mismatch in %q", queries[0])
	}
}

func TestBuildSearchQueriesChunksByLength(t *testing.T) {
	terms := []string{
		"review-requested:@me",
		"author:@me",
		"reviewed-by:@me",
		"author:alice",
		"author:bob",
		"author:charlie",
		"author:dana",
		"author:eve",
		"author:frank",
		"author:grace",
		"author:heidi",
		"author:ivan",
		"author:judy",
		"author:mallory",
		"author:oscar",
		"author:peggy",
		"author:trent",
		"author:victor",
	}

	queries := buildSearchQueries(terms)

	if len(queries) < 2 {
		t.Fatalf("expected chunked queries, got %d: %v", len(queries), queries)
	}

	found := make(map[string]int)
	for _, query := range queries {
		if len(query) > maxSearchQueryLength {
			t.Fatalf("query exceeds max length (%d): %q", len(query), query)
		}
		for _, term := range terms {
			if strings.Contains(query, term) {
				found[term]++
			}
		}
	}

	for _, term := range terms {
		if found[term] != 1 {
			t.Fatalf("term %q expected once, got %d", term, found[term])
		}
	}
}

func TestUniqueQueries(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "nil input",
			input:    nil,
			expected: nil,
		},
		{
			name:     "empty input",
			input:    []string{},
			expected: nil,
		},
		{
			name:     "no duplicates",
			input:    []string{"query-c", "query-a", "query-b"},
			expected: []string{"query-a", "query-b", "query-c"},
		},
		{
			name:     "with duplicates",
			input:    []string{"query-b", "query-a", "query-b", "query-c", "query-a"},
			expected: []string{"query-a", "query-b", "query-c"},
		},
		{
			name:     "single entry",
			input:    []string{"query-x"},
			expected: []string{"query-x"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := uniqueQueries(tt.input)

			if len(result) != len(tt.expected) {
				t.Fatalf("length mismatch: got %d want %d", len(result), len(tt.expected))
			}

			for i, v := range result {
				if v != tt.expected[i] {
					t.Fatalf("element mismatch at index %d: got %q want %q", i, v, tt.expected[i])
				}
			}
		})
	}
}

func TestSortedKeys(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]struct{}
		expected []string
	}{
		{
			name:     "nil map",
			input:    nil,
			expected: nil,
		},
		{
			name:     "empty map",
			input:    map[string]struct{}{},
			expected: nil,
		},
		{
			name:     "single entry",
			input:    map[string]struct{}{"key-x": {}},
			expected: []string{"key-x"},
		},
		{
			name: "multiple entries",
			input: map[string]struct{}{
				"key-c": {},
				"key-a": {},
				"key-b": {},
			},
			expected: []string{"key-a", "key-b", "key-c"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sortedKeys(tt.input)

			if len(result) != len(tt.expected) {
				t.Fatalf("length mismatch: got %d want %d", len(result), len(tt.expected))
			}

			for i, v := range result {
				if v != tt.expected[i] {
					t.Fatalf("element mismatch at index %d: got %q want %q", i, v, tt.expected[i])
				}
			}
		})
	}
}

func TestMapValues(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]dashboard.RawPR
		expected int
	}{
		{
			name:     "nil map",
			input:    nil,
			expected: 0,
		},
		{
			name:     "empty map",
			input:    map[string]dashboard.RawPR{},
			expected: 0,
		},
		{
			name: "single entry",
			input: map[string]dashboard.RawPR{
				"url1": {PR: models.PR{URL: "url1"}},
			},
			expected: 1,
		},
		{
			name: "multiple entries",
			input: map[string]dashboard.RawPR{
				"url1": {PR: models.PR{URL: "url1"}},
				"url2": {PR: models.PR{URL: "url2"}},
				"url3": {PR: models.PR{URL: "url3"}},
			},
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := mapValues(tt.input)

			if len(result) != tt.expected {
				t.Fatalf("length mismatch: got %d want %d", len(result), tt.expected)
			}
		})
	}
}

func TestBuildLookupSet(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected map[string]struct{}
	}{
		{
			name:     "nil input",
			input:    nil,
			expected: map[string]struct{}{},
		},
		{
			name:     "empty input",
			input:    []string{},
			expected: map[string]struct{}{},
		},
		{
			name:  "normalizes values",
			input: []string{"  CADBOT ", "alice", "ALICE", ""},
			expected: map[string]struct{}{
				"cadbot": {},
				"alice":  {},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildLookupSet(tt.input)

			if len(result) != len(tt.expected) {
				t.Fatalf("length mismatch: got %d want %d", len(result), len(tt.expected))
			}

			for key := range tt.expected {
				if _, ok := result[key]; !ok {
					t.Fatalf("missing key %q", key)
				}
			}
		})
	}
}

func TestIsInOrganizations(t *testing.T) {
	organizations := map[string]struct{}{
		"cadbot":  {},
		"my-org":  {},
		"another": {},
	}

	tests := []struct {
		name       string
		repository string
		expected   bool
	}{
		{name: "matches organization owner", repository: "cadbot/gh-dash", expected: true},
		{name: "matches organization owner case insensitive", repository: "My-Org/repo", expected: true},
		{name: "does not match personal owner", repository: "mobot11/repo", expected: false},
		{name: "invalid repository format", repository: "missing-slash", expected: false},
		{name: "empty repository", repository: "", expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isInOrganizations(tt.repository, organizations)
			if result != tt.expected {
				t.Fatalf("isInOrganizations(%q) = %v, want %v", tt.repository, result, tt.expected)
			}
		})
	}
}
