package templates

import (
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func Navbar(currentPath string) g.Node {
	class := "sticky top-0 z-50 flex items-center gap-4 p-4 font-mono animated-gradient text-xl font-bold outline outline-ctp-mocha-blue w-fit"

	return h.Nav(
		h.Class(class),
		navbarLink("/", "home", currentPath),
		navbarLink("/photos", "photos", currentPath),
		h.Button(
			h.Type("button"),
			h.ID("scroll-to-top"),
			h.Class("cursor-pointer text-ctp-mocha-subtext0 hover:text-ctp-mocha-text"),
			g.Attr("hidden"),
			h.Aria("label", "Scroll to top"),
			h.Title("Scroll to top"),
			g.Text("↑ (scroll to top)"),
		),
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
