// SPDX-License-Identifier: Apache-2.0

// Command gallery is an interactive tour of the fish components.
//
//	go run ./cmd/gallery            # light theme
//	go run ./cmd/gallery -dark      # dark theme
//	go run ./cmd/gallery -cjk /path/to/NotoSansTC.ttf
//	go run ./cmd/gallery -lang ar  # Arabic, right to left (also ja, de, zh-TW)
package main

import (
	"flag"
	"log"
	"os"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/files"
	"github.com/Poseidoncode/fish/fish/fonts"
	"github.com/Poseidoncode/fish/gallery"
	"github.com/Poseidoncode/fish/i18n"
)

func main() {
	dark := flag.Bool("dark", false, "start in dark mode")
	perf := flag.Bool("perf", false, "show the performance overlay")
	cjk := flag.String("cjk", "", "path of a font for Chinese/Japanese/Korean text (default: search the system)")
	lang := flag.String("lang", "", "the gallery's language, such as en, zh-TW, ja, de or ar (default: from LANGUAGE, LC_ALL and LANG)")
	flag.Parse()
	if *lang == "" {
		if l := i18n.EnvLanguages(); len(l) > 0 {
			*lang = l[0]
		}
	}

	go func() {
		w := new(app.Window)
		w.Option(app.Title("Fish UI for Gio"), app.Size(unit.Dp(1280), unit.Dp(820)), app.MinSize(unit.Dp(420), unit.Dp(560)))
		if err := run(w, *dark, *perf, *cjk, *lang); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window, dark, perf bool, cjkPath, lang string) error {
	th := fish.NewTheme(fish.WithDark(dark))
	th.PerfOverlay = th.PerfOverlay || perf
	g := gallery.New(th)
	g.Files = &fileAdapter{d: files.New(w)}
	if lang != "" {
		g.SetLanguage(lang)
	}
	// An Arabic font is small and quick; it shows Arabic words, which
	// Inter lacks.
	if p := fonts.FindArabic(); p != "" {
		if faces, err := fonts.LoadOne(p, "Arabic"); err == nil {
			th.AddFallbackFonts(faces...)
			g.Arabic = true
		}
	}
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
			log.Printf("gallery: %v", err)
			return
		}
		cjk <- faces
		w.Invalidate()
	}()
	var ops op.Ops
	for {
		e := w.Event()
		g.Files.(*fileAdapter).d.ListenEvents(e)
		switch e := e.(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			select {
			case faces := <-cjk:
				th.AddFallbackFonts(faces...)
				g.CJK = true
			default:
			}
			gtx := app.NewContext(&ops, e)
			g.Layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

// fileAdapter connects the gallery to native file dialogs.
type fileAdapter struct{ d *files.Dialogs }

func (f *fileAdapter) Open(ext ...string) bool { return f.d.Open(ext...) }
func (f *fileAdapter) Folder() bool            { return f.d.Folder() }

func (f *fileAdapter) Poll() (string, bool, error, bool) {
	r, ok := f.d.Result()
	if !ok {
		return "", false, nil, false
	}
	if r.File != nil {
		r.File.Close()
	}
	name := r.Name
	if name == "" && r.Err == nil {
		name = "Selected file"
	}
	return name, r.Kind == files.OpenFolder, r.Err, true
}
