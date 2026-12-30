// SPDX-License-Identifier: Apache-2.0

// Command i18n runs the sample of the translation guide: words from PO
// files, Fish's own words and the reading direction following the
// user's language, and plural forms.
//
//	go run ./i18n            # the system's language
//	LANGUAGE=zh_TW go run ./i18n
package main

import (
	"log"
	"os"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/examples/docs/i18n/locales"
	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishapp"
	"github.com/Poseidoncode/fish/i18n"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Fish i18n"), app.Size(unit.Dp(640), unit.Dp(420)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := fish.NewTheme()
	var save widget.Clickable
	n, name := 3, "Ada"

	tr := i18n.NewBundle("en") // the language the code is written in
	tr.LoadFS(locales.FS, ".")
	tr.SetLanguage(fishapp.Languages()...) // the user's language, if loaded
	th.Strings = tr.FishStrings()          // Fish's own words follow
	th.RTL = tr.RTL()                      // Arabic, Hebrew, Persian, Urdu

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
				return fish.Column(gtx, fish.S4,
					fish.Button(th, &save, tr.T("Save")).Layout,
					fish.Text(th, fish.Body, tr.N("%d file", "%d files", n)).Layout,
					fish.Text(th, fish.Body, tr.Tf("Hello, %s", name)).Layout,
					fish.Text(th, fish.Body, tr.C("door", "Open")).Layout, // the same English with another meaning
				)
			})
			e.Frame(gtx.Ops)
		}
	}
}
