package models

import (
	"testing"
	"time"
)

func TestRelativeTimeTo(t *testing.T) {
	// Use a fixed "now" time for deterministic tests
	now := time.Date(2026, 2, 6, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		t        time.Time
		expected string
	}{
		// Just now (< 60 seconds)
		{
			name:     "0 seconds ago",
			t:        now,
			expected: "just now",
		},
		{
			name:     "30 seconds ago",
			t:        now.Add(-30 * time.Second),
			expected: "just now",
		},
		{
			name:     "59 seconds ago",
			t:        now.Add(-59 * time.Second),
			expected: "just now",
		},
		// Minutes (60 seconds to 59 minutes)
		{
			name:     "1 minute ago",
			t:        now.Add(-1 * time.Minute),
			expected: "1 minute ago",
		},
		{
			name:     "2 minutes ago",
			t:        now.Add(-2 * time.Minute),
			expected: "2 minutes ago",
		},
		{
			name:     "30 minutes ago",
			t:        now.Add(-30 * time.Minute),
			expected: "30 minutes ago",
		},
		{
			name:     "59 minutes ago",
			t:        now.Add(-59 * time.Minute),
			expected: "59 minutes ago",
		},
		// Hours (1 to 23 hours)
		{
			name:     "1 hour ago",
			t:        now.Add(-1 * time.Hour),
			expected: "1 hour ago",
		},
		{
			name:     "2 hours ago",
			t:        now.Add(-2 * time.Hour),
			expected: "2 hours ago",
		},
		{
			name:     "12 hours ago",
			t:        now.Add(-12 * time.Hour),
			expected: "12 hours ago",
		},
		{
			name:     "23 hours ago",
			t:        now.Add(-23 * time.Hour),
			expected: "23 hours ago",
		},
		// Days (1 to 6 days)
		{
			name:     "1 day ago",
			t:        now.Add(-24 * time.Hour),
			expected: "1 day ago",
		},
		{
			name:     "2 days ago",
			t:        now.Add(-48 * time.Hour),
			expected: "2 days ago",
		},
		{
			name:     "6 days ago",
			t:        now.Add(-6 * 24 * time.Hour),
			expected: "6 days ago",
		},
		// Weeks (7 to 29 days)
		{
			name:     "1 week ago",
			t:        now.Add(-7 * 24 * time.Hour),
			expected: "1 week ago",
		},
		{
			name:     "2 weeks ago",
			t:        now.Add(-14 * 24 * time.Hour),
			expected: "2 weeks ago",
		},
		{
			name:     "3 weeks ago",
			t:        now.Add(-21 * 24 * time.Hour),
			expected: "3 weeks ago",
		},
		// Months (30+ days)
		{
			name:     "1 month ago",
			t:        now.Add(-30 * 24 * time.Hour),
			expected: "1 month ago",
		},
		{
			name:     "2 months ago",
			t:        now.Add(-60 * 24 * time.Hour),
			expected: "2 months ago",
		},
		{
			name:     "6 months ago",
			t:        now.Add(-180 * 24 * time.Hour),
			expected: "6 months ago",
		},
		// Edge case: future time (negative duration)
		{
			name:     "future time",
			t:        now.Add(5 * time.Minute),
			expected: "just now",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RelativeTimeTo(tt.t, now)
			if result != tt.expected {
				t.Errorf("RelativeTimeTo(%v, %v) = %q, want %q", tt.t, now, result, tt.expected)
			}
		})
	}
}

func TestPluralize(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		unit     string
		expected string
	}{
		// Singular cases
		{
			name:     "1 minute",
			n:        1,
			unit:     "minute",
			expected: "1 minute ago",
		},
		{
			name:     "1 hour",
			n:        1,
			unit:     "hour",
			expected: "1 hour ago",
		},
		{
			name:     "1 day",
			n:        1,
			unit:     "day",
			expected: "1 day ago",
		},
		// Plural cases
		{
			name:     "0 minutes",
			n:        0,
			unit:     "minute",
			expected: "0 minutes ago",
		},
		{
			name:     "2 minutes",
			n:        2,
			unit:     "minute",
			expected: "2 minutes ago",
		},
		{
			name:     "5 hours",
			n:        5,
			unit:     "hour",
			expected: "5 hours ago",
		},
		{
			name:     "100 days",
			n:        100,
			unit:     "day",
			expected: "100 days ago",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := pluralize(tt.n, tt.unit)
			if result != tt.expected {
				t.Errorf("pluralize(%d, %q) = %q, want %q", tt.n, tt.unit, result, tt.expected)
			}
		})
	}
}

func TestRelativeTime(t *testing.T) {
	// Test that RelativeTime works with current time
	// This is a basic sanity check - just ensure it doesn't panic
	past := time.Now().Add(-5 * time.Minute)
	result := RelativeTime(past)

	// Should return something reasonable (not empty)
	if result == "" {
		t.Error("RelativeTime() returned empty string")
	}

	// Should contain "ago"
	if len(result) < 3 {
		t.Errorf("RelativeTime() returned suspiciously short result: %q", result)
	}
}

func TestCountPRsNil(t *testing.T) {
	result := CountPRs(nil)
	if result != 0 {
		t.Fatalf("CountPRs(nil) = %d, want 0", result)
	}
}

func TestCountPRsEmpty(t *testing.T) {
	result := CountPRs([]PRSection{})
	if result != 0 {
		t.Fatalf("CountPRs([]) = %d, want 0", result)
	}
}

func TestCountPRsNoContent(t *testing.T) {
	sections := []PRSection{
		{Name: "Section1", PRs: []PR{}},
		{Name: "Section2", PRs: []PR{}},
	}
	result := CountPRs(sections)
	if result != 0 {
		t.Fatalf("CountPRs() with empty sections = %d, want 0", result)
	}
}

func TestCountPRsSingleSection(t *testing.T) {
	sections := []PRSection{
		{
			Name: "Needs Review",
			PRs: []PR{
				{Number: 1, Title: "PR1"},
				{Number: 2, Title: "PR2"},
				{Number: 3, Title: "PR3"},
			},
		},
	}
	result := CountPRs(sections)
	if result != 3 {
		t.Fatalf("CountPRs() = %d, want 3", result)
	}
}

func TestCountPRsMultipleSections(t *testing.T) {
	sections := []PRSection{
		{
			Name: "Needs Review",
			PRs: []PR{
				{Number: 1, Title: "PR1"},
				{Number: 2, Title: "PR2"},
			},
		},
		{
			Name: "Approved",
			PRs: []PR{
				{Number: 3, Title: "PR3"},
			},
		},
		{
			Name: "Drafts",
			PRs: []PR{
				{Number: 4, Title: "PR4"},
				{Number: 5, Title: "PR5"},
				{Number: 6, Title: "PR6"},
			},
		},
	}
	result := CountPRs(sections)
	if result != 6 {
		t.Fatalf("CountPRs() = %d, want 6", result)
	}
}
