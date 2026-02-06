package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Header style - simple, no background color
	headerStyle = lipgloss.NewStyle().
			Padding(0, 1)

	// Footer/help style - lighter, more visible
	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("250")).
			Padding(1, 0, 0, 0)

	// Error message style - simple, no bold or bright colors
	errorStyle = lipgloss.NewStyle().
			Padding(1, 2)

	// Empty state style - subtle gray
	emptyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Padding(1, 2)
)
