// SPDX-License-Identifier: Apache-2.0

// Command imecheck opens a window with one focused Fish text field and
// writes the field's text to a file after every change, so a script can
// type into it through a real input method and read the result. See
// tools/imecheck.sh, which runs it under Xvfb with IBus and Fcitx5.
//
//	go run ./cmd/imecheck -out /tmp/imecheck.txt
//	go run ./cmd/imecheck -field search
package main

import (
	"flag"
	"log"
	"os"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

func main() {
	out := flag.String("out", "/tmp/imecheck.txt", "file that receives the text")
	kind := flag.String("field", "text", "field to type into: text, multi, search or autocomplete")
	flag.Parse()
	go func() {
		w := new(app.Window)
		w.Option(app.Title("imecheck"), app.Size(unit.Dp(560), unit.Dp(320)))
		if err := run(w, *out, *kind); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window, out, kind string) error {
	th := fish.NewTheme()
	var (
		ed     widget.Editor
		search fish.Search
		auto   fish.Autocomplete
		ops    op.Ops
	)
	editor := &ed
	var field layout.Widget
	switch kind {
	case "multi":
		field = fish.TextField(th, &ed, "Notes", "").Layout
	case "search":
		editor = &search.Editor
		field = fish.SearchBar(th, &search, "Search", "你好", "日本", "한국").Layout
	case "autocomplete":
		editor = &auto.Editor
		field = fish.AutocompleteField(th, &auto, "City", "", "臺北", "東京", "서울").Layout
	default:
		ed.SingleLine = true
		field = fish.TextField(th, &ed, "Name", "").Layout
	}
	last := "\x00"
	focused := false
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			if !focused {
				gtx.Execute(key.FocusCmd{Tag: editor})
				focused = true
			}
			th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(24).Layout(gtx, field)
			})
			e.Frame(gtx.Ops)
			if t := editor.Text(); t != last {
				last = t
				if err := os.WriteFile(out, []byte(t), 0o644); err != nil {
					log.Print(err)
				}
			}
		}
	}
}
