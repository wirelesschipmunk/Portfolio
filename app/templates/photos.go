package templates

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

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
				h.Link(h.Rel("stylesheet"), h.Href(assetURL("/static/tailwind.css"))),
				h.Script(h.Src(assetURL("/static/tilt.js")), h.Defer()),
				h.Script(h.Src(assetURL("/static/lightbox.js")), h.Defer()),
				h.Script(h.Src(assetURL("/static/scroll.js")), h.Defer()),
				h.Script(h.Src(assetURL("/static/sort.js")), h.Defer()),
				h.Script(h.Src(assetURL("/static/dropdown.js")), h.Defer()),
			),
			h.Body(
				h.Class("animated-gradient min-h-screen font-mono subpixel-antialiased text-ctp-mocha-text"),
				Navbar("/photos"),
				h.Div(
					h.Class("flex justify-center content-center"),
					h.H1(h.Class("text-lg"), g.Text("My photos ("+strconv.Itoa(len(photos))+")")),
				),

				h.Div(
					h.Class("p-4"),

					h.Div(
						h.Class("flex items-center justify-center gap-4 my-4"),
						AlbumControl(),
						SortControls(),
					),

					PhotosGrid(photos),
				),
			),
		),
	)
}

func AlbumControl() g.Node {
	return h.Div(
		h.Class("flex items-center justify-center gap-4 my-4"),
		h.Span(g.Text("album: ")),
		albumMenu(),
	)
}

func SortControls() g.Node {
	return h.Div(
		h.Class("flex items-center justify-center gap-4 my-4"),
		h.Span(g.Text("sort: ")),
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

func albumMenu() g.Node {
	return h.Div(
		h.Class("relative"),
		h.Data("dropdown", ""),
		h.Button(
			h.Type("button"),
			h.ID("more-menu-button"),
			h.Data("dropdown-button", ""),
			g.Attr("aria-haspopup", "menu"),
			g.Attr("aria-expanded", "false"),
			g.Attr("aria-controls", "more-menu"),
			h.Class("cursor-pointer text-ctp-mocha-subtext0 hover:text-ctp-mocha-text"),
			g.Text("more ▾"),
		),
		h.Div(
			h.ID("more-menu"),
			h.Data("dropdown-menu", ""),
			g.Attr("role", "menu"),
			g.Attr("hidden"),
			h.Class("absolute z-50 left-0 top-full mt-2 min-w-40 rounded-xl p-2 outline outline-ctp-mocha-blue animated-gradient"),
			h.A(g.Attr("role", "menuitem"), h.Href("/photos"), h.Class("block p-2 hover:text-ctp-mocha-blue"), g.Text("photos")),
			h.A(g.Attr("role", "menuitem"), h.Href("/about"), h.Class("block p-2 hover:text-ctp-mocha-blue"), g.Text("about")),
		),
	)
}

func PhotosGrid(items []database.Photo) g.Node {
	cards := g.Map(items, func(p database.Photo) g.Node {
		return photoCard(p)
	})

	return h.Div(
		h.Class("grid grid-cols-1 sm:grid-cols-1 md:grid-cols-2 min-[56rem]:grid-cols-3 lg:grid-cols-4 3xl:grid-cols-5 grid-flow-row-dense gap-4 w-auto mx-auto"),
		h.Data("photo-grid", ""),
		cards,
	)
}

func photoCard(p database.Photo) g.Node {
	src := "/uploads/" + url.PathEscape(p.Filename)
	spanClass := "col-span-1"
	width, height, ok := p.Resolution()
	if ok && width > height {
		spanClass += " md:col-span-2"
	}

	var cameraInfo database.CameraInfo
	if info, err := p.GetCameraInfo(); err == nil {
		cameraInfo = info
	}

	taken := p.Date
	if !cameraInfo.DateTaken.IsZero() {
		taken = cameraInfo.DateTaken
	} else if d, err := p.GetDateTaken(); err == nil {
		taken = d
	}

	title := p.Title
	album := p.Album

	if p.Title == "" {
		title = "No title"
	}

	if p.Album == "" {
		title = "No Album"
	}

	return h.Div(
		h.Class("@container w-full relative font-bold outline outline-ctp-mocha-blue text-ctp-mocha-text photo-card p-3.5 animated-gradient rounded-2xl "+spanClass),
		h.Data("rating", strconv.Itoa(p.Rating)),
		h.Data("date", strconv.FormatInt(taken.Unix(), 10)),
		h.Data("description", p.Description),
		h.Span(
			h.Class("@max-xs:hidden absolute top-4 right-4 z-10 flex items-center leading-none font-normal whitespace-nowrap pointer-events-none"),
			h.Title(fmt.Sprintf("Rated %d out of 5", p.Rating)),
			ratingStars(p.Rating),
		),

		h.H1(h.Class("text-base w-1/2 p-1 m-1"), g.Text(title+" / "+album)),

		g.If(!taken.IsZero(),
			h.Span(
				h.Class("text-xs w-1/2 p-1 m-1 font-normal text-ctp-mocha-subtext0 pointer-events-none"),
				g.Text("Date taken: "+formatDate(taken)),
			),
		),

		h.Div(
			h.Class("relative"),
			h.Img(h.Class("rounded-4xl w-full p-4 drop-shadow-md "), g.Attr("loading", "lazy"), g.Attr("decoding", "async"), h.Src(src), h.Alt("")),
			cameraInfoLeft(cameraInfo),
			cameraInfoRight(cameraInfo),
		),

		// g.If(p.Album != "",
		// 	h.H1(h.Class("text-base w-1/2 p-1 m-1"), g.Text(p.Album)),
		// ),
		// g.If(p.Album == "",
		// 	h.H1(h.Class("text-base w-1/2 p-1 m-1"), g.Text("No album")),
		// ),
	)
}

func ratingStars(rating int) g.Node {
	if rating < 0 {
		rating = 0
	}
	if rating > 5 {
		rating = 5
	}

	stars := make([]g.Node, 0, 5)
	for i := range 5 {
		class := "text-ctp-mocha-surface2"
		if i >= 5-rating {
			class = "text-ctp-mocha-yellow"
		}
		stars = append(stars, h.SVG(
			h.Class("h-9 w-9 shrink-0 "+class),
			g.Attr("viewBox", "0 0 24 24"),
			g.Attr("fill", "currentColor"),
			g.El("path", g.Attr("d", "M12 2l2.9 6.26 6.6.6-5 4.35 1.5 6.45L12 16.9 5.99 19.66l1.5-6.45-5-4.35 6.6-.6z")),
		))
	}
	return g.Group(stars)
}

func formatDate(t time.Time) string {
	day := t.Day()
	suffix := "th"
	switch day % 100 {
	case 11, 12, 13:
	default:
		switch day % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("%s %d%s, %d", t.Format("January"), day, suffix, t.Year())
}

func cameraInfoLeft(info database.CameraInfo) g.Node {
	var lines []g.Node

	camera := info.Model
	if info.Make != "" {
		if camera != "" {
			camera = info.Make + " " + camera
		} else {
			camera = info.Make
		}
	}
	if camera != "" {
		lines = append(lines, h.Div(g.Text(camera)))
	}
	if info.LensModel != "" {
		lines = append(lines, h.Div(g.Text(info.LensModel)))
	}

	if len(lines) == 0 {
		return g.Group(nil)
	}

	return h.Div(
		h.Class("@max-lg:hidden absolute bottom-6 left-6 z-10 max-w-[calc(100%-3rem)] rounded-xl bg-ctp-mocha-crust/80 px-3 py-2 text-xs font-normal text-ctp-mocha-text text-left space-y-0.5 pointer-events-none"),
		g.Group(lines),
	)
}

func cameraInfoRight(info database.CameraInfo) g.Node {
	var settings []string
	if info.Aperture != "" {
		settings = append(settings, info.Aperture)
	}
	if info.ShutterSpeed != "" {
		settings = append(settings, info.ShutterSpeed)
	}
	if info.ISO != "" {
		settings = append(settings, "ISO "+info.ISO)
	}
	if info.FocalLength != "" {
		settings = append(settings, info.FocalLength)
	}
	// if info.ExposureCompensation != "" {
	// 	settings = append(settings, info.ExposureCompensation)
	// }
	// if info.ExposureProgram != "" {
	// 	settings = append(settings, info.ExposureProgram)
	// }
	// if info.MeteringMode != "" {
	// 	settings = append(settings, info.MeteringMode)
	// }
	// if info.Flash != "" {
	// 	settings = append(settings, info.Flash)
	// }

	if len(settings) == 0 {
		return g.Group(nil)
	}

	return h.Div(
		h.Class("absolute bottom-6 right-6 z-10 max-w-[calc(100%-3rem)] rounded-xl bg-ctp-mocha-crust/80 px-3 py-2 text-xs font-normal text-ctp-mocha-text text-right pointer-events-none"),
		g.Text(strings.Join(settings, " · ")),
	)
}
