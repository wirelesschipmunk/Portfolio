package backend

import (
	"context"
	"image"

	"github.com/wirelesschipmunk/Portfolio/app/database"
)

// Backend is the storage interface used by the CLI. It is implemented by Local
// for a direct SQLite + uploads directory and by Remote for the admin HTTP API.
type Backend interface {
	ListPhotos(ctx context.Context) ([]database.Photo, error)
	AddPhoto(ctx context.Context, localPath string, photo database.Photo) (*database.Photo, error)
	EditPhoto(ctx context.Context, photo database.Photo, replacementPath string) (*database.Photo, error)
	DeletePhoto(ctx context.Context, photo database.Photo) error
	LoadImage(ctx context.Context, photo database.Photo) (image.Image, error)
	Close() error
}
