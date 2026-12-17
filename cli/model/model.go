package model

import (
	"flag"
	"log"
	"path/filepath"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/wirelesschipmunk/Portfolio/app/database"
)

type state int

const (
    tableView state = iota
    addPhotoView
)

type model struct {
	store *database.Store
	photos []database.Photo
	selectedPhoto *database.Photo

	titleTextarea textinput.Model
	albumTextarea textinput.Model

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

	return store, &model{
		store, make([]database.Photo, 0), nil,

		getTitleTextarea(),
		getAlbumTextarea(),

		tableView,
		databaseErrMsg{nil},
	}
}

func (m model) Init() tea.Cmd {
	// Just return `nil`, which means "no I/O right now, please."
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {

	case databaseErrMsg:
		m.databaseErr = msg
		return m, nil 

	case tea.KeyPressMsg:
		switch msg.String() {

		case "a":
			m.state = addPhotoView	
			return m, m.titleTextarea.Focus()

		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}

	m.titleTextarea, cmd = m.titleTextarea.Update(msg)
	m.albumTextarea, cmd = m.albumTextarea.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	switch m.state {
		case tableView:
			table := m.PhotoTableView()

			return tea.NewView(table.View())

		case addPhotoView:
			return m.AddPhotoView()
	}

	return tea.NewView("ui failed to load :(")
}
