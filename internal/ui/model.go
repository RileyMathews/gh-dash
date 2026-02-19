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
	sections []models.PRSection
	username string
	repo     string
	err      error
	quitting bool
}

type sectionHeaderItem struct {
	name  string
	count int
}

func (i sectionHeaderItem) Title() string {
	return fmt.Sprintf("[%s] (%d)", i.name, i.count)
}

func (i sectionHeaderItem) Description() string {
	return ""
}

func (i sectionHeaderItem) FilterValue() string {
	return i.name
}

// sectionPRItem implements list.Item interface for a PR inside a section.
type sectionPRItem struct {
	sectionName string
	pr          models.PR
}

func (i sectionPRItem) Title() string {
	statusPrefix := FormatStatusIndicators(i.pr)
	return fmt.Sprintf("%s %s#%d - %s", statusPrefix, i.pr.Repository, i.pr.Number, i.pr.Title)
}

func (i sectionPRItem) Description() string {
	return fmt.Sprintf("Section: %s | Requested: %s | Author: @%s",
		i.sectionName,
		models.RelativeTime(i.pr.RequestedAt),
		i.pr.Author)
}

func (i sectionPRItem) FilterValue() string {
	return i.pr.Title
}

// NewModel creates a new TUI model
func NewModel(sections []models.PRSection, username, repo string) Model {
	items := make([]list.Item, 0, totalRows(sections))
	for _, section := range sections {
		items = append(items, sectionHeaderItem{name: section.Name, count: len(section.PRs)})
		for _, pr := range section.PRs {
			items = append(items, sectionPRItem{sectionName: section.Name, pr: pr})
		}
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
		sections: sections,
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
	if countPRs(m.sections) == 0 {
		return nil
	}

	selected := m.list.SelectedItem()
	if selected == nil {
		return nil
	}

	item, ok := selected.(sectionPRItem)
	if !ok {
		return nil
	}

	return &item.pr
}

func totalRows(sections []models.PRSection) int {
	total := 0
	for _, section := range sections {
		total++
		total += len(section.PRs)
	}

	return total
}

func countPRs(sections []models.PRSection) int {
	total := 0
	for _, section := range sections {
		total += len(section.PRs)
	}

	return total
}
