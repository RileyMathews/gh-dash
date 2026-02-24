package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/riley/gh-dash/internal/models"
)

// PRsLoadedMsg is sent when PR data has been fetched successfully
type PRsLoadedMsg struct {
	Sections []models.PRSection
	Username string
}

// PRsErrorMsg is sent when PR fetching fails
type PRsErrorMsg struct {
	Err error
}

// Model represents the TUI state
type Model struct {
	list              list.Model
	spinner           spinner.Model
	sections          []models.PRSection
	collapsedSections map[string]bool
	username          string
	repo              string
	err               error
	quitting          bool
	loading           bool
	fetchCmd          tea.Cmd
	width             int
	height            int
}

type sectionHeaderItem struct {
	name      string
	count     int
	collapsed bool
	isEmpty   bool
}

func (i sectionHeaderItem) Title() string {
	state := "-"
	if i.collapsed {
		state = "+"
	}

	return fmt.Sprintf("[%s] %s (%d)", state, i.name, i.count)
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

// NewModel creates a new TUI model that starts in a loading state.
// fetchCmd is executed on Init to load PR data asynchronously.
func NewModel(repo string, fetchCmd tea.Cmd) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))

	return Model{
		repo:     repo,
		loading:  true,
		spinner:  s,
		fetchCmd: fetchCmd,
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
	if m.fetchCmd != nil {
		return tea.Batch(m.spinner.Tick, m.fetchCmd)
	}
	return nil
}

func (m *Model) buildList() {
	items := make([]list.Item, 0, totalRows(m.sections, m.collapsedSections))
	for _, section := range m.sections {
		collapsed := m.isSectionCollapsed(section.Name)
		items = append(items, sectionHeaderItem{
			name:      section.Name,
			count:     len(section.PRs),
			collapsed: collapsed,
			isEmpty:   len(section.PRs) == 0,
		})

		if collapsed {
			continue
		}

		for _, pr := range section.PRs {
			items = append(items, sectionPRItem{sectionName: section.Name, pr: pr})
		}
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(lipgloss.Color("255")).Bold(false)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(lipgloss.Color("250")).Bold(false)
	delegate.Styles.NormalTitle = delegate.Styles.NormalTitle.Foreground(lipgloss.Color("255")).Bold(false)
	delegate.Styles.NormalDesc = delegate.Styles.NormalDesc.Foreground(lipgloss.Color("245")).Bold(false)
	delegate.Styles.NormalTitle = delegate.Styles.NormalTitle.UnsetBackground()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.UnsetBackground()
	delegate.Styles.NormalDesc = delegate.Styles.NormalDesc.UnsetBackground()
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.UnsetBackground()

	l := list.New(items, sectionListDelegate{prDelegate: delegate}, 0, 0)
	l.Title = "Pull Requests Awaiting Review"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(false)
	l.Styles.Title = l.Styles.Title.Foreground(lipgloss.Color("255")).Bold(false).Background(lipgloss.Color("")).UnsetBackground()
	l.Styles.PaginationStyle = l.Styles.PaginationStyle.Foreground(lipgloss.Color("245"))
	l.Styles.HelpStyle = l.Styles.HelpStyle.Foreground(lipgloss.Color("245"))

	if m.width > 0 && m.height > 0 {
		h, v := headerStyle.GetFrameSize()
		l.SetSize(m.width-h, m.height-v-4)
	}

	m.list = l
}

func (m *Model) initializeCollapsedSections() {
	if m.collapsedSections == nil {
		m.collapsedSections = make(map[string]bool, len(m.sections))
	}

	for _, section := range m.sections {
		if _, exists := m.collapsedSections[section.Name]; exists {
			continue
		}

		m.collapsedSections[section.Name] = section.Name == "Team review requests (everything else)"
	}
}

func (m Model) isSectionCollapsed(sectionName string) bool {
	if m.collapsedSections == nil {
		return false
	}

	return m.collapsedSections[sectionName]
}

func (m *Model) toggleSelectedSection() bool {
	selected := m.list.SelectedItem()
	header, ok := selected.(sectionHeaderItem)
	if !ok {
		return false
	}

	m.collapsedSections[header.name] = !m.isSectionCollapsed(header.name)
	currentIndex := m.list.Index()
	m.buildList()

	lastIndex := len(m.list.Items()) - 1
	if lastIndex < 0 {
		return true
	}

	if currentIndex > lastIndex {
		currentIndex = lastIndex
	}
	m.list.Select(currentIndex)

	return true
}

// GetSelectedPR returns the currently selected PR, if any
func (m Model) GetSelectedPR() *models.PR {
	if models.CountPRs(m.sections) == 0 {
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

func totalRows(sections []models.PRSection, collapsedSections map[string]bool) int {
	total := 0
	for _, section := range sections {
		total++
		if collapsedSections[section.Name] {
			continue
		}
		total += len(section.PRs)
	}

	return total
}
