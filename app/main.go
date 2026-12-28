package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/wirelesschipmunk/Portfolio/app/database"
	"github.com/wirelesschipmunk/Portfolio/app/templates"

	g "maragu.dev/gomponents"
	gh "maragu.dev/gomponents/http"
)

var store *database.Store

func main() {
	dbPath := flag.String("db", database.DefaultPath(), "path to the SQLite database")
	uploadsDir := flag.String("uploads", "uploads", "path to the uploads directory")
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
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return templates.Home(photos), nil
}

func photos(w http.ResponseWriter, r *http.Request) (g.Node, error) {
	photos, err := store.ListPhotos(r.Context())
	if err != nil {
		return nil, err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return templates.Photos(photos), nil
}
