package model

import (
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/wirelesschipmunk/Portfolio/app/database"
)

var (
	focusedBorderStyle    = lipgloss.NewStyle().Border(lipgloss.NormalBorder(), true).BorderForeground(Mauve).Padding(1)
	unfocusedBorderStyle  = lipgloss.NewStyle().Border(lipgloss.NormalBorder(), true).BorderForeground(Overlay0).Padding(1)
	disabledTextareaStyle = lipgloss.NewStyle().Border(lipgloss.NormalBorder(), true).BorderForeground(Surface0).Foreground(Surface0).Padding(1).Faint(true)

	width              = 60
	filepickerMinWidth = 15

	widthStyle = lipgloss.NewStyle().Width(60)

	deletePhotoStyle = lipgloss.NewStyle().Align(lipgloss.Center).Foreground(Red)

	errorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
)

var noPhotosRow = table.Row{"", "no photos yet :(", ""}

const (
	titleHeight = 4
)

func getPhotoTable() table.Model {
	columns := []table.Column{
		{Title: "Filename", Width: width / 3},
		{Title: "Name", Width: width / 3},
		{Title: "Album", Width: width / 3},
	}

	width := width
	// for _, c := range columns {
	// 	width += c.Width + 2 // cell horizontal padding
	// }

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(9),
		table.WithWidth(width),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(Surface0).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(Mauve).
		Background(Mantle).
		Bold(true)
	t.SetStyles(s)

	return t
}

var titles = []string{
	"Title",
	"Album",
}

func (m model) AddPhotoView() tea.View {
	rows := []string{}
	cursorY := make([]int, len(m.addPhotoTextareas))
	borderInsetX := focusedBorderStyle.GetPaddingLeft() + focusedBorderStyle.GetBorderLeftSize()
	borderInsetY := focusedBorderStyle.GetPaddingTop() + focusedBorderStyle.GetBorderTopSize()

	y := lipgloss.Height(titles[0])
	for i, ti := range m.addPhotoTextareas {
		if i < len(titles) {
			rows = append(rows, titles[i])
		}

		ti.SetWidth(width - filepickerMinWidth)

		textareaStyle := unfocusedBorderStyle
		if ti.Focused() {
			textareaStyle = focusedBorderStyle
		}

		if m.getTextareaDisabled(textAreaType(i)) {
			textareaStyle = disabledTextareaStyle
		}

		row := textareaStyle.Render(m.addPhotoTextareas[i].View()) + "\n"

		rows = append(rows, row)
		cursorY[i] = y + borderInsetY + titleHeight
		y += lipgloss.Height(row) + 1
	}

	if len(titles) > len(m.addPhotoTextareas) {
		rows = append(rows, titles[len(m.addPhotoTextareas)])
	}

	filepickerRows := []string{"File"}

	// selected := "no file selected"
	// if m.selectedFile != "" {
	// 	selected = m.selectedFile
	// }
	// filepickerRows = append(filepickerRows, selected)

	if m.filepickerErr != nil {
		filepickerRows = append(filepickerRows, errorStyle.Render(m.filepickerErr.Error()))
	}

	if m.filepickerFocused {
		filepickerRows = append(filepickerRows, focusedBorderStyle.Render(m.filepicker.View()))
	} else {
		filepickerRows = append(filepickerRows, unfocusedBorderStyle.Render(m.filepicker.View()))
	}

	v := tea.NewView(
		lipgloss.JoinVertical(lipgloss.Left, titleView(),
			lipgloss.JoinHorizontal(
				lipgloss.Left,
				lipgloss.JoinVertical(lipgloss.Top, rows...),
				lipgloss.JoinVertical(lipgloss.Top, filepickerRows...),
			)),
	)

	for i := range m.addPhotoTextareas {
		ti := m.addPhotoTextareas[i]
		if ti.VirtualCursor() {
			continue
		}
		c := ti.Cursor()
		if c == nil {
			continue
		}
		c.X += borderInsetX
		c.Y += cursorY[i]
		v.Cursor = c
		break
	}

	return v
}

func (m model) DeletePhotoView() tea.View {
	return tea.NewView(
		lipgloss.JoinVertical(lipgloss.Left, titleView(),
			lipgloss.JoinVertical(
				lipgloss.Center,
				deletePhotoStyle.Render("Are you sure you want to delete this photo?\n"),
				m.selectedPhoto.Path+" | "+m.selectedPhoto.Title+" | "+m.selectedPhoto.Album,
			)))
}

func getPhotoRows(photos []database.Photo) []table.Row {
	rows := make([]table.Row, 0)
	for _, p := range photos {
		rows = append(rows, table.Row{p.Filename, p.Title, p.Album})
	}

	return rows
}

func titleView() string {
	return strings.Join([]string{
		"░█▀█░█▀█░█▀▄░▀█▀░█▀▀░█▀█░█░░░▀█▀░█▀█░░░█▀▀░█░░░▀█▀░",
		"░█▀▀░█░█░█▀▄░░█░░█▀▀░█░█░█░░░░█░░█░█░░░█░░░█░░░░█░░",
		"░▀░░░▀▀▀░▀░▀░░▀░░▀░░░▀▀▀░▀▀▀░▀▀▀░▀▀▀░░░▀▀▀░▀▀▀░▀▀▀░",
	}, "\n") + "\n"
}

func layoutContent(content string, width, height int, centerVertically bool) (string, int, int) {
	lines := strings.Split(content, "\n")

	contentWidth := 0
	for _, line := range lines {
		contentWidth = max(contentWidth, lipgloss.Width(line))
	}

	offsetX, offsetY := 0, 0
	if contentWidth < width {
		offsetX = (width - contentWidth) / 2
	}
	if centerVertically && len(lines) < height {
		offsetY = (height - len(lines)) / 2
	}

	if offsetX == 0 && offsetY == 0 {
		return content, 0, 0
	}

	pad := strings.Repeat(" ", offsetX)
	rows := make([]string, 0, len(lines)+offsetY)
	for range offsetY {
		rows = append(rows, "")
	}
	for _, line := range lines {
		rows = append(rows, pad+line)
	}

	return strings.Join(rows, "\n"), offsetX, offsetY
}

func getTitleTextarea() textinput.Model {
	ti := textinput.New()
	ti.Placeholder = "eg. cafe at dawn"
	ti.SetVirtualCursor(false)
	ti.CharLimit = 156
	ti.SetWidth(20)

	return ti
}

func getAlbumTextarea() textinput.Model {
	ti := textinput.New()
	ti.Placeholder = "eg. city"
	ti.SetVirtualCursor(false)
	ti.CharLimit = 156
	ti.SetWidth(20)

	return ti
}

func (m model) errorLogView() string {
	if len(m.errLog) == 0 {
		return ""
	}

	lines := make([]string, 0, len(m.errLog))
	for _, entry := range m.errLog {
		if entry.err == nil {
			continue
		}
		lines = append(lines, entry.err.Error())
	}

	return errorStyle.Render(strings.Join(lines, "\n"))
}
