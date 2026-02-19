package output

import (
	"encoding/json"
	"time"

	"github.com/riley/gh-dash/internal/models"
)

type jsonOutput struct {
	GeneratedAt  string   `json:"generated_at"`
	Username     string   `json:"username,omitempty"`
	Repository   string   `json:"repository,omitempty"`
	PullRequests []jsonPR `json:"pull_requests"`
}

type jsonPR struct {
	Number       int    `json:"number"`
	Title        string `json:"title"`
	URL          string `json:"url"`
	Repository   string `json:"repository"`
	RequestedAt  string `json:"requested_at"`
	RequestedAgo string `json:"requested_ago"`
	Author       string `json:"author"`
	CIStatus     string `json:"ci_status"`
	ReviewStatus string `json:"review_status"`
}

// RenderJSONNow renders pull request output as JSON using the current time.
func RenderJSONNow(prs []models.PR, username, repo string) (string, error) {
	return RenderJSON(prs, username, repo, time.Now())
}

// RenderJSON renders pull request output as pretty-printed JSON.
func RenderJSON(prs []models.PR, username, repo string, now time.Time) (string, error) {
	jsonPRs := make([]jsonPR, len(prs))
	for i, pr := range prs {
		jsonPRs[i] = jsonPR{
			Number:       pr.Number,
			Title:        pr.Title,
			URL:          pr.URL,
			Repository:   pr.Repository,
			RequestedAt:  pr.RequestedAt.Format(time.RFC3339),
			RequestedAgo: models.RelativeTimeTo(pr.RequestedAt, now),
			Author:       pr.Author,
			CIStatus:     string(pr.CIStatus),
			ReviewStatus: string(pr.ReviewStatus),
		}
	}

	payload := jsonOutput{
		GeneratedAt:  now.Format(time.RFC3339),
		Username:     username,
		Repository:   repo,
		PullRequests: jsonPRs,
	}

	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}

	return string(b) + "\n", nil
}
