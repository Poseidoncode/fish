// SPDX-License-Identifier: Apache-2.0

// Command snapshot renders every gallery page to PNG files without a
// window, using Gio's headless GPU renderer. On Linux without a display,
// run it with EGL_PLATFORM=surfaceless.
//
//	go run ./cmd/snapshot -out screenshots
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/fonts"
	"github.com/Poseidoncode/fish/gallery"
)

func main() {
	out := flag.String("out", "screenshots", "output directory")
	only := flag.String("only", "", "render only shots whose name starts with this")
	width := flag.Int("w", 1360, "width in dp")
	height := flag.Int("h", 900, "height in dp")
	scale := flag.Float64("scale", 1, "pixels per dp")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	var fallback []fish.Option
	cjk := fonts.FindCJK()
	if cjk != "" {
		faces, err := fonts.LoadOne(cjk, "CJK")
		if err != nil {
			log.Fatal(err)
		}
		fallback = append(fallback, fish.WithFallbackFonts(faces...))
	}
	px := image.Pt(int(float64(*width)**scale), int(float64(*height)**scale))
	win, err := headless.NewWindow(px.X, px.Y)
	if err != nil {
		log.Fatalf("headless window: %v (on Linux, try EGL_PLATFORM=surfaceless)", err)
	}
	defer win.Release()

	type shot struct {
		name  string
		page  gallery.Page
		setup func(*gallery.App)
	}
	shots := []shot{
		{"overview", gallery.Overview, nil},
		{"buttons", gallery.Buttons, nil},
		{"forms", gallery.Forms, nil},
		{"navigation", gallery.Navigation, nil},
		{"feedback", gallery.Feedback, func(a *gallery.App) {
			a.Toast(fish.Positive, "Changes saved", "Your profile was updated.")
			a.Toast(fish.Caution, "Storage almost full", "You have used 92% of your 10 GB plan.")
		}},
		{"dialog", gallery.Feedback, func(a *gallery.App) { a.OpenDialog() }},
		{"foundations", gallery.Foundations, nil},
		{"pickers", gallery.Pickers, nil},
		{"pickers-date", gallery.Pickers, func(a *gallery.App) { a.Demo("date") }},
		{"pickers-menu", gallery.Pickers, func(a *gallery.App) { a.Demo("menu") }},
		{"structure", gallery.Structure, nil},
		{"sheet-bottom", gallery.Structure, func(a *gallery.App) { a.Demo("bottom") }},
		{"sheet-side", gallery.Structure, func(a *gallery.App) { a.Demo("side") }},
		{"drawer", gallery.Structure, func(a *gallery.App) { a.Demo("drawer") }},
		{"buttons-fabmenu", gallery.Buttons, func(a *gallery.App) { a.Demo("fabmenu"); a.Demo("split") }},
		{"forms-search", gallery.Forms, func(a *gallery.App) { a.Demo("search") }},
		{"data", gallery.Data, nil},
		{"content", gallery.Content, nil},
		{"content-menubar", gallery.Content, func(a *gallery.App) { a.Demo("menubar") }},
		{"forms-validation", gallery.Forms, func(a *gallery.App) { a.Demo("validate") }},
		{"structure-adaptive", gallery.Structure, func(a *gallery.App) { a.Demo("scroll-adaptive") }},
	}
	start := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		for _, s := range shots {
			if *only != "" && !strings.HasPrefix(s.name, *only) {
				continue
			}
			opts := append([]fish.Option{fish.WithDark(dark)}, fallback...)
			th := fish.NewTheme(opts...)
			app := gallery.New(th)
			app.CJK = cjk != ""
			app.Page = s.page
			if s.setup != nil {
				s.setup(app)
			}
			var router input.Router
			var ops op.Ops
			// Two frames: the first registers widgets, the second shows
			// the settled state.
			for i := 0; i < 2; i++ {
				ops.Reset()
				gtx := layout.Context{
					Ops:         &ops,
					Now:         start.Add(time.Duration(i) * time.Second),
					Metric:      unit.Metric{PxPerDp: float32(*scale), PxPerSp: float32(*scale)},
					Constraints: layout.Exact(px),
					Source:      router.Source(),
				}
				app.Layout(gtx)
				router.Frame(&ops)
			}
			if err := win.Frame(&ops); err != nil {
				log.Fatal(err)
			}
			img := image.NewRGBA(image.Rectangle{Max: px})
			if err := win.Screenshot(img); err != nil {
				log.Fatal(err)
			}
			name := filepath.Join(*out, fmt.Sprintf("%s-%s.png", s.name, mode))
			if err := writePNG(name, img); err != nil {
				log.Fatal(err)
			}
			fmt.Println(strings.TrimPrefix(name, "./"))
		}
	}
}

func writePNG(name string, img image.Image) error {
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
