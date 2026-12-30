// SPDX-License-Identifier: Apache-2.0

// Command paint is a small painting program built on Fish's canvas
// package: a large image that zooms about the pointer, pans and turns,
// with a brush, an eraser, spring-loaded tool keys (hold Space to pan,
// R to turn, Z to zoom), number fields for the brush and undo.
//
//	go run ./examples/paint
//	go run ./examples/paint -size 8192x8192 -dark
//	go run ./examples/paint -out picture.png   # Ctrl+S saves there
//
// The panels' layout is kept in the user's configuration folder
// (fish-paint/layout.json); -reset-layout starts from the default.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/dock"
	"github.com/Poseidoncode/fish/examples/paint/studio"
	"github.com/Poseidoncode/fish/fish"
)

func main() {
	size := flag.String("size", "4096x4096", "image size, width x height")
	dark := flag.Bool("dark", false, "start in dark mode")
	out := flag.String("out", "", "PNG file that Ctrl+S saves to")
	reset := flag.Bool("reset-layout", false, "start with the default panel layout")
	flag.Parse()
	var w, h int
	if _, err := fmt.Sscanf(*size, "%dx%d", &w, &h); err != nil || w < 1 || h < 1 || w > 65536 || h > 65536 {
		log.Fatalf("paint: bad -size %q", *size)
	}
	go func() {
		win := new(app.Window)
		win.Option(app.Title("Fish Paint"), app.Size(unit.Dp(1280), unit.Dp(820)), app.MinSize(unit.Dp(560), unit.Dp(420)))
		if err := run(win, w, h, *dark, *out, *reset); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(win *app.Window, w, h int, dark bool, out string, reset bool) error {
	th := fish.NewTheme(fish.WithDark(dark))
	s := studio.New(th, w, h)
	layoutFile := ""
	if dir, err := os.UserConfigDir(); err == nil {
		layoutFile = filepath.Join(dir, "fish-paint", "layout.json")
		if data, err := os.ReadFile(layoutFile); err == nil && !reset {
			if err := s.Dock.Load(data, studio.PanelIDs...); err != nil {
				log.Printf("paint: %s: %v", layoutFile, err)
				s.Dock.Root = studio.DefaultLayout()
			}
		}
	}
	s.Keys.Add("save", fish.Shortcut{Modifiers: key.ModShortcut, Name: "S"})
	// Floating panels have windows of their own, which share the studio:
	// every window lays out holding mu.
	var mu sync.Mutex
	floats := dock.FloatWindows{Lock: &mu, Title: "Fish Paint: "}
	var ops op.Ops
	for {
		switch e := win.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.ConfigEvent:
			if !e.Config.Focused {
				// Keys held when the window lost focus come up elsewhere.
				mu.Lock()
				s.Keys.Reset()
				mu.Unlock()
			}
		case app.FrameEvent:
			mu.Lock()
			gtx := app.NewContext(&ops, e)
			s.Layout(gtx)
			floats.Update(s.Workspace(), win.Invalidate)
			if s.Dock.Changed() && layoutFile != "" {
				saveLayout(s, layoutFile)
			}
			for _, id := range s.Commands() {
				if id == "save" {
					save(s, out)
				}
			}
			mu.Unlock()
			e.Frame(gtx.Ops)
		}
	}
}

func saveLayout(s *studio.Studio, path string) {
	data, err := s.Dock.Save()
	if err == nil {
		err = os.MkdirAll(filepath.Dir(path), 0o755)
	}
	if err == nil {
		err = os.WriteFile(path, data, 0o644)
	}
	if err != nil {
		log.Printf("paint: saving the layout: %v", err)
	}
}

func save(s *studio.Studio, path string) {
	if path == "" {
		log.Print("paint: no -out file to save to")
		return
	}
	f, err := os.Create(path)
	if err != nil {
		log.Print(err)
		return
	}
	defer f.Close()
	if err := png.Encode(f, s.Image.ToRGBA()); err != nil {
		log.Print(err)
		return
	}
	log.Printf("paint: saved %s", path)
}
