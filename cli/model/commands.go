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
