package model

import "charm.land/bubbles/v2/key"

type keyMap struct {
	AddPhoto  key.Binding
	Submit    key.Binding
	NextField key.Binding
	PrevField key.Binding
	Cancel    key.Binding
	Quit      key.Binding
}

var defaultKeyMap = keyMap{
	AddPhoto:  key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add photo")),
	Submit:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "save photo")),
	NextField: key.NewBinding(key.WithKeys("tab", "down"), key.WithHelp("tab/↓", "next field")),
	PrevField: key.NewBinding(key.WithKeys("shift+tab", "up"), key.WithHelp("shift+tab/↑", "previous field")),
	Cancel:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
	Quit:      key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
}

func (m model) ShortHelp() []key.Binding {
	if m.state == addPhotoView {
		return []key.Binding{
			defaultKeyMap.Submit,
			defaultKeyMap.NextField,
			defaultKeyMap.PrevField,
			defaultKeyMap.Cancel,
			defaultKeyMap.Quit,
		}
	}

	return []key.Binding{
		defaultKeyMap.AddPhoto,
		defaultKeyMap.Quit,
	}
}

func (m model) FullHelp() [][]key.Binding {
	return [][]key.Binding{m.ShortHelp()}
}
