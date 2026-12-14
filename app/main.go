package main

import (
	"flag"
	"log"
	"net/http"
	"path/filepath"

	"github.com/wirelesschipmunk/Portfolio/app/database"
	"github.com/wirelesschipmunk/Portfolio/app/templates"

	g "maragu.dev/gomponents"
	gh "maragu.dev/gomponents/http"
)

const title = "Isaac's Portfolio"

func main() {
	dbPath := flag.String("db", database.DefaultPath(), "path to the SQLite database")
	flag.Parse()

	store, err := database.OpenStore(*dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer store.Close()

	abs, err := filepath.Abs(*dbPath)
	if err != nil {
		abs = *dbPath
	}
	log.Printf("database: %s", abs)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", gh.Adapt(index))
	mux.HandleFunc("GET /photos", gh.Adapt(photos))

	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// index renders the main page.
func index(w http.ResponseWriter, r *http.Request) (g.Node, error) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return templates.Home(title), nil
}

func photos(w http.ResponseWriter, r *http.Request) (g.Node, error) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return templates.Photos(), nil
}
