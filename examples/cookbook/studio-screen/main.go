// SPDX-License-Identifier: Apache-2.0

// Command studio-screen shows a screen laid out in Fish Studio.
// settings.go is the file Studio wrote, with a few lines written by hand
// that Studio keeps when it opens and saves the file again; this file
// holds the rest of the program, which Studio never touches.
package main

import (
	"log"
	"os"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Settings"), app.Size(unit.Dp(720), unit.Dp(860)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := fish.NewTheme()
	s := NewSettings(th)
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, s.update)
			e.Frame(gtx.Ops)
		}
	}
}

// update handles the buttons, then draws the screen.
func (s *Settings) update(gtx layout.Context) layout.Dimensions {
	if s.save.Clicked(gtx) {
		s.status = "Saved " + s.displayName.Editor.Text()
	}
	if s.revert.Clicked(gtx) {
		s.displayName.Editor.SetText("")
		s.email.Editor.SetText("")
		s.status = "Reverted"
	}
	return s.Layout(gtx)
}
