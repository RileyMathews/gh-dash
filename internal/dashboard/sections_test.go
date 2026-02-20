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
		{ // Team review requests
			PR: models.PR{Number: 4, URL: "u4", Author: "bob", ReviewStatus: models.ReviewStatusReviewRequired, CIStatus: models.CIStatusPassing, RequestedAt: now},
		},
		{ // Team review requests (everything else)
			PR: models.PR{Number: 8, URL: "u8", Author: "dana", ReviewStatus: models.ReviewStatusReviewRequired, CIStatus: models.CIStatusFailing, RequestedAt: now},
		},
		{ // Waiting for reviews
			PR: models.PR{Number: 5, URL: "u5", Author: "me", ReviewStatus: models.ReviewStatusReviewRequired, RequestedAt: now},
		},
		{ // Drafts
			PR: models.PR{Number: 6, URL: "u6", Author: "me", IsDraft: true, ReviewStatus: models.ReviewStatusNone, RequestedAt: now},
		},
		{ // Waiting for author
			PR: models.PR{Number: 7, URL: "u7", Author: "charlie", ReviewStatus: models.ReviewStatusChangesRequested, RequestedAt: now},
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
		"Needs my review":                        1,
		"Returned to me":                         1,
		"Approved":                               1,
		"Team review requests":                   1,
		"Waiting for reviews":                    1,
		"Drafts":                                 1,
		"Waiting for author":                     1,
		"Team review requests (everything else)": 1,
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
		if section.Name == "Team review requests" && len(section.PRs) != 0 {
			t.Fatal("team review requests should exclude PRs authored by me")
		}
		if section.Name == "Team review requests (everything else)" && len(section.PRs) != 0 {
			t.Fatal("team review requests (everything else) should exclude PRs authored by me")
		}
	}
}

func TestTeamReviewRequestsEverythingElseIsLastSection(t *testing.T) {
	sections := BuildSections(nil, Config{})

	if len(sections) == 0 {
		t.Fatal("expected non-empty sections")
	}

	last := sections[len(sections)-1]
	if last.Name != "Team review requests (everything else)" {
		t.Fatalf("last section mismatch: got %q", last.Name)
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
