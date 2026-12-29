package backend

import (
	"context"
	"errors"
	"image"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/wirelesschipmunk/Portfolio/app/database"
)

// Local writes directly to a SQLite database and a local uploads directory.
type Local struct {
	store      *database.Store
	uploadsDir string
}

func NewLocal(store *database.Store, uploadsDir string) *Local {
	return &Local{store: store, uploadsDir: uploadsDir}
}

func (b *Local) ListPhotos(ctx context.Context) ([]database.Photo, error) {
	return b.store.ListPhotos(ctx)
}

func (b *Local) AddPhoto(ctx context.Context, localPath string, photo database.Photo) (*database.Photo, error) {
	newPath, err := b.copyToUploads(localPath)
	if err != nil {
		return nil, err
	}
	photo.Path = newPath
	photo.Filename = filepath.Base(newPath)
	return b.store.AddPhoto(ctx, photo)
}

func (b *Local) EditPhoto(ctx context.Context, photo database.Photo, replacementPath string) (*database.Photo, error) {
	if replacementPath != "" {
		newPath, err := b.copyToUploads(replacementPath)
		if err != nil {
			return nil, err
		}
		photo.Path = newPath
		photo.Filename = filepath.Base(newPath)
	}
	return b.store.EditPhoto(ctx, photo)
}

func (b *Local) DeletePhoto(ctx context.Context, photo database.Photo) error {
	if err := b.store.DeletePhoto(ctx, photo.ID); err != nil {
		return err
	}
	if photo.Filename != "" {
		path := filepath.Join(b.uploadsDir, filepath.Base(photo.Filename))
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("remove upload %s: %v", path, err)
		}
	}
	return nil
}

func (b *Local) LoadImage(_ context.Context, photo database.Photo) (image.Image, error) {
	return photo.GetImage()
}

func (b *Local) Close() error {
	return b.store.Close()
}

func (b *Local) copyToUploads(path string) (string, error) {
	src, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer src.Close()

	if err := os.MkdirAll(b.uploadsDir, 0o755); err != nil {
		return "", err
	}

	newPath := filepath.Join(b.uploadsDir, filepath.Base(path))
	dst, err := os.Create(newPath)
	if err != nil {
		return "", err
	}

	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		return "", err
	}
	if err := dst.Close(); err != nil {
		return "", err
	}
	return newPath, nil
}
