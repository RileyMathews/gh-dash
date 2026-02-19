package data

import (
	"context"

	"github.com/riley/gh-dash/internal/models"
)

// DashboardConfig controls opinionated dashboard behavior.
type DashboardConfig struct {
	WatchedTeams   []string
	WatchedMembers []string
}

// Provider fetches and processes pull request data.
// Implementations handle all data fetching, transformation, and sorting,
// returning ready-to-use PR data for the UI.
type Provider interface {
	// GetPRs fetches pull requests for opinionated dashboard sections.
	// Returns sectioned pull requests (sorted within each section by review request time, newest first),
	// the username of the current user, and any error encountered.
	GetPRs(ctx context.Context, cfg DashboardConfig) (prs []models.PRSection, username string, err error)
}
