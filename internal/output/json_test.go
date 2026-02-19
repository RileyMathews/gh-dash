package output

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/riley/gh-dash/internal/models"
)

func TestRenderJSON(t *testing.T) {
	now := time.Date(2026, 2, 19, 12, 0, 0, 0, time.UTC)
	requestedAt := now.Add(-2 * time.Hour)

	sections := []models.PRSection{{
		Name: "Needs review",
		PRs: []models.PR{{
			Number:       42,
			Title:        "Fix flaky test",
			URL:          "https://github.com/example/repo/pull/42",
			Repository:   "example/repo",
			RequestedAt:  requestedAt,
			Author:       "alice",
			CIStatus:     models.CIStatusPassing,
			ReviewStatus: models.ReviewStatusReviewRequired,
		}},
	}}

	rendered, err := RenderJSON(sections, "riley", "example/repo", now)
	if err != nil {
		t.Fatalf("RenderJSON() unexpected error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(rendered), &parsed); err != nil {
		t.Fatalf("RenderJSON() returned invalid JSON: %v\n%s", err, rendered)
	}

	if parsed["generated_at"] != "2026-02-19T12:00:00Z" {
		t.Fatalf("generated_at mismatch: %#v", parsed["generated_at"])
	}
	if parsed["username"] != "riley" {
		t.Fatalf("username mismatch: %#v", parsed["username"])
	}
	if parsed["repository"] != "example/repo" {
		t.Fatalf("repository mismatch: %#v", parsed["repository"])
	}

	sectionsJSON, ok := parsed["sections"].([]interface{})
	if !ok {
		t.Fatalf("sections has wrong type: %#v", parsed["sections"])
	}
	if len(sectionsJSON) != 1 {
		t.Fatalf("sections length mismatch: %d", len(sectionsJSON))
	}

	firstSection, ok := sectionsJSON[0].(map[string]interface{})
	if !ok {
		t.Fatalf("first section has wrong type: %#v", sectionsJSON[0])
	}

	if firstSection["name"] != "Needs review" {
		t.Fatalf("section name mismatch: %#v", firstSection["name"])
	}
	pullRequests, ok := firstSection["pull_requests"].([]interface{})
	if !ok {
		t.Fatalf("pull_requests has wrong type: %#v", firstSection["pull_requests"])
	}
	if len(pullRequests) != 1 {
		t.Fatalf("pull_requests length mismatch: %d", len(pullRequests))
	}

	first, ok := pullRequests[0].(map[string]interface{})
	if !ok {
		t.Fatalf("first pull request has wrong type: %#v", pullRequests[0])
	}

	if first["number"] != float64(42) {
		t.Fatalf("number mismatch: %#v", first["number"])
	}
	if first["requested_at"] != "2026-02-19T10:00:00Z" {
		t.Fatalf("requested_at mismatch: %#v", first["requested_at"])
	}
	if first["requested_ago"] != "2 hours ago" {
		t.Fatalf("requested_ago mismatch: %#v", first["requested_ago"])
	}
	if first["ci_status"] != "passing" {
		t.Fatalf("ci_status mismatch: %#v", first["ci_status"])
	}
	if first["review_status"] != "review-required" {
		t.Fatalf("review_status mismatch: %#v", first["review_status"])
	}
}

func TestRenderJSONOmitsOptionalFields(t *testing.T) {
	now := time.Date(2026, 2, 19, 12, 0, 0, 0, time.UTC)

	rendered, err := RenderJSON(nil, "", "", now)
	if err != nil {
		t.Fatalf("RenderJSON() unexpected error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(rendered), &parsed); err != nil {
		t.Fatalf("RenderJSON() returned invalid JSON: %v\n%s", err, rendered)
	}

	if _, ok := parsed["username"]; ok {
		t.Fatal("username should be omitted when empty")
	}
	if _, ok := parsed["repository"]; ok {
		t.Fatal("repository should be omitted when empty")
	}

	sectionsJSON, ok := parsed["sections"].([]interface{})
	if !ok {
		t.Fatalf("sections has wrong type: %#v", parsed["sections"])
	}
	if len(sectionsJSON) != 0 {
		t.Fatalf("expected empty sections, got %d items", len(sectionsJSON))
	}
}
