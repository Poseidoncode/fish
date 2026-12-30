// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
)

type splitFrames struct {
	r   input.Router
	ops op.Ops
	now time.Time
	rtl bool
}

func (f *splitFrames) frame(w layout.Widget) {
	f.ops.Reset()
	f.now = f.now.Add(16 * time.Millisecond)
	gtx := layout.Context{Ops: &f.ops, Now: f.now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(801, 400)), Source: f.r.Source()}
	if f.rtl {
		gtx.Locale.Direction = system.RTL
	}
	w(gtx)
	f.r.Frame(&f.ops)
}

func paneSizes(th *Theme, s *Split, axis layout.Axis, a, b *image.Point) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		st := SplitOf(th, s,
			func(gtx layout.Context) layout.Dimensions {
				*a = gtx.Constraints.Max
				return layout.Dimensions{Size: *a}
			},
			func(gtx layout.Context) layout.Dimensions {
				*b = gtx.Constraints.Max
				return layout.Dimensions{Size: *b}
			},
		)
		st.Axis = axis
		st.Label = "Resize"
		return st.Layout(gtx)
	}
}

func TestSplitDragAndLimits(t *testing.T) {
	th := NewTheme()
	var s Split
	var a, b image.Point
	f := &splitFrames{now: time.Unix(1e6, 0)}
	w := paneSizes(th, &s, layout.Horizontal, &a, &b)
	f.frame(w)
	if a.X != 400 || b.X != 400 || a.Y != 400 {
		t.Fatalf("panes %v and %v, want 400 wide each", a, b)
	}
	// Drag the divider 100 px right.
	at := f32.Pt(400.5, 200)
	f.r.Queue(
		pointer.Event{Kind: pointer.Press, Position: at, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Move, Position: at.Add(f32.Pt(50, 0)), Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Move, Position: at.Add(f32.Pt(100, 0)), Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Release, Position: at.Add(f32.Pt(100, 0)), Source: pointer.Mouse},
	)
	f.frame(w)
	f.frame(w)
	if a.X != 500 || b.X != 300 || !s.Changed() {
		t.Fatalf("after dragging 100 px: panes %d and %d wide, want 500 and 300", a.X, b.X)
	}
	// Dragging far past the end stops at the second pane's minimum.
	at = f32.Pt(500.5, 200)
	f.r.Queue(
		pointer.Event{Kind: pointer.Press, Position: at, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Move, Position: f32.Pt(2000, 200), Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Release, Position: f32.Pt(2000, 200), Source: pointer.Mouse},
	)
	f.frame(w)
	f.frame(w)
	if b.X != 48 || a.X != 800-48 {
		t.Errorf("past the end: panes %d and %d, want the second at its 48 dp minimum", a.X, b.X)
	}
}

func TestSplitKeyboard(t *testing.T) {
	th := NewTheme()
	var s Split
	var a, b image.Point
	f := &splitFrames{now: time.Unix(1e6, 0)}
	w := paneSizes(th, &s, layout.Vertical, &a, &b)
	f.frame(w)
	f.r.MoveFocus(key.FocusForward)
	f.frame(w)
	f.r.Queue(key.Event{Name: key.NameDownArrow, State: key.Press})
	f.frame(w)
	f.frame(w)
	want := 200 + int(math.Round(0.02*399))
	if a.Y != want {
		t.Fatalf("after Down: first pane %d high, want %d", a.Y, want)
	}
	f.r.Queue(key.Event{Name: key.NameHome, State: key.Press})
	f.frame(w)
	f.frame(w)
	if a.Y != 48 {
		t.Errorf("after Home: first pane %d high, want its 48 dp minimum", a.Y)
	}
	f.r.Queue(key.Event{Name: key.NameUpArrow, State: key.Press, Modifiers: key.ModShift})
	f.frame(w)
	f.frame(w)
	if a.Y != 48 {
		t.Errorf("Up past the minimum moved the divider: %d", a.Y)
	}
}

func TestSplitRightToLeft(t *testing.T) {
	th := NewTheme()
	s := Split{Ratio: 0.25}
	var a, b image.Point
	f := &splitFrames{now: time.Unix(1e6, 0), rtl: true}
	w := paneSizes(th, &s, layout.Horizontal, &a, &b)
	f.frame(w)
	if a.X != 200 {
		t.Fatalf("first pane %d wide, want 200", a.X)
	}
	// The first pane is on the right; its divider is at 800-200-1.
	at := f32.Pt(800-200-0.5, 200)
	f.r.Queue(
		pointer.Event{Kind: pointer.Press, Position: at, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Move, Position: at.Add(f32.Pt(-100, 0)), Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Release, Position: at.Add(f32.Pt(-100, 0)), Source: pointer.Mouse},
	)
	f.frame(w)
	f.frame(w)
	if a.X != 300 {
		t.Errorf("dragging the divider left in a right-to-left window: first pane %d, want 300", a.X)
	}
}

func TestSplitSteadyFrameAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector adds allocations")
	}
	th := NewTheme()
	var outer, inner Split
	var ops op.Ops
	now := time.Unix(1e6, 0)
	pane := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Max} }
	innerW := func(gtx layout.Context) layout.Dimensions {
		s := SplitOf(th, &inner, pane, pane)
		s.Axis = layout.Vertical
		return s.Layout(gtx)
	}
	frame := func() {
		ops.Reset()
		now = now.Add(time.Second)
		gtx := layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(800, 600))}
		SplitOf(th, &outer, pane, innerW).Layout(gtx)
	}
	for i := 0; i < 5; i++ {
		frame()
	}
	if n := testing.AllocsPerRun(20, frame); n != 0 {
		t.Errorf("a steady frame of nested splits made %v allocations", n)
	}
}
