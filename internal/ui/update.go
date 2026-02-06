package ui

import (
	"os/exec"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"
)

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Don't process keys if we have an error
		if m.err != nil {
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

		case "enter":
			// Get selected PR and open in browser
			pr := m.GetSelectedPR()
			if pr != nil {
				return m, openBrowserCmd(pr.URL)
			}
			return m, nil
		}

	case tea.WindowSizeMsg:
		h, v := headerStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v-4) // Reserve space for header and footer
		return m, nil
	}

	// Let the list handle other messages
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
