// SPDX-License-Identifier: Apache-2.0

package canvas

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

type viewHarness struct {
	th     *fish.Theme
	r      input.Router
	ops    op.Ops
	now    time.Time
	size   image.Point
	view   View
	img    *Image
	events []Event
}

func newViewHarness(w, h int) *viewHarness {
	return &viewHarness{th: fish.NewTheme(fish.WithSystemFonts(false)), now: time.Unix(1e6, 0), size: image.Pt(800, 600), img: NewImage(w, h)}
}

func (h *viewHarness) frame() {
	h.ops.Reset()
	h.now = h.now.Add(16 * time.Millisecond)
	gtx := layout.Context{Ops: &h.ops, Now: h.now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(h.size), Source: h.r.Source()}
	h.th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
		for {
			e, ok := h.view.Update(gtx)
			if !ok {
				break
			}
			h.events = append(h.events, e)
		}
		return ViewOf(h.th, &h.view, h.img).Layout(gtx)
	})
	h.r.Frame(&h.ops)
}

func (h *viewHarness) send(evs ...pointer.Event) {
	for i := range evs {
		if evs[i].Source == pointer.Mouse && evs[i].Kind == pointer.Press && evs[i].Buttons == 0 {
			evs[i].Buttons = pointer.ButtonPrimary
		}
	}
	for _, e := range evs {
		h.r.Queue(e)
	}
	h.frame()
}

func near(a, b f32.Point) bool {
	return math.Abs(float64(a.X-b.X)) < 0.01 && math.Abs(float64(a.Y-b.Y)) < 0.01
}

func TestViewFitAndTransform(t *testing.T) {
	h := newViewHarness(1000, 500)
	h.frame()
	v := &h.view
	if math.Abs(float64(v.Zoom-0.736)) > 1e-4 {
		t.Fatalf("fit zoom %v, want 0.8*0.92", v.Zoom)
	}
	c := v.ToView(f32.Pt(500, 250))
	if !near(c, f32.Pt(400, 300)) {
		t.Fatalf("image center at %v, want the view's center", c)
	}
	// Zooming and rotating about a point keeps the image point there.
	at := f32.Pt(123, 456)
	q := v.ToImage(at)
	v.ZoomAt(3.7, at)
	v.RotateAt(0.6, at)
	if !near(v.ToView(q), at) {
		t.Fatalf("point moved to %v", v.ToView(q))
	}
	if !near(v.ToImage(v.ToView(f32.Pt(7, 9))), f32.Pt(7, 9)) {
		t.Fatal("ToImage does not invert ToView")
	}
	v.ZoomAt(1e9, at)
	if v.Zoom != MaxZoom {
		t.Fatalf("zoom %v past the limit", v.Zoom)
	}
	v.Fit()
	h.frame()
	if v.Rotation != 0 || !near(v.ToView(f32.Pt(500, 250)), f32.Pt(400, 300)) {
		t.Fatal("Fit did not straighten and center")
	}
	// A resize keeps the center in the center.
	v.SetZoom(2)
	q = v.ToImage(f32.Pt(400, 300))
	h.size = image.Pt(1000, 400)
	h.frame()
	if !near(v.ToView(q), f32.Pt(500, 200)) {
		t.Fatalf("after a resize the center point is at %v", v.ToView(q))
	}
}

func TestViewDrawEvents(t *testing.T) {
	h := newViewHarness(1000, 500)
	h.frame()
	v := &h.view
	if !v.Changed() {
		t.Fatal("fitting the image did not report a change")
	}
	p0, p1 := f32.Pt(300, 300), f32.Pt(320, 310)
	h.send(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Position: p0},
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: p1, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: p1},
	)
	if len(h.events) != 3 {
		t.Fatalf("%d events, want press, drag, release", len(h.events))
	}
	e := h.events[1]
	if e.Kind != pointer.Drag || !near(e.Pos, v.ToImage(p1)) || e.Pressure != 1 || e.Screen != p1 {
		t.Fatalf("drag event %+v", e)
	}
	if h.events[2].Pressure != 0 {
		t.Fatal("release has pressure")
	}
	if v.Changed() {
		t.Fatal("drawing changed the view")
	}
}

func TestViewNavigation(t *testing.T) {
	h := newViewHarness(1000, 500)
	h.frame()
	v := &h.view
	off := v.Offset
	// The middle button pans, whatever Navigate says.
	h.send(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Position: f32.Pt(100, 100), Buttons: pointer.ButtonTertiary},
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(150, 80), Buttons: pointer.ButtonTertiary},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(150, 80)},
	)
	if !near(v.Offset, off.Add(f32.Pt(50, -20))) || len(h.events) != 0 || !v.Changed() {
		t.Fatalf("middle drag: offset %v (from %v), %d events", v.Offset, off, len(h.events))
	}
	// Navigate = Pan: the primary button pans.
	v.Navigate = Pan
	off = v.Offset
	h.send(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Position: f32.Pt(100, 100)},
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(90, 130), Buttons: pointer.ButtonPrimary},
	)
	if !v.Navigating() || !near(v.Offset, off.Add(f32.Pt(-10, 30))) {
		t.Fatalf("hand tool: offset %v", v.Offset)
	}
	h.send(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(90, 130)})
	// Navigate = Rotate, with Shift snapping to 15 degrees.
	v.Navigate = Rotate
	h.send(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Position: f32.Pt(600, 300)},
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(600, 480), Buttons: pointer.ButtonPrimary, Modifiers: key.ModShift},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(600, 480)},
	)
	// From straight right of the center to 42 degrees below: 45 snapped.
	if math.Abs(float64(v.Rotation)-math.Pi/4) > 1e-4 {
		t.Fatalf("rotation %v degrees, want 45", v.Rotation*180/math.Pi)
	}
	// The wheel scrolls, and zooms about the pointer with Ctrl.
	v.Navigate = Draw
	off = v.Offset
	h.send(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(200, 200), Scroll: f32.Pt(0, 30)})
	if !near(v.Offset, off.Add(f32.Pt(0, -30))) {
		t.Fatalf("scroll: offset %v", v.Offset)
	}
	z := v.Zoom
	q := v.ToImage(f32.Pt(200, 200))
	h.send(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(200, 200), Scroll: f32.Pt(0, -50), Modifiers: key.ModCtrl})
	if math.Abs(float64(v.Zoom/z-2)) > 1e-3 || !near(v.ToView(q), f32.Pt(200, 200)) {
		t.Fatalf("ctrl+wheel: zoom x%v, point at %v", v.Zoom/z, v.ToView(q))
	}
}

func TestViewPinch(t *testing.T) {
	h := newViewHarness(1000, 500)
	h.frame()
	v := &h.view
	z := v.Zoom
	a, b := f32.Pt(300, 300), f32.Pt(500, 300)
	// The first finger starts a stroke; the second turns it into a pinch.
	h.send(pointer.Event{Kind: pointer.Press, Source: pointer.Touch, PointerID: 1, Position: a})
	h.send(pointer.Event{Kind: pointer.Press, Source: pointer.Touch, PointerID: 2, Position: b})
	if len(h.events) != 2 || h.events[1].Kind != pointer.Cancel {
		t.Fatalf("events %+v, want press then cancel", h.events)
	}
	mid := v.ToImage(f32.Pt(400, 300))
	// Spread to twice the distance and turn 90 degrees, about the middle.
	h.send(
		pointer.Event{Kind: pointer.Move, Source: pointer.Touch, PointerID: 1, Position: f32.Pt(400, 100)},
		pointer.Event{Kind: pointer.Move, Source: pointer.Touch, PointerID: 2, Position: f32.Pt(400, 500)},
	)
	if math.Abs(float64(v.Zoom/z-2)) > 1e-3 || math.Abs(float64(v.Rotation)-math.Pi/2) > 1e-3 || !near(v.ToView(mid), f32.Pt(400, 300)) {
		t.Fatalf("pinch: zoom x%v, rotation %v, middle at %v", v.Zoom/z, v.Rotation, v.ToView(mid))
	}
	h.send(
		pointer.Event{Kind: pointer.Release, Source: pointer.Touch, PointerID: 1, Position: f32.Pt(400, 100)},
		pointer.Event{Kind: pointer.Move, Source: pointer.Touch, PointerID: 2, Position: f32.Pt(420, 520)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Touch, PointerID: 2, Position: f32.Pt(420, 520)},
	)
	if len(h.events) != 2 || v.Navigating() {
		t.Fatalf("after the pinch: %d events, navigating %v", len(h.events), v.Navigating())
	}
}

// Only tiles that changed are made into new GPU images.
func TestViewUploadsChangedTiles(t *testing.T) {
	h := newViewHarness(4096, 4096)
	h.img.Fill(h.img.Bounds(), red)
	h.view.Zoom, h.view.Offset = 1, f32.Pt(-1000, -1000)
	h.frame()
	first := h.img.uploads
	if first < 12 || first > 20 {
		t.Fatalf("first frame made %d tile images, want the visible 12 to 20", first)
	}
	h.frame()
	if h.img.uploads != first {
		t.Fatalf("an unchanged frame made %d tile images", h.img.uploads-first)
	}
	h.img.Fill(image.Rect(1300, 1300, 1320, 1320), blue)
	h.frame()
	if n := h.img.uploads - first; n != 1 {
		t.Fatalf("a 20 px dab made %d tile images, want 1", n)
	}
	// A dab on a tile's edge changes the copy of its neighbor too.
	before := h.img.uploads
	h.img.Fill(image.Rect(1530, 1300, 1540, 1310), blue)
	h.frame()
	if n := h.img.uploads - before; n != 2 {
		t.Fatalf("a dab on a tile edge made %d tile images, want 2", n)
	}
	// Zoomed out, the dab changes one tile of the smaller level.
	h.view.Fit()
	h.frame()
	before = h.img.uploads
	h.img.Fill(image.Rect(2000, 2000, 2010, 2010), blue)
	h.frame()
	if n := h.img.uploads - before; n != 1 {
		t.Fatalf("zoomed out, a dab made %d tile images, want 1", n)
	}
}
