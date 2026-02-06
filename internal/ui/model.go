package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/riley/gh-dash/internal/models"
)

// Model represents the TUI state
type Model struct {
	list     list.Model
	prs      []models.PR
	username string
	repo     string
	err      error
	quitting bool
}

// prItem implements list.Item interface for PR
type prItem struct {
	pr models.PR
}

func (i prItem) Title() string {
	statusPrefix := FormatStatusIndicators(i.pr)
	return fmt.Sprintf("%s %s#%d - %s", statusPrefix, i.pr.Repository, i.pr.Number, i.pr.Title)
}

func (i prItem) Description() string {
	return fmt.Sprintf("Requested: %s | Author: @%s",
		models.RelativeTime(i.pr.RequestedAt),
		i.pr.Author)
}

func (i prItem) FilterValue() string {
	return i.pr.Title
}

// NewModel creates a new TUI model
func NewModel(prs []models.PR, username, repo string) Model {
	// Convert PRs to list items
	items := make([]list.Item, len(prs))
	for i, pr := range prs {
		items[i] = prItem{pr: pr}
	}

	// Create list with custom delegate for neutral styling
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(lipgloss.Color("255")).Bold(false)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(lipgloss.Color("250")).Bold(false)
	delegate.Styles.NormalTitle = delegate.Styles.NormalTitle.Foreground(lipgloss.Color("255")).Bold(false)
	delegate.Styles.NormalDesc = delegate.Styles.NormalDesc.Foreground(lipgloss.Color("245")).Bold(false)

	l := list.New(items, delegate, 0, 0)
	l.Title = "Pull Requests Awaiting Review"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(false)

	// Use neutral colors for the list title
	l.Styles.Title = l.Styles.Title.Foreground(lipgloss.Color("255")).Bold(false).Background(lipgloss.Color("")).UnsetBackground()

	return Model{
		list:     l,
		prs:      prs,
		username: username,
		repo:     repo,
	}
}

// NewErrorModel creates a model with an error state
func NewErrorModel(err error) Model {
	return Model{
		err: err,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return nil
}

// GetSelectedPR returns the currently selected PR, if any
func (m Model) GetSelectedPR() *models.PR {
	if len(m.prs) == 0 {
		return nil
	}

	selected := m.list.SelectedItem()
	if selected == nil {
		return nil
	}

	item, ok := selected.(prItem)
	if !ok {
		return nil
	}

	return &item.pr
}
