package github

import (
	"errors"

	"github.com/shurcooL/githubv4"
)

var (
	ErrMissingToken = errors.New("GITHUB_TOKEN environment variable not set")
)

// QueryResult represents the GraphQL query response
type QueryResult struct {
	Viewer struct {
		Login githubv4.String
	}
	Search struct {
		IssueCount githubv4.Int
		Nodes      []struct {
			PullRequest struct {
				Number    githubv4.Int
				Title     githubv4.String
				URL       githubv4.String
				CreatedAt githubv4.DateTime
				Author    struct {
					Login githubv4.String
				}
				Repository struct {
					Owner struct {
						Login githubv4.String
					}
					Name githubv4.String
				}
				TimelineItems struct {
					Nodes []struct {
						ReviewRequestedEvent struct {
							CreatedAt githubv4.DateTime
						} `graphql:"... on ReviewRequestedEvent"`
					}
				} `graphql:"timelineItems(first: 100, itemTypes: REVIEW_REQUESTED_EVENT)"`
				ReviewDecision    githubv4.String
				StatusCheckRollup *struct {
					State githubv4.String
				}
			} `graphql:"... on PullRequest"`
		}
	} `graphql:"search(query: $searchQuery, type: ISSUE, first: 100, after: $cursor)"`
}
