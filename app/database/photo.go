package database

import (
	"os"
	"time"

	"image"
	_ "image/jpeg" // registers JPEG decoder
	_ "image/png"  // registers PNG decoder
)

type Photo struct {
	ID        int64
	Title     string
	Album     string
	Path      string
	Filename  string
	CreatedAt time.Time
	Date      time.Time
	Rating    int // Out of 5 stars.
}

func (p Photo) GetImage() (image.Image, error) {
	f, err := os.Open(p.Path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return img, nil
}

func (p Photo) GetResolution() (width, height int, err error) {
	f, err := os.Open(p.Path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()

	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0, err
	}
	return cfg.Width, cfg.Height, nil
}
