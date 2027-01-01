package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/wirelesschipmunk/Portfolio/app/database"
	"github.com/wirelesschipmunk/Portfolio/cli/backend"
	"github.com/wirelesschipmunk/Portfolio/cli/model"
)

// test

func main() {
	uploadsDefault := "uploads"
	if v := os.Getenv("PORTFOLIO_UPLOADS"); v != "" {
		uploadsDefault = v
	}

	dbPath := flag.String("db", database.DefaultPath(), "path to the local SQLite database")
	uploadsDir := flag.String("uploads", uploadsDefault, "path to the local uploads directory")
	serverURL := flag.String("server", os.Getenv("PORTFOLIO_SERVER"), "admin API base URL (enables remote mode)")
	token := flag.String("token", os.Getenv("PORTFOLIO_ADMIN_TOKEN"), "admin API bearer token (remote mode)")
	flag.Parse()

	var b backend.Backend
	if *serverURL != "" {
		if *token == "" {
			log.Fatal("remote mode requires -token or PORTFOLIO_ADMIN_TOKEN")
		}
		b = backend.NewRemote(*serverURL, *token)
		log.Printf("portfolio cli using admin API %s", *serverURL)
	} else {
		store, err := database.OpenStore(*dbPath)
		if err != nil {
			log.Fatalf("open database: %v", err)
		}

		abs, err := filepath.Abs(*dbPath)
		if err != nil {
			abs = *dbPath
		}
		log.Printf("portfolio cli using database %s", abs)
		b = backend.NewLocal(store, *uploadsDir)
	}
	defer b.Close()

	m := model.InitialModel(b)
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v\n", err)
		os.Exit(1)
	}
}
