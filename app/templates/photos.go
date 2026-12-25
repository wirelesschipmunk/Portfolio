package templates

import (
	"net/url"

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
			),
			h.Body(
				h.Class("animated-gradient min-h-screen font-mono subpixel-antialiased text-ctp-mocha-text"),
				Navbar("/photos"),
				h.Div(
					h.Class("p-4"),
					PhotosGrid(photos),
				),
			),
		),
	)
}

func PhotosGrid(items []database.Photo) g.Node {
	cards := g.Map(items, func(p database.Photo) g.Node {
		return photoCard("/uploads/"+url.PathEscape(p.Filename), p.Title, p.Album)
	})

	return h.Div(
		h.Class("grid grid-cols-5 w-auto mx-auto gap-4"),
		cards,
	)
}

func photoCard(src, title string, album string) g.Node {
	return h.Div(
		h.Class("font-bold outline outline-ctp-mocha-blue text-ctp-mocha-text photo-card p-3.5 animated-gradient rounded-2xl"),
		g.If(title != "",
			h.H1(h.Class("text-xl w-1/2 p-1 m-1"), g.Text(title)),
		),
		g.If(title == "",
			h.H1(h.Class("text-xl w-1/2 p-1 m-1"), g.Text("No title")),
		),

		h.Img(h.Class("rounded-4xl w-full p-4 drop-shadow-md"), h.Src(src), h.Alt("")),

		g.If(album != "",
			h.H1(h.Class("text-xl w-1/2 p-1 m-1"), g.Text(title)),
		),
		g.If(album == "",
			h.H1(h.Class("text-xl w-1/2 p-1 m-1"), g.Text("No album")),
		),
	)
}
