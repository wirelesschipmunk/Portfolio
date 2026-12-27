package model

import (
	"context"
	"errors"
	"image"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/wirelesschipmunk/Portfolio/app/database"
)

type photoAddedMsg struct {
	photo *database.Photo
}

type photosDirectoryAddedMsg struct {
	photos []database.Photo
}

type photoDeletedMsg struct {
	id int64
}

type photoEditedMsg struct {
	index    int
	newPhoto database.Photo
}

type errMsg struct{ err error }
type photosLoadedMsg struct{ photos []database.Photo }

func parseRating(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	rating, err := strconv.Atoi(value)
	if err != nil || rating < 0 || rating > 5 {
		return 0, errors.New("rating must be a number from 0 to 5.")
	}
	return rating, nil
}

func addPhotoCmd(store *database.Store, uploadsDir string, path string, title string, album string, rating int, description string) tea.Cmd {
	return func() tea.Msg {
		err, newPath := copyPhotoToUploads(path, uploadsDir)
		if err != nil {
			return errMsg{err}
		}

		pathSlice := strings.Split(newPath, "/")
		filename := pathSlice[len(pathSlice)-1]

		p := database.Photo{
			Title:       title,
			Album:       album,
			Path:        newPath,
			Filename:    filename,
			Rating:      rating,
			Description: description,
		}
		photo, err := store.AddPhoto(context.Background(), p)
		if err != nil {
			return errMsg{err}
		}
		return photoAddedMsg{photo}
	}
}
func addPhotoDirectoryCmd(store *database.Store, uploadsDir string, directoryPath string, album string, rating int, description string) tea.Cmd {
	return func() tea.Msg {
		errs := make([]errMsg, 0)
		photos := make([]database.Photo, 0)
		entires, err := os.ReadDir(directoryPath)
		if err != nil {
			return errMsg{err}
		}

		for _, entry := range entires {
			if entry.IsDir() {
				continue
			}
			filePath := filepath.Join(directoryPath, entry.Name())

			err, newPath := copyPhotoToUploads(filePath, uploadsDir)
			if err != nil {
				return errMsg{err}
			}

			p := database.Photo{
				Album:       album,
				Path:        newPath,
				Filename:    entry.Name(),
				Rating:      rating,
				Description: description,
			}
			photo, err := store.AddPhoto(context.Background(), p)
			if err != nil {
				errs = append(errs, errMsg{err})
				continue
			}
			photos = append(photos, *photo)
		}
		return photosDirectoryAddedMsg{photos}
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

func editPhotoCmd(store *database.Store, photo *database.Photo, tableIndex int, uploadsDir string, pathChanged bool) tea.Cmd {
	return func() tea.Msg {
		if photo == nil {
			return errMsg{errors.New("no photo selected")}
		}

		if pathChanged {
			err, newPath := copyPhotoToUploads(photo.Path, uploadsDir)
			if err != nil {
				return errMsg{err}
			}

			photo.Path = newPath

			pathSlice := strings.Split(newPath, "/")
			filename := pathSlice[len(pathSlice)-1]

			photo.Filename = filename
		}

		photo, err := store.EditPhoto(context.Background(), *photo)
		if err != nil {
			return errMsg{err}
		}
		return photoEditedMsg{index: tableIndex, newPhoto: *photo}
	}
}

func deletePhotoCmd(store *database.Store, photo *database.Photo) tea.Cmd {
	return func() tea.Msg {
		if photo == nil {
			return errMsg{errors.New("no photo selected")}
		}

		if err := store.DeletePhoto(context.Background(), photo.ID); err != nil {
			return errMsg{err}
		}
		return photoDeletedMsg{id: photo.ID}
	}
}

func loadPhotosCmd(store *database.Store) tea.Cmd {
	return func() tea.Msg {
		photos, err := store.ListPhotos(context.Background())
		if err != nil {
			return errMsg{err}
		}
		return photosLoadedMsg{photos}
	}
}

func (m *model) focusTextarea(t textAreaType) tea.Cmd {
	m.filepickerFocused = false

	var cmd tea.Cmd
	for i := range m.photoTextareas {
		if textAreaType(i) == t {
			cmd = m.photoTextareas[i].Focus()
			continue
		}
		m.photoTextareas[i].Blur()
	}
	return cmd
}

func (m *model) focusFilepicker() tea.Cmd {
	for i := range m.photoTextareas {
		m.photoTextareas[i].Blur()
	}
	m.filepickerFocused = true
	return nil
}

func (m *model) focusedTextarea() (textAreaType, bool) {
	for i := range m.photoTextareas {
		if m.photoTextareas[i].Focused() {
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
	if len(m.photoTextareas) == 0 {
		return nil
	}

	const filepickerFocus = -1
	focusOrder := []int{
		int(titleTextarea),
		int(albumTextarea),
		int(descriptionTextarea),
		filepickerFocus,
		int(ratingTextarea),
	}

	cur := 0
	if m.filepickerFocused {
		cur = 3
	} else if focused, ok := m.focusedTextarea(); ok {
		for i, target := range focusOrder {
			if target == int(focused) {
				cur = i
				break
			}
		}
	}

	n := len(focusOrder)
	next := cur
	for range n {
		next = ((next+delta)%n + n) % n
		target := focusOrder[next]
		if target == filepickerFocus {
			return m.focusFilepicker()
		}
		if !m.getTextareaDisabled(textAreaType(target)) {
			return m.focusTextarea(textAreaType(target))
		}
	}
	return nil
}

type photoPreviewLoadedMsg struct {
	path string
	img  image.Image
	err  error
}

func loadPreviewImage(p database.Photo) tea.Cmd {
	return func() tea.Msg {
		img, err := p.GetImage()
		return photoPreviewLoadedMsg{path: p.Path, img: img, err: err}
	}
}
