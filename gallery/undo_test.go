// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

// TestSwipeUndo presses Undo in the toast of a swiped-away row.
func TestSwipeUndo(t *testing.T) {
	a := New(fish.NewTheme())
	w := fishtest.New(t, a.Layout, fishtest.Size(1100, 760))
	// Swipe the row away in a window of its own.
	s := &a.more.swipes[1]
	height := 0
	row := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		d := fish.SwipeToDismiss(a.Theme, s, func(layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(300, 40)}
		}).Layout(gtx)
		height = d.Size.Y
		return d
	}, fishtest.Size(1100, 760))
	row.DragFrom(image.Pt(20, 20), image.Pt(280, 20))
	row.Advance(time.Second)
	if height != 0 {
		t.Fatalf("the swiped row is still %d high", height)
	}
	w.Find("Undo").Click()
	row.Advance(time.Second)
	if height != 40 {
		t.Fatalf("after Undo the row is %d high, want 40", height)
	}
}
