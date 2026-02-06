package github

import (
	"sort"
	"time"

	"github.com/riley/gh-dash/internal/models"
	"github.com/shurcooL/githubv4"
)

// ProcessPRs converts the GraphQL response into a list of PR models.
// PRs are sorted by earliest review request time, newest first.
func ProcessPRs(result *QueryResult) []models.PR {
	prs := make([]models.PR, 0, len(result.Search.Nodes))

	for _, node := range result.Search.Nodes {
		pr := node.PullRequest

		// Find the earliest review request time
		requestedAt := findEarliestReviewRequest(pr.TimelineItems.Nodes, pr.CreatedAt.Time)

		prs = append(prs, models.PR{
			Number:      int(pr.Number),
			Title:       string(pr.Title),
			URL:         string(pr.URL),
			Repository:  string(pr.Repository.Owner.Login) + "/" + string(pr.Repository.Name),
			RequestedAt: requestedAt,
			Author:      string(pr.Author.Login),
		})
	}

	// Sort by requested date, newest first
	sort.Slice(prs, func(i, j int) bool {
		return prs[i].RequestedAt.After(prs[j].RequestedAt)
	})

	return prs
}

// timelineEvent represents a review request event from the timeline.
// This type alias helps make findEarliestReviewRequest testable.
type timelineEvent = struct {
	ReviewRequestedEvent struct {
		CreatedAt githubv4.DateTime
	} `graphql:"... on ReviewRequestedEvent"`
}

// findEarliestReviewRequest finds the earliest review request event time.
// Returns the fallback time if no review request events are found.
// This is a pure function that can be easily unit tested.
func findEarliestReviewRequest(events []timelineEvent, fallback time.Time) time.Time {
	var earliest time.Time

	for _, item := range events {
		eventTime := item.ReviewRequestedEvent.CreatedAt.Time
		if earliest.IsZero() || eventTime.Before(earliest) {
			earliest = eventTime
		}
	}

	if earliest.IsZero() {
		return fallback
	}
	return earliest
}
