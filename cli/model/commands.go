package model

import (
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/wirelesschipmunk/Portfolio/app/database"
	"github.com/wirelesschipmunk/Portfolio/cli/backend"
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

func addPhotoCmd(b backend.Backend, path string, title string, album string, rating int, description string) tea.Cmd {
	return func() tea.Msg {
		p := database.Photo{
			Title:       title,
			Album:       album,
			Rating:      rating,
			Description: description,
		}
		photo, err := b.AddPhoto(context.Background(), path, p)
		if err != nil {
			return errMsg{err}
		}
		return photoAddedMsg{photo}
	}
}

func addPhotoDirectoryCmd(b backend.Backend, directoryPath string, album string, rating int, description string) tea.Cmd {
	return func() tea.Msg {
		errs := make([]errMsg, 0)
		photos := make([]database.Photo, 0)
		entries, err := os.ReadDir(directoryPath)
		if err != nil {
			return errMsg{err}
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			filePath := filepath.Join(directoryPath, entry.Name())

			p := database.Photo{
				Album:       album,
				Rating:      rating,
				Description: description,
			}
			photo, err := b.AddPhoto(context.Background(), filePath, p)
			if err != nil {
				errs = append(errs, errMsg{err})
				continue
			}
			photos = append(photos, *photo)
		}

		if len(errs) > 0 && len(photos) == 0 {
			return errs[0]
		}
		return photosDirectoryAddedMsg{photos: photos}
	}
}

func editPhotoCmd(b backend.Backend, photo *database.Photo, tableIndex int, replacementPath string) tea.Cmd {
	return func() tea.Msg {
		if photo == nil {
			return errMsg{errors.New("no photo selected")}
		}

		updated, err := b.EditPhoto(context.Background(), *photo, replacementPath)
		if err != nil {
			return errMsg{err}
		}
		return photoEditedMsg{index: tableIndex, newPhoto: *updated}
	}
}

func deletePhotoCmd(b backend.Backend, photo *database.Photo) tea.Cmd {
	return func() tea.Msg {
		if photo == nil {
			return errMsg{errors.New("no photo selected")}
		}

		if err := b.DeletePhoto(context.Background(), *photo); err != nil {
			return errMsg{err}
		}
		return photoDeletedMsg{id: photo.ID}
	}
}

func loadPhotosCmd(b backend.Backend) tea.Cmd {
	return func() tea.Msg {
		photos, err := b.ListPhotos(context.Background())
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

func loadPreviewImage(b backend.Backend, p database.Photo) tea.Cmd {
	return func() tea.Msg {
		img, err := b.LoadImage(context.Background(), p)
		return photoPreviewLoadedMsg{path: p.Path, img: img, err: err}
	}
}

func loadLocalPreviewImage(path string) tea.Cmd {
	return func() tea.Msg {
		p := database.Photo{Path: path}
		img, err := p.GetImage()
		return photoPreviewLoadedMsg{path: path, img: img, err: err}
	}
}
