// SPDX-License-Identifier: Apache-2.0

// Command tutorial is the focus timer that the tutorial builds, from an
// empty folder to a release: a timer with a length to pick, dark mode,
// a notification when the time is up, and Chinese.
package main

import (
	"embed"
	"log"
	"os"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/fonts"
	"github.com/Poseidoncode/fish/fishapp"
	"github.com/Poseidoncode/fish/i18n"
)

//go:embed locales/*.po
var locales embed.FS

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Focus timer"), app.Size(unit.Dp(420), unit.Dp(520)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	tr := i18n.NewBundle("en")
	tr.LoadFS(locales, "locales")
	lang := tr.SetLanguage(fishapp.Languages()...)
	th := fish.NewTheme()
	th.Strings = tr.FishStrings()
	// Chinese, Japanese and Korean need one of the system's fonts.
	if path := fonts.ForLanguage(lang); path != "" {
		if faces, err := fonts.LoadOne(path, "Fallback"); err == nil {
			th.AddFallbackFonts(faces...)
		}
	}

	u := newUI(th, tr)
	u.done = func() {
		fishapp.Notify("Focus timer", tr.T("Focus timer"), tr.T("Time for a break."))
	}

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, u.Layout)
			e.Frame(gtx.Ops)
		}
	}
}
