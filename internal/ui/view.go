package ui

import (
	"fmt"
	"strings"

	"github.com/riley/gh-dash/internal/models"
)

// View renders the TUI
func (m Model) View() string {
	if m.quitting {
		return ""
	}

	if m.err != nil {
		return renderError(m.err)
	}

	if m.loading {
		return renderLoading(m.spinner.View(), m.repo)
	}

	if models.CountPRs(m.sections) == 0 {
		return renderEmpty(m.repo)
	}

	var b strings.Builder

	header := renderHeader(m.username, m.repo)
	b.WriteString(header)
	b.WriteString("\n\n")

	b.WriteString(m.list.View())
	b.WriteString("\n")

	footer := renderFooter()
	b.WriteString(footer)

	return b.String()
}

// renderHeader creates the header bar
func renderHeader(username, repo string) string {
	title := "gh-dash"

	info := fmt.Sprintf("@%s", username)
	if repo != "" {
		info = fmt.Sprintf("Repository: %s | @%s", repo, username)
	}

	return headerStyle.Render(title + " | " + info)
}

// renderFooter creates the help footer
func renderFooter() string {
	help := "↑/↓: navigate | space: toggle section | enter: open in browser | r: refresh | q: quit"
	return footerStyle.Render(help)
}

// renderError displays an error message
func renderError(err error) string {
	return errorStyle.Render(fmt.Sprintf("Error: %s\n\nPress q to quit", err))
}

func renderLoading(spinnerView, repo string) string {
	msg := fmt.Sprintf("%s Fetching pull requests…", spinnerView)
	if repo != "" {
		msg = fmt.Sprintf("%s Fetching pull requests for %s…", spinnerView, repo)
	}
	help := "\n\nPress q to quit"
	return loadingStyle.Render(msg + help)
}

// renderEmpty displays an empty state message
func renderEmpty(repo string) string {
	msg := "No pull requests matched your configured sections"
	if repo != "" {
		msg = fmt.Sprintf("No pull requests matched your configured sections (current repo: %s)", repo)
	}
	help := "\n\nPress q to quit"
	return emptyStyle.Render(msg + help)
}
