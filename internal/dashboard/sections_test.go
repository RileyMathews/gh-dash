package dashboard

import (
	"testing"
	"time"

	"github.com/riley/gh-dash/internal/models"
)

func TestBuildSectionsAssignsExpectedBuckets(t *testing.T) {
	now := time.Date(2026, 2, 19, 12, 0, 0, 0, time.UTC)

	raw := []RawPR{
		{ // Needs my review
			PR:                 models.PR{Number: 1, URL: "u1", Author: "alice", ReviewStatus: models.ReviewStatusReviewRequired, RequestedAt: now},
			ReviewRequestUsers: []string{"me"},
		},
		{ // Returned to me
			PR: models.PR{Number: 2, URL: "u2", Author: "me", ReviewStatus: models.ReviewStatusChangesRequested, RequestedAt: now},
		},
		{ // Approved
			PR: models.PR{Number: 3, URL: "u3", Author: "me", ReviewStatus: models.ReviewStatusApproved, RequestedAt: now},
		},
		{ // Team review requests (ready)
			PR: models.PR{Number: 4, URL: "u4", Author: "bob", ReviewStatus: models.ReviewStatusReviewRequired, CIStatus: models.CIStatusPassing, RequestedAt: now},
		},
		{ // Team review requests (not ready)
			PR: models.PR{Number: 8, URL: "u8", Author: "dana", ReviewStatus: models.ReviewStatusReviewRequired, CIStatus: models.CIStatusFailing, RequestedAt: now},
		},
		{ // Waiting for reviews
			PR: models.PR{Number: 5, URL: "u5", Author: "me", ReviewStatus: models.ReviewStatusReviewRequired, RequestedAt: now},
		},
		{ // Drafts
			PR: models.PR{Number: 6, URL: "u6", Author: "me", IsDraft: true, ReviewStatus: models.ReviewStatusNone, RequestedAt: now},
		},
		{ // Waiting for author
			PR:                 models.PR{Number: 7, URL: "u7", Author: "charlie", ReviewStatus: models.ReviewStatusChangesRequested, RequestedAt: now},
			ReviewRequestUsers: []string{"me"},
			Reviews: []Review{{
				Author:    "me",
				State:     "CHANGES_REQUESTED",
				Submitted: now,
			}},
		},
	}

	sections := BuildSections(raw, Config{
		Username:       "me",
		WatchedAuthors: []string{"bob", "dana"},
	})

	expectedCounts := map[string]int{
		"Needs my review":                  1,
		"Returned to me":                   1,
		"Approved":                         1,
		"Team review requests (ready)":     1,
		"Waiting for reviews":              1,
		"Drafts":                           1,
		"Waiting for author":               1,
		"Team review requests (not ready)": 1,
	}

	for _, section := range sections {
		count, ok := expectedCounts[section.Name]
		if !ok {
			t.Fatalf("unexpected section %q", section.Name)
		}
		if len(section.PRs) != count {
			t.Fatalf("section %q count mismatch: got %d want %d", section.Name, len(section.PRs), count)
		}
	}
}

func TestTeamReviewRequestsExcludeMyPRs(t *testing.T) {
	raw := []RawPR{{
		PR: models.PR{Number: 9, URL: "u9", Author: "me", ReviewStatus: models.ReviewStatusReviewRequired},
	}}

	sections := BuildSections(raw, Config{Username: "me", WatchedAuthors: []string{"me"}})

	for _, section := range sections {
		if section.Name == "Team review requests (ready)" && len(section.PRs) != 0 {
			t.Fatal("team review requests should exclude PRs authored by me")
		}
		if section.Name == "Team review requests (not ready)" && len(section.PRs) != 0 {
			t.Fatal("team review requests (not ready) should exclude PRs authored by me")
		}
	}
}

func TestTeamReviewRequestsNotReadyIsLastSection(t *testing.T) {
	sections := BuildSections(nil, Config{})

	if len(sections) == 0 {
		t.Fatal("expected non-empty sections")
	}

	last := sections[len(sections)-1]
	if last.Name != "Team review requests (not ready)" {
		t.Fatalf("last section mismatch: got %q", last.Name)
	}
}

func TestTeamReviewRequestsReadinessDependsOnFailingChecksOnly(t *testing.T) {
	raw := []RawPR{
		{
			PR: models.PR{Number: 15, URL: "u15", Author: "alice", ReviewStatus: models.ReviewStatusReviewRequired, CIStatus: models.CIStatusPassing},
		},
		{
			PR: models.PR{Number: 16, URL: "u16", Author: "alice", ReviewStatus: models.ReviewStatusReviewRequired, CIStatus: models.CIStatusPending},
		},
		{
			PR: models.PR{Number: 17, URL: "u17", Author: "alice", ReviewStatus: models.ReviewStatusReviewRequired, CIStatus: models.CIStatusNone},
		},
		{
			PR: models.PR{Number: 18, URL: "u18", Author: "alice", ReviewStatus: models.ReviewStatusReviewRequired, CIStatus: models.CIStatusFailing},
		},
	}

	sections := BuildSections(raw, Config{Username: "me", WatchedAuthors: []string{"alice"}})

	for _, section := range sections {
		switch section.Name {
		case "Team review requests (ready)":
			if len(section.PRs) != 3 {
				t.Fatalf("team review requests (ready) count mismatch: got %d want 3", len(section.PRs))
			}
		case "Team review requests (not ready)":
			if len(section.PRs) != 1 {
				t.Fatalf("team review requests (not ready) count mismatch: got %d want 1", len(section.PRs))
			}
		}
	}
}

func TestNeedsMyReviewExcludesDrafts(t *testing.T) {
	raw := []RawPR{{
		PR: models.PR{
			Number:       10,
			URL:          "u10",
			Author:       "alice",
			IsDraft:      true,
			ReviewStatus: models.ReviewStatusReviewRequired,
		},
		ReviewRequestUsers: []string{"me"},
	}}

	sections := BuildSections(raw, Config{Username: "me"})

	for _, section := range sections {
		if section.Name == "Needs my review" && len(section.PRs) != 0 {
			t.Fatal("needs my review should exclude draft PRs")
		}
	}
}

func TestWaitingForAuthorIncludesApprovedByMeWhenNotRerequested(t *testing.T) {
	raw := []RawPR{{
		PR: models.PR{
			Number:       12,
			URL:          "u12",
			Author:       "alice",
			ReviewStatus: models.ReviewStatusApproved,
		},
		Reviews: []Review{{
			Author:    "me",
			State:     "APPROVED",
			Submitted: time.Now(),
		}},
	}}

	sections := BuildSections(raw, Config{Username: "me"})

	for _, section := range sections {
		if section.Name == "Waiting for author" {
			if len(section.PRs) != 1 {
				t.Fatalf("waiting for author count mismatch: got %d want 1", len(section.PRs))
			}
			return
		}
	}

	t.Fatal("waiting for author section not found")
}

func TestApprovedPRRerequestedToMeStaysInNeedsMyReview(t *testing.T) {
	raw := []RawPR{{
		PR: models.PR{
			Number:       13,
			URL:          "u13",
			Author:       "alice",
			ReviewStatus: models.ReviewStatusReviewRequired,
		},
		ReviewRequestUsers: []string{"me"},
		Reviews: []Review{{
			Author:    "me",
			State:     "APPROVED",
			Submitted: time.Now(),
		}},
	}}

	sections := BuildSections(raw, Config{Username: "me"})

	for _, section := range sections {
		switch section.Name {
		case "Needs my review":
			if len(section.PRs) != 1 {
				t.Fatalf("needs my review count mismatch: got %d want 1", len(section.PRs))
			}
		case "Waiting for author":
			if len(section.PRs) != 0 {
				t.Fatalf("waiting for author should be empty when rerequested: got %d", len(section.PRs))
			}
		}
	}
}

func TestWaitingForAuthorIncludesCommentedByMeWhenNotRerequested(t *testing.T) {
	raw := []RawPR{{
		PR: models.PR{
			Number:       14,
			URL:          "u14",
			Author:       "alice",
			ReviewStatus: models.ReviewStatusReviewRequired,
			CIStatus:     models.CIStatusFailing,
		},
		Reviews: []Review{{
			Author:    "me",
			State:     "COMMENTED",
			Submitted: time.Now(),
		}},
	}}

	sections := BuildSections(raw, Config{Username: "me", WatchedAuthors: []string{"alice"}})

	for _, section := range sections {
		switch section.Name {
		case "Waiting for author":
			if len(section.PRs) != 1 {
				t.Fatalf("waiting for author count mismatch: got %d want 1", len(section.PRs))
			}
		case "Team review requests (not ready)":
			if len(section.PRs) != 0 {
				t.Fatalf("team review requests (not ready) should exclude PR already reviewed by me: got %d", len(section.PRs))
			}
		}
	}
}

func TestTeamReviewRequestsReadyExcludesPRAlreadyReviewedByMe(t *testing.T) {
	raw := []RawPR{{
		PR: models.PR{
			Number:       19,
			URL:          "u19",
			Author:       "alice",
			ReviewStatus: models.ReviewStatusReviewRequired,
			CIStatus:     models.CIStatusPassing,
		},
		Reviews: []Review{{
			Author:    "me",
			State:     "APPROVED",
			Submitted: time.Now(),
		}},
	}}

	sections := BuildSections(raw, Config{Username: "me", WatchedAuthors: []string{"alice"}})

	for _, section := range sections {
		switch section.Name {
		case "Waiting for author":
			if len(section.PRs) != 1 {
				t.Fatalf("waiting for author count mismatch: got %d want 1", len(section.PRs))
			}
		case "Team review requests (ready)":
			if len(section.PRs) != 0 {
				t.Fatalf("team review requests (ready) should exclude PR already reviewed by me: got %d", len(section.PRs))
			}
		}
	}
}

func TestDraftPRsOnlyAppearInDraftSection(t *testing.T) {
	raw := []RawPR{{
		PR: models.PR{
			Number:       11,
			URL:          "u11",
			Author:       "alice",
			IsDraft:      true,
			ReviewStatus: models.ReviewStatusChangesRequested,
		},
		ReviewRequestUsers: []string{"me"},
		ReviewRequestTeams: []string{"acme/platform"},
		Reviews: []Review{{
			Author:    "me",
			State:     "CHANGES_REQUESTED",
			Submitted: time.Now(),
		}},
	}}

	sections := BuildSections(raw, Config{Username: "me", WatchedAuthors: []string{"alice"}})

	for _, section := range sections {
		if section.Name == "Drafts" {
			if len(section.PRs) != 0 {
				t.Fatal("draft section should only include PRs authored by me")
			}
			continue
		}

		if len(section.PRs) != 0 {
			t.Fatalf("draft PR should not appear in section %q", section.Name)
		}
	}
}

func TestLatestReviewStateByUser(t *testing.T) {
	now := time.Date(2026, 2, 19, 12, 0, 0, 0, time.UTC)
	earlier := now.Add(-1 * time.Hour)

	tests := []struct {
		name     string
		reviews  []Review
		username string
		want     reviewState
	}{
		{
			name:     "empty username returns none",
			reviews:  []Review{},
			username: "",
			want:     reviewStateNone,
		},
		{
			name:     "no reviews returns none",
			reviews:  []Review{},
			username: "alice",
			want:     reviewStateNone,
		},
		{
			name: "single approved review by user returns approved",
			reviews: []Review{
				{Author: "alice", State: "APPROVED", Submitted: now},
			},
			username: "alice",
			want:     reviewStateApproved,
		},
		{
			name: "single changes requested review by user returns changes requested",
			reviews: []Review{
				{Author: "alice", State: "CHANGES_REQUESTED", Submitted: now},
			},
			username: "alice",
			want:     reviewStateChangesRequested,
		},
		{
			name: "multiple reviews, latest is approved",
			reviews: []Review{
				{Author: "alice", State: "CHANGES_REQUESTED", Submitted: earlier},
				{Author: "alice", State: "APPROVED", Submitted: now},
			},
			username: "alice",
			want:     reviewStateApproved,
		},
		{
			name: "multiple reviews, latest is changes requested",
			reviews: []Review{
				{Author: "alice", State: "APPROVED", Submitted: earlier},
				{Author: "alice", State: "CHANGES_REQUESTED", Submitted: now},
			},
			username: "alice",
			want:     reviewStateChangesRequested,
		},
		{
			name: "reviews from other users ignored",
			reviews: []Review{
				{Author: "bob", State: "APPROVED", Submitted: now},
				{Author: "charlie", State: "CHANGES_REQUESTED", Submitted: now},
			},
			username: "alice",
			want:     reviewStateNone,
		},
		{
			name: "case insensitive author matching",
			reviews: []Review{
				{Author: "Alice", State: "APPROVED", Submitted: now},
			},
			username: "alice",
			want:     reviewStateApproved,
		},
		{
			name: "case insensitive state matching",
			reviews: []Review{
				{Author: "alice", State: "approved", Submitted: now},
			},
			username: "alice",
			want:     reviewStateApproved,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := latestReviewStateByUser(tt.reviews, tt.username)
			if got != tt.want {
				t.Errorf("latestReviewStateByUser() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNormalizeSet(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  map[string]struct{}
	}{
		{
			name:  "nil input returns empty map",
			input: nil,
			want:  map[string]struct{}{},
		},
		{
			name:  "empty slice returns empty map",
			input: []string{},
			want:  map[string]struct{}{},
		},
		{
			name:  "empty strings are skipped",
			input: []string{"alice", "", "bob", "  "},
			want:  map[string]struct{}{"alice": {}, "bob": {}},
		},
		{
			name:  "values are lowercased",
			input: []string{"Alice", "BOB", "ChArLie"},
			want:  map[string]struct{}{"alice": {}, "bob": {}, "charlie": {}},
		},
		{
			name:  "values are trimmed",
			input: []string{"  alice  ", "\tbob\t", " charlie "},
			want:  map[string]struct{}{"alice": {}, "bob": {}, "charlie": {}},
		},
		{
			name:  "deduplication case insensitive",
			input: []string{"alice", "Alice", "ALICE", "bob", "Bob"},
			want:  map[string]struct{}{"alice": {}, "bob": {}},
		},
		{
			name:  "combined trimming and lowercasing",
			input: []string{"  ALICE  ", "\tBOB\t", " ChArLie "},
			want:  map[string]struct{}{"alice": {}, "bob": {}, "charlie": {}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeSet(tt.input)
			if len(got) != len(tt.want) {
				t.Errorf("normalizeSet() length = %d, want %d", len(got), len(tt.want))
			}
			for key := range tt.want {
				if _, ok := got[key]; !ok {
					t.Errorf("normalizeSet() missing key %q", key)
				}
			}
		})
	}
}

func TestContainsValue(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		needle string
		want   bool
	}{
		{
			name:   "empty needle returns false",
			values: []string{"alice", "bob"},
			needle: "",
			want:   false,
		},
		{
			name:   "empty values returns false",
			values: []string{},
			needle: "alice",
			want:   false,
		},
		{
			name:   "matching value returns true",
			values: []string{"alice", "bob", "charlie"},
			needle: "bob",
			want:   true,
		},
		{
			name:   "case insensitive matching",
			values: []string{"Alice", "Bob", "Charlie"},
			needle: "bob",
			want:   true,
		},
		{
			name:   "no match returns false",
			values: []string{"alice", "bob", "charlie"},
			needle: "dana",
			want:   false,
		},
		{
			name:   "case insensitive no match",
			values: []string{"alice", "bob"},
			needle: "DANA",
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := containsValue(tt.values, tt.needle)
			if got != tt.want {
				t.Errorf("containsValue() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestContainsInSet(t *testing.T) {
	tests := []struct {
		name       string
		value      string
		candidates map[string]struct{}
		want       bool
	}{
		{
			name:       "empty value returns false",
			value:      "",
			candidates: map[string]struct{}{"alice": {}, "bob": {}},
			want:       false,
		},
		{
			name:       "empty candidates returns false",
			value:      "alice",
			candidates: map[string]struct{}{},
			want:       false,
		},
		{
			name:       "matching value returns true",
			value:      "bob",
			candidates: map[string]struct{}{"alice": {}, "bob": {}, "charlie": {}},
			want:       true,
		},
		{
			name:       "no match returns false",
			value:      "dana",
			candidates: map[string]struct{}{"alice": {}, "bob": {}, "charlie": {}},
			want:       false,
		},
		{
			name:       "single candidate match",
			value:      "alice",
			candidates: map[string]struct{}{"alice": {}},
			want:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := containsInSet(tt.value, tt.candidates)
			if got != tt.want {
				t.Errorf("containsInSet() = %v, want %v", got, tt.want)
			}
		})
	}
}
