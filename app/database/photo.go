package database

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/rwcarlsen/goexif/exif"
	"image"
	_ "image/jpeg" // registers JPEG decoder
	_ "image/png"  // registers PNG decoder
)

type Photo struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Album       string    `json:"album"`
	Path        string    `json:"path"`
	Filename    string    `json:"filename"`
	CreatedAt   time.Time `json:"created_at"`
	Date        time.Time `json:"date"`
	Rating      int       `json:"rating"` // Out of 5 stars.
	Description string    `json:"description"`

	Width              int       `json:"width"`
	Height             int       `json:"height"`
	CameraMake         string    `json:"camera_make"`
	CameraModel        string    `json:"camera_model"`
	LensModel          string    `json:"lens_model"`
	Aperture           string    `json:"aperture"`
	ShutterSpeed       string    `json:"shutter_speed"`
	ISO                string    `json:"iso"`
	FocalLength        string    `json:"focal_length"`
	CameraDateTaken    time.Time `json:"camera_date_taken"`
	CameraInfoLoaded   bool      `json:"camera_info_loaded"`
}

type CameraInfo struct {
	Make                 string
	Model                string
	LensModel            string
	Aperture             string
	ShutterSpeed         string
	ISO                  string
	FocalLength          string
	ExposureCompensation string
	ExposureProgram      string
	MeteringMode         string
	Flash                string
	DateTaken            time.Time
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

func (p Photo) readResolutionFromFile() (width, height int, err error) {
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

func (p Photo) GetResolution() (width, height int, err error) {
	if p.Width > 0 && p.Height > 0 {
		return p.Width, p.Height, nil
	}
	return p.readResolutionFromFile()
}

func (p Photo) Resolution() (width, height int, ok bool) {
	if p.Width > 0 && p.Height > 0 {
		return p.Width, p.Height, true
	}
	w, h, err := p.readResolutionFromFile()
	if err != nil {
		return 0, 0, false
	}
	return w, h, true
}

func (p Photo) withExif(fn func(*exif.Exif) error) error {
	f, err := os.Open(p.Path)
	if err != nil {
		return err
	}
	defer f.Close()

	x, err := exif.Decode(f)
	if err != nil {
		return err
	}
	return fn(x)
}

func exifString(x *exif.Exif, name exif.FieldName) (string, error) {
	tag, err := x.Get(name)
	if err != nil {
		return "", err
	}
	s, err := tag.StringVal()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(s), nil
}

func exifRatValue(x *exif.Exif, name exif.FieldName) (float64, error) {
	tag, err := x.Get(name)
	if err != nil {
		return 0, err
	}
	r, err := tag.Rat(0)
	if err != nil {
		return 0, err
	}
	v, _ := r.Float64()
	return v, nil
}

func formatAperture(f float64) string {
	return "f/" + strconv.FormatFloat(f, 'g', -1, 64)
}

func formatShutterSpeed(seconds float64) string {
	if seconds <= 0 {
		return ""
	}
	if seconds < 1 {
		inv := 1 / seconds
		if rounded := math.Round(inv); math.Abs(inv-rounded) < 0.05 {
			return fmt.Sprintf("1/%ds", int(rounded))
		}
	}
	return strconv.FormatFloat(seconds, 'g', -1, 64) + "s"
}

func formatFocalLength(mm float64) string {
	return strconv.FormatFloat(mm, 'g', -1, 64) + "mm"
}

func formatExposureCompensation(ev float64) string {
	if ev == 0 {
		return "0 EV"
	}
	return fmt.Sprintf("%+.1f EV", ev)
}

func exposureProgramName(v int) string {
	switch v {
	case 0:
		return "Not defined"
	case 1:
		return "Manual"
	case 2:
		return "Normal program"
	case 3:
		return "Aperture priority"
	case 4:
		return "Shutter priority"
	case 5:
		return "Creative"
	case 6:
		return "Action"
	case 7:
		return "Portrait"
	case 8:
		return "Landscape"
	case 9:
		return "Bulb"
	default:
		return ""
	}
}

func meteringModeName(v int) string {
	switch v {
	case 0:
		return "Unknown"
	case 1:
		return "Average"
	case 2:
		return "Center-weighted average"
	case 3:
		return "Spot"
	case 4:
		return "Multi-spot"
	case 5:
		return "Pattern"
	case 6:
		return "Partial"
	case 255:
		return "Other"
	default:
		return ""
	}
}

func flashName(v int) string {
	switch v {
	case 0x0:
		return "No flash"
	case 0x1:
		return "Fired"
	case 0x5:
		return "Fired, return not detected"
	case 0x7:
		return "Fired, return detected"
	case 0x8:
		return "On, did not fire"
	case 0x9:
		return "On, fired"
	case 0x10:
		return "Off, did not fire"
	case 0x18:
		return "Auto, did not fire"
	case 0x19:
		return "Auto, fired"
	case 0x20:
		return "No flash function"
	default:
		if v&0x1 != 0 {
			return "Fired"
		}
		return "Did not fire"
	}
}

// GetCameraInfo reads camera settings from the photo row when available.
// It falls back to EXIF only when the row has not been populated yet.
func (p Photo) GetCameraInfo() (CameraInfo, error) {
	if p.CameraInfoLoaded {
		info := CameraInfo{
			Make:         p.CameraMake,
			Model:        p.CameraModel,
			LensModel:    p.LensModel,
			Aperture:     p.Aperture,
			ShutterSpeed: p.ShutterSpeed,
			ISO:          p.ISO,
			FocalLength:  p.FocalLength,
			DateTaken:    p.CameraDateTaken,
		}
		return info, nil
	}

	var info CameraInfo
	err := p.withExif(func(x *exif.Exif) error {
		info.Make, _ = exifString(x, exif.Make)
		info.Model, _ = exifString(x, exif.Model)
		info.LensModel, _ = exifString(x, exif.LensModel)

		if v, err := exifRatValue(x, exif.FNumber); err == nil {
			info.Aperture = formatAperture(v)
		}
		if v, err := exifRatValue(x, exif.ExposureTime); err == nil {
			info.ShutterSpeed = formatShutterSpeed(v)
		}
		if tag, err := x.Get(exif.ISOSpeedRatings); err == nil {
			if v, err := tag.Int(0); err == nil {
				info.ISO = strconv.Itoa(v)
			}
		}
		if v, err := exifRatValue(x, exif.FocalLength); err == nil {
			info.FocalLength = formatFocalLength(v)
		}
		if v, err := exifRatValue(x, exif.ExposureBiasValue); err == nil {
			info.ExposureCompensation = formatExposureCompensation(v)
		}
		if tag, err := x.Get(exif.ExposureProgram); err == nil {
			if v, err := tag.Int(0); err == nil {
				info.ExposureProgram = exposureProgramName(v)
			}
		}
		if tag, err := x.Get(exif.MeteringMode); err == nil {
			if v, err := tag.Int(0); err == nil {
				info.MeteringMode = meteringModeName(v)
			}
		}
		if tag, err := x.Get(exif.Flash); err == nil {
			if v, err := tag.Int(0); err == nil {
				info.Flash = flashName(v)
			}
		}
		if taken, err := x.DateTime(); err == nil {
			info.DateTaken = taken
		}
		return nil
	})
	if err != nil {
		return CameraInfo{}, err
	}
	if info.Make == "" && info.Model == "" && info.LensModel == "" &&
		info.Aperture == "" && info.ShutterSpeed == "" && info.ISO == "" &&
		info.FocalLength == "" && info.ExposureCompensation == "" &&
		info.ExposureProgram == "" && info.MeteringMode == "" && info.Flash == "" {
		return CameraInfo{}, errors.New("no camera information found")
	}
	return info, nil
}

func (p Photo) GetDateTaken() (time.Time, error) {
	if !p.CameraDateTaken.IsZero() {
		return p.CameraDateTaken, nil
	}
	var out time.Time
	err := p.withExif(func(x *exif.Exif) error {
		var err error
		out, err = x.DateTime()
		return err
	})
	return out, err
}

func (p Photo) GetCameraModel() (string, error) {
	var model string
	err := p.withExif(func(x *exif.Exif) error {
		var err error
		model, err = exifString(x, exif.Model)
		return err
	})
	return model, err
}

func (p Photo) GetCameraMake() (string, error) {
	var make string
	err := p.withExif(func(x *exif.Exif) error {
		var err error
		make, err = exifString(x, exif.Make)
		return err
	})
	return make, err
}

func (p Photo) GetLensModel() (string, error) {
	var lens string
	err := p.withExif(func(x *exif.Exif) error {
		var err error
		lens, err = exifString(x, exif.LensModel)
		return err
	})
	return lens, err
}

func (p Photo) GetAperture() (string, error) {
	var out string
	err := p.withExif(func(x *exif.Exif) error {
		v, err := exifRatValue(x, exif.FNumber)
		if err != nil {
			return err
		}
		out = formatAperture(v)
		return nil
	})
	return out, err
}

func (p Photo) GetShutterSpeed() (string, error) {
	var out string
	err := p.withExif(func(x *exif.Exif) error {
		v, err := exifRatValue(x, exif.ExposureTime)
		if err != nil {
			return err
		}
		out = formatShutterSpeed(v)
		return nil
	})
	return out, err
}

func (p Photo) GetISO() (int, error) {
	var out int
	err := p.withExif(func(x *exif.Exif) error {
		tag, err := x.Get(exif.ISOSpeedRatings)
		if err != nil {
			return err
		}
		out, err = tag.Int(0)
		return err
	})
	return out, err
}

func (p Photo) GetFocalLength() (string, error) {
	var out string
	err := p.withExif(func(x *exif.Exif) error {
		v, err := exifRatValue(x, exif.FocalLength)
		if err != nil {
			return err
		}
		out = formatFocalLength(v)
		return nil
	})
	return out, err
}

func (p Photo) GetExposureCompensation() (string, error) {
	var out string
	err := p.withExif(func(x *exif.Exif) error {
		v, err := exifRatValue(x, exif.ExposureBiasValue)
		if err != nil {
			return err
		}
		out = formatExposureCompensation(v)
		return nil
	})
	return out, err
}
