package templates

import (
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func Navbar(currentPath string) g.Node {
	return h.Nav(
		h.Class("flex items-center gap-4 p-4 font-mono animated-gradient text-xl font-bold outline outline-ctp-mocha-blue"),
		navbarLink("/", "home", currentPath),
		navbarLink("/photos", "photos", currentPath),
	)
}

func navbarLink(href, label, currentPath string) g.Node {
	active := currentPath == href
	class := "text-ctp-mocha-subtext0 hover:text-ctp-mocha-text"
	if active {
		class = "text-ctp-mocha-blue"
	}

	return h.A(
		h.Href(href),
		h.Class(class),
		g.If(active, g.Attr("aria-current", "page")),
		g.Text(label),
	)
}
