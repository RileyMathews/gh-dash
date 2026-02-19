package models

import (
	"fmt"
	"time"
)

// CIStatus represents the status of CI checks for a PR
type CIStatus string

const (
	CIStatusPassing CIStatus = "passing"
	CIStatusFailing CIStatus = "failing"
	CIStatusPending CIStatus = "pending"
	CIStatusNone    CIStatus = "none"
)

// ReviewStatus represents the review status of a PR
type ReviewStatus string

const (
	ReviewStatusApproved         ReviewStatus = "approved"
	ReviewStatusChangesRequested ReviewStatus = "changes-requested"
	ReviewStatusReviewRequired   ReviewStatus = "review-required"
	ReviewStatusNone             ReviewStatus = "none"
)

// PR represents a pull request
type PR struct {
	Number       int
	Title        string
	URL          string
	Repository   string // "owner/repo"
	RequestedAt  time.Time
	Author       string
	IsDraft      bool
	CIStatus     CIStatus
	ReviewStatus ReviewStatus
}

// RelativeTime returns a human-friendly relative time string
func RelativeTime(t time.Time) string {
	return RelativeTimeTo(t, time.Now())
}

// RelativeTimeTo returns a human-friendly relative time string from t to now.
// This pure function is easily testable.
func RelativeTimeTo(t, now time.Time) string {
	duration := now.Sub(t)

	seconds := int(duration.Seconds())
	if seconds < 0 {
		seconds = 0
	}

	switch {
	case seconds < 60:
		return "just now"
	case seconds < 3600:
		minutes := seconds / 60
		return pluralize(minutes, "minute")
	case seconds < 86400:
		hours := seconds / 3600
		return pluralize(hours, "hour")
	case seconds < 604800:
		days := seconds / 86400
		return pluralize(days, "day")
	case seconds < 2592000:
		weeks := seconds / 604800
		return pluralize(weeks, "week")
	default:
		months := seconds / 2592000
		return pluralize(months, "month")
	}
}

// pluralize formats a time unit with proper singular/plural form
func pluralize(n int, unit string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s ago", unit)
	}
	return fmt.Sprintf("%d %ss ago", n, unit)
}
