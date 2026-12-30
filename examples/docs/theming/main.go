// SPDX-License-Identifier: Apache-2.0

// Command theming runs the samples of the theming guide: a theme made
// with options, changed while the program runs, a brand accent, a
// custom surface, restyled areas and a CJK font loaded in the
// background.
//
//	go run ./theming
//	go run ./theming -zh     # Fish's own words and the guide's labels in Chinese
package main

import (
	"flag"
	"image"
	"log"
	"os"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/fonts"
)

func main() {
	zh := flag.Bool("zh", false, "use Chinese")
	flag.Parse()
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Fish theming"), app.Size(unit.Dp(900), unit.Dp(640)))
		if err := run(w, *zh); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window, zh bool) error {
	// Options when the theme is made.
	th := fish.NewTheme(
		fish.WithDark(true),           // dark scheme
		fish.WithAccent(fish.Emerald), // accent for primary actions and focus
		fish.WithHighContrast(false),
		fish.WithStrings(fish.ChineseStrings),
	)
	if !zh {
		th.Strings = fish.EnglishStrings
	}

	// A CJK font is large; load it in the background.
	cjk := make(chan []font.FontFace, 1)
	go func() {
		path := fonts.FindCJK() // searches the system
		faces, err := fonts.LoadOne(path, "CJK")
		if err == nil {
			cjk <- faces
			w.Invalidate()
		}
	}()

	var dark, rose, brandBtn, contrast, chinese widget.Clickable
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			// In the frame loop:
			select {
			case faces := <-cjk:
				th.AddFallbackFonts(faces...)
			default:
			}
			if dark.Clicked(gtx) {
				th.SetDark(!th.Dark())
			}
			if rose.Clicked(gtx) {
				th.SetAccent(fish.Rose)
			}
			if contrast.Clicked(gtx) {
				th.SetHighContrast(true)
			}
			if chinese.Clicked(gtx) {
				th.Strings = fish.ChineseStrings // language of Fish's own words
			}
			if brandBtn.Clicked(gtx) {
				setBrand(th)
			}
			th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
				return fish.Column(gtx, fish.S4,
					func(gtx layout.Context) layout.Dimensions {
						return fish.Row(gtx, layout.Middle, fish.S2,
							fish.Button(th, &dark, "Dark").Layout,
							fish.Button(th, &rose, "Rose").Layout,
							fish.Button(th, &brandBtn, "Brand").Layout,
							fish.Button(th, &contrast, "High contrast").Layout,
							fish.Button(th, &chinese, "中文").Layout,
						)
					},
					func(gtx layout.Context) layout.Dimensions { return surface(gtx, th) },
					func(gtx layout.Context) layout.Dimensions { return dangerZone(gtx, th, zh) },
				)
			})
			e.Frame(gtx.Ops)
		}
	}
}

// setBrand gives the theme a brand color, one shade per scheme.
func setBrand(th *fish.Theme) {
	brand := fish.Accent{Light: fish.RGB(0x0f766e), Dark: fish.RGB(0x14b8a6)}
	th.SetAccent(brand)
}

// surface draws with the theme's colors, as a custom widget does.
func surface(gtx layout.Context, th *fish.Theme) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(80))
	paint.FillShape(gtx.Ops, th.Scheme.Surface, clip.Rect{Max: size}.Op())
	return layout.Dimensions{Size: size}
}

var del widget.Clickable

// dangerZone restyles a button and a section.
func dangerZone(gtx layout.Context, th *fish.Theme, zh bool) layout.Dimensions {
	sidebar := func(gtx layout.Context) layout.Dimensions {
		return fish.Text(th, fish.Body, "Sidebar").Layout(gtx)
	}
	danger := fish.Tweaks(fish.PrimaryColor(fish.RGB(0xdc2626)), fish.Rounded(0))
	if zh {
		return fish.Column(gtx, fish.S2,
			func(gtx layout.Context) layout.Dimensions {
				return th.Override(gtx, fish.Button(th, &del, "刪除").Layout, danger)
			},
			func(gtx layout.Context) layout.Dimensions {
				return th.Override(gtx, sidebar, fish.DarkMode(true), fish.Dense())
			},
		)
	}
	return fish.Column(gtx, fish.S2,
		func(gtx layout.Context) layout.Dimensions {
			return th.Override(gtx, fish.Button(th, &del, "Delete").Layout, danger)
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.Override(gtx, sidebar, fish.DarkMode(true), fish.Dense())
		},
	)
}
