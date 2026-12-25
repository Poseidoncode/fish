// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/Poseidoncode/fish/fish"
)

// TestSwipeUndo presses Undo in the toast of a swiped-away row.
func TestSwipeUndo(t *testing.T) {
	a := New(fish.NewTheme())
	size := image.Pt(1100, 760)
	var r input.Router
	var ops op.Ops
	now := time.Unix(1e6, 0)
	frames := func(n int) {
		for i := 0; i < n; i++ {
			ops.Reset()
			now = now.Add(16 * time.Millisecond)
			a.Layout(layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
				Constraints: layout.Exact(size), Source: r.Source()})
			r.Frame(&ops)
		}
	}
	// Swipe the row away in a window of its own.
	s := &a.more.swipes[1]
	var r2 input.Router
	var ops2 op.Ops
	row := func(n int) (height int) {
		for i := 0; i < n; i++ {
			ops2.Reset()
			now = now.Add(16 * time.Millisecond)
			gtx := layout.Context{Ops: &ops2, Now: now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
				Constraints: layout.Constraints{Max: size}, Source: r2.Source()}
			height = fish.SwipeToDismiss(a.Theme, s, func(layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(300, 40)}
			}).Layout(gtx).Size.Y
			r2.Frame(&ops2)
		}
		return height
	}
	row(2)
	r2.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(20, 20)})
	row(1)
	for x := float32(40); x <= 280; x += 40 {
		r2.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 20)})
		row(1)
	}
	r2.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(280, 20)})
	if h := row(60); h != 0 {
		t.Fatalf("the swiped row is still %d high", h)
	}
	frames(40)
	// The Undo button of the two-line toast at the bottom right.
	p := f32.Pt(float32(size.X-100), float32(size.Y-79))
	r.Queue(
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: p},
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: p},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: p},
	)
	frames(3)
	if h := row(60); h != 40 {
		t.Fatalf("after Undo the row is %d high, want 40", h)
	}
}
