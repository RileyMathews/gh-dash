package data

import (
	"context"
	"fmt"
	"sort"

	"github.com/riley/gh-dash/internal/dashboard"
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

// GetPRs fetches pull requests, computes derived fields, and assigns opinionated sections.
func (p *GitHubProvider) GetPRs(ctx context.Context, cfg DashboardConfig) ([]models.PRSection, string, error) {
	queries := buildCoarseQueries(cfg)
	if len(queries) == 0 {
		return nil, "", nil
	}

	rawByURL := make(map[string]dashboard.RawPR)
	username := ""

	for _, query := range queries {
		result, err := p.client.QueryPRs(ctx, query)
		if err != nil {
			return nil, "", fmt.Errorf("query %q failed: %w", query, err)
		}

		if username == "" {
			username = string(result.Viewer.Login)
		}

		for _, pr := range github.ExtractRawPRs(result) {
			rawByURL[pr.PR.URL] = pr
		}
	}

	raw := mapValues(rawByURL)
	sections := dashboard.BuildSections(raw, dashboard.Config{
		Username:       username,
		WatchedTeams:   cfg.WatchedTeams,
		WatchedMembers: cfg.WatchedMembers,
	})

	return sections, username, nil
}

func buildCoarseQueries(cfg DashboardConfig) []string {
	queries := []string{
		"type:pr state:open review-requested:@me",
		"type:pr state:open author:@me",
		"type:pr state:open reviewed-by:@me",
	}

	for _, team := range cfg.WatchedTeams {
		queries = append(queries, "type:pr state:open review-requested:"+team)
	}
	for _, member := range cfg.WatchedMembers {
		queries = append(queries, "type:pr state:open review-requested:"+member)
	}

	return uniqueQueries(queries)
}

func uniqueQueries(queries []string) []string {
	seen := make(map[string]struct{}, len(queries))
	unique := make([]string, 0, len(queries))
	for _, query := range queries {
		if _, ok := seen[query]; ok {
			continue
		}
		seen[query] = struct{}{}
		unique = append(unique, query)
	}

	sort.Strings(unique)
	return unique
}

func mapValues(m map[string]dashboard.RawPR) []dashboard.RawPR {
	result := make([]dashboard.RawPR, 0, len(m))
	for _, value := range m {
		result = append(result, value)
	}

	return result
}
