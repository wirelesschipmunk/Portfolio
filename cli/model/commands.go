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

func addPhotoCmd(store *database.Store, p database.Photo) tea.Cmd {
	return func() tea.Msg {
		photo, err := store.AddPhoto(context.Background(), p)
		
		if err != nil {
			return databaseErrMsg{ err }
		}

		return photoAddedMsg{ photo }
	}
}

// focusTextarea focuses the given text input and blurs the others.
func (m *model) focusTextarea(t textAreaType) tea.Cmd {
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

// focusedTextarea returns the currently focused text input, if any.
func (m *model) focusedTextarea() (textAreaType, bool) {
	for i := range m.addPhotoTextareas {
		if m.addPhotoTextareas[i].Focused() {
			return textAreaType(i), true
		}
	}
	return 0, false
}

func (m *model) focusNext() tea.Cmd {
	return m.moveFocus(1)
}

func (m *model) focusPrevious() tea.Cmd {
	return m.moveFocus(-1)
}

// moveFocus moves focus by delta text inputs, wrapping around at either end.
func (m *model) moveFocus(delta int) tea.Cmd {
	n := len(m.addPhotoTextareas)
	if m.state != addPhotoView || n == 0 {
		return nil
	}

	cur, ok := m.focusedTextarea()
	if !ok {
		cur = 0
	}

	next := textAreaType(((int(cur)+delta)%n + n) % n)
	return m.focusTextarea(next)
}
