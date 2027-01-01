package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/wirelesschipmunk/Portfolio/app/admin"
	"github.com/wirelesschipmunk/Portfolio/app/database"
	"github.com/wirelesschipmunk/Portfolio/app/templates"

	g "maragu.dev/gomponents"
	gh "maragu.dev/gomponents/http"
)

// test

var store *database.Store

func main() {
	uploadsDefault := "uploads"
	if v := os.Getenv("PORTFOLIO_UPLOADS"); v != "" {
		uploadsDefault = v
	}

	dbPath := flag.String("db", database.DefaultPath(), "path to the SQLite database")
	uploadsDir := flag.String("uploads", uploadsDefault, "path to the uploads directory")
	adminToken := flag.String("admin-token", os.Getenv("PORTFOLIO_ADMIN_TOKEN"), "bearer token for the admin API (empty disables it)")
	flag.Parse()

	s, err := database.OpenStore(*dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer s.Close()

	abs, err := filepath.Abs(*dbPath)
	if err != nil {
		abs = *dbPath
	}
	log.Printf("database: %s", abs)

	store = s

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", gh.Adapt(index))
	mux.HandleFunc("GET /photos", gh.Adapt(photos))
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(*uploadsDir))))
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir()))))

	if *adminToken != "" {
		admin.NewHandler(s, *uploadsDir, *adminToken).Register(mux)
		log.Println("admin API enabled at /admin/")
	} else {
		log.Println("admin API disabled (set PORTFOLIO_ADMIN_TOKEN or -admin-token)")
	}

	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func staticDir() string {
	for _, dir := range []string{
		filepath.Join("app", "templates", "static"),
		filepath.Join("templates", "static"),
	} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	return filepath.Join("app", "templates", "static")
}

func index(w http.ResponseWriter, r *http.Request) (g.Node, error) {
	photos, err := store.ListPhotos(r.Context())
	if err != nil {
		return nil, err
	}
	photos = ensurePhotoMetadata(r.Context(), photos)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return templates.Home(photos), nil
}

func photos(w http.ResponseWriter, r *http.Request) (g.Node, error) {
	photos, err := store.ListPhotos(r.Context())
	if err != nil {
		return nil, err
	}
	photos = ensurePhotoMetadata(r.Context(), photos)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return templates.Photos(photos), nil
}

func ensurePhotoMetadata(ctx context.Context, photos []database.Photo) []database.Photo {
	for i := range photos {
		p := &photos[i]
		changed := false

		if p.Width == 0 || p.Height == 0 {
			if w, h, err := p.GetResolution(); err == nil {
				p.Width, p.Height = w, h
				changed = true
			}
		}

		if !p.CameraInfoLoaded {
			if info, err := p.GetCameraInfo(); err == nil {
				p.CameraMake = info.Make
				p.CameraModel = info.Model
				p.LensModel = info.LensModel
				p.Aperture = info.Aperture
				p.ShutterSpeed = info.ShutterSpeed
				p.ISO = info.ISO
				p.FocalLength = info.FocalLength
				p.CameraDateTaken = info.DateTaken
				p.CameraInfoLoaded = true
				changed = true
			} else {
				// Mark as loaded to avoid repeated file reads for photos without EXIF.
				p.CameraInfoLoaded = true
				changed = true
			}
		}

		if changed {
			if err := store.UpdatePhotoMetadata(ctx, *p); err != nil {
				log.Printf("photo %d: failed to persist metadata: %v", p.ID, err)
			}
		}
	}
	return photos
}
