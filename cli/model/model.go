package model

import (
	"flag"
	"log"
	"path/filepath"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/wirelesschipmunk/Portfolio/app/database"
)

type state int

const (
    tableView state = iota
    addPhotoView
)

type textAreaType int

const (
	titleTextarea textAreaType = iota
	albumTextarea
)

type model struct {
	store *database.Store
	photos []database.Photo
	selectedPhoto *database.Photo

	addPhotoTextareas []textinput.Model

	viewport viewport.Model

	state state

	databaseErr databaseErrMsg
}

func InitialModel() (*database.Store, *model) {
	dbPath := flag.String("db", database.DefaultPath(), "path to the SQLite database")
	flag.Parse()

	store, err := database.OpenStore(*dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}

	abs, err := filepath.Abs(*dbPath)
	if err != nil {
		abs = *dbPath
	}
	log.Printf("portfolio cli using database %s", abs)

	textareas := make([]textinput.Model, 2)

	textareas[titleTextarea] = getTitleTextarea()
	textareas[albumTextarea] = getAlbumTextarea()

	m := &model{
		store, make([]database.Photo, 0), nil,

		textareas,

		viewport.New(viewport.WithWidth(80), viewport.WithHeight(24)),

		tableView,
		databaseErrMsg{nil},
	}
	m.syncViewport()

	return store, m
}

func (m model) Init() tea.Cmd {
	// Just return `nil`, which means "no I/O right now, please."
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.viewport.SetWidth(msg.Width)
		m.viewport.SetHeight(msg.Height)
		m.viewport.SetYOffset(m.viewport.YOffset())
		m.viewport.SetXOffset(m.viewport.XOffset())
		m.syncViewport()
		return m, nil

	case databaseErrMsg:
		m.databaseErr = msg
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {

		case "a":
			if m.state == tableView {
				m.state = addPhotoView
				cmd = m.focusTextarea(titleTextarea)
				m.syncViewport()
				return m, cmd
			}

		case "tab", "down":
			if m.state == addPhotoView {
				cmd = m.focusNext()
				m.syncViewport()
				return m, cmd
			}

		case "shift+tab", "up":
			if m.state == addPhotoView {
				cmd = m.focusPrevious()
				m.syncViewport()
				return m, cmd
			}

		case "ctrl+c":
			return m, tea.Quit
		}
	}

	for i := range m.addPhotoTextareas {
		var c tea.Cmd
		m.addPhotoTextareas[i], c = m.addPhotoTextareas[i].Update(msg)
		cmd = tea.Batch(cmd, c)
	}

	// In the table view keys scroll the viewport; in the add photo view keys
	// belong to the text inputs (and up/down switch focus).
	if _, isKey := msg.(tea.KeyPressMsg); !isKey || m.state == tableView {
		var vc tea.Cmd
		m.viewport, vc = m.viewport.Update(msg)
		cmd = tea.Batch(cmd, vc)
	}

	m.syncViewport()
	return m, cmd
}

func (m model) contentView() tea.View {
	switch m.state {
	case tableView:
		table := m.PhotoTableView()

		return tea.NewView(table.View())

	case addPhotoView:
		return m.AddPhotoView()
	}

	return tea.NewView("ui failed to load :(")
}

func (m *model) syncViewport() {
	m.viewport.SetContent(m.contentView().Content)
	m.ensureCursorVisible()
}

// ensureCursorVisible scrolls the viewport so the focused text input's cursor
// stays on screen, which matters when the terminal is smaller than the view.
func (m *model) ensureCursorVisible() {
	c := m.contentView().Cursor
	if c == nil {
		return
	}
	m.viewport.EnsureVisible(c.Y, c.X, c.X)
}

func (m model) View() tea.View {
	content := m.contentView()
	v := tea.NewView(m.viewport.View())

	if c := content.Cursor; c != nil {
		c.Y -= m.viewport.YOffset()
		c.X -= m.viewport.XOffset()
		if c.Y >= 0 && c.Y < m.viewport.Height() && c.X >= 0 && c.X < m.viewport.Width() {
			v.Cursor = c
		}
	}

	return v
}
