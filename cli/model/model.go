package model

import (
	"flag"
	"log"
	"path/filepath"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/wirelesschipmunk/Portfolio/app/database"
)

type state int

const (
	tableView state = iota
	addPhotoView
)

const (
	maxDatabaseErrors = 3
	helpBarHeight     = 1
)

type textAreaType int

const (
	titleTextarea textAreaType = iota
	albumTextarea
)

type model struct {
	store         *database.Store
	photos        []database.Photo
	selectedPhoto *database.Photo

	photoTable table.Model

	addPhotoTextareas []textinput.Model

	viewport viewport.Model

	help help.Model

	state state

	databaseErrLog []databaseErrMsg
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

		getPhotoTable(),

		textareas,

		viewport.New(viewport.WithWidth(80), viewport.WithHeight(24)),

		help.New(),

		tableView,
		make([]databaseErrMsg, 0),
	}
	m.setPhotoRows(m.photos)
	m.syncViewport()

	return store, m
}

func (m model) Init() tea.Cmd {
	return loadPhotosCmd(m.store)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.viewport.SetWidth(msg.Width)
		m.viewport.SetHeight(max(msg.Height-helpBarHeight, 1))
		m.help.SetWidth(msg.Width)
		m.viewport.SetYOffset(m.viewport.YOffset())
		m.viewport.SetXOffset(m.viewport.XOffset())
		m.syncViewport()
		return m, cmd

	case photosLoadedMsg:
		m.photos = msg.photos
		m.setPhotoRows(msg.photos)
		m.syncViewport()
		return m, cmd

	case photoAddedMsg:
		m.photos = append(m.photos, *msg.photo)
		m.setPhotoRows(m.photos)
		m.syncViewport()
		return m, nil

	case databaseErrMsg:
		m.databaseErrLog = append(m.databaseErrLog, msg)
		if len(m.databaseErrLog) > maxDatabaseErrors {
			m.databaseErrLog = m.databaseErrLog[len(m.databaseErrLog)-maxDatabaseErrors:]
		}
		m.syncViewport()
		return m, cmd

	case tea.KeyPressMsg:
		switch {

		case key.Matches(msg, defaultKeyMap.AddPhoto):
			if m.state == tableView {
				m.state = addPhotoView
				cmd = m.focusTextarea(titleTextarea)
				m.syncViewport()
				return m, cmd
			}

		case key.Matches(msg, defaultKeyMap.Submit):
			if m.state == addPhotoView {
				cmd = addPhotoCmd(m.store, "sunset.jpg", m.addPhotoTextareas[0].Value(), m.addPhotoTextareas[1].Value())

				m.clearAddPhotoTextareas()

				m.state = tableView
				m.photoTable.Focus()
				m.syncViewport()
				return m, cmd
			}

		case key.Matches(msg, defaultKeyMap.NextField):
			if m.state == addPhotoView {
				cmd = m.focusNextTextarea()
				m.syncViewport()
				return m, cmd
			}

		case key.Matches(msg, defaultKeyMap.PrevField):
			if m.state == addPhotoView {
				cmd = m.focusPreviousTextarea()
				m.syncViewport()
				return m, cmd
			}

		case key.Matches(msg, defaultKeyMap.Cancel):
			if m.state == addPhotoView {
				m.clearAddPhotoTextareas()

				m.state = tableView
				m.photoTable.Focus()
				m.syncViewport()
				return m, cmd
			}

		case key.Matches(msg, defaultKeyMap.Quit):
			return m, tea.Quit
		}
	}

	for i := range m.addPhotoTextareas {
		var c tea.Cmd
		m.addPhotoTextareas[i], c = m.addPhotoTextareas[i].Update(msg)
		cmd = tea.Batch(cmd, c)
	}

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
		return tea.NewView(lipgloss.JoinVertical(lipgloss.Left, m.photoTable.View(), m.databaseErrorLogView()))

	case addPhotoView:
		return m.AddPhotoView()
	}

	return tea.NewView("ui failed to load :(")
}

func (m *model) syncViewport() {
	content, offsetX, offsetY := layoutContent(m.contentView().Content, m.viewport.Width(), m.viewport.Height())
	m.viewport.SetContent(content)
	m.ensureCursorVisible(offsetX, offsetY)
}

func (m *model) setPhotoRows(photos []database.Photo) {
	if len(photos) == 0 {
		m.photoTable.SetRows([]table.Row{noPhotosRow})
		return
	}
	m.photoTable.SetRows(getPhotoRows(photos))
}

func (m *model) clearAddPhotoTextareas() {
	for i := range m.addPhotoTextareas {
		m.addPhotoTextareas[i].Reset()
	}
}

func (m *model) ensureCursorVisible(offsetX, offsetY int) {
	c := m.contentView().Cursor
	if c == nil {
		return
	}
	m.viewport.EnsureVisible(c.Y+offsetY, c.X+offsetX, c.X+offsetX)
}

func (m model) View() tea.View {
	content := m.contentView()
	_, offsetX, offsetY := layoutContent(content.Content, m.viewport.Width(), m.viewport.Height())
	helpBar := lipgloss.PlaceHorizontal(m.viewport.Width(), lipgloss.Center, m.help.View(m))
	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, m.viewport.View(), helpBar))
	v.AltScreen = true

	if c := content.Cursor; c != nil {
		c.X += offsetX - m.viewport.XOffset()
		c.Y += offsetY - m.viewport.YOffset()
		if c.Y >= 0 && c.Y < m.viewport.Height() && c.X >= 0 && c.X < m.viewport.Width() {
			v.Cursor = c
		}
	}

	return v
}
