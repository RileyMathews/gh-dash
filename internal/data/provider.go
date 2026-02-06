package data

import (
	"context"

	"github.com/riley/gh-dash/internal/models"
)

// Provider fetches and processes pull request data.
// Implementations handle all data fetching, transformation, and sorting,
// returning ready-to-use PR data for the UI.
type Provider interface {
	// GetPRs fetches pull requests awaiting review.
	// If repo is non-empty, filters to that specific repository (format: "owner/repo").
	// Returns the list of PRs (sorted by review request time, newest first),
	// the username of the current user, and any error encountered.
	GetPRs(ctx context.Context, repo string) (prs []models.PR, username string, err error)
}
