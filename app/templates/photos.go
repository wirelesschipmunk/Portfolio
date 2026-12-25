package templates

import (
	"net/url"
	"strconv"

	"github.com/wirelesschipmunk/Portfolio/app/database"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func Photos(photos []database.Photo) g.Node {
	return h.Doctype(
		h.HTML(
			h.Lang("en"),
			h.Head(
				h.Meta(h.Charset("utf-8")),
				h.Meta(h.Name("viewport"), h.Content("width=device-width, initial-scale=1")),
				h.Link(h.Rel("stylesheet"), h.Href("/static/tailwind.css")),
				h.Script(h.Src("/static/tilt.js"), h.Defer()),
				h.Script(h.Src("/static/scroll.js"), h.Defer()),
				h.Script(h.Src("/static/sort.js"), h.Defer()),
			),
			h.Body(
				h.Class("animated-gradient min-h-screen font-mono subpixel-antialiased text-ctp-mocha-text"),
				Navbar("/photos"),
				h.Div(
					h.Class("p-4"),
					SortControls(),
					PhotosGrid(photos),
				),
			),
		),
	)
}

func SortControls() g.Node {
	return h.Div(
		h.Class("flex items-center justify-center gap-4 my-4"),
		sortButton("random", "random"),
		sortButton("rating", "rating"),
		sortButton("date", "date"),
	)
}

func sortButton(sort, label string) g.Node {
	class := "sort-button"
	pressed := "false"
	title := "Click again to reverse the order"
	if sort == "random" {
		class += " is-active"
		pressed = "true"
		title = "Shuffle photos"
	}

	return h.Button(
		h.Type("button"),
		h.Class(class),
		h.Data("sort", sort),
		g.Attr("aria-pressed", pressed),
		h.Title(title),
		g.Text(label),
	)
}

func PhotosGrid(items []database.Photo) g.Node {
	cards := g.Map(items, func(p database.Photo) g.Node {
		return photoCard(p)
	})

	return h.Div(
		h.Class("grid grid-cols-5 w-auto mx-auto gap-4"),
		h.Data("photo-grid", ""),
		cards,
	)
}

func photoCard(p database.Photo) g.Node {
	src := "/uploads/" + url.PathEscape(p.Filename)

	return h.Div(
		h.Class("font-bold outline outline-ctp-mocha-blue text-ctp-mocha-text photo-card p-3.5 animated-gradient rounded-2xl"),
		h.Data("rating", strconv.Itoa(p.Rating)),
		h.Data("date", strconv.FormatInt(p.Date.Unix(), 10)),
		g.If(p.Title != "",
			h.H1(h.Class("text-xl w-1/2 p-1 m-1"), g.Text(p.Title)),
		),
		g.If(p.Title == "",
			h.H1(h.Class("text-xl w-1/2 p-1 m-1"), g.Text("No title")),
		),

		h.Img(h.Class("rounded-4xl w-full p-4 drop-shadow-md"), h.Src(src), h.Alt("")),

		g.If(p.Album != "",
			h.H1(h.Class("text-xl w-1/2 p-1 m-1"), g.Text(p.Title)),
		),
		g.If(p.Album == "",
			h.H1(h.Class("text-xl w-1/2 p-1 m-1"), g.Text("No album")),
		),
	)
}
