package github

import (
	"testing"
	"time"

	"github.com/riley/gh-dash/internal/models"
	"github.com/shurcooL/githubv4"
)

func TestFindEarliestReviewRequest(t *testing.T) {
	// Fixed times for deterministic tests
	time1 := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	time2 := time.Date(2026, 2, 2, 10, 0, 0, 0, time.UTC)
	time3 := time.Date(2026, 2, 3, 10, 0, 0, 0, time.UTC)
	fallback := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		events   []timelineEvent
		fallback time.Time
		expected time.Time
	}{
		{
			name:     "No events - returns fallback",
			events:   []timelineEvent{},
			fallback: fallback,
			expected: fallback,
		},
		{
			name: "Single event",
			events: []timelineEvent{
				{
					ReviewRequestedEvent: struct {
						CreatedAt githubv4.DateTime
					}{
						CreatedAt: githubv4.DateTime{Time: time2},
					},
				},
			},
			fallback: fallback,
			expected: time2,
		},
		{
			name: "Multiple events - returns earliest",
			events: []timelineEvent{
				{
					ReviewRequestedEvent: struct {
						CreatedAt githubv4.DateTime
					}{
						CreatedAt: githubv4.DateTime{Time: time3},
					},
				},
				{
					ReviewRequestedEvent: struct {
						CreatedAt githubv4.DateTime
					}{
						CreatedAt: githubv4.DateTime{Time: time1},
					},
				},
				{
					ReviewRequestedEvent: struct {
						CreatedAt githubv4.DateTime
					}{
						CreatedAt: githubv4.DateTime{Time: time2},
					},
				},
			},
			fallback: fallback,
			expected: time1,
		},
		{
			name: "Events in chronological order",
			events: []timelineEvent{
				{
					ReviewRequestedEvent: struct {
						CreatedAt githubv4.DateTime
					}{
						CreatedAt: githubv4.DateTime{Time: time1},
					},
				},
				{
					ReviewRequestedEvent: struct {
						CreatedAt githubv4.DateTime
					}{
						CreatedAt: githubv4.DateTime{Time: time2},
					},
				},
				{
					ReviewRequestedEvent: struct {
						CreatedAt githubv4.DateTime
					}{
						CreatedAt: githubv4.DateTime{Time: time3},
					},
				},
			},
			fallback: fallback,
			expected: time1,
		},
		{
			name: "Events in reverse chronological order",
			events: []timelineEvent{
				{
					ReviewRequestedEvent: struct {
						CreatedAt githubv4.DateTime
					}{
						CreatedAt: githubv4.DateTime{Time: time3},
					},
				},
				{
					ReviewRequestedEvent: struct {
						CreatedAt githubv4.DateTime
					}{
						CreatedAt: githubv4.DateTime{Time: time2},
					},
				},
				{
					ReviewRequestedEvent: struct {
						CreatedAt githubv4.DateTime
					}{
						CreatedAt: githubv4.DateTime{Time: time1},
					},
				},
			},
			fallback: fallback,
			expected: time1,
		},
		{
			name: "Two events with same timestamp",
			events: []timelineEvent{
				{
					ReviewRequestedEvent: struct {
						CreatedAt githubv4.DateTime
					}{
						CreatedAt: githubv4.DateTime{Time: time2},
					},
				},
				{
					ReviewRequestedEvent: struct {
						CreatedAt githubv4.DateTime
					}{
						CreatedAt: githubv4.DateTime{Time: time2},
					},
				},
			},
			fallback: fallback,
			expected: time2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := findEarliestReviewRequest(tt.events, tt.fallback)
			if !result.Equal(tt.expected) {
				t.Errorf("findEarliestReviewRequest() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestConvertCIStatus(t *testing.T) {
	tests := []struct {
		name     string
		rollup   *struct{ State githubv4.String }
		expected models.CIStatus
	}{
		{
			name:     "Nil rollup - returns CIStatusNone",
			rollup:   nil,
			expected: models.CIStatusNone,
		},
		{
			name: "SUCCESS state - returns CIStatusPassing",
			rollup: &struct{ State githubv4.String }{
				State: githubv4.String("SUCCESS"),
			},
			expected: models.CIStatusPassing,
		},
		{
			name: "FAILURE state - returns CIStatusFailing",
			rollup: &struct{ State githubv4.String }{
				State: githubv4.String("FAILURE"),
			},
			expected: models.CIStatusFailing,
		},
		{
			name: "ERROR state - returns CIStatusFailing",
			rollup: &struct{ State githubv4.String }{
				State: githubv4.String("ERROR"),
			},
			expected: models.CIStatusFailing,
		},
		{
			name: "PENDING state - returns CIStatusPending",
			rollup: &struct{ State githubv4.String }{
				State: githubv4.String("PENDING"),
			},
			expected: models.CIStatusPending,
		},
		{
			name: "EXPECTED state - returns CIStatusPending",
			rollup: &struct{ State githubv4.String }{
				State: githubv4.String("EXPECTED"),
			},
			expected: models.CIStatusPending,
		},
		{
			name: "Unknown state - returns CIStatusNone",
			rollup: &struct{ State githubv4.String }{
				State: githubv4.String("UNKNOWN"),
			},
			expected: models.CIStatusNone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertCIStatus(tt.rollup)
			if result != tt.expected {
				t.Errorf("convertCIStatus() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestConvertReviewStatus(t *testing.T) {
	tests := []struct {
		name     string
		decision string
		expected models.ReviewStatus
	}{
		{
			name:     "Empty string - returns ReviewStatusNone",
			decision: "",
			expected: models.ReviewStatusNone,
		},
		{
			name:     "APPROVED - returns ReviewStatusApproved",
			decision: "APPROVED",
			expected: models.ReviewStatusApproved,
		},
		{
			name:     "CHANGES_REQUESTED - returns ReviewStatusChangesRequested",
			decision: "CHANGES_REQUESTED",
			expected: models.ReviewStatusChangesRequested,
		},
		{
			name:     "REVIEW_REQUIRED - returns ReviewStatusReviewRequired",
			decision: "REVIEW_REQUIRED",
			expected: models.ReviewStatusReviewRequired,
		},
		{
			name:     "Unknown value - returns ReviewStatusNone",
			decision: "UNKNOWN",
			expected: models.ReviewStatusNone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertReviewStatus(tt.decision)
			if result != tt.expected {
				t.Errorf("convertReviewStatus() = %v, want %v", result, tt.expected)
			}
		})
	}
}
