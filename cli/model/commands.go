package model

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/wirelesschipmunk/Portfolio/app/database"
)

type photoAddedMsg struct {
	photo *database.Photo
}

type databaseErrMsg struct{ err error }
type photosLoadedMsg struct{ photos []database.Photo }

func addPhotoCmd(store *database.Store, path string, title string, album string) tea.Cmd {
	return func() tea.Msg {
		p := database.Photo{
			Title:    title,
			Album:    album,
			Filename: path,
		}
		photo, err := store.AddPhoto(context.Background(), p)
		if err != nil {
			return databaseErrMsg{err}
		}
		return photoAddedMsg{photo}
	}
}

func loadPhotosCmd(store *database.Store) tea.Cmd {
	return func() tea.Msg {
		photos, err := store.ListPhotos(context.Background())
		if err != nil {
			return databaseErrMsg{err}
		}
		return photosLoadedMsg{photos}
	}
}

func (m *model) focusTextarea(t textAreaType) tea.Cmd {
	m.filepickerFocused = false

	var cmd tea.Cmd
	for i := range m.addPhotoTextareas {
		if textAreaType(i) == t {
			cmd = m.addPhotoTextareas[i].Focus()
			continue
		}
		m.addPhotoTextareas[i].Blur()
	}
	return cmd
}

func (m *model) focusFilepicker() tea.Cmd {
	for i := range m.addPhotoTextareas {
		m.addPhotoTextareas[i].Blur()
	}
	m.filepickerFocused = true
	return nil
}

func (m *model) focusedTextarea() (textAreaType, bool) {
	for i := range m.addPhotoTextareas {
		if m.addPhotoTextareas[i].Focused() {
			return textAreaType(i), true
		}
	}
	return 0, false
}

func (m *model) focusNextTextarea() tea.Cmd {
	return m.moveFocus(1)
}

func (m *model) focusPreviousTextarea() tea.Cmd {
	return m.moveFocus(-1)
}

func (m *model) moveFocus(delta int) tea.Cmd {
	textareaCount := len(m.addPhotoTextareas)
	if m.state != addPhotoView || textareaCount == 0 {
		return nil
	}

	n := textareaCount + 1
	cur := 0
	if m.filepickerFocused {
		cur = textareaCount
	} else if focused, ok := m.focusedTextarea(); ok {
		cur = int(focused)
	}

	next := ((cur+delta)%n + n) % n
	if next == textareaCount {
		return m.focusFilepicker()
	}
	return m.focusTextarea(textAreaType(next))
}
