package templates

import (
	"log"
	"math/rand/v2"

	"github.com/wirelesschipmunk/Portfolio/app/database"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func Home(photos []database.Photo) g.Node {
	randomPhotos := RandomVerticalFiveStarPhotos(photos)

	return h.Doctype(
		h.HTML(
			h.Lang("en"),
			h.Head(
				h.Meta(h.Charset("utf-8")),
				h.Meta(h.Name("viewport"), h.Content("width=device-width, initial-scale=1")),
				h.Link(h.Rel("stylesheet"), h.Href(assetURL("/static/tailwind.css"))),
				h.Script(h.Src(assetURL("/static/tilt.js")), h.Defer()),
			),
			h.Body(
				h.Class("animated-gradient min-h-screen font-mono subpixel-antialiased text-ctp-mocha-text"),
				Navbar("/"),
				h.Div(
					h.Class("mx-auto w-full p-4 text-left"),

					Card(h.H1(h.Class("text-2xl"), g.Text("Isaac Thomas"))),

					// infoNode(
					// 		h.Div(
					// 			h.Class("flex flex-row content-center items-center justify-center"),
					// 			h.A(h.Class("p-1 m-1 font-bold"), g.Text("cli:")),
					// 			charmLink("https://github.com/charmbracelet/bubbletea", "bubbletea"),
					// 			charmLink("https://github.com/charmbracelet/bubbles", "bubbles"),
					// 			charmLink("https://github.com/charmbracelet/lipgloss", "lipgloss"),
					// 			h.A(h.Class("p-1 m-1 font-bold"), g.Text("app:")),
					// 			catppuccinLink("https://github.com/catppuccin/catppuccin", "catppuccin"),
					// 			tailwindLink("https://github.com/tailwindlabs/tailwindcss", "tailwindcss"),
					// 			githubLink("https://github.com/maragudk/gomponents", "gomponents"),
					// 		),
					// ),

					h.Hr(h.Class("mx-auto border-ctp-mocha-blue my-4")),

					// h.A(h.Class("text-base"), g.Text("I'm a 16 year old software developer and photographer from Colorado")),
					//
					// h.Hr(h.Class("mx-auto border-ctp-mocha-blue my-4")),

					h.A(h.Class("text-lg"), g.Text("I'm a 16 year old software developer and photographer from Colorado -- here's what I've done: ")),

					h.Hr(h.Class("mx-auto border-ctp-mocha-blue my-4")),

					h.Div(
						h.Class("mx-auto flex flex-col 2xl:flex-row content-center justify-center gap-4"),
						Card(
								h.Div(
									h.Class("w-full"),
									h.H1(h.Class("text-xl font-bold p-1 m-1"), g.Text("FRC")),
									h.H3(h.Class("text-base p-1 m-1"), g.Text("I am a student member of 1619, Up a Creek Robotics, and have been for three years")),

									h.Hr(h.Class("mx-auto border-ctp-mocha-blue my-4")),

									h.Div(
											h.Class("flex w-full max-h-max gap-4"),

									h.Div(
										h.Class("flex flex-col w-1/2 gap-4"),
										Card(
											h.Div(
												h.Img(h.Class("rounded-xl w-full drop-shadow-md"), h.Src(assetURL("/static/photos/2025robotnobg.png")), h.Alt("")),
												info("Our team's 2025 Reefscape robot, Daedalus"),
											),
										),

										h.Div(
											h.Class("flex w-full max-h-max gap-4"),
											Card(h.Img(h.Class("rounded-xl w-full drop-shadow-md"), h.Src(assetURL("/static/photos/reefscapelogo.jpg")), h.Alt(""))),
											Card(h.Img(h.Class("rounded-xl w-full drop-shadow-md"), h.Src(assetURL("/static/photos/rebuiltlogo.jpg")), h.Alt(""))),
										),
									),

									Card(
										h.Div(
											h.Img(h.Class("rounded-xl w-full drop-shadow-md"), h.Src(assetURL("/static/photos/2026robotnobg.png")), h.Alt("")),
											info("Our team's 2026 Rebuilt robot, Janus"),
										),
									),

								),

								h.Hr(h.Class("mx-auto border-ctp-mocha-blue my-4")),

								h.Div(
									h.Class("flex w-full max-h-max items-center justify-between"),

									h.Div(
										h.Class("flex w-fit max-h-max items-center"),
										h.H3(h.Class("text-lg font-bold p-1 m-1"), g.Text("What I do on the team:")),
										h.H3(h.Class("text-lg p-1 m-1"), g.Text("Software, CAD, Systems, and Drive Team")),
									),

									h.Div(
										h.Class("text-lg font-bold p-1 m-1"),
										link("https://team1619.org", "team1619.org"),
									),
								),
							),
						),
						Card(
							h.Div(
								h.Class("w-full"),
								h.H1(h.Class("text-xl font-bold p-1 m-1"), g.Text("Photography")),
								h.H3(h.Class("text-base p-1 m-1"), g.Text("I have taken thousands of photos, in many US states, and multiple countries in Europe")),

								h.Hr(h.Class("mx-auto border-ctp-mocha-blue my-4")),

								h.Div(
									h.Class("flex w-full max-h-max gap-4"),

									g.Iff(len(randomPhotos) > 0, func() g.Node { return photoCard(randomPhotos[0]) }),
									g.Iff(len(randomPhotos) > 1, func() g.Node { return photoCard(randomPhotos[1]) }),
								),

								h.Hr(h.Class("mx-auto border-ctp-mocha-blue my-4")),

								h.Div(
									h.Class("flex w-full max-h-max items-center justify-between"),

									h.Div(
										h.Class("flex w-fit max-h-max items-center"),
										h.H3(h.Class("text-lg font-bold p-1 m-1"), g.Text("My camera:")),
										h.H3(h.Class("text-lg p-1 m-1"), g.Text("Fujifilm X-T2")),
									),

									h.Div(
										h.Class("text-lg font-bold p-1 m-1"),
										link("photos", "More photos >>"),
									),
								),
							),
						),
						Card(
							h.Div(
								h.Class("w-full"),
								h.H1(h.Class("text-xl font-bold p-1 m-1"), g.Text("Programming")),
								h.H3(h.Class("text-base p-1 m-1"), g.Text("Ever since I started learning programming in 2023, I have made many personal projects, and even programmed real robots")),

								h.Hr(h.Class("mx-auto border-ctp-mocha-blue my-4")),

								VideoCard("/static/videos/2025auto.mp4", "One of our 2025 robot's first four piece autonomous routines, which I helped program and test."),

								h.Hr(h.Class("mx-auto border-ctp-mocha-blue my-4")),

								h.Div(
									h.Class("flex w-full max-h-max"),

									h.Div(
										h.H1(h.Class("text-xl font-bold p-1 m-1"), g.Text("Other projects")),
										githubLink("https://github.com/wirelesschipmunk/Wave-Function-Collapse", "wfc - wave function collape procedural generation algorithm in godot"),
										githubLink("https://github.com/wirelesschipmunk/gowordle", "gowordle - wordle in the terminal using the golang charm.sh libraries"),
										githubLink("https://github.com/wirelesschipmunk/gotype", "gotype - monkeytype inspired typing test in the terminal using golang charm.sh libraries"),
										githubLink("https://github.com/wirelesschipmunk/Portfolio", "Portfolio - this portfolio!"),
									),

									h.Div(
										h.H1(h.Class("text-xl font-bold p-1 m-1"), g.Text("Favorite technologies")),
										charmLink("https://github.com/charmbracelet/bubbletea", "bubbletea"),
										charmLink("https://github.com/charmbracelet/bubbles", "bubbles"),
										charmLink("https://github.com/charmbracelet/lipgloss", "lipgloss"),
										catppuccinLink("https://github.com/catppuccin/catppuccin", "catppuccin"),
										godotLink("https://github.com/godotengine/godot", "godot"),
										tailwindLink("https://github.com/tailwindlabs/tailwindcss", "tailwindcss"),
										githubLink("https://github.com/maragudk/gomponents", "gomponents"),
									),
								),
							),
						),
					),
				),
			),
		),
	)
}

func RandomVerticalFiveStarPhotos(photos []database.Photo) []database.Photo {
	verticalFiveStar := make([]database.Photo, 0)
	for _, p := range photos {
		if p.Rating != 5 {
			continue
		}
		width, height, err := p.GetResolution()
		if err != nil {
			log.Printf("photo %q (%s): failed to read resolution: %v", p.Title, p.Filename, err)
			continue
		}
		if height > width {
			verticalFiveStar = append(verticalFiveStar, p)
		}
	}

	rand.Shuffle(len(verticalFiveStar), func(i, j int) {
		verticalFiveStar[i], verticalFiveStar[j] = verticalFiveStar[j], verticalFiveStar[i]
	})

	if len(verticalFiveStar) > 2 {
		verticalFiveStar = verticalFiveStar[:2]
	}
	return verticalFiveStar
}

func Card(content g.Node) g.Node {
	return h.Div(
		h.Class("relative flex-1 min-w-0 h-fit outline outline-ctp-mocha-blue text-ctp-mocha-text photo-card p-3.5 animated-gradient rounded-2xl"),
		content,
	)
}

func VideoCard(src string, caption string) g.Node {
	return Card(
		h.Div(
			h.Video(
				h.Class("w-full rounded-2xl"),
				// h.Controls(),
				h.Preload("metadata"),
				h.PlaysInline(),
				h.Width("1280"),
				h.Height("720"),
				h.Source(h.Src(src), h.Type("video/mp4")),
				h.AutoPlay(),
				h.Loop(),
				h.Muted(),
				g.Text("Your browser does not support video."),
			),
			info(caption),
		),
	)
}

func info(str string) g.Node {
	return h.Div(
		h.Class("absolute bottom-6 left-6 z-10 max-w-[calc(100%-3rem)] rounded-xl bg-ctp-mocha-crust/80 px-3 py-2 text-xs font-normal text-ctp-mocha-text text-left space-y-0.5 pointer-events-none"),
		h.Span(g.Text(str)),
	)
}

func infoNode(node g.Node) g.Node {
	return h.Div(
		h.Class("absolute bottom-1 left-1 z-10 max-w-1/4 rounded-xl bg-ctp-mocha-crust/80 px-3 py-2 text-xs font-normal text-ctp-mocha-text text-left space-y-0.5"),
		node,
	)
}

func link(href, label string) g.Node {
	class := "p-1 m-1 text-ctp-mocha-yellow hover:text-ctp-mocha-blue"

	return h.A(
		h.Href(href),
		h.Class(class),
		g.Text(label),
	)
}

func iconLink(href, label string, icon g.Node) g.Node {
	class := "inline-flex items-center gap-2 p-1 m-1 text-ctp-mocha-yellow hover:text-ctp-mocha-blue"

	return h.A(
		h.Href(href),
		h.Class(class),
		icon,
		g.Text(label),
	)
}

func githubLink(href, label string) g.Node {
	return iconLink(href, label, githubIcon())
}

func charmLink(href, label string) g.Node {
	return iconLink(href, label, charmIcon())
}

func tailwindLink(href, label string) g.Node {
	return iconLink(href, label, tailwindIcon())
}

func godotLink(href, label string) g.Node {
	return iconLink(href, label, godotIcon())
}

func catppuccinLink(href, label string) g.Node {
	return iconLink(href, label, catppuccinIcon())
}

func iconSVG(viewBox, path string) g.Node {
	return h.SVG(
		h.Class("h-5 w-5 shrink-0"),
		g.Attr("viewBox", viewBox),
		g.Attr("fill", "currentColor"),
		g.Attr("aria-hidden", "true"),
		g.El("path", g.Attr("d", path)),
	)
}

func githubIcon() g.Node {
	return iconSVG("0 0 16 16", `M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.013 8.013 0 0016 8c0-4.42-3.58-8-8-8z`)
}

func charmIcon() g.Node {
	return h.SVG(
		h.Class("h-5 w-5 shrink-0"),
		g.Attr("viewBox", "0 0 32 32"),
		g.Attr("aria-hidden", "true"),
		g.El("rect", g.Attr("width", "32"), g.Attr("height", "32"), g.Attr("rx", "8"), g.Attr("fill", "#6B51FF")),
		g.El("path", g.Attr("d", "M15.5 4.5L18.6 11.6L26.2 12.3L20.4 17.3L22.2 24.8L15.5 21L8.8 24.8L10.6 17.3L4.8 12.3L12.4 11.6Z"), g.Attr("fill", "#D9F99D"), g.Attr("stroke", "#D9F99D"), g.Attr("stroke-width", "2"), g.Attr("stroke-linejoin", "round")),
		g.El("path", g.Attr("d", "M12.4 14.6v3.2M18.6 14.6v3.2"), g.Attr("stroke", "#220F41"), g.Attr("stroke-width", "1.7"), g.Attr("stroke-linecap", "round")),
		g.El("path", g.Attr("d", "M14.1 19.7c.6.9 2.2.9 2.8 0"), g.Attr("fill", "none"), g.Attr("stroke", "#220F41"), g.Attr("stroke-width", "1.4"), g.Attr("stroke-linecap", "round")),
		g.El("circle", g.Attr("cx", "10.5"), g.Attr("cy", "18.6"), g.Attr("r", "0.9"), g.Attr("fill", "#FF8DE0")),
		g.El("circle", g.Attr("cx", "20.5"), g.Attr("cy", "18.6"), g.Attr("r", "0.9"), g.Attr("fill", "#FF8DE0")),
		g.El("path", g.Attr("d", "M26.5 4.8l.8 2.2 2.2.8-2.2.8-.8 2.2-.8-2.2-2.2-.8 2.2-.8z"), g.Attr("fill", "#FFFDF5")),
		g.El("path", g.Attr("d", "M27 20.5l.6 1.6 1.6.6-1.6.6-.6 1.6-.6-1.6-1.6-.6 1.6-.6z"), g.Attr("fill", "#FFFDF5")),
	)
}

func tailwindIcon() g.Node {
	return iconSVG("0 0 24 24", `M12.001 4.8c-3.2 0-5.2 1.6-6 4.8 1.2-1.6 2.6-2.2 4.2-1.8.913.228 1.565.89 2.288 1.624C13.666 10.618 15.027 12 18.001 12c3.2 0 5.2-1.6 6-4.8-1.2 1.6-2.6 2.2-4.2 1.8-.913-.228-1.565-.89-2.288-1.624C16.337 6.182 14.976 4.8 12.001 4.8zM6.001 12c-3.2 0-5.2 1.6-6 4.8 1.2-1.6 2.6-2.2 4.2-1.8.913.228 1.565.89 2.288 1.624 1.177 1.194 2.538 2.576 5.512 2.576 3.2 0 5.2-1.6 6-4.8-1.2 1.6-2.6 2.2-4.2 1.8-.913-.228-1.565-.89-2.288-1.624C10.337 13.382 8.976 12 6.001 12z`)
}

func godotIcon() g.Node {
	return iconSVG("0 0 24 24", `M9.5598.683c-1.096.244-2.1812.5831-3.1983 1.0951.023.8981.081 1.7582.199 2.6323-.395.253-.81.47-1.178.766-.375.288-.7581.564-1.0971.9011-.6781-.448-1.3962-.869-2.1352-1.2411C1.3532 5.6934.608 6.6186 0 7.6546c.458.7411.936 1.4352 1.4521 2.0942h.014v6.3565c.012 0 .023 0 .035.003l3.8963.376c.204.02.364.184.378.3891l.12 1.7201 3.3994.242.234-1.587c.03-.206.207-.358.415-.358h4.1114c.208 0 .385.152.415.358l.234 1.587 3.3993-.242.12-1.72a.4196.4196 0 01.378-.3891l3.8954-.376c.012 0 .023-.003.035-.003v-.5071h.002V9.7498h.014c.516-.659.994-1.3531 1.4521-2.0942-.608-1.036-1.3541-1.9611-2.1512-2.8192-.739.372-1.4571.793-2.1352 1.2411-.339-.337-.721-.613-1.096-.901-.369-.296-.7841-.5131-1.1781-.7661.117-.8741.175-1.7342.199-2.6323-1.0171-.512-2.1012-.851-3.1983-1.095-.438.736-.838 1.533-1.1871 2.3121-.414-.069-.829-.094-1.2461-.099h-.016c-.417.005-.832.03-1.2461.099-.349-.779-.749-1.576-1.1881-2.3121l.001-.001zM6.4765 9.9889c1.2971 0 2.3492 1.0511 2.3492 2.3482s-1.052 2.3482-2.3492 2.3482c-1.296 0-2.3482-1.051-2.3482-2.3482 0-1.297 1.0511-2.3482 2.3482-2.3482zm11.049 0c1.296 0 2.3482 1.0511 2.3482 2.3482s-1.0511 2.3482-2.3482 2.3482-2.3492-1.051-2.3492-2.3482c0-1.297 1.051-2.3482 2.3492-2.3482zm-10.824.9301c-.861 0-1.559.698-1.559 1.5591s.698 1.5582 1.559 1.5582c.8611 0 1.5592-.698 1.5592-1.5582 0-.86-.697-1.559-1.5591-1.559zm10.598 0c-.8611 0-1.5582.698-1.5582 1.5591s.697 1.5582 1.5581 1.5582c.8611 0 1.5592-.698 1.5592-1.5582 0-.86-.697-1.559-1.5592-1.559zm-5.2985.453c.417 0 .757.308.757.6871v2.1622c0 .379-.339.687-.757.687s-.756-.308-.756-.687V12.059c0-.379.339-.687.756-.687zM1.4601 16.9464c.002.377.006.789.006.871 0 3.7014 4.6944 5.4795 10.5269 5.5005h.014c5.8325-.02 10.5259-1.7991 10.5259-5.5004 0-.084.005-.495.007-.871l-3.5023.338-.121 1.729a.421.421 0 01-.389.3901l-4.1814.296a.4203.4203 0 01-.415-.358l-.238-1.6141h-3.3863l-.238 1.6141a.4192.4192 0 01-.4451.357l-4.1513-.296c-.208-.015-.375-.181-.389-.389l-.12-1.7292-3.5044-.337z`)
}

func catppuccinIcon() g.Node {
	return h.SVG(
		h.Class("h-5 w-5 shrink-0"),
		g.Attr("viewBox", "0 0 1042 1042"),
		g.Attr("aria-hidden", "true"),
		g.El("path", g.Attr("fill", "currentColor"), g.Attr("d", `M269.674,977.131C277.459,917.643 288.971,865.594 304.253,820.942C230.693,783.22 176.311,719.788 163.638,628.187C152.587,548.35 170.863,455.283 218.463,389.317C206.77,345.051 190.821,259.827 202.438,211.44C205.5,198.683 217.086,190.138 230.218,190.947C292.238,194.792 342.533,219.1 383.109,266.19C459.454,237.793 556.31,238.25 619.339,256.653C652.324,210.83 691.445,186.095 743.348,173.414C755.547,170.423 767.822,175.993 773.592,187.117C796.857,232.01 799.322,295.076 787.46,347.476C937.257,492.043 898.963,702.56 732.756,802.631C744.947,862.032 751.721,923.505 753.048,987.084C683.119,1022.01 604.253,1041.67 520.833,1041.67C429.796,1041.67 344.182,1018.26 269.674,977.131Z`)),
		g.El("path", g.Attr("fill", "var(--color-ctp-mocha-base)"), g.Attr("d", `M694.109,394.75C729.358,392.628 759.725,416.083 769.077,448.295C770.011,451.53 768.71,454.81 765.801,456.489C762.878,458.167 759.297,457.695 756.893,455.299C741.221,439.704 719.486,430.594 696.267,431.784C673.247,432.959 653.349,443.991 640.232,460.563C638.273,463.05 634.967,463.828 632.059,462.47C629.15,461.113 627.575,458.061 628.095,454.825C633.191,422.918 659.41,396.84 694.109,394.75ZM465.102,400.273C485.122,399.037 503.872,405.492 518.949,417.166C534.162,428.945 545.672,445.991 551.03,465.644C552.101,469.612 550.57,473.641 547.219,475.67C543.867,477.684 539.764,477.058 537.025,474.144C519.071,455.085 494.168,443.899 467.566,445.258C441.348,446.601 418.695,459.922 403.849,479.912C401.583,482.994 397.864,483.895 394.573,482.216C391.283,480.538 389.431,476.799 389.997,472.953C392.828,453.635 401.72,436.134 414.7,423.162C427.787,410.086 445.235,401.509 465.102,400.273ZM616.325,520.594C627.084,519.907 637.523,519.236 647.609,518.609C650.946,518.411 654.192,521.158 655.859,525.552C657.528,529.947 657.191,534.738 655.048,537.988C641.626,558.345 633.053,568.446 623.121,569.682C612.88,570.949 600.82,562.708 579.055,545.527C575.136,542.459 572.947,537.118 573.437,531.885C573.896,526.636 577.004,523.096 581.274,522.82C593.366,522.042 605.059,521.31 616.325,520.594ZM623.304,594.31C625.844,590.892 629.809,590.175 633.191,592.48C643.921,599.895 653.211,602.52 661.156,600.735C668.931,598.965 677.257,597.256 683.808,587.017C694.017,571.086 696.848,581.157 691.691,593.96C688.507,601.819 682.476,611.02 674.058,617.123C665.426,623.364 653.961,626.584 639.85,621.656C634.937,619.946 629.993,621.076 625.768,624.89C615.942,633.756 604.034,638.715 591.667,638.914C578.733,639.127 564.958,634.198 552.438,622.876C538.556,610.318 538.632,596.523 561.192,610.47C574.402,618.68 585.896,616.284 595.937,614.346C605.718,612.423 614.809,605.74 623.304,594.31Z`)),
		g.El("path", g.Attr("fill", "var(--color-ctp-mocha-red)"), g.Attr("d", `M616.661,875.066C606.238,896.597 580.891,913.993 558.973,915.777C556.585,915.961 554.443,914.847 553.249,912.772C535.801,882.467 533.903,849.11 539.703,821.064C540.055,819.37 540.989,818.042 542.474,817.141C543.973,816.241 545.58,816.013 547.249,816.485C576.835,824.772 599.227,835.376 614.427,848.301C624.957,834.476 639.483,824.909 658.018,819.629C661.186,818.729 664.492,820.53 665.456,823.658C672.237,845.845 674.073,869.664 668.273,891.134C667.43,894.246 663.344,896.75 659.395,895.712C644.028,891.699 628.125,884.008 616.661,875.066Z`)),
	)
}
