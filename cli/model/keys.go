package model

import (
	"charm.land/bubbles/v2/filepicker"
	"charm.land/bubbles/v2/key"
)

type filepickerKeyMap struct {
	GoToTop  key.Binding
	GoToLast key.Binding
	Down     key.Binding
	Up       key.Binding
	PageUp   key.Binding
	PageDown key.Binding
	Back     key.Binding
	Open     key.Binding
	Select   key.Binding
}

func (k filepickerKeyMap) bubblesKeyMap() filepicker.KeyMap {
	return filepicker.KeyMap{
		GoToTop:  k.GoToTop,
		GoToLast: k.GoToLast,
		Down:     k.Down,
		Up:       k.Up,
		PageUp:   k.PageUp,
		PageDown: k.PageDown,
		Back:     k.Back,
		Open:     k.Open,
		Select:   k.Select,
	}
}

func (k filepickerKeyMap) bindings() []key.Binding {
	return []key.Binding{
		k.Down,
		k.Up,
		k.Open,
		k.Back,
		k.Select,
		k.GoToTop,
		k.GoToLast,
		k.PageUp,
		k.PageDown,
	}
}

type keyMap struct {
	AddPhoto           key.Binding
	EditPhoto          key.Binding
	AddPhotoDirectory  key.Binding
	DeletePhoto        key.Binding
	ConfirmDeletePhoto key.Binding
	Submit             key.Binding
	NextField          key.Binding
	PrevField          key.Binding
	Cancel             key.Binding
	Quit               key.Binding

	Filepicker filepickerKeyMap
}

var defaultKeyMap = keyMap{
	AddPhoto:           key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add photo")),
	EditPhoto:          key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit photo")),
	AddPhotoDirectory:  key.NewBinding(key.WithKeys("A"), key.WithHelp("A", "add photo directory")),
	DeletePhoto:        key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete photo")),
	ConfirmDeletePhoto: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "confirm delete photo")),
	Submit:             key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "save photo")),
	NextField:          key.NewBinding(key.WithKeys("tab", "down"), key.WithHelp("tab/↓", "next field")),
	PrevField:          key.NewBinding(key.WithKeys("shift+tab", "up"), key.WithHelp("shift+tab/↑", "previous field")),
	Cancel:             key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
	Quit:               key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),

	Filepicker: filepickerKeyMap{
		GoToTop:  key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "first")),
		GoToLast: key.NewBinding(key.WithKeys("G"), key.WithHelp("G", "last")),
		Down:     key.NewBinding(key.WithKeys("j", "down", "ctrl+n"), key.WithHelp("j", "down")),
		Up:       key.NewBinding(key.WithKeys("k", "up", "ctrl+p"), key.WithHelp("k", "up")),
		PageUp:   key.NewBinding(key.WithKeys("K", "pgup"), key.WithHelp("pgup", "page up")),
		PageDown: key.NewBinding(key.WithKeys("J", "pgdown"), key.WithHelp("pgdown", "page down")),
		Back:     key.NewBinding(key.WithKeys("h", "backspace", "left", "esc"), key.WithHelp("h", "back")),
		Open:     key.NewBinding(key.WithKeys("l", "right", "enter"), key.WithHelp("l", "open")),
		Select:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
	},
}

func (m model) ShortHelp() []key.Binding {
	if m.state == addPhotoView || m.state == editPhotoView {
		if m.filepickerFocused {
			bindings := defaultKeyMap.Filepicker.bindings()
			return append(bindings,
				defaultKeyMap.NextField,
				defaultKeyMap.PrevField,
				defaultKeyMap.Cancel,
				defaultKeyMap.Quit,
			)
		}

		return []key.Binding{
			defaultKeyMap.Submit,
			defaultKeyMap.NextField,
			defaultKeyMap.PrevField,
			defaultKeyMap.Cancel,
			defaultKeyMap.Quit,
		}
	}

	if m.state == deletePhotoView {
		return []key.Binding{
			defaultKeyMap.ConfirmDeletePhoto,
			defaultKeyMap.Cancel,
			defaultKeyMap.Quit,
		}
	}

	return []key.Binding{
		defaultKeyMap.AddPhoto,
		defaultKeyMap.EditPhoto,
		defaultKeyMap.AddPhotoDirectory,
		defaultKeyMap.DeletePhoto,
		defaultKeyMap.Quit,
	}
}

func (m model) FullHelp() [][]key.Binding {
	return [][]key.Binding{m.ShortHelp()}
}
