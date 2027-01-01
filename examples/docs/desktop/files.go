// SPDX-License-Identifier: Apache-2.0

package main

import (
	"image"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/io/clipboard"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/transfer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

// runFiles shows the guide's window for files dragged in and out, the
// clipboard's formats and a second window, until it closes.
func runFiles(win *app.Window) error {
	const margin = unit.Dp(16)
	th := fish.NewTheme()
	var (
		zone    fish.DropZone
		src     fish.DragSource
		clips   clips
		another widget.Clickable
		opened  []string
		ops     op.Ops
	)
	// Something to pull out of the window.
	report := filepath.Join(os.TempDir(), "fish-report.txt")
	if err := os.WriteFile(report, []byte("A file from Fish.\n"), 0o600); err != nil {
		return err
	}
	defer os.Remove(report)
	open := func(path string) { opened = append(opened, filepath.Base(path)) }

	for {
		switch e := win.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FileDropEvent:
			switch e.Kind {
			case app.FileDragEnter:
				zone.Enter(e.Position, e.Paths)
			case app.FileDragMove:
				zone.Move(e.Position)
			case app.FileDragLeave:
				zone.Leave()
			case app.FileDrop:
				zone.Drop(e.Position, e.Paths)
			}
			win.Invalidate()
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			if another.Clicked(gtx) {
				openWindow("Notes", &Doc{Text: "A window of its own."})
			}
			dropArea := func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.Y = min(gtx.Constraints.Max.Y, gtx.Dp(140))
				// The zone is inside the margin, so it must say where.
				zone.Origin = image.Pt(gtx.Dp(margin), gtx.Dp(margin))
				content := fish.Text(th, fish.Body, "Opened: "+strings.Join(opened, ", ")).Layout
				zone.Accept = func(p string) bool { return strings.HasSuffix(p, ".png") }
				fish.DropArea(th, &zone, "Drop images here").Layout(gtx, content)
				for _, path := range zone.Files() {
					open(path)
				}
				return layout.Dimensions{Size: gtx.Constraints.Max} // the area fills it
			}
			dragOut := func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(gtx.Constraints.Max.X, gtx.Dp(28)))
				content := fish.Text(th, fish.Body, "Pull this line out to copy "+filepath.Base(report)).Layout
				src.Paths = []string{report} // absolute, existing
				src.Layout(gtx, content)
				if src.Started() {
					if err := win.DragFiles(src.Paths); err != nil {
						// not supported here, or no mouse button is down
						log.Printf("drag out: %v", err)
					}
				}
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}
			th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(margin).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return fish.Column(gtx, 12,
						dropArea,
						dragOut,
						func(gtx layout.Context) layout.Dimensions { return clips.Layout(gtx, th) },
						fish.Button(th, &another, "Another window").Layout,
					)
				})
			})
			e.Frame(gtx.Ops)
		}
	}
}

// clips copies and pastes in more than one format.
type clips struct {
	copy, paste widget.Clickable
	pasted      string
}

func (e *clips) Layout(gtx layout.Context, th *fish.Theme) layout.Dimensions {
	if e.copy.Clicked(gtx) {
		text := io.NopCloser(strings.NewReader("Hello"))
		html := io.NopCloser(strings.NewReader("<p><b>Hello</b></p>"))
		// Copy: several commands in one frame make one clipboard entry.
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: text})
		gtx.Execute(clipboard.WriteCmd{Type: "text/html", Data: html})
	}
	if e.paste.Clicked(gtx) {
		// Paste: ask for HTML first; the DataEvent has the Type asked for, and
		// empty data when the clipboard holds none.
		gtx.Execute(clipboard.ReadCmd{Tag: e, Type: "text/html"})
	}
	for {
		ev, ok := gtx.Event(transfer.TargetFilter{Target: e, Type: "text/html"})
		if !ok {
			break
		}
		if data, ok := ev.(transfer.DataEvent); ok {
			r := data.Open()
			b, err := io.ReadAll(r)
			r.Close()
			if e.pasted = string(b); err != nil || len(b) == 0 {
				e.pasted = "no HTML on the clipboard"
			}
		}
	}
	dims := fish.Row(gtx, layout.Middle, 8,
		fish.Button(th, &e.copy, "Copy").Layout,
		fish.Button(th, &e.paste, "Paste").Layout,
		fish.Text(th, fish.Body, e.pasted).Layout,
	)
	defer clip.Rect(image.Rectangle{Max: dims.Size}).Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, e)
	return dims
}

// Doc is what a second window shows.
type Doc struct{ Text string }

// Layout draws the document with the theme of the window it is in.
func (d *Doc) Layout(th *fish.Theme, gtx layout.Context) layout.Dimensions {
	return layout.UniformInset(unit.Dp(16)).Layout(gtx, fish.Text(th, fish.Body, d.Text).Layout)
}

// openWindow opens one more window, which shows doc.
func openWindow(title string, doc *Doc) {
	go func() {
		w := new(app.Window)
		w.Option(app.Title(title))
		th := fish.NewTheme() // one Theme per window: it owns a text shaper
		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				return
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				th.Root(gtx, func(gtx layout.Context) layout.Dimensions { return doc.Layout(th, gtx) })
				e.Frame(gtx.Ops)
			}
		}
	}()
}
