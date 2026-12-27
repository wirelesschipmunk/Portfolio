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

var noPhotosRow = table.Row{"", "no photos yet :(", "", ""}

func getPhotoTable() table.Model {
	columns := []table.Column{
		{Title: "Filename", Width: 14},
		{Title: "Name", Width: 14},
		{Title: "Album", Width: 16},
		{Title: "Rating", Width: 8},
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
	"Rating",
	"Description",
}

// photoFormView renders the shared add/edit photo form fields and returns the
// form content with the cursor positioned relative to it.
func (m model) photoFormView() (string, *tea.Cursor) {
	leftRows := []string{}
	cursorX := make([]int, len(m.photoTextareas))
	cursorY := make([]int, len(m.photoTextareas))
	cursorSet := make([]bool, len(m.photoTextareas))
	borderInsetX := focusedBorderStyle.GetPaddingLeft() + focusedBorderStyle.GetBorderLeftSize()
	borderInsetY := focusedBorderStyle.GetPaddingTop() + focusedBorderStyle.GetBorderTopSize()

	leftFields := []int{int(titleTextarea), int(albumTextarea), int(descriptionTextarea)}
	y := lipgloss.Height(titles[0])
	for _, i := range leftFields {
		ti := m.photoTextareas[i]
		leftRows = append(leftRows, titles[i])

		ti.SetWidth(width - filepickerMinWidth)

		textareaStyle := unfocusedBorderStyle
		if ti.Focused() {
			textareaStyle = focusedBorderStyle
		}

		if m.getTextareaDisabled(textAreaType(i)) {
			textareaStyle = disabledTextareaStyle
		}

		row := textareaStyle.Render(ti.View()) + "\n"

		leftRows = append(leftRows, row)
		cursorX[i] = borderInsetX
		cursorY[i] = y + borderInsetY
		cursorSet[i] = true
		y += lipgloss.Height(row) + 1
	}

	leftContent := lipgloss.JoinVertical(lipgloss.Top, leftRows...)
	leftWidth := lipgloss.Width(leftContent)

	rightRows := []string{"File"}
	rightY := lipgloss.Height("File")

	if m.filepickerErr != nil {
		errLine := errorStyle.Render(m.filepickerErr.Error())
		rightRows = append(rightRows, errLine)
		rightY += lipgloss.Height(errLine)
	}

	var filepickerView string
	if m.filepickerFocused {
		filepickerView = focusedBorderStyle.Render(m.filepicker.View())
	} else {
		filepickerView = unfocusedBorderStyle.Render(m.filepicker.View())
	}
	rightRows = append(rightRows, filepickerView)
	rightY += lipgloss.Height(filepickerView)

	const ratingWidth = 10
	ratingStyle := unfocusedBorderStyle.Padding(0, 1)
	if m.photoTextareas[ratingTextarea].Focused() {
		ratingStyle = focusedBorderStyle.Padding(0, 1)
	}
	if m.getTextareaDisabled(ratingTextarea) {
		ratingStyle = disabledTextareaStyle.Padding(0, 1)
	}

	ratingTi := m.photoTextareas[ratingTextarea]
	ratingTi.SetWidth(ratingWidth)
	ratingRow := ratingStyle.Render(ratingTi.View()) + "\n"

	rightRows = append(rightRows, titles[ratingTextarea])
	rightY += lipgloss.Height(titles[ratingTextarea])
	rightRows = append(rightRows, ratingRow)
	cursorX[ratingTextarea] = leftWidth + ratingStyle.GetPaddingLeft() + ratingStyle.GetBorderLeftSize()
	cursorY[ratingTextarea] = rightY + ratingStyle.GetPaddingTop() + ratingStyle.GetBorderTopSize()
	cursorSet[ratingTextarea] = true

	content := lipgloss.JoinHorizontal(
		lipgloss.Left,
		leftContent,
		lipgloss.JoinVertical(lipgloss.Top, rightRows...),
	)

	var cursor *tea.Cursor
	for i := range m.photoTextareas {
		ti := m.photoTextareas[i]
		if !cursorSet[i] || ti.VirtualCursor() {
			continue
		}
		c := ti.Cursor()
		if c == nil {
			continue
		}
		c.X += cursorX[i]
		c.Y += cursorY[i]
		cursor = c
		break
	}

	return content, cursor
}
func (m model) AddPhotoView() tea.View {
	form, cursor := m.photoFormView()
	title := titleView()

	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, title, form))
	if cursor != nil {
		cursor.Y += lipgloss.Height(title)
		v.Cursor = cursor
	}

	return v
}

func (m model) EditPhotoView() tea.View {
	form, cursor := m.photoFormView()
	title := titleView()

	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, title, form))
	if cursor != nil {
		cursor.Y += lipgloss.Height(title)
		v.Cursor = cursor
	}

	return v
}

func (m model) DeletePhotoView() tea.View {
	return tea.NewView(
		lipgloss.JoinVertical(lipgloss.Left, titleView(),
			lipgloss.JoinVertical(
				lipgloss.Center,
				deletePhotoStyle.Render("Are you sure you want to delete this photo?\n"),
				m.selectedPhoto.Path,
			)))
}

func ratingStars(rating int) string {
	if rating < 0 {
		rating = 0
	}
	if rating > 5 {
		rating = 5
	}
	return strings.Repeat("#", rating) + strings.Repeat("-", 5-rating)
}

func getPhotoRows(photos []database.Photo) []table.Row {
	rows := make([]table.Row, 0)
	for _, p := range photos {
		rows = append(rows, table.Row{p.Filename, p.Title, p.Album, ratingStars(p.Rating)})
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

func getRatingTextarea() textinput.Model {
	ti := textinput.New()
	ti.Placeholder = "0-5"
	ti.SetVirtualCursor(false)
	ti.CharLimit = 1
	ti.SetWidth(20)

	return ti
}

func getDescriptionTextarea() textinput.Model {
	ti := textinput.New()
	ti.Placeholder = "eg. sunrise over the city (optional)"
	ti.SetVirtualCursor(false)
	ti.CharLimit = 500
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
