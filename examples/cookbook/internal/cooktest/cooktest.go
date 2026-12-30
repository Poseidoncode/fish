// SPDX-License-Identifier: Apache-2.0

// Package cooktest runs a cookbook recipe's window without a display, for
// the recipes' tests: frames go through a real input router, so clicks,
// keys and focus behave as in a window.
package cooktest

import (
	"image"
	"time"

	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// Window is a window without a display.
type Window struct {
	Router input.Router
	Ops    op.Ops
	// Now is the time of the last frame; each frame adds 16 ms.
	Now  time.Time
	Size image.Point

	focus event.Tag
}

// New returns a w×h dp window whose clock starts at noon, 24 December
// 2026, UTC.
func New(w, h int) *Window {
	return &Window{Now: time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC), Size: image.Pt(w, h)}
}

// Frame lays out one frame of w under th.Root and hands it to the router.
func (win *Window) Frame(th *fish.Theme, w layout.Widget) {
	win.Ops.Reset()
	win.Now = win.Now.Add(16 * time.Millisecond)
	gtx := layout.Context{
		Ops:         &win.Ops,
		Now:         win.Now,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(win.Size),
		Source:      win.Router.Source(),
	}
	if win.focus != nil {
		gtx.Execute(key.FocusCmd{Tag: win.focus})
		win.focus = nil
	}
	th.Root(gtx, w)
	win.Router.Frame(&win.Ops)
}

// Frames lays out n frames.
func (win *Window) Frames(n int, th *fish.Theme, w layout.Widget) {
	for i := 0; i < n; i++ {
		win.Frame(th, w)
	}
}

// Focus moves the keyboard focus to tag in the next frame.
func (win *Window) Focus(tag event.Tag) { win.focus = tag }

// Press presses and releases a key.
func (win *Window) Press(name key.Name) {
	win.Router.Queue(key.Event{Name: name, State: key.Press}, key.Event{Name: name, State: key.Release})
}
