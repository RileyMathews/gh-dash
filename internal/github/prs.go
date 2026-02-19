package github

import (
	"sort"
	"strings"
	"time"

	"github.com/riley/gh-dash/internal/dashboard"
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
			Number:       int(pr.Number),
			Title:        string(pr.Title),
			URL:          string(pr.URL),
			Repository:   string(pr.Repository.Owner.Login) + "/" + string(pr.Repository.Name),
			RequestedAt:  requestedAt,
			Author:       string(pr.Author.Login),
			IsDraft:      bool(pr.IsDraft),
			CIStatus:     convertCIStatus(pr.StatusCheckRollup),
			ReviewStatus: convertReviewStatus(string(pr.ReviewDecision)),
		})
	}

	// Sort by requested date, newest first
	sort.Slice(prs, func(i, j int) bool {
		return prs[i].RequestedAt.After(prs[j].RequestedAt)
	})

	return prs
}

// ExtractRawPRs converts the GraphQL response into normalized raw PR records for dashboard enrichment.
func ExtractRawPRs(result *QueryResult) []dashboard.RawPR {
	raw := make([]dashboard.RawPR, 0, len(result.Search.Nodes))

	for _, node := range result.Search.Nodes {
		pr := node.PullRequest
		requestedAt := findEarliestReviewRequest(pr.TimelineItems.Nodes, pr.CreatedAt.Time)

		reviewRequestUsers := make([]string, 0, len(pr.ReviewRequests.Nodes))
		reviewRequestTeams := make([]string, 0, len(pr.ReviewRequests.Nodes))
		for _, rr := range pr.ReviewRequests.Nodes {
			if rr.RequestedReviewer.User.Login != "" {
				reviewRequestUsers = append(reviewRequestUsers, string(rr.RequestedReviewer.User.Login))
			}

			if rr.RequestedReviewer.Team.Slug != "" && rr.RequestedReviewer.Team.Organization.Login != "" {
				team := string(rr.RequestedReviewer.Team.Organization.Login) + "/" + string(rr.RequestedReviewer.Team.Slug)
				reviewRequestTeams = append(reviewRequestTeams, strings.ToLower(team))
			}
		}

		reviews := make([]dashboard.Review, 0, len(pr.Reviews.Nodes))
		for _, review := range pr.Reviews.Nodes {
			reviews = append(reviews, dashboard.Review{
				Author:    string(review.Author.Login),
				State:     string(review.State),
				Submitted: review.SubmittedAt.Time,
			})
		}

		raw = append(raw, dashboard.RawPR{
			PR: models.PR{
				Number:       int(pr.Number),
				Title:        string(pr.Title),
				URL:          string(pr.URL),
				Repository:   string(pr.Repository.Owner.Login) + "/" + string(pr.Repository.Name),
				RequestedAt:  requestedAt,
				Author:       string(pr.Author.Login),
				IsDraft:      bool(pr.IsDraft),
				CIStatus:     convertCIStatus(pr.StatusCheckRollup),
				ReviewStatus: convertReviewStatus(string(pr.ReviewDecision)),
			},
			ReviewRequestUsers: reviewRequestUsers,
			ReviewRequestTeams: reviewRequestTeams,
			Reviews:            reviews,
		})
	}

	return raw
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

// convertCIStatus converts the GraphQL StatusCheckRollup to our CI status model.
// This is a pure function that maps GitHub's status states to our simplified model.
func convertCIStatus(rollup *struct{ State githubv4.String }) models.CIStatus {
	if rollup == nil {
		return models.CIStatusNone
	}

	state := string(rollup.State)
	switch state {
	case "SUCCESS":
		return models.CIStatusPassing
	case "FAILURE", "ERROR":
		return models.CIStatusFailing
	case "PENDING", "EXPECTED":
		return models.CIStatusPending
	default:
		return models.CIStatusNone
	}
}

// convertReviewStatus converts the GraphQL ReviewDecision to our review status model.
// This is a pure function that maps GitHub's review decisions to our simplified model.
func convertReviewStatus(decision string) models.ReviewStatus {
	if decision == "" {
		return models.ReviewStatusNone
	}

	switch decision {
	case "APPROVED":
		return models.ReviewStatusApproved
	case "CHANGES_REQUESTED":
		return models.ReviewStatusChangesRequested
	case "REVIEW_REQUIRED":
		return models.ReviewStatusReviewRequired
	default:
		return models.ReviewStatusNone
	}
}
