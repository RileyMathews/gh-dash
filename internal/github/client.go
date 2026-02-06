package github

import (
	"context"
	"net/http"
	"os"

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

// QueryPRs fetches pull requests that need the user's review.
// If repo is non-empty, filters to that specific repository (format: "owner/repo").
func (c *Client) QueryPRs(ctx context.Context, repo string) (*QueryResult, error) {
	var query QueryResult

	searchQuery := "type:pr state:open review-requested:@me"
	if repo != "" {
		searchQuery += " repo:" + repo
	}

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
