// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"testing"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/widget"
)

func TestBoundaryReplaysAndInvalidates(t *testing.T) {
	h := newHarness(false)
	th := h.th
	val := NewValue("hello")
	var b Boundary
	calls := 0
	w := func(gtx layout.Context) layout.Dimensions {
		return b.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
			calls++
			return Label(th, val.Get()).Layout(gtx)
		}, val)
	}
	for i := 0; i < 10; i++ {
		h.frame(w)
	}
	// Live for the first frames, recorded on the fourth, replayed after.
	if calls != 4 || !b.Replaying() {
		t.Fatalf("calls %d, replaying %v; want 4 and true", calls, b.Replaying())
	}
	val.Set("world")
	h.frame(w)
	if calls != 5 || b.Replaying() {
		t.Fatalf("a changed Value must lay the content out again (calls %d)", calls)
	}
	// Changed constraints also lay out again.
	for i := 0; i < 5; i++ {
		h.frame(w)
	}
	n := calls
	h.size = image.Pt(400, 300)
	h.frame(w)
	if calls != n+1 {
		t.Fatal("new constraints must lay the content out again")
	}
}

func TestBoundaryAnimatingStaysLive(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var b Boundary
	calls := 0
	target := float32(1)
	w := func(gtx layout.Context) layout.Dimensions {
		return b.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
			calls++
			th.Animate(gtx, &calls, 0, target, th.Motion.Slow)
			return layout.Dimensions{Size: image.Pt(10, 10)}
		})
	}
	h.frame(w)
	target = 0 // start a long animation
	for i := 0; i < 8; i++ {
		h.frame(w)
	}
	if calls != 9 {
		t.Fatalf("an animating boundary must stay live, got %d layouts of 9", calls)
	}
}

func TestBoundaryHoverAndFocusGoLive(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var b Boundary
	var click widget.Clickable
	calls := 0
	w := func(gtx layout.Context) layout.Dimensions {
		return b.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
			calls++
			return Button(th, &click, "OK").Layout(gtx)
		})
	}
	for i := 0; i < 10; i++ {
		h.frame(w)
	}
	if !b.Replaying() {
		t.Fatal("a still button should be replayed")
	}
	h.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(5, 5)})
	n := calls
	h.frame(w)
	h.frame(w)
	if calls != n+2 {
		t.Fatalf("hovering must lay the content out live: %d new layouts", calls-n)
	}
	h.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(700, 500)})
	// The button's hover animation runs out first. (Stock Gio may never
	// tell the button about the hover, so it can replay sooner.)
	for i := 0; i < 20; i++ {
		h.frame(w)
	}
	if !b.Replaying() {
		t.Fatal("the boundary should replay again once the pointer left")
	}
	// Keyboard focus inside makes it live again.
	h.router.MoveFocus(key.FocusForward)
	n = calls
	h.frame(w)
	h.frame(w)
	if calls != n+2 {
		t.Fatalf("focus inside must lay the content out live: %d new layouts", calls-n)
	}
}

func TestBoundaryNested(t *testing.T) {
	h := newHarness(false)
	th := h.th
	val := NewValue(1)
	var outer, inner Boundary
	innerCalls := 0
	w := func(gtx layout.Context) layout.Dimensions {
		return outer.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
			return inner.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
				innerCalls++
				return Label(th, itoa(val.Get())).Layout(gtx)
			}, val)
		})
	}
	for i := 0; i < 12; i++ {
		h.frame(w)
	}
	if !outer.Replaying() {
		t.Fatal("outer boundary should replay")
	}
	n := innerCalls
	val.Set(2)
	h.frame(w)
	if innerCalls != n+1 {
		t.Fatal("a Value read by an inner boundary must lay the outer one out again")
	}
}

func TestBoundaryClickInsideCached(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var b Boundary
	var click widget.Clickable
	clicks := 0
	w := func(gtx layout.Context) layout.Dimensions {
		return b.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
			if click.Clicked(gtx) {
				clicks++
			}
			return Button(th, &click, "OK").Layout(gtx)
		})
	}
	for i := 0; i < 10; i++ {
		h.frame(w)
	}
	if !b.Replaying() {
		t.Fatal("expected replay")
	}
	// A mouse arrives before it clicks.
	h.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(10, 10)})
	h.frame(w)
	h.click(image.Pt(10, 10))
	h.frame(w)
	h.frame(w)
	if clicks != 1 {
		t.Fatalf("a click on a cached button must reach it, got %d", clicks)
	}
}

func TestBoundaryTouchKeepsInteractiveLive(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var b Boundary
	var click widget.Clickable
	clicks := 0
	w := func(gtx layout.Context) layout.Dimensions {
		return b.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
			if click.Clicked(gtx) {
				clicks++
			}
			return Button(th, &click, "OK").Layout(gtx)
		})
	}
	for i := 0; i < 10; i++ {
		h.frame(w)
	}
	pos := f32.Pt(10, 10)
	tap := func() {
		h.router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Touch, Buttons: pointer.ButtonPrimary, Position: pos})
		h.frame(w)
		h.router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Touch, Position: pos})
		h.frame(w)
	}
	tap() // may be lost: the content was not listening
	for i := 0; i < 10; i++ {
		h.frame(w)
	}
	if b.Replaying() {
		t.Fatal("interactive content must stay live once touch is in use")
	}
	n := clicks
	tap()
	if clicks != n+1 {
		t.Fatal("taps must reach a live boundary")
	}
}

func TestBoundaryInstantClickFallsBackToLive(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var b Boundary
	var click widget.Clickable
	clicks := 0
	w := func(gtx layout.Context) layout.Dimensions {
		return b.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
			if click.Clicked(gtx) {
				clicks++
			}
			return Button(th, &click, "OK").Layout(gtx)
		})
	}
	for i := 0; i < 10; i++ {
		h.frame(w)
	}
	h.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(700, 500)})
	// The button's hover animation runs out first. (Stock Gio may never
	// tell the button about the hover, so it can replay sooner.)
	for i := 0; i < 20; i++ {
		h.frame(w)
	}
	h.click(image.Pt(10, 10)) // arrives and presses at once
	h.frame(w)
	h.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(700, 500)})
	// The button's hover animation runs out first. (Stock Gio may never
	// tell the button about the hover, so it can replay sooner.)
	for i := 0; i < 20; i++ {
		h.frame(w)
	}
	n := clicks
	h.click(image.Pt(10, 10))
	h.frame(w)
	h.frame(w)
	if clicks != n+1 || b.Replaying() {
		t.Fatalf("after a lost press, interactive content must stay live (clicks %d, replaying %v)", clicks-n, b.Replaying())
	}
}

func TestBoundaryRedrawsOnThemeFields(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var b Boundary
	calls := 0
	w := func(gtx layout.Context) layout.Dimensions {
		return b.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
			calls++
			return Label(th, th.Strings.Search).Layout(gtx)
		})
	}
	for i := 0; i < 8; i++ {
		h.frame(w)
	}
	if !b.Replaying() {
		t.Fatal("want the boundary to replay")
	}
	for _, change := range []struct {
		name string
		set  func()
	}{
		{"Strings", func() { th.Strings = ChineseStrings }},
		{"Type", func() { th.Type[Body].Size++ }},
		{"Radius", func() { th.Radius.Md++ }},
		{"CrispText", func() { th.CrispText = !th.CrispText }},
	} {
		for i := 0; i < 8; i++ {
			h.frame(w)
		}
		n := calls
		change.set()
		h.frame(w)
		if calls != n+1 {
			t.Errorf("setting Theme.%s must lay the content out again", change.name)
		}
	}
}

// TestBoundaryHoverUnderStillPointer moves a replayed boundary under a
// pointer that doesn't move, as scrolling does, in one frame. The widgets
// inside didn't run that frame, and Gio doesn't tell a widget about a
// hover it didn't ask for, so the boundary must ask on their behalf.
func TestBoundaryHoverUnderStillPointer(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var b Boundary
	var click widget.Clickable
	var field widget.Editor
	bg := new(int)
	y := 300
	w := func(gtx layout.Context) layout.Dimensions {
		// A background that follows the pointer, as a scrolling list does,
		// so Gio keeps track of the pointer.
		for {
			if _, ok := gtx.Event(pointer.Filter{Target: bg, Kinds: pointer.Move | pointer.Enter | pointer.Leave}); !ok {
				break
			}
		}
		area := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
		event.Op(gtx.Ops, bg)
		area.Pop()
		defer op.Offset(image.Pt(0, y)).Push(gtx.Ops).Pop()
		return b.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(Button(th, &click, "OK").Layout),
				layout.Rigid(TextField(th, &field, "Name", "").Layout),
			)
		})
	}
	for i := 0; i < 10; i++ {
		h.frame(w)
	}
	if !b.Replaying() {
		t.Fatal("still content should be replayed")
	}
	// The pointer rests above the content.
	h.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(20, 15)})
	for i := 0; i < 3; i++ {
		h.frame(w)
	}
	if click.Hovered() {
		t.Fatal("the button is not under the pointer yet")
	}
	// The content moves under it in one frame.
	y = 0
	for i := 0; i < 20; i++ {
		h.frame(w)
	}
	if !click.Hovered() {
		t.Error("the button under the still pointer should be hovered")
	}
	// And away again.
	y = 300
	for i := 0; i < 20; i++ {
		h.frame(w)
	}
	if click.Hovered() {
		t.Error("the button should not stay hovered once the pointer is off it")
	}
}

// A press in an area of IsolatePresses doesn't refresh boundaries
// elsewhere; a press outside it still does.
func TestIsolatePressesKeepsBoundariesReplaying(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var b Boundary
	calls, canvasPresses := 0, 0
	var canvasTag int
	panel := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Exact(image.Pt(200, 200))
		return b.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
			calls++
			return Label(th, "Brush").Layout(gtx)
		})
	}
	canvas := func(gtx layout.Context) layout.Dimensions {
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: &canvasTag, Kinds: pointer.Press})
			if !ok {
				break
			}
			if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press {
				canvasPresses++
			}
		}
		size := image.Pt(400, 400)
		defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, &canvasTag)
		return layout.Dimensions{Size: size}
	}
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		panel(gtx)
		defer op.Offset(image.Pt(300, 0)).Push(gtx.Ops).Pop()
		return th.IsolatePresses(gtx, canvas)
	})
	press := func(x, y float32) {
		h.router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y), PointerID: 1})
		h.frame(w)
		h.router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(x, y), PointerID: 1})
		h.frame(w)
	}
	h.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(500, 100)})
	for i := 0; i < 10; i++ {
		h.frame(w)
	}
	if !b.Replaying() {
		t.Fatal("the panel should replay")
	}
	n := calls
	for i := 0; i < 3; i++ {
		press(500, 100)
	}
	if canvasPresses != 3 {
		t.Fatalf("the canvas got %d presses, want 3", canvasPresses)
	}
	if calls != n || !b.Replaying() {
		t.Fatalf("presses on the canvas laid the panel out %d times", calls-n)
	}
	// A press outside, in empty space, refreshes as before.
	press(250, 450)
	if calls == n {
		t.Fatal("a press outside the isolated area must refresh boundaries")
	}
}
