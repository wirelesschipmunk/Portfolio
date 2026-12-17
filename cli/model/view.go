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

func (m model) AddPhotoView() tea.View {
	var titleCursor *tea.Cursor
	if !m.titleTextarea.VirtualCursor() {
		titleCursor = m.titleTextarea.Cursor()
		titleCursor.Y += lipgloss.Height(m.titleHeaderView())
	}

	str := lipgloss.JoinVertical(lipgloss.Top, m.titleHeaderView(), m.titleTextarea.View(), m.footerView())

	return tea.NewView(str)
}

func (m model) titleHeaderView() string { return "Title\n" }

func (m model) footerView() string { return "\n(esc to quit)" }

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
