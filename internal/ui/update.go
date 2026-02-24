package ui

import (
	"os/exec"
	"runtime"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.err != nil || m.loading {
			if msg.String() == "q" || msg.String() == "ctrl+c" {
				m.quitting = true
				return m, tea.Quit
			}
			return m, nil
		}

		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit

		case " ", "space":
			if m.toggleSelectedSection() {
				return m, nil
			}
			return m, nil

		case "r":
			if m.fetchCmd == nil {
				return m, nil
			}

			m.err = nil
			m.loading = true
			return m, tea.Batch(m.spinner.Tick, m.fetchCmd)

		case "enter":
			pr := m.GetSelectedPR()
			if pr != nil {
				return m, openBrowserCmd(pr.URL)
			}
			return m, nil
		}

	case PRsLoadedMsg:
		m.loading = false
		m.sections = msg.Sections
		m.username = msg.Username
		m.initializeCollapsedSections()
		m.buildList()
		return m, nil

	case PRsErrorMsg:
		m.loading = false
		m.err = msg.Err
		return m, nil

	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if !m.loading {
			h, v := headerStyle.GetFrameSize()
			m.list.SetSize(msg.Width-h, msg.Height-v-4)
		}
		return m, nil
	}

	if m.loading {
		return m, nil
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// openBrowserCmd returns a command that opens a URL in the browser
func openBrowserCmd(url string) tea.Cmd {
	return func() tea.Msg {
		_ = openBrowser(url)
		return nil
	}
}

// openBrowser opens a URL in the default browser
func openBrowser(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return nil
	}

	return cmd.Start()
}
