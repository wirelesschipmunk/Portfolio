package model

import (
	"errors"
	"flag"
	"image"
	"log"
	"os"
	"path/filepath"

	"charm.land/bubbles/v2/filepicker"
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
	deletePhotoView
)

const (
	maxErrors              = 3
	helpBarHeight          = 1
	maxFilepickerHeight    = 10
	filepickerChromeHeight = 9 // form fields, labels, selected file, and error row
)

type textAreaType int

const (
	titleTextarea textAreaType = iota
	albumTextarea
)

type filepickerMode int

const (
	pickFile filepickerMode = iota
	pickDirectory
)

type model struct {
	store         *database.Store
	uploadsDir    string
	photos        []database.Photo
	selectedPhoto *database.Photo

	photoTable table.Model

	filepicker        filepicker.Model
	selectedFile      string
	selectedDirectory string
	filepickerErr     error
	filepickerFocused bool
	filepickerMode    filepickerMode

	addPhotoTextareas         []textinput.Model
	disabledAddPhotoTextareas []bool

	viewport         viewport.Model
	previewImage     image.Image
	previewImagePath string

	help help.Model

	state state

	errLog []errMsg
}

func InitialModel() (*database.Store, *model) {
	dbPath := flag.String("db", database.DefaultPath(), "path to the SQLite database")
	uploadsDir := flag.String("uploads", "uploads", "path to the uploads directory")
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

	filepicker := getFilepicker()

	m := &model{
		store, *uploadsDir, make([]database.Photo, 0), nil,

		getPhotoTable(),

		filepicker,
		"",
		"",
		nil,
		false,
		pickFile,

		textareas,
		make([]bool, len(textareas)),

		viewport.New(viewport.WithWidth(80), viewport.WithHeight(24)),
		nil,
		"",

		help.New(),

		tableView,
		make([]errMsg, 0),
	}

	m.setPickerMode(pickFile)

	m.setPhotoRows(m.photos)
	m.syncViewport()

	return store, m
}

func (m model) Init() tea.Cmd {
	return tea.Batch(loadPhotosCmd(m.store), m.filepicker.Init())
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.viewport.SetWidth(msg.Width)
		m.viewport.SetHeight(max(msg.Height-helpBarHeight, 1))
		m.help.SetWidth(msg.Width)
		m.filepicker.SetHeight(m.filepickerHeight())
		var fc tea.Cmd
		m.filepicker, fc = m.filepicker.Update(msg)
		cmd = tea.Batch(cmd, fc)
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

	case photosDirectoryAddedMsg:
		m.photos = append(m.photos, msg.photos...)
		m.setPhotoRows(m.photos)
		m.syncViewport()
		return m, nil

	case photoDeletedMsg:
		for i := range m.photos {
			if m.photos[i].ID == msg.id {
				m.photos = append(m.photos[:i], m.photos[i+1:]...)
				break
			}
		}
		m.selectedPhoto = nil
		m.setPhotoRows(m.photos)
		m.syncViewport()
		return m, nil

	case photoPreviewLoadedMsg:
		if msg.path != "" && msg.path == m.previewImageTargetPath() {
			if msg.err != nil {
				m.errLog = append(m.errLog, errMsg{msg.err})
			} else {
				m.previewImage = msg.img
				m.previewImagePath = msg.path
			}
		}
		m.syncViewport()
		return m, nil

	case errMsg:
		m.errLog = append(m.errLog, msg)
		if len(m.errLog) > maxErrors {
			m.errLog = m.errLog[len(m.errLog)-maxErrors:]
		}
		m.syncViewport()
		return m, cmd

	case tea.KeyPressMsg:
		switch {

		case key.Matches(msg, defaultKeyMap.AddPhoto):
			if m.state == tableView {
				m.state = addPhotoView
				m.selectedPhoto = nil
				m.resetPreview()

				m.disableTextarea(titleTextarea, false)
				cmd = tea.Batch(m.setPickerMode(pickFile), m.focusTextarea(titleTextarea))
				m.syncViewport()
				return m, cmd
			}

		case key.Matches(msg, defaultKeyMap.AddPhotoDirectory):
			if m.state == tableView {
				m.state = addPhotoView
				m.selectedPhoto = nil
				m.resetPreview()

				m.disableTextarea(titleTextarea, true)
				cmd = tea.Batch(m.setPickerMode(pickDirectory), m.focusTextarea(albumTextarea))
				m.syncViewport()
				return m, cmd
			}

		case key.Matches(msg, defaultKeyMap.DeletePhoto):
			if m.state == tableView && len(m.photos) > 0 {
				cursor := m.photoTable.Cursor()
				if cursor >= 0 && cursor < len(m.photos) {
					m.selectedPhoto = &m.photos[cursor]
					m.state = deletePhotoView
					m.syncViewport()
					return m, cmd
				}
			}

		case m.state == deletePhotoView && key.Matches(msg, defaultKeyMap.ConfirmDeletePhoto):
			cmd = deletePhotoCmd(m.store, m.selectedPhoto)

			m.state = tableView
			m.syncViewport()
			return m, cmd

		case m.state == addPhotoView && !m.filepickerFocused && key.Matches(msg, defaultKeyMap.Submit):
			if m.filepickerMode == pickDirectory {
				if m.selectedDirectory == "" {
					m.filepickerErr = errors.New("select a directory.")
					m.syncViewport()
					return m, cmd
				}

				cmd = tea.Batch(
					addPhotoDirectoryCmd(m.store, m.uploadsDir, m.selectedDirectory, m.addPhotoTextareas[1].Value()),
					m.clearAddPhotoView(),
				)
			} else {
				if m.selectedFile == "" {
					m.filepickerErr = errors.New("select a file.")
					m.syncViewport()
					return m, cmd
				}

				cmd = tea.Batch(
					addPhotoCmd(m.store, m.uploadsDir, m.selectedFile, m.addPhotoTextareas[0].Value(), m.addPhotoTextareas[1].Value()),
					m.clearAddPhotoView(),
				)
			}

			m.state = tableView
			m.photoTable.Focus()
			m.syncViewport()
			return m, cmd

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
				cmd = m.clearAddPhotoView()

				m.state = tableView
				m.photoTable.Focus()
				m.syncViewport()
				return m, cmd
			}

			if m.state == deletePhotoView {
				m.state = tableView
				m.photoTable.Focus()
				m.syncViewport()
				return m, cmd
			}

		case key.Matches(msg, defaultKeyMap.Quit):
			return m, tea.Quit
		}
	}

	// photo table
	if m.state == tableView {
		var tableCmd tea.Cmd
		m.photoTable, tableCmd = m.photoTable.Update(msg)
		cmd = tea.Batch(cmd, tableCmd)
	}

	oldSelectedPhoto := m.selectedPhoto

	cursor := m.photoTable.Cursor()

	if m.state == tableView {
		if cursor >= 0 && cursor < len(m.photos) && m.photoTable.Focused() {
			m.selectedPhoto = &m.photos[cursor]

			if oldSelectedPhoto == nil || oldSelectedPhoto.ID != m.selectedPhoto.ID {
				m.resetPreview()
				cmd = tea.Batch(cmd, loadPreviewImage(*m.selectedPhoto))
			}
		} else {
			m.selectedPhoto = nil
			m.resetPreview()
		}
	}

	_, isKey := msg.(tea.KeyPressMsg)

	// textareas
	if m.state == addPhotoView && !m.filepickerFocused {
		for i := range m.addPhotoTextareas {
			var c tea.Cmd
			m.addPhotoTextareas[i], c = m.addPhotoTextareas[i].Update(msg)
			cmd = tea.Batch(cmd, c)
		}
	}

	if !isKey || m.state == tableView {
		var vc tea.Cmd
		m.viewport, vc = m.viewport.Update(msg)
		cmd = tea.Batch(cmd, vc)
	}

	// filepicker
	if !isKey || (m.state == addPhotoView && m.filepickerFocused) {
		var fc tea.Cmd
		m.filepicker, fc = m.filepicker.Update(msg)
		cmd = tea.Batch(cmd, fc)

		if didSelect, path := m.filepicker.DidSelectFile(msg); didSelect {
			m.filepickerErr = nil

			if m.filepickerMode == pickDirectory {
				m.selectedDirectory = path
				m.selectedFile = ""
				m.resetPreview()
				cmd = tea.Batch(cmd, m.focusTextarea(albumTextarea))
			} else {
				m.selectedFile = path
				m.selectedDirectory = ""
				m.resetPreview()

				cmd = tea.Batch(cmd, m.focusTextarea(titleTextarea), loadPreviewImage(database.Photo{Path: path}))
			}
		}

		if didSelect, path := m.filepicker.DidSelectDisabledFile(msg); didSelect {
			m.filepickerErr = errors.New(path + " is not valid.")
			m.selectedFile = ""
			m.selectedDirectory = ""
			m.resetPreview()
		}
	}

	m.syncViewport()
	return m, cmd
}

func (m model) contentView() tea.View {
	switch m.state {
	case tableView:
		borderStyle := unfocusedBorderStyle
		if m.photoTable.Focused() {
			borderStyle = focusedBorderStyle
		}
		return tea.NewView(lipgloss.JoinVertical(lipgloss.Left, titleView(), borderStyle.Render(m.photoTable.View()), m.errorLogView()))

	case addPhotoView:
		return m.AddPhotoView()

	case deletePhotoView:
		return m.DeletePhotoView()
	}

	return tea.NewView("ui failed to load :(")
}

func (m *model) syncViewport() {
	content, offsetX, offsetY := layoutContent(m.contentView().Content, m.viewport.Width(), m.viewport.Height(), m.state != tableView)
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
		m.addPhotoTextareas[i].Blur()
	}
}

func (m *model) resetPreview() {
	m.previewImage = nil
	m.previewImagePath = ""
}

func (m model) previewImageTargetPath() string {
	if m.state == addPhotoView {
		return m.selectedFile
	}
	if m.selectedPhoto != nil {
		return m.selectedPhoto.Path
	}
	return ""
}

func (m *model) disableTextarea(t textAreaType, state bool) {
	m.filepickerFocused = false

	for i := range m.addPhotoTextareas {
		if textAreaType(i) != t {
			continue
		}

		m.disabledAddPhotoTextareas[i] = state
		break
	}
}

func (m *model) getTextareaDisabled(t textAreaType) bool {
	for i := range m.addPhotoTextareas {
		if textAreaType(i) != t {
			continue
		}

		return m.disabledAddPhotoTextareas[i]
	}
	return false
}

func (m *model) clearAddPhotoView() tea.Cmd {
	m.clearAddPhotoTextareas()

	m.selectedFile = ""
	m.selectedDirectory = ""
	m.filepickerErr = nil
	m.filepickerFocused = false
	m.selectedPhoto = nil
	m.resetPreview()

	m.filepicker = getFilepicker()
	m.filepicker.SetHeight(m.filepickerHeight())

	return m.filepicker.Init()
}

func (m model) filepickerHeight() int {
	return max(1, min(maxFilepickerHeight, m.viewport.Height()-filepickerChromeHeight))
}

func getFilepicker() filepicker.Model {
	fp := filepicker.New()

	fp.AutoHeight = false
	fp.SetHeight(maxFilepickerHeight)

	fp.KeyMap = defaultKeyMap.Filepicker.bubblesKeyMap()

	fp.ShowPermissions = false
	fp.ShowSize = false

	if home, err := os.UserHomeDir(); err == nil {
		fp.CurrentDirectory = home
	}
	return fp
}

func (m *model) setPickerMode(mode filepickerMode) tea.Cmd {
	fp := getFilepicker() // fresh picker, clean Path/selection state
	switch mode {
	case pickFile:
		fp.AllowedTypes = []string{".jpg", ".jpeg", ".png", ".webp"}
		fp.FileAllowed = true
		fp.DirAllowed = false
	case pickDirectory:
		fp.AllowedTypes = nil
		fp.FileAllowed = false
		fp.DirAllowed = true
	}
	m.filepicker = fp
	m.filepicker.SetHeight(m.filepickerHeight())
	m.filepickerMode = mode
	return m.filepicker.Init()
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
	_, offsetX, offsetY := layoutContent(content.Content, m.viewport.Width(), m.viewport.Height(), m.state != tableView)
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

	if m.previewImage != nil && m.previewImagePath == m.previewImageTargetPath() {
		const (
			imageMaxWidth  = 60
			imageMaxHeight = 30
			imageGap       = 2
		)

		viewportWidth := m.viewport.Width()
		viewportHeight := m.viewport.Height()

		var imageX, imageY, imageWidth, imageHeight int
		if m.state == addPhotoView {
			// The form fills most of the viewport height, so show the preview
			// in the space to the right of the form when available.
			contentWidth := lipgloss.Width(content.Content)
			imageX = offsetX + contentWidth + imageGap
			imageY = max(0, offsetY-m.viewport.YOffset())
			imageWidth = min(imageMaxWidth, viewportWidth-imageX)
			imageHeight = min(imageMaxHeight, viewportHeight-imageY)
		} else {
			// Place the image just below the table/error content, centered
			// horizontally in the viewport and sized to the remaining space.
			contentHeight := lipgloss.Height(content.Content)
			imageY = offsetY + contentHeight - m.viewport.YOffset()
			imageX = (viewportWidth - min(imageMaxWidth, viewportWidth)) / 2
			imageWidth = min(imageMaxWidth, viewportWidth)
			imageHeight = min(imageMaxHeight, viewportHeight-imageY)
		}

		if availableWidth := viewportWidth - imageX; imageWidth > 0 && imageHeight > 0 && availableWidth >= imageWidth {
			clip := image.Rect(0, 0, viewportWidth, viewportHeight)
			v.Images = []tea.Image{{
				Image:  m.previewImage,
				Key:    m.previewImagePath,
				X:      imageX,
				Y:      imageY,
				Width:  imageWidth,
				Height: imageHeight,
				Fit:    tea.FitContain,
				Clip:   &clip,
			}}
		}
	}

	return v
}
