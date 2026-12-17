package model

import (
	"strconv"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) PhotoTableView() table.Model {
	columns := []table.Column{
		{Title: "ID", Width: 4},
		{Title: "Title", Width: 10},
		{Title: "Album", Width: 10},
	}

	rows := make([]table.Row, 0)
	
	for _, p := range m.photos {
		rows = append(rows, table.Row{strconv.FormatInt(p.ID, 10), p.Title, p.Album})
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(7),
		table.WithWidth(42),
	)

	return t
}

var titles = []string{
	"Title",
	"Album",
}

func (m model) AddPhotoView() tea.View {
	rows := []string{}
	cursorY := make([]int, len(m.addPhotoTextareas))

	y := lipgloss.Height(titles[0])
	for i := range m.addPhotoTextareas {
		if (i < len(titles)) {
			rows = append(rows, titles[i])
		}

		row := m.addPhotoTextareas[i].View() + "\n"
		rows = append(rows, row)
		cursorY[i] = y
		y += lipgloss.Height(row) +1
	}

	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Top, rows...))

	for i := range m.addPhotoTextareas {
		ti := m.addPhotoTextareas[i]
		if ti.VirtualCursor() {
			continue
		}
		c := ti.Cursor()
		if c == nil {
			continue
		}
		c.Y += cursorY[i]
		v.Cursor = c
		break
	}

	return v
}

func getTitleTextarea() (textinput.Model) {
	ti := textinput.New()
	ti.Placeholder = "eg. cafe at dawn"
	ti.SetVirtualCursor(false)
	ti.CharLimit = 156
	ti.SetWidth(20)

	return ti
}

func getAlbumTextarea() (textinput.Model) {
	ti := textinput.New()
	ti.Placeholder = "eg. city"
	ti.SetVirtualCursor(false)
	ti.CharLimit = 156
	ti.SetWidth(20)

	return ti
}
