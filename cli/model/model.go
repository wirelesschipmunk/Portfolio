package model

import (
	"errors"
	"image"
	"os"
	"strconv"

	"charm.land/bubbles/v2/filepicker"
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/wirelesschipmunk/Portfolio/app/database"
	"github.com/wirelesschipmunk/Portfolio/cli/backend"
)

type state int

const (
	tableView state = iota
	addPhotoView
	editPhotoView
	deletePhotoView
)

const (
	maxErrors              = 3
	helpBarHeight          = 1
	maxFilepickerHeight    = 10
	filepickerChromeHeight = 10 // form fields, labels, selected file, and error row
)

type textAreaType int

const (
	titleTextarea textAreaType = iota
	albumTextarea
	ratingTextarea
	descriptionTextarea
)

type filepickerMode int

const (
	pickFile filepickerMode = iota
	pickDirectory
)

type model struct {
	backend       backend.Backend
	photos        []database.Photo
	selectedPhoto *database.Photo

	photoTable table.Model

	filepicker        filepicker.Model
	selectedFile      string
	selectedDirectory string
	filepickerErr     error
	filepickerFocused bool
	filepickerMode    filepickerMode

	photoTextareas         []textinput.Model
	disabledPhotoTextareas []bool

	viewport         viewport.Model
	previewImage     image.Image
	previewImagePath string

	help help.Model

	state state

	errLog []errMsg
}

func InitialModel(b backend.Backend) *model {
	textareas := make([]textinput.Model, 4)

	textareas[titleTextarea] = getTitleTextarea()
	textareas[albumTextarea] = getAlbumTextarea()
	textareas[ratingTextarea] = getRatingTextarea()
	textareas[descriptionTextarea] = getDescriptionTextarea()

	filepicker := getFilepicker()

	m := &model{
		backend:                b,
		photos:                 make([]database.Photo, 0),
		selectedPhoto:          nil,
		photoTable:             getPhotoTable(),
		filepicker:             filepicker,
		selectedFile:           "",
		selectedDirectory:      "",
		filepickerErr:          nil,
		filepickerFocused:      false,
		filepickerMode:         pickFile,
		photoTextareas:         textareas,
		disabledPhotoTextareas: make([]bool, len(textareas)),
		viewport:               viewport.New(viewport.WithWidth(80), viewport.WithHeight(24)),
		previewImage:           nil,
		previewImagePath:       "",
		help:                   help.New(),
		state:                  tableView,
		errLog:                 make([]errMsg, 0),
	}

	m.setPickerMode(pickFile)

	m.setPhotoRows(m.photos)
	m.syncViewport()

	return m
}

func (m model) Init() tea.Cmd {
	return tea.Batch(loadPhotosCmd(m.backend), m.filepicker.Init())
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

	case photoEditedMsg:
		m.photos[msg.index] = msg.newPhoto
		m.setPhotoRows(m.photos)
		if m.state == tableView && m.selectedPhoto != nil && m.selectedPhoto.ID == msg.newPhoto.ID &&
			m.previewImagePath != m.previewImageTargetPath() {
			m.resetPreview()
			cmd = loadPreviewImage(m.backend, msg.newPhoto)
		}
		m.syncViewport()
		return m, cmd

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

		case key.Matches(msg, defaultKeyMap.EditPhoto):
			if m.state == tableView && len(m.photos) > 0 {
				cursor := m.photoTable.Cursor()
				if cursor >= 0 && cursor < len(m.photos) {
					m.state = editPhotoView
					m.selectedPhoto = &m.photos[cursor]

					m.photoTextareas[0].SetValue(m.selectedPhoto.Title)
					m.photoTextareas[1].SetValue(m.selectedPhoto.Album)
					m.photoTextareas[ratingTextarea].SetValue(strconv.Itoa(m.selectedPhoto.Rating))
					m.photoTextareas[descriptionTextarea].SetValue(m.selectedPhoto.Description)

					m.disableTextarea(titleTextarea, false)
					cmd = tea.Batch(m.setPickerMode(pickFile), m.focusTextarea(titleTextarea))
					m.syncViewport()
					return m, cmd
				}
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
			cmd = deletePhotoCmd(m.backend, m.selectedPhoto)

			m.state = tableView
			m.syncViewport()
			return m, cmd

		case m.state == addPhotoView && !m.filepickerFocused && key.Matches(msg, defaultKeyMap.Submit):
			rating, err := parseRating(m.photoTextareas[ratingTextarea].Value())
			if err != nil {
				m.filepickerErr = err
				m.syncViewport()
				return m, cmd
			}

			if m.filepickerMode == pickDirectory {
				if m.selectedDirectory == "" {
					m.filepickerErr = errors.New("select a directory.")
					m.syncViewport()
					return m, cmd
				}

				cmd = tea.Batch(
					addPhotoDirectoryCmd(m.backend, m.selectedDirectory, m.photoTextareas[1].Value(), rating, m.photoTextareas[descriptionTextarea].Value()),
					m.clearPhotoForm(),
				)
			} else {
				if m.selectedFile == "" {
					m.filepickerErr = errors.New("select a file.")
					m.syncViewport()
					return m, cmd
				}

				cmd = tea.Batch(
					addPhotoCmd(m.backend, m.selectedFile, m.photoTextareas[0].Value(), m.photoTextareas[1].Value(), rating, m.photoTextareas[descriptionTextarea].Value()),
					m.clearPhotoForm(),
				)
			}

			m.state = tableView
			m.photoTable.Focus()
			m.syncViewport()
			return m, cmd

		case m.state == editPhotoView && !m.filepickerFocused && key.Matches(msg, defaultKeyMap.Submit):
			rating, err := parseRating(m.photoTextareas[ratingTextarea].Value())
			if err != nil {
				m.filepickerErr = err
				m.syncViewport()
				return m, cmd
			}

			p := *m.selectedPhoto

			p.Title = m.photoTextareas[0].Value()
			p.Album = m.photoTextareas[1].Value()
			p.Rating = rating
			p.Description = m.photoTextareas[descriptionTextarea].Value()

			replacementPath := ""
			if m.selectedFile != "" && m.selectedFile != p.Path {
				replacementPath = m.selectedFile
			}

			cmd = tea.Batch(
				editPhotoCmd(m.backend, &p, m.photoTable.Cursor(), replacementPath),
				m.clearPhotoForm(),
			)

			m.state = tableView
			m.photoTable.Focus()
			cmd = tea.Batch(cmd, m.restoreTableSelection())
			m.syncViewport()
			return m, cmd

		case key.Matches(msg, defaultKeyMap.NextField):
			if m.isInPhotoView() {
				cmd = m.focusNextTextarea()
				m.syncViewport()
				return m, cmd
			}

		case key.Matches(msg, defaultKeyMap.PrevField):
			if m.isInPhotoView() {
				cmd = m.focusPreviousTextarea()
				m.syncViewport()
				return m, cmd
			}

		case key.Matches(msg, defaultKeyMap.Cancel):
			if m.isInPhotoView() {
				cmd = m.clearPhotoForm()

				m.state = tableView
				m.photoTable.Focus()
				cmd = tea.Batch(cmd, m.restoreTableSelection())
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
				cmd = tea.Batch(cmd, loadPreviewImage(m.backend, *m.selectedPhoto))
			}
		} else {
			m.selectedPhoto = nil
			m.resetPreview()
		}
	}

	_, isKey := msg.(tea.KeyPressMsg)

	// textareas
	if m.isInPhotoView() && !m.filepickerFocused {
		for i := range m.photoTextareas {
			var c tea.Cmd
			m.photoTextareas[i], c = m.photoTextareas[i].Update(msg)
			cmd = tea.Batch(cmd, c)
		}
	}

	if !isKey || m.state == tableView {
		var vc tea.Cmd
		m.viewport, vc = m.viewport.Update(msg)
		cmd = tea.Batch(cmd, vc)
	}

	// filepicker
	if !isKey || (m.isInPhotoView() && m.filepickerFocused) {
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

				cmd = tea.Batch(cmd, m.focusTextarea(titleTextarea), loadLocalPreviewImage(path))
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

	case editPhotoView:
		return m.EditPhotoView()

	case deletePhotoView:
		return m.DeletePhotoView()
	}

	return tea.NewView("ui failed to load :(")
}

func (m *model) syncViewport() {
	content, offsetX, offsetY := layoutContent(m.contentView().Content, m.viewport.Width(), m.viewport.Height(), false)
	m.viewport.SetContent(content)
	m.ensureCursorVisible(offsetX, offsetY)
}

func (m *model) isInPhotoView() bool {
	return m.state == addPhotoView || m.state == editPhotoView
}

func (m *model) setPhotoRows(photos []database.Photo) {
	if len(photos) == 0 {
		m.photoTable.SetRows([]table.Row{noPhotosRow})
		return
	}
	m.photoTable.SetRows(getPhotoRows(photos))
}

func (m *model) clearPhotoTextareas() {
	for i := range m.photoTextareas {
		m.photoTextareas[i].Reset()
		m.photoTextareas[i].Blur()
	}
}

func (m *model) resetPreview() {
	m.previewImage = nil
	m.previewImagePath = ""
}

// restoreTableSelection re-selects the photo under the table cursor and loads
// its preview after returning to the table view.
func (m *model) restoreTableSelection() tea.Cmd {
	cursor := m.photoTable.Cursor()
	if cursor < 0 || cursor >= len(m.photos) {
		m.selectedPhoto = nil
		m.resetPreview()
		return nil
	}
	m.selectedPhoto = &m.photos[cursor]
	m.resetPreview()
	return loadPreviewImage(m.backend, *m.selectedPhoto)
}

func (m model) previewImageTargetPath() string {
	if m.state == addPhotoView || (m.state == editPhotoView && m.selectedFile != "") {
		return m.selectedFile
	}
	if m.selectedPhoto != nil {
		return m.selectedPhoto.Path
	}
	return ""
}

func (m *model) disableTextarea(t textAreaType, state bool) {
	m.filepickerFocused = false

	for i := range m.photoTextareas {
		if textAreaType(i) != t {
			continue
		}

		m.disabledPhotoTextareas[i] = state
		break
	}
}

func (m *model) getTextareaDisabled(t textAreaType) bool {
	for i := range m.photoTextareas {
		if textAreaType(i) != t {
			continue
		}

		return m.disabledPhotoTextareas[i]
	}
	return false
}

func (m *model) clearPhotoForm() tea.Cmd {
	m.clearPhotoTextareas()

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
	_, offsetX, offsetY := layoutContent(content.Content, m.viewport.Width(), m.viewport.Height(), false)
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
			imageGap       = 0
		)

		viewportWidth := m.viewport.Width()
		viewportHeight := m.viewport.Height()

		// Place the image just below the table/error content, centered
		// horizontally in the viewport and sized to the remaining space.
		contentHeight := lipgloss.Height(content.Content)
		imageY := offsetY + contentHeight + imageGap - m.viewport.YOffset()
		availableHeight := min(imageMaxHeight, viewportHeight-imageY)
		imageWidth := min(imageMaxWidth, viewportWidth)

		if availableHeight > 0 && imageWidth > 0 {
			clip := image.Rect(0, 0, viewportWidth, viewportHeight)
			v.Images = []tea.Image{{
				Image:  m.previewImage,
				Key:    m.previewImagePath,
				X:      (viewportWidth - imageWidth) / 2,
				Y:      imageY,
				Width:  imageWidth,
				Height: availableHeight,
				Fit:    tea.FitContain,
				Clip:   &clip,
			}}
		}
	}

	return v
}
