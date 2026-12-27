package templates

import (
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func Home(title string) g.Node {
	return h.Doctype(
		h.HTML(
			h.Lang("en"),
			h.Head(
				h.Meta(h.Charset("utf-8")),
				h.Meta(h.Name("viewport"), h.Content("width=device-width, initial-scale=1")),
				h.Link(h.Rel("stylesheet"), h.Href(assetURL("/static/tailwind.css"))),
				h.TitleEl(g.Text(title)),
			),
			h.Body(
				h.H1(g.Text(title)),
				h.A(h.Href("/photos"), g.Text("photos")),
			),
		),
	)
}
