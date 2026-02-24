package github

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/shurcooL/githubv4"
)

// tokenTransport is an http.RoundTripper that adds the GitHub token to requests
type tokenTransport struct {
	token     string
	transport http.RoundTripper
}

func (t *tokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+t.token)
	return t.transport.RoundTrip(req)
}

// Client wraps the GitHub GraphQL client
type Client struct {
	client *githubv4.Client
}

// NewClient creates a new GitHub client using the GITHUB_TOKEN environment variable
func NewClient() (*Client, error) {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		return nil, ErrMissingToken
	}

	httpClient := &http.Client{
		Transport: &tokenTransport{
			token:     token,
			transport: http.DefaultTransport,
		},
	}

	return &Client{
		client: githubv4.NewClient(httpClient),
	}, nil
}

// QueryPRs fetches pull requests using the provided GitHub search query.
func (c *Client) QueryPRs(ctx context.Context, searchQuery string) (*QueryResult, error) {
	var query QueryResult

	variables := map[string]interface{}{
		"searchQuery": githubv4.String(searchQuery),
		"cursor":      (*githubv4.String)(nil),
	}

	err := c.client.Query(ctx, &query, variables)
	if err != nil {
		return nil, err
	}

	return &query, nil
}

// QueryTeamMembers fetches all members for an org/team watch target.
func (c *Client) QueryTeamMembers(ctx context.Context, team string) ([]string, error) {
	parts := strings.SplitN(strings.ToLower(strings.TrimSpace(team)), "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("invalid team %q: expected org/team", team)
	}

	orgLogin := parts[0]
	teamSlug := parts[1]

	members := make([]string, 0, 100)
	var cursor *githubv4.String

	for {
		var query TeamMembersQueryResult
		variables := map[string]interface{}{
			"orgLogin": githubv4.String(orgLogin),
			"teamSlug": githubv4.String(teamSlug),
			"cursor":   cursor,
		}

		if err := c.client.Query(ctx, &query, variables); err != nil {
			return nil, err
		}

		if query.Organization == nil {
			return nil, fmt.Errorf("organization %q not found", orgLogin)
		}
		if query.Organization.Team == nil {
			return nil, fmt.Errorf("team %q not found in organization %q", teamSlug, orgLogin)
		}

		for _, node := range query.Organization.Team.Members.Nodes {
			if node.Login != "" {
				members = append(members, string(node.Login))
			}
		}

		page := query.Organization.Team.Members.PageInfo
		if !bool(page.HasNextPage) {
			break
		}

		next := githubv4.String(page.EndCursor)
		cursor = &next
	}

	return members, nil
}

// QueryViewerOrganizations fetches the organizations the current viewer belongs to.
func (c *Client) QueryViewerOrganizations(ctx context.Context) ([]string, error) {
	organizations := make([]string, 0, 100)
	var cursor *githubv4.String

	for {
		var query ViewerOrganizationsQueryResult
		variables := map[string]interface{}{
			"cursor": cursor,
		}

		if err := c.client.Query(ctx, &query, variables); err != nil {
			return nil, err
		}

		for _, node := range query.Viewer.Organizations.Nodes {
			if node.Login != "" {
				organizations = append(organizations, string(node.Login))
			}
		}

		page := query.Viewer.Organizations.PageInfo
		if !bool(page.HasNextPage) {
			break
		}

		next := githubv4.String(page.EndCursor)
		cursor = &next
	}

	return organizations, nil
}
