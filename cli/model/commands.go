package model

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/wirelesschipmunk/Portfolio/app/database"
)

type photoAddedMsg struct {
	photo *database.Photo
}

type photoDeletedMsg struct {
	id int64
}

type databaseErrMsg struct{ err error }
type photosLoadedMsg struct{ photos []database.Photo }

func addPhotoCmd(store *database.Store, uploadsDir string, path string, title string, album string) tea.Cmd {
	return func() tea.Msg {
		err, newPath := copyPhotoToUploads(path, uploadsDir)
		if err != nil {
			return databaseErrMsg{err}
		}

		p := database.Photo{
			Title:    title,
			Album:    album,
			Filename: newPath,
		}
		photo, err := store.AddPhoto(context.Background(), p)
		if err != nil {
			return databaseErrMsg{err}
		}
		return photoAddedMsg{photo}
	}
}

func copyPhotoToUploads(path string, uploadsDir string) (error, string) {
	src, err := os.Open(path)
	if err != nil {
		return err, ""
	}
	defer src.Close()

	if err := os.MkdirAll(uploadsDir, 0o755); err != nil {
		return err, ""
	}

	newPath := filepath.Join(uploadsDir, filepath.Base(path))
	dst, err := os.Create(newPath)
	if err != nil {
		return err, ""
	}

	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return err, ""
	}
	if err := dst.Close(); err != nil {
		return err, ""
	}

	return nil, newPath
}

func deletePhotoCmd(store *database.Store, photo *database.Photo) tea.Cmd {
	return func() tea.Msg {
		if photo == nil {
			return databaseErrMsg{errors.New("no photo selected")}
		}

		if err := store.DeletePhoto(context.Background(), photo.ID); err != nil {
			return databaseErrMsg{err}
		}
		return photoDeletedMsg{id: photo.ID}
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

	next := cur
	for range n {
		next = ((next+delta)%n + n) % n
		if next == textareaCount {
			return m.focusFilepicker()
		}
		if !m.getTextareaDisabled(textAreaType(next)) {
			return m.focusTextarea(textAreaType(next))
		}
	}
	return nil
}
