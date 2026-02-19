package output

import (
	"strings"
	"testing"
	"time"

	"github.com/riley/gh-dash/internal/models"
)

func TestRender(t *testing.T) {
	now := time.Date(2026, 2, 19, 12, 0, 0, 0, time.UTC)

	sections := []models.PRSection{{
		Name: "Needs my review",
		PRs: []models.PR{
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
		},
	}}

	output := Render(sections, "riley", "example/repo", now)

	checks := []string{
		"gh-dash | Repository: example/repo | @riley",
		"[Needs my review] (1)",
		"example/repo#42: Fix flaky test",
		"  Author: @alice",
		"  Requested: 2 hours ago",
		"  CI: passing | Review: review-required",
		"  URL: https://github.com/example/repo/pull/42",
	}

	for _, check := range checks {
		if !strings.Contains(output, check) {
			t.Fatalf("Render() missing expected text %q\nOutput:\n%s", check, output)
		}
	}

	if !strings.Contains(output, "\n") {
		t.Fatalf("Render() should include newlines, got %q", output)
	}
}

func TestRenderEmpty(t *testing.T) {
	now := time.Date(2026, 2, 19, 12, 0, 0, 0, time.UTC)

	out := Render(nil, "", "", now)
	if out != "No pull requests matched your configured sections\n" {
		t.Fatalf("Render() empty output mismatch: %q", out)
	}
}

func TestRenderUnknownStatuses(t *testing.T) {
	now := time.Date(2026, 2, 19, 12, 0, 0, 0, time.UTC)

	sections := []models.PRSection{{
		Name: "Unknown",
		PRs: []models.PR{{
			Number:       1,
			Title:        "Unknown statuses",
			URL:          "https://example.com/pr/1",
			Repository:   "owner/repo",
			RequestedAt:  now,
			Author:       "alice",
			CIStatus:     models.CIStatus("mystery"),
			ReviewStatus: models.ReviewStatus("mystery"),
		}},
	}}

	output := Render(sections, "", "", now)
	if !strings.Contains(output, "CI: unknown | Review: unknown") {
		t.Fatalf("Render() should show unknown status labels, got:\n%s", output)
	}
}
