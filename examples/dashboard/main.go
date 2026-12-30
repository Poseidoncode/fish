// SPDX-License-Identifier: Apache-2.0

// Command dashboard is a small customer management tool built only from
// Fish's public API: a sidebar that adapts to the window, a searchable
// and sortable table of 100,000 customers, a validated form, settings for
// theme, accent and language, dialogs, notifications and CSV export.
//
//	go run ./examples/dashboard
//	go run ./examples/dashboard -dark -lang zh
//	go run ./examples/dashboard -cjk /path/to/NotoSansTC.ttf
package main

import (
	"flag"
	"log"
	"os"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/examples/dashboard/dash"
	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/files"
	"github.com/Poseidoncode/fish/fish/fonts"
)

func main() {
	dark := flag.Bool("dark", false, "start in dark mode")
	lang := flag.String("lang", "en", "language: en or zh")
	cjk := flag.String("cjk", "", "path of a font for Chinese/Japanese/Korean text (default: search the system)")
	flag.Parse()

	go func() {
		w := new(app.Window)
		w.Option(app.Title("Fish Dashboard"), app.Size(unit.Dp(1280), unit.Dp(820)), app.MinSize(unit.Dp(400), unit.Dp(560)))
		if err := run(w, *dark, *lang, *cjk); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window, dark bool, lang, cjkPath string) error {
	th := fish.NewTheme(fish.WithDark(dark))
	d := dash.New(th)
	if lang == "zh" {
		d.SetLanguage(dash.Chinese)
	}
	dialogs := files.New(w)
	d.Files = dialogs
	// A CJK font takes tens of megabytes and a moment to parse, so the
	// window opens first and the font is added when it is ready.
	cjk := make(chan []font.FontFace, 1)
	go func() {
		if cjkPath == "" {
			cjkPath = fonts.FindCJK()
		}
		if cjkPath == "" {
			return
		}
		faces, err := fonts.LoadOne(cjkPath, "CJK")
		if err != nil {
			log.Printf("dashboard: %v", err)
			return
		}
		cjk <- faces
		w.Invalidate()
	}()
	var ops op.Ops
	for {
		e := w.Event()
		dialogs.ListenEvents(e)
		switch e := e.(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			select {
			case faces := <-cjk:
				th.AddFallbackFonts(faces...)
				d.CJK = true
			default:
			}
			gtx := app.NewContext(&ops, e)
			d.Layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}
