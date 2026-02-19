package data

import (
	"context"
	"time"

	"github.com/riley/gh-dash/internal/dashboard"
	"github.com/riley/gh-dash/internal/models"
)

// DummyProvider returns sample data for UI development and testing.
type DummyProvider struct{}

// NewDummyProvider creates a new dummy data provider.
func NewDummyProvider() *DummyProvider {
	return &DummyProvider{}
}

// GetPRs returns sample pull request data grouped by opinionated dashboard sections.
func (p *DummyProvider) GetPRs(ctx context.Context, cfg DashboardConfig) ([]models.PRSection, string, error) {
	_ = ctx

	now := time.Now()
	username := "demo-user"

	raw := []dashboard.RawPR{
		{
			PR: models.PR{
				Number:       101,
				Title:        "Fix flaky integration test",
				URL:          "https://github.com/acme/api/pull/101",
				Repository:   "acme/api",
				RequestedAt:  now.Add(-20 * time.Minute),
				Author:       "alice",
				ReviewStatus: models.ReviewStatusReviewRequired,
			},
			ReviewRequestUsers: []string{"demo-user"},
		},
		{
			PR: models.PR{
				Number:       202,
				Title:        "Improve migration rollback safety",
				URL:          "https://github.com/acme/db/pull/202",
				Repository:   "acme/db",
				RequestedAt:  now.Add(-90 * time.Minute),
				Author:       username,
				ReviewStatus: models.ReviewStatusChangesRequested,
			},
		},
		{
			PR: models.PR{
				Number:       303,
				Title:        "Refactor auth middleware",
				URL:          "https://github.com/acme/auth/pull/303",
				Repository:   "acme/auth",
				RequestedAt:  now.Add(-3 * time.Hour),
				Author:       username,
				ReviewStatus: models.ReviewStatusApproved,
			},
		},
		{
			PR: models.PR{
				Number:       404,
				Title:        "Roll out tracing improvements",
				URL:          "https://github.com/acme/platform/pull/404",
				Repository:   "acme/platform",
				RequestedAt:  now.Add(-4 * time.Hour),
				Author:       "charlie",
				ReviewStatus: models.ReviewStatusReviewRequired,
			},
			ReviewRequestTeams: []string{"acme/platform"},
		},
		{
			PR: models.PR{
				Number:       505,
				Title:        "Feature flag cleanup",
				URL:          "https://github.com/acme/web/pull/505",
				Repository:   "acme/web",
				RequestedAt:  now.Add(-5 * time.Hour),
				Author:       username,
				ReviewStatus: models.ReviewStatusReviewRequired,
			},
		},
		{
			PR: models.PR{
				Number:       606,
				Title:        "Prototype cache invalidation strategy",
				URL:          "https://github.com/acme/cache/pull/606",
				Repository:   "acme/cache",
				RequestedAt:  now.Add(-8 * time.Hour),
				Author:       username,
				IsDraft:      true,
				ReviewStatus: models.ReviewStatusNone,
			},
		},
		{
			PR: models.PR{
				Number:       707,
				Title:        "Harden billing webhook retries",
				URL:          "https://github.com/acme/billing/pull/707",
				Repository:   "acme/billing",
				RequestedAt:  now.Add(-12 * time.Hour),
				Author:       "dana",
				ReviewStatus: models.ReviewStatusChangesRequested,
			},
			Reviews: []dashboard.Review{{
				Author:    username,
				State:     "CHANGES_REQUESTED",
				Submitted: now.Add(-10 * time.Hour),
			}},
		},
	}

	sections := dashboard.BuildSections(raw, dashboard.Config{
		Username:       username,
		WatchedTeams:   cfg.WatchedTeams,
		WatchedMembers: cfg.WatchedMembers,
	})

	return sections, username, nil
}
