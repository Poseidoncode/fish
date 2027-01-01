// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
)

// DropZone is the state of an area that takes files dragged in from the
// operating system, a file manager for example. It does not import the
// window package: the frame loop passes it what the window reports, from
// the cases of app.FileDropEvent:
//
//	case app.FileDropEvent:
//		switch e.Kind {
//		case app.FileDragEnter:
//			zone.Enter(e.Position, e.Paths)
//		case app.FileDragMove:
//			zone.Move(e.Position)
//		case app.FileDragLeave:
//			zone.Leave()
//		case app.FileDrop:
//			zone.Drop(e.Position, e.Paths)
//		}
//		win.Invalidate() // the event alone draws no frame
//
// The window accepts a drag over its whole area; the zone decides from the
// position whether the files are meant for it.
type DropZone struct {
	// Accept, when set, says which paths the zone takes; a drag with a
	// path it refuses shows the zone as refusing. For example, to take only
	// PNG files:
	//
	//	zone.Accept = func(p string) bool { return strings.HasSuffix(p, ".png") }
	Accept func(path string) bool

	// Origin is where the zone's top left corner is in the window, in
	// pixels. A widget cannot learn its place in the window while it is
	// laid out, so the program says it: leave it zero for a zone that
	// fills the area below the title bar, and set it for a zone inside
	// other layout (the window reports positions from the same point).
	Origin image.Point

	paths   []string // the drag in progress
	pos     image.Point
	over    bool
	refuse  bool
	dropped []string
	bounds  image.Rectangle // from the last Layout
}

// Enter starts a drag at pos with the given paths.
func (d *DropZone) Enter(pos image.Point, paths []string) {
	d.paths = paths
	d.Move(pos)
}

// Move reports the pointer of a drag over the window.
func (d *DropZone) Move(pos image.Point) {
	d.pos = pos
	d.over = pos.In(d.bounds)
	d.refuse = d.over && !d.accepts(d.paths)
}

// Leave ends a drag that left the window or was cancelled.
func (d *DropZone) Leave() {
	d.paths, d.over, d.refuse = nil, false, false
}

// Drop ends a drag with a drop at pos. The accepted paths wait for Files
// when the drop was on the zone.
func (d *DropZone) Drop(pos image.Point, paths []string) {
	d.Move(pos)
	if d.over {
		for _, p := range paths {
			if d.Accept == nil || d.Accept(p) {
				d.dropped = append(d.dropped, p)
			}
		}
	}
	d.Leave()
}

func (d *DropZone) accepts(paths []string) bool {
	if d.Accept == nil || len(paths) == 0 {
		return true
	}
	for _, p := range paths {
		if d.Accept(p) {
			return true
		}
	}
	return false
}

// Active reports whether a drag of files is over the zone.
func (d *DropZone) Active() bool { return d.over }

// Refusing reports whether a drag is over the zone but none of its files
// is accepted.
func (d *DropZone) Refusing() bool { return d.refuse }

// Files returns the files dropped on the zone since the last call, and
// forgets them.
func (d *DropZone) Files() []string {
	f := d.dropped
	d.dropped = nil
	return f
}

// DropZoneStyle draws a DropZone: a dashed-looking outlined area around
// content that turns to the primary color while files are over it.
type DropZoneStyle struct {
	Zone *DropZone
	// Label names the zone for assistive technology.
	Label  string
	Radius unit.Dp
	th     *Theme
}

// DropArea returns the style of a zone.
func DropArea(th *Theme, z *DropZone, label string) DropZoneStyle {
	return DropZoneStyle{Zone: z, Label: label, Radius: 12, th: th}
}

// Layout draws the zone around w. The zone fills the space it is given
// and keeps its place for the next Move.
func (s DropZoneStyle) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	th, z := s.th, s.Zone
	sc := &th.Scheme
	size := gtx.Constraints.Max
	if size.X >= 1<<20 {
		size.X = gtx.Constraints.Min.X
	}
	if size.Y >= 1<<20 {
		size.Y = gtx.Constraints.Min.Y
	}
	rect := image.Rectangle{Max: size}
	rr := gtx.Dp(s.Radius)

	// The zone's place in the window, for the position of the next drag.
	z.bounds = rect.Add(z.Origin)

	border, fill := sc.BorderStrong, sc.SurfaceSunken
	switch {
	case z.refuse:
		t := th.Tone(Critical)
		border, fill = t.Base, t.Soft
	case z.over:
		t := th.Tone(Info)
		border, fill = t.Base, t.Soft
	}
	fillRRect(gtx, rect, rr, fill)
	strokeRRect(gtx, rect, rr, float32(gtx.Dp(2)), border)

	defer clip.Rect(rect).Push(gtx.Ops).Pop()
	semantic.DescriptionOp(s.Label).Add(gtx.Ops)
	gtx.Constraints.Min = size
	gtx.Constraints.Max = size
	w(gtx)
	return layout.Dimensions{Size: size}
}
