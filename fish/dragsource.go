// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"

	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
)

// DragSource is an area that files can be dragged out of, into a file
// manager or another program. It does not import the window package: it
// tells the frame loop when the user has pulled on it, and the loop starts
// the system drag:
//
//	src.Paths = []string{"/home/me/report.pdf"}
//	src.Layout(gtx, content)
//	if src.Started() {
//		err := win.DragFiles(src.Paths) // app.Window.DragFiles
//	}
//
// DragFiles needs Loaves v0.3.2 or newer, and works on macOS and on
// X11 without cgo; elsewhere it returns an error, and the drag does not
// start.
type DragSource struct {
	// Paths are the files the drag carries: absolute paths of existing
	// files or folders. Set them before Layout; the drag carries what they
	// are when it starts.
	Paths []string
	// Threshold is how far the pointer moves with the button down before
	// the drag starts. The zero value is 6 dp, so a click does not drag.
	Threshold unit.Dp
	// Label names the area for assistive technology.
	Label string

	start   image.Point
	pressed bool
	started bool
}

// Started reports whether the user has pulled the area far enough to start
// the drag, once per pull: it is true on the first call after, and false
// again until the next press.
func (d *DragSource) Started() bool {
	s := d.started
	d.started = false
	return s
}

// Layout draws w and listens for the pull on its area.
func (d *DragSource) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	dims := w(gtx)
	th := d.Threshold
	if th == 0 {
		th = 6
	}
	limit := gtx.Dp(th)
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target: d,
			Kinds:  pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel,
		})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch e.Kind {
		case pointer.Press:
			if e.Buttons == pointer.ButtonPrimary || e.Source == pointer.Touch {
				d.pressed = true
				d.start = image.Pt(int(e.Position.X), int(e.Position.Y))
			}
		case pointer.Drag:
			p := image.Pt(int(e.Position.X), int(e.Position.Y)).Sub(d.start)
			if d.pressed && p.X*p.X+p.Y*p.Y >= limit*limit && len(d.Paths) > 0 {
				d.pressed = false
				d.started = true
			}
		case pointer.Release, pointer.Cancel:
			d.pressed = false
		}
	}
	defer clip.Rect(image.Rectangle{Max: dims.Size}).Push(gtx.Ops).Pop()
	if d.Label != "" {
		semantic.DescriptionOp(d.Label).Add(gtx.Ops)
	}
	pointer.CursorGrab.Add(gtx.Ops)
	event.Op(gtx.Ops, d)
	return dims
}
