package ui

import (
	"fmt"
	"strings"
)

// View renders the TUI
func (m Model) View() string {
	if m.quitting {
		return ""
	}

	// Show error if present
	if m.err != nil {
		return renderError(m.err)
	}

	// Show empty state if no PRs
	if countPRs(m.sections) == 0 {
		return renderEmpty(m.repo)
	}

	// Build the view
	var b strings.Builder

	// Header
	header := renderHeader(m.username, m.repo)
	b.WriteString(header)
	b.WriteString("\n\n")

	// PR List
	b.WriteString(m.list.View())
	b.WriteString("\n")

	// Footer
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
	help := "↑/↓: navigate | enter: open in browser | q: quit"
	return footerStyle.Render(help)
}

// renderError displays an error message
func renderError(err error) string {
	return errorStyle.Render(fmt.Sprintf("Error: %s\n\nPress q to quit", err))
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
