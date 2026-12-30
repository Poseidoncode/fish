// SPDX-License-Identifier: Apache-2.0

// Command hello is the smallest fish program: a card with a text field, a
// switch and a button.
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
		w.Option(app.Title("Hello, Fish"), app.Size(unit.Dp(520), unit.Dp(420)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := fish.NewTheme()
	var (
		ops     op.Ops
		name    = widget.Editor{SingleLine: true, Submit: true}
		dark    widget.Bool
		greet   widget.Clickable
		toaster fish.Toaster
	)
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			if dark.Update(gtx) {
				th.SetDark(dark.Value)
			}
			if greet.Clicked(gtx) {
				toaster.Push(fish.Positive, "Hello, "+name.Text()+"!", "Nice to meet you.")
			}
			th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
				paint.Fill(gtx.Ops, th.Scheme.Background)
				layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Max.X = gtx.Dp(400)
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return fish.Card(th).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return fish.Column(gtx, fish.S4,
							fish.Text(th, fish.Heading, "Welcome").Layout,
							fish.TextField(th, &name, "Your name", "Ada").Layout,
							fish.Switch(th, &dark, "Dark mode").Layout,
							func(gtx layout.Context) layout.Dimensions {
								b := fish.Button(th, &greet, "Say hello")
								b.FullWidth = true
								return b.Layout(gtx)
							},
						)
					})
				})
				fish.Toasts(th, &toaster).Layout(gtx)
				return layout.Dimensions{Size: gtx.Constraints.Max}
			})
			e.Frame(gtx.Ops)
		}
	}
}
