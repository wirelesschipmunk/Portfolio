package main

import (
	"log"
	"net/http"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
	gh "maragu.dev/gomponents/http"
)

const title = "Isaac's Portfolio"

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", gh.Adapt(index))

	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// index renders the main page.
func index(w http.ResponseWriter, r *http.Request) (g.Node, error) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return page(title), nil
}

// page builds the shared HTML shell for the site.
func page(title string) g.Node {
	return h.Doctype(
		h.HTML(
			h.Lang("en"),
			h.Head(
				h.Meta(h.Charset("utf-8")),
				h.Meta(h.Name("viewport"), h.Content("width=device-width, initial-scale=1")),
				h.TitleEl(g.Text(title)),
			),
			h.Body(
				h.H1(g.Text(title)),
			),
		),
	)
}
