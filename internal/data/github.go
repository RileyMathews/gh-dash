package data

import (
	"context"
	"fmt"
	"sort"
	"strings"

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
	watchedAuthors, err := p.resolveWatchedAuthors(ctx, cfg)
	if err != nil {
		return nil, "", err
	}

	viewerOrganizations, err := p.client.QueryViewerOrganizations(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("fetch viewer organizations: %w", err)
	}

	organizationSet := buildLookupSet(viewerOrganizations)
	if len(organizationSet) == 0 {
		return nil, "", nil
	}

	queries := buildCoarseQueries(watchedAuthors)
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
			if !isInOrganizations(pr.PR.Repository, organizationSet) {
				continue
			}
			rawByURL[pr.PR.URL] = pr
		}
	}

	raw := mapValues(rawByURL)
	sections := dashboard.BuildSections(raw, dashboard.Config{
		Username:       username,
		WatchedAuthors: watchedAuthors,
	})

	return sections, username, nil
}

func buildCoarseQueries(watchedAuthors []string) []string {
	queries := []string{
		"type:pr state:open review-requested:@me",
		"type:pr state:open author:@me",
		"type:pr state:open reviewed-by:@me",
	}

	for _, author := range watchedAuthors {
		queries = append(queries, "type:pr state:open author:"+author)
	}

	return uniqueQueries(queries)
}

func (p *GitHubProvider) resolveWatchedAuthors(ctx context.Context, cfg DashboardConfig) ([]string, error) {
	watchSet := make(map[string]struct{})

	for _, member := range cfg.WatchedMembers {
		normalized := strings.ToLower(strings.TrimSpace(member))
		if normalized == "" {
			continue
		}
		watchSet[normalized] = struct{}{}
	}

	for _, team := range cfg.WatchedTeams {
		members, err := p.client.QueryTeamMembers(ctx, team)
		if err != nil {
			return nil, fmt.Errorf("resolve watch team %q: %w", team, err)
		}

		for _, member := range members {
			normalized := strings.ToLower(strings.TrimSpace(member))
			if normalized == "" {
				continue
			}
			watchSet[normalized] = struct{}{}
		}
	}

	return sortedKeys(watchSet), nil
}

func sortedKeys(set map[string]struct{}) []string {
	if len(set) == 0 {
		return nil
	}

	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}

	sort.Strings(keys)
	return keys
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

func buildLookupSet(values []string) map[string]struct{} {
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		normalized := strings.ToLower(strings.TrimSpace(value))
		if normalized == "" {
			continue
		}

		set[normalized] = struct{}{}
	}

	return set
}

func isInOrganizations(repository string, organizations map[string]struct{}) bool {
	owner, _, found := strings.Cut(strings.ToLower(strings.TrimSpace(repository)), "/")
	if !found || owner == "" {
		return false
	}

	_, ok := organizations[owner]
	return ok
}
