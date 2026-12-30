// SPDX-License-Identifier: Apache-2.0

// Command theming is the cookbook recipe for a theme of your own: the
// theme comes from code exported by the gallery's theme editor, the user
// switches dark mode, accent and contrast while the program runs, and
// one part of the window is restyled with Override. See
// docs/cookbook/theming.md.
//
//	go run ./examples/cookbook/theming
package main

import (
	"log"
	"os"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Theming"), app.Size(unit.Dp(720), unit.Dp(720)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := newTheme()
	ui := newUI(th)
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, ui.Layout)
			e.Frame(gtx.Ops)
		}
	}
}

// newTheme returns the theme made in the Fish gallery's theme editor.
// Paste the editor's code over it to use your own.
func newTheme() *fish.Theme {
	th := fish.NewTheme(
		fish.WithDark(false),
		fish.WithAccent(fish.Emerald),
	)
	th.Radius = fish.Radii{Sm: 9, Md: 12, Lg: 18, XL: 24}
	for i := range th.Type {
		th.Type[i].Size *= 1.05
	}
	return th
}

type ui struct {
	th             *fish.Theme
	dark, contrast widget.Bool
	accents        []widget.Bool
	accent         int
	save, del      widget.Clickable
	name           widget.Editor
	list           widget.List
	// danger restyles the danger zone: red buttons with square corners.
	danger fish.Tweak
}

func newUI(th *fish.Theme) *ui {
	u := &ui{th: th}
	u.list.Axis = layout.Vertical
	u.name.SingleLine = true
	u.dark.Value = th.Dark()
	u.accents = make([]widget.Bool, len(fish.Accents))
	for i, a := range fish.Accents {
		if a.Accent == fish.Emerald {
			u.accent = i
		}
	}
	u.danger = fish.Tweaks(fish.PrimaryColor(fish.RGB(0xdc2626)), fish.Rounded(4))
	return u
}

func (u *ui) Layout(gtx layout.Context) layout.Dimensions {
	// Gio leaves the window clear; paint the theme's background first.
	paint.Fill(gtx.Ops, u.th.Scheme.Background)
	th := u.th
	// Changes to the theme apply to the whole window from this frame on.
	if u.dark.Update(gtx) {
		th.SetDark(u.dark.Value)
	}
	if u.contrast.Update(gtx) {
		th.SetHighContrast(u.contrast.Value)
	}
	for i := range u.accents {
		if u.accents[i].Update(gtx) && u.accents[i].Value && i != u.accent {
			u.accent = i
			th.SetAccent(fish.Accents[i].Accent)
		}
	}
	for i := range u.accents {
		u.accents[i].Value = i == u.accent // the chips act as one choice
	}
	return fish.List(th, &u.list).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		return layout.UniformInset(fish.S6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fish.Column(gtx, fish.S5,
				fish.Text(th, fish.Title, "Appearance").Layout,
				fish.Switch(th, &u.dark, "Dark mode").Layout,
				fish.Switch(th, &u.contrast, "High contrast").Layout,
				func(gtx layout.Context) layout.Dimensions {
					return fish.WrapFunc(gtx, fish.S2, len(u.accents), func(gtx layout.Context, i int) (layout.Dimensions, bool) {
						return fish.Chip(th, &u.accents[i], fish.Accents[i].Name).Layout(gtx), true
					})
				},
				func(gtx layout.Context) layout.Dimensions {
					return fish.Card(th).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return fish.Column(gtx, fish.S4,
							fish.Text(th, fish.Heading, "Profile").Layout,
							fish.TextField(th, &u.name, "Display name", "Ada").Layout,
							func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = 0
								return fish.Button(th, &u.save, "Save").Layout(gtx)
							},
						)
					})
				},
				// Override restyles only what it draws, like a CSS class.
				func(gtx layout.Context) layout.Dimensions {
					return th.Override(gtx, u.dangerZone, u.danger)
				},
			)
		})
	})
}

func (u *ui) dangerZone(gtx layout.Context) layout.Dimensions {
	th := u.th
	return fish.Card(th).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return fish.Column(gtx, fish.S4,
			fish.Text(th, fish.Heading, "Danger zone").Layout,
			fish.Text(th, fish.Body, "Deleting the account removes all of its data.").Muted().Layout,
			func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = 0
				return fish.Button(th, &u.del, "Delete account").Layout(gtx)
			},
		)
	})
}
