package github

import (
	"sort"
	"time"

	"github.com/riley/gh-dash/internal/models"
)

// ProcessPRs converts the GraphQL response into a list of PR models
func ProcessPRs(result *QueryResult) []models.PR {
	var prs []models.PR
	viewerLogin := string(result.Viewer.Login)

	// Build a map of user's teams for quick lookup
	userTeams := make(map[string]bool)
	for _, org := range result.Viewer.Organizations.Nodes {
		for _, team := range org.Teams.Nodes {
			teamKey := string(org.Login) + "/" + string(team.Slug)
			userTeams[teamKey] = true
		}
	}

	for _, node := range result.Search.Nodes {
		pr := node.PullRequest

		// Find the earliest review request time for this user or their teams
		var requestedAt time.Time
		for _, item := range pr.TimelineItems.Nodes {
			event := item.ReviewRequestedEvent

			// Check if this is a direct user request
			if string(event.RequestedReviewer.User.Login) == viewerLogin {
				if requestedAt.IsZero() || event.CreatedAt.Before(requestedAt) {
					requestedAt = event.CreatedAt.Time
				}
			}

			// Check if this is a team request for one of the user's teams
			if event.RequestedReviewer.Team.Slug != "" {
				// Try to find which org this team belongs to
				// Since we don't have org in the event, we'll check all user's teams
				for teamKey := range userTeams {
					// teamKey is in format "org/slug"
					if string(event.RequestedReviewer.Team.Slug) == teamKey[len(teamKey)-len(string(event.RequestedReviewer.Team.Slug)):] {
						if requestedAt.IsZero() || event.CreatedAt.Before(requestedAt) {
							requestedAt = event.CreatedAt.Time
						}
						break
					}
				}
			}
		}

		// If we couldn't find a review request event (shouldn't happen), use PR creation time
		if requestedAt.IsZero() {
			requestedAt = pr.CreatedAt.Time
		}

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

// FilterByRepo filters PRs to only those matching the given repository
func FilterByRepo(prs []models.PR, repo string) []models.PR {
	if repo == "" {
		return prs
	}

	var filtered []models.PR
	for _, pr := range prs {
		if pr.Repository == repo {
			filtered = append(filtered, pr)
		}
	}
	return filtered
}
