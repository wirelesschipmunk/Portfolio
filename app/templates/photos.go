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
			),
			h.Body(
				h.H1(g.Text("photos")),
				h.A(h.Href("/"), g.Text("back")),
				PhotosGrid(photos),
			),
		),
	)
}

func PhotosGrid(items []database.Photo) g.Node {
	cards := g.Map(items, func(p database.Photo) g.Node {
		return photoCard("/uploads/"+url.PathEscape(p.Filename), p.Title)
	})

	return h.Div(cards...)
}

func photoCard(src, alt string) g.Node {
	return h.Figure(
		h.Img(h.Src(src), h.Alt(alt)),
	)
}
