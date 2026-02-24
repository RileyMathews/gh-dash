package ui

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

type sectionListDelegate struct {
	prDelegate list.DefaultDelegate
}

func (d sectionListDelegate) Height() int {
	return d.prDelegate.Height()
}

func (d sectionListDelegate) Spacing() int {
	return d.prDelegate.Spacing()
}

func (d sectionListDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return d.prDelegate.Update(msg, m)
}

func (d sectionListDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	header, ok := item.(sectionHeaderItem)
	if !ok {
		d.prDelegate.Render(w, m, index, item)
		return
	}

	style := sectionHeaderStyle
	if header.isEmpty {
		style = sectionHeaderEmptyStyle
	}

	prefix := "  "
	if index == m.Index() {
		prefix = "> "
		style = sectionHeaderSelectedStyle
		if header.isEmpty {
			style = sectionHeaderEmptySelectedStyle
		}
	}

	_, _ = fmt.Fprint(w, style.Render(prefix+header.Title()))
}
