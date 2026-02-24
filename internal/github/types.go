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
				IsDraft   githubv4.Boolean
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
				ReviewRequests struct {
					Nodes []struct {
						RequestedReviewer struct {
							User struct {
								Login githubv4.String
							} `graphql:"... on User"`
							Team struct {
								Slug         githubv4.String
								Organization struct {
									Login githubv4.String
								}
							} `graphql:"... on Team"`
						}
					} `graphql:"nodes"`
				} `graphql:"reviewRequests(first: 100)"`
				Reviews struct {
					Nodes []struct {
						Author struct {
							Login githubv4.String
						}
						State       githubv4.String
						SubmittedAt githubv4.DateTime
					} `graphql:"nodes"`
				} `graphql:"reviews(first: 100)"`
			} `graphql:"... on PullRequest"`
		}
	} `graphql:"search(query: $searchQuery, type: ISSUE, first: 100, after: $cursor)"`
}

// TeamMembersQueryResult represents the GraphQL response for listing team members.
type TeamMembersQueryResult struct {
	Organization *struct {
		Team *struct {
			Members struct {
				Nodes []struct {
					Login githubv4.String
				} `graphql:"nodes"`
				PageInfo struct {
					HasNextPage githubv4.Boolean
					EndCursor   githubv4.String
				} `graphql:"pageInfo"`
			} `graphql:"members(first: 100, after: $cursor)"`
		} `graphql:"team(slug: $teamSlug)"`
	} `graphql:"organization(login: $orgLogin)"`
}

// ViewerOrganizationsQueryResult represents the GraphQL response for viewer org memberships.
type ViewerOrganizationsQueryResult struct {
	Viewer struct {
		Organizations struct {
			Nodes []struct {
				Login githubv4.String
			} `graphql:"nodes"`
			PageInfo struct {
				HasNextPage githubv4.Boolean
				EndCursor   githubv4.String
			} `graphql:"pageInfo"`
		} `graphql:"organizations(first: 100, after: $cursor)"`
	}
}
