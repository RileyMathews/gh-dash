package output

import (
	"strings"
	"testing"
	"time"

	"github.com/riley/gh-dash/internal/models"
)

func TestRender(t *testing.T) {
	now := time.Date(2026, 2, 19, 12, 0, 0, 0, time.UTC)

	prs := []models.PR{
		{
			Number:       42,
			Title:        "Fix flaky test",
			URL:          "https://github.com/example/repo/pull/42",
			Repository:   "example/repo",
			RequestedAt:  now.Add(-2 * time.Hour),
			Author:       "alice",
			CIStatus:     models.CIStatusPassing,
			ReviewStatus: models.ReviewStatusReviewRequired,
		},
		{
			Number:       101,
			Title:        "Update release docs",
			URL:          "https://github.com/docs/site/pull/101",
			Repository:   "docs/site",
			RequestedAt:  now.Add(-25 * time.Hour),
			Author:       "bob",
			CIStatus:     models.CIStatusNone,
			ReviewStatus: models.ReviewStatusApproved,
		},
	}

	output := Render(prs, "riley", "example/repo", now)

	checks := []string{
		"gh-dash | Repository: example/repo | @riley",
		"example/repo#42: Fix flaky test",
		"  Author: @alice",
		"  Requested: 2 hours ago",
		"  CI: passing | Review: review-required",
		"  URL: https://github.com/example/repo/pull/42",
		"docs/site#101: Update release docs",
		"  Requested: 1 day ago",
		"  CI: none | Review: approved",
	}

	for _, check := range checks {
		if !strings.Contains(output, check) {
			t.Fatalf("Render() missing expected text %q\nOutput:\n%s", check, output)
		}
	}

	if !strings.HasSuffix(output, "\n") {
		t.Fatalf("Render() should end with newline, got %q", output)
	}
}

func TestRenderEmpty(t *testing.T) {
	now := time.Date(2026, 2, 19, 12, 0, 0, 0, time.UTC)

	out := Render(nil, "", "", now)
	if out != "No pull requests awaiting your review\n" {
		t.Fatalf("Render() empty output mismatch: %q", out)
	}

	out = Render(nil, "", "owner/repo", now)
	if out != "No pull requests awaiting your review in owner/repo\n" {
		t.Fatalf("Render() empty repo output mismatch: %q", out)
	}
}

func TestRenderUnknownStatuses(t *testing.T) {
	now := time.Date(2026, 2, 19, 12, 0, 0, 0, time.UTC)

	prs := []models.PR{{
		Number:       1,
		Title:        "Unknown statuses",
		URL:          "https://example.com/pr/1",
		Repository:   "owner/repo",
		RequestedAt:  now,
		Author:       "alice",
		CIStatus:     models.CIStatus("mystery"),
		ReviewStatus: models.ReviewStatus("mystery"),
	}}

	output := Render(prs, "", "", now)
	if !strings.Contains(output, "CI: unknown | Review: unknown") {
		t.Fatalf("Render() should show unknown status labels, got:\n%s", output)
	}
}
