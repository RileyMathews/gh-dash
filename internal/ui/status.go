package ui

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/riley/gh-dash/internal/models"
)

// statusSymbols holds the symbol set for the current terminal
type statusSymbols struct {
	check  string
	cross  string
	circle string
	none   string
}

var (
	// Symbol sets for different terminal capabilities
	utf8Symbols = statusSymbols{
		check:  "✓",
		cross:  "✗",
		circle: "○",
		none:   "·",
	}

	asciiSymbols = statusSymbols{
		check:  "+",
		cross:  "X",
		circle: "?",
		none:   "-",
	}

	// Cached terminal capability detection
	terminalSymbols = detectSymbols()
)

// detectSymbols determines which symbol set to use based on terminal capabilities.
// This is a pure function that can be easily tested.
func detectSymbols() statusSymbols {
	if supportsUTF8() {
		return utf8Symbols
	}
	return asciiSymbols
}

// supportsUTF8 checks if the terminal supports UTF-8 encoding.
// It checks the LANG and LC_ALL environment variables.
func supportsUTF8() bool {
	lang := os.Getenv("LANG")
	lcAll := os.Getenv("LC_ALL")

	// Check LC_ALL first as it overrides LANG
	if lcAll != "" {
		return strings.Contains(strings.ToUpper(lcAll), "UTF-8") ||
			strings.Contains(strings.ToUpper(lcAll), "UTF8")
	}

	// Fall back to LANG
	return strings.Contains(strings.ToUpper(lang), "UTF-8") ||
		strings.Contains(strings.ToUpper(lang), "UTF8")
}

// FormatStatusIndicators returns a formatted string with CI and review status indicators.
// This is the main entry point for displaying status in the UI.
func FormatStatusIndicators(pr models.PR) string {
	ciSymbol := renderCIStatus(pr.CIStatus)
	reviewSymbol := renderReviewStatus(pr.ReviewStatus)

	return ciSymbol + " " + reviewSymbol
}

// renderCIStatus converts a CI status to a colored symbol string.
func renderCIStatus(status models.CIStatus) string {
	var symbol string
	var style lipgloss.Style

	switch status {
	case models.CIStatusPassing:
		symbol = terminalSymbols.check
		style = statusPassStyle
	case models.CIStatusFailing:
		symbol = terminalSymbols.cross
		style = statusFailStyle
	case models.CIStatusPending:
		symbol = terminalSymbols.circle
		style = statusPendingStyle
	case models.CIStatusNone:
		symbol = terminalSymbols.none
		style = statusNoneStyle
	default:
		symbol = terminalSymbols.none
		style = statusNoneStyle
	}

	return style.Render(symbol)
}

// renderReviewStatus converts a review status to a colored symbol string.
func renderReviewStatus(status models.ReviewStatus) string {
	var symbol string
	var style lipgloss.Style

	switch status {
	case models.ReviewStatusApproved:
		symbol = terminalSymbols.check
		style = statusPassStyle
	case models.ReviewStatusChangesRequested:
		symbol = terminalSymbols.cross
		style = statusFailStyle
	case models.ReviewStatusReviewRequired:
		symbol = terminalSymbols.circle
		style = statusPendingStyle
	case models.ReviewStatusNone:
		symbol = terminalSymbols.none
		style = statusNoneStyle
	default:
		symbol = terminalSymbols.none
		style = statusNoneStyle
	}

	return style.Render(symbol)
}
