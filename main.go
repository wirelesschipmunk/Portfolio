package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	// GET / returns the main page title.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte("<h1>Isaac's Portfolio</h1>"))
	})

	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
