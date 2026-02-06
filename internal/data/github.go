package data

import (
	"context"

	"github.com/riley/gh-dash/internal/github"
	"github.com/riley/gh-dash/internal/models"
)

// GitHubProvider fetches pull request data from the GitHub API
type GitHubProvider struct {
	client *github.Client
}

// NewGitHubProvider creates a new GitHub data provider
func NewGitHubProvider(client *github.Client) *GitHubProvider {
	return &GitHubProvider{
		client: client,
	}
}

// GetPRs fetches pull requests from GitHub and processes them into the application model
func (p *GitHubProvider) GetPRs(ctx context.Context, repo string) ([]models.PR, string, error) {
	// Query GitHub API
	result, err := p.client.QueryPRs(ctx, repo)
	if err != nil {
		return nil, "", err
	}

	// Extract username
	username := string(result.Viewer.Login)

	// Process PRs (convert GraphQL response to model, sort by date)
	prs := github.ProcessPRs(result)

	return prs, username, nil
}
