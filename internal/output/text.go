package output

import (
	"fmt"
	"strings"
	"time"

	"github.com/riley/gh-dash/internal/models"
)

// RenderNow renders pull request output using the current time.
func RenderNow(sections []models.PRSection, username, repo string) string {
	return Render(sections, username, repo, time.Now())
}

// Render renders pull requests in a plain-text format for terminal output.
func Render(sections []models.PRSection, username, repo string, now time.Time) string {
	if countPRs(sections) == 0 {
		return "No pull requests matched your configured sections\n"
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

	for i, section := range sections {
		b.WriteString(fmt.Sprintf("[%s] (%d)", section.Name, len(section.PRs)))
		b.WriteString("\n")

		if len(section.PRs) == 0 {
			b.WriteString("  No matching pull requests\n")
		} else {
			for _, pr := range section.PRs {
				b.WriteString(fmt.Sprintf("%s#%d: %s\n", pr.Repository, pr.Number, pr.Title))
				b.WriteString(fmt.Sprintf("  Author: @%s\n", pr.Author))
				b.WriteString(fmt.Sprintf("  Requested: %s\n", models.RelativeTimeTo(pr.RequestedAt, now)))
				b.WriteString(fmt.Sprintf("  CI: %s | Review: %s\n", formatCIStatus(pr.CIStatus), formatReviewStatus(pr.ReviewStatus)))
				b.WriteString(fmt.Sprintf("  URL: %s\n", pr.URL))
				b.WriteString("\n")
			}
		}

		if i < len(sections)-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

func countPRs(sections []models.PRSection) int {
	total := 0
	for _, section := range sections {
		total += len(section.PRs)
	}

	return total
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
