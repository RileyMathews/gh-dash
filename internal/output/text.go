package output

import (
	"fmt"
	"strings"
	"time"

	"github.com/riley/gh-dash/internal/models"
)

// RenderNow renders pull request output using the current time.
func RenderNow(prs []models.PR, username, repo string) string {
	return Render(prs, username, repo, time.Now())
}

// Render renders pull requests in a plain-text format for terminal output.
func Render(prs []models.PR, username, repo string, now time.Time) string {
	if len(prs) == 0 {
		if repo != "" {
			return fmt.Sprintf("No pull requests awaiting your review in %s\n", repo)
		}
		return "No pull requests awaiting your review\n"
	}

	var b strings.Builder

	b.WriteString("gh-dash")
	if repo != "" {
		b.WriteString(" | Repository: ")
		b.WriteString(repo)
	}
	if username != "" {
		b.WriteString(" | @")
		b.WriteString(username)
	}
	b.WriteString("\n")
	b.WriteString("\n")

	for i, pr := range prs {
		b.WriteString(fmt.Sprintf("%s#%d: %s\n", pr.Repository, pr.Number, pr.Title))
		b.WriteString(fmt.Sprintf("  Author: @%s\n", pr.Author))
		b.WriteString(fmt.Sprintf("  Requested: %s\n", models.RelativeTimeTo(pr.RequestedAt, now)))
		b.WriteString(fmt.Sprintf("  CI: %s | Review: %s\n", formatCIStatus(pr.CIStatus), formatReviewStatus(pr.ReviewStatus)))
		b.WriteString(fmt.Sprintf("  URL: %s\n", pr.URL))

		if i < len(prs)-1 {
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	return b.String()
}

func formatCIStatus(status models.CIStatus) string {
	switch status {
	case models.CIStatusPassing:
		return "passing"
	case models.CIStatusFailing:
		return "failing"
	case models.CIStatusPending:
		return "pending"
	case models.CIStatusNone:
		return "none"
	default:
		return "unknown"
	}
}

func formatReviewStatus(status models.ReviewStatus) string {
	switch status {
	case models.ReviewStatusApproved:
		return "approved"
	case models.ReviewStatusChangesRequested:
		return "changes-requested"
	case models.ReviewStatusReviewRequired:
		return "review-required"
	case models.ReviewStatusNone:
		return "none"
	default:
		return "unknown"
	}
}
