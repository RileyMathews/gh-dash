package data

import (
	"context"
	"time"

	"github.com/riley/gh-dash/internal/models"
)

// DummyProvider returns hardcoded sample data for UI development and testing
type DummyProvider struct{}

// NewDummyProvider creates a new dummy data provider
func NewDummyProvider() *DummyProvider {
	return &DummyProvider{}
}

// GetPRs returns sample pull request data with varied characteristics
func (p *DummyProvider) GetPRs(ctx context.Context, repo string) ([]models.PR, string, error) {
	now := time.Now()

	// Create varied sample PRs with different status combinations
	prs := []models.PR{
		{
			Number:       1234,
			Title:        "Add user authentication with OAuth2 and JWT tokens",
			URL:          "https://github.com/example/backend/pull/1234",
			Repository:   "example/backend",
			RequestedAt:  now.Add(-10 * time.Minute),
			Author:       "alice",
			CIStatus:     models.CIStatusPassing,
			ReviewStatus: models.ReviewStatusApproved,
		},
		{
			Number:       567,
			Title:        "Fix memory leak in connection pool",
			URL:          "https://github.com/acme/api/pull/567",
			Repository:   "acme/api",
			RequestedAt:  now.Add(-2 * time.Hour),
			Author:       "bob",
			CIStatus:     models.CIStatusFailing,
			ReviewStatus: models.ReviewStatusReviewRequired,
		},
		{
			Number:       89,
			Title:        "Update dependencies and migrate to Go 1.22",
			URL:          "https://github.com/example/backend/pull/89",
			Repository:   "example/backend",
			RequestedAt:  now.Add(-5 * time.Hour),
			Author:       "carol",
			CIStatus:     models.CIStatusPending,
			ReviewStatus: models.ReviewStatusReviewRequired,
		},
		{
			Number:       2001,
			Title:        "Refactor database queries for better performance",
			URL:          "https://github.com/acme/core/pull/2001",
			Repository:   "acme/core",
			RequestedAt:  now.Add(-1 * 24 * time.Hour),
			Author:       "alice",
			CIStatus:     models.CIStatusPassing,
			ReviewStatus: models.ReviewStatusChangesRequested,
		},
		{
			Number:       456,
			Title:        "Add comprehensive integration tests for payment processing module with edge cases",
			URL:          "https://github.com/payments/processor/pull/456",
			Repository:   "payments/processor",
			RequestedAt:  now.Add(-2 * 24 * time.Hour),
			Author:       "dave",
			CIStatus:     models.CIStatusPassing,
			ReviewStatus: models.ReviewStatusReviewRequired,
		},
		{
			Number:       123,
			Title:        "UI improvements",
			URL:          "https://github.com/example/frontend/pull/123",
			Repository:   "example/frontend",
			RequestedAt:  now.Add(-3 * 24 * time.Hour),
			Author:       "eve",
			CIStatus:     models.CIStatusNone,
			ReviewStatus: models.ReviewStatusApproved,
		},
		{
			Number:       789,
			Title:        "Implement rate limiting middleware with Redis backend and configurable thresholds",
			URL:          "https://github.com/acme/api/pull/789",
			Repository:   "acme/api",
			RequestedAt:  now.Add(-5 * 24 * time.Hour),
			Author:       "bob",
			CIStatus:     models.CIStatusFailing,
			ReviewStatus: models.ReviewStatusChangesRequested,
		},
		{
			Number:       3000,
			Title:        "Security patch for CVE-2024-12345",
			URL:          "https://github.com/security/scanner/pull/3000",
			Repository:   "security/scanner",
			RequestedAt:  now.Add(-1 * 7 * 24 * time.Hour),
			Author:       "frank",
			CIStatus:     models.CIStatusPending,
			ReviewStatus: models.ReviewStatusNone,
		},
		{
			Number:       42,
			Title:        "Documentation updates for API v2",
			URL:          "https://github.com/example/docs/pull/42",
			Repository:   "example/docs",
			RequestedAt:  now.Add(-2 * 7 * 24 * time.Hour),
			Author:       "grace",
			CIStatus:     models.CIStatusNone,
			ReviewStatus: models.ReviewStatusNone,
		},
		{
			Number:       999,
			Title:        "Migration script for new database schema",
			URL:          "https://github.com/acme/migrations/pull/999",
			Repository:   "acme/migrations",
			RequestedAt:  now.Add(-30 * 24 * time.Hour),
			Author:       "alice",
			CIStatus:     models.CIStatusPassing,
			ReviewStatus: models.ReviewStatusReviewRequired,
		},
	}

	// If a specific repo is requested, filter to include some from that repo
	// This makes the demo mode context-aware like the real GitHub mode
	if repo != "" {
		// Add a couple PRs from the requested repo at the top
		repoSpecific := []models.PR{
			{
				Number:       100,
				Title:        "Feature implementation for current repository",
				URL:          "https://github.com/" + repo + "/pull/100",
				Repository:   repo,
				RequestedAt:  now.Add(-30 * time.Minute),
				Author:       "charlie",
				CIStatus:     models.CIStatusPassing,
				ReviewStatus: models.ReviewStatusReviewRequired,
			},
			{
				Number:       101,
				Title:        "Bug fix in main module",
				URL:          "https://github.com/" + repo + "/pull/101",
				Repository:   repo,
				RequestedAt:  now.Add(-4 * time.Hour),
				Author:       "bob",
				CIStatus:     models.CIStatusFailing,
				ReviewStatus: models.ReviewStatusApproved,
			},
		}
		// Prepend repo-specific PRs, keep rest for variety
		prs = append(repoSpecific, prs[:8]...)
	}

	return prs, "demo-user", nil
}
