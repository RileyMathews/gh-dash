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

	loadingStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")).
			Padding(1, 2)

	sectionHeaderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252"))

	sectionHeaderSelectedStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("255"))

	sectionHeaderEmptyStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("240"))

	sectionHeaderEmptySelectedStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("245"))

	// Status indicator styles
	statusPassStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("2")) // Green

	statusFailStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("1")) // Red

	statusPendingStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("3")) // Yellow

	statusNoneStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")) // Gray
)
