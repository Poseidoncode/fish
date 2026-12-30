// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"cmp"
	"image"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
)

// Reorder is the state of a list the user can reorder by dragging.
type Reorder struct {
	handles  []reorderHandle
	heights  []int
	dragging int // index+1 of the dragged item
	startY   float32
	dy       float32
	drawnDy  float32 // the offset the dragged handle was drawn at
	moved    [2]int
	has      bool
}

type reorderHandle struct {
	drag gesture.Drag
}

// Moved reports an item the user moved from index from to index to since
// the last call. Apply the move to your data, for example with MoveItem.
func (r *Reorder) Moved() (from, to int, ok bool) {
	ok = r.has
	r.has = false
	return r.moved[0], r.moved[1], ok
}

// MoveItem moves s[from] to index to, shifting the items in between.
func MoveItem[T any](s []T, from, to int) {
	if from == to || from < 0 || to < 0 || from >= len(s) || to >= len(s) {
		return
	}
	v := s[from]
	if from < to {
		copy(s[from:to], s[from+1:to+1])
	} else {
		copy(s[to+1:from+1], s[to:from])
	}
	s[to] = v
}

// ReorderListStyle draws items with a drag handle each. Drag a handle, or
// focus it and press Up or Down, to move its item.
type ReorderListStyle struct {
	State *Reorder
	Count int
	Item  func(gtx layout.Context, i int) layout.Dimensions
	Gap   unit.Dp
	th    *Theme
}

// ReorderList returns a reorderable list of count items.
func ReorderList(th *Theme, r *Reorder, count int, item func(gtx layout.Context, i int) layout.Dimensions) ReorderListStyle {
	return ReorderListStyle{State: r, Count: count, Item: item, Gap: 6, th: th}
}

type reorderKey struct {
	r *Reorder
	i int
}

func (s ReorderListStyle) target(gap int) int {
	r := s.State
	d := r.dragging - 1
	if d < 0 || d >= len(r.heights) {
		return -1
	}
	// Center of the dragged item in list coordinates.
	y := 0
	for i := 0; i < d; i++ {
		y += r.heights[i] + gap
	}
	c := float32(y) + r.dy + float32(r.heights[d])/2
	t := 0
	acc := 0
	for i := 0; i < len(r.heights); i++ {
		mid := float32(acc + r.heights[i]/2)
		if i != d && c > mid {
			if i < d {
				t = i + 1
			} else {
				t = i
			}
		}
		acc += r.heights[i] + gap
	}
	if c <= float32(r.heights[0]/2) {
		t = 0
	}
	return max(0, min(len(r.heights)-1, t))
}

// Layout draws the list.
func (s ReorderListStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	r := s.State
	if len(r.handles) != s.Count {
		r.handles = make([]reorderHandle, s.Count)
		r.dragging = 0
	}
	gap := gtx.Dp(s.Gap)
	// Input.
	for i := range r.handles {
		h := &r.handles[i]
		for {
			ev, ok := h.drag.Update(gtx.Metric, gtx.Source, gesture.Vertical)
			if !ok {
				break
			}
			switch ev.Kind {
			case pointer.Press:
				r.dragging, r.startY, r.dy, r.drawnDy = i+1, ev.Position.Y, 0, 0
				gtx.Execute(key.FocusCmd{Tag: h})
			case pointer.Drag:
				if r.dragging == i+1 {
					// Positions are relative to the handle, which moves
					// with the item; add back where it was drawn.
					r.dy = ev.Position.Y + r.drawnDy - r.startY
				}
			case pointer.Release, pointer.Cancel:
				if r.dragging == i+1 {
					// A canceled drag, for example one interrupted by a
					// system gesture, puts the item back.
					t := s.target(gap)
					if ev.Kind == pointer.Release && t >= 0 && t != i {
						r.moved, r.has = [2]int{i, t}, true
						// Keep the visual position stable across the move.
						s.settle(gtx, i, t, gap)
					} else {
						th.Animate(gtx, reorderKey{r, i}, slotValue, r.dy, 0)
						th.Animate(gtx, reorderKey{r, i}, slotValue, 0, th.Motion.Fast)
					}
					r.dragging = 0
				}
			}
		}
		for {
			ev, ok := gtx.Event(
				key.FocusFilter{Target: h},
				key.Filter{Focus: h, Name: key.NameUpArrow},
				key.Filter{Focus: h, Name: key.NameDownArrow},
			)
			if !ok {
				break
			}
			if e, ok := ev.(key.Event); ok && e.State == key.Press {
				t := i - 1
				if e.Name == key.NameDownArrow {
					t = i + 1
				}
				if t >= 0 && t < s.Count {
					r.moved, r.has = [2]int{i, t}, true
					gtx.Execute(key.FocusCmd{Tag: &r.handles[t]})
				}
			}
		}
	}
	// Measure.
	w := gtx.Constraints.Max.X
	handleW := gtx.Dp(32)
	calls := make([]op.CallOp, s.Count)
	r.heights = r.heights[:0]
	for i := 0; i < s.Count; i++ {
		m := op.Record(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Constraints{Min: image.Pt(w-handleW, 0), Max: image.Pt(w-handleW, gtx.Constraints.Max.Y)}
		d := s.Item(cg, i)
		calls[i] = m.Stop()
		r.heights = append(r.heights, d.Size.Y)
	}
	d := r.dragging - 1
	t := s.target(gap)
	y := 0
	var dragY int
	for i := 0; i < s.Count; i++ {
		shift := float32(0)
		if d >= 0 && i != d {
			dh := float32(r.heights[d] + gap)
			if d < t && i > d && i <= t {
				shift = -dh
			} else if t < d && i >= t && i < d {
				shift = dh
			}
		}
		off := th.Animate(gtx, reorderKey{r, i}, slotValue, shift, th.Motion.Fast)
		if i == d {
			dragY = y
			y += r.heights[i] + gap
			continue
		}
		s.drawItem(gtx, i, calls[i], y+int(off), w, handleW, false)
		y += r.heights[i] + gap
	}
	if d >= 0 {
		r.drawnDy = float32(int(r.dy))
		s.drawItem(gtx, d, calls[d], dragY+int(r.dy), w, handleW, true)
	}
	return layout.Dimensions{Size: image.Pt(w, max(0, y-gap))}
}

// settle offsets items after a drop so they glide into their new places.
func (s ReorderListStyle) settle(gtx layout.Context, from, to, gap int) {
	th := s.th
	r := s.State
	// After the move, item "to" is the dragged one: start it where it was
	// dropped. The others start at their shifted positions, which equal
	// their new positions, so they need no offset.
	y0 := 0
	for i := 0; i < from; i++ {
		y0 += r.heights[i] + gap
	}
	y1 := 0
	hs := append([]int(nil), r.heights...)
	MoveItem(hs, from, to)
	for i := 0; i < to; i++ {
		y1 += hs[i] + gap
	}
	start := float32(y0) + r.dy - float32(y1)
	for i := range hs {
		th.Animate(gtx, reorderKey{r, i}, slotValue, 0, 0)
	}
	th.Animate(gtx, reorderKey{r, to}, slotValue, start, 0)
	th.Animate(gtx, reorderKey{r, to}, slotValue, 0, th.Motion.Normal)
}

func (s ReorderListStyle) drawItem(gtx layout.Context, i int, call op.CallOp, y, w, handleW int, lifted bool) {
	th := s.th
	sc := &th.Scheme
	r := s.State
	h := r.heights[i]
	st := opOffset(gtx, image.Pt(0, y))
	rect := image.Rectangle{Max: image.Pt(w, h)}
	rr := gtx.Dp(th.Radius.Md)
	lift := th.AnimateBool(gtx, reorderKey{r, -2 - i}, slotExtra, lifted, th.Motion.Fast)
	if lift > 0 {
		Shadow(gtx, th, rect, rr, unit.Dp(3*lift))
	}
	fillRRect(gtx, rect, rr, Mix(sc.Surface, sc.SurfaceRaised, lift))
	strokeRRect(gtx, rect, rr, float32(max(1, gtx.Dp(1))), Mix(sc.Border, WithAlpha(sc.Primary.Base, 0.5), lift))
	// Handle.
	hd := &r.handles[i]
	hx := startX(gtx, w, 0, handleW)
	hr := image.Rect(hx, 0, hx+handleW, h)
	area := clip.Rect(hr).Push(gtx.Ops)
	hd.drag.Add(gtx.Ops)
	{
		pass := pointer.PassOp{}.Push(gtx.Ops)
		event.Op(gtx.Ops, hd)
		pass.Pop()
	}
	pointer.CursorGrab.Add(gtx.Ops)
	if lifted {
		pointer.CursorGrabbing.Add(gtx.Ops)
	}
	semantic.DescriptionOp(cmp.Or(th.Strings.Reorder, EnglishStrings.Reorder)).Add(gtx.Ops)
	area.Pop()
	gs := gtx.Dp(18)
	o := opOffset(gtx, image.Pt(startX(gtx, w, (handleW-gs)/2+gtx.Dp(2), gs), (h-gs)/2))
	Glyph(GlyphDrag, 18, Mix(sc.TextSubtle, sc.Primary.Base, lift))(gtx)
	o.Pop()
	focusRing(gtx, th, rect, rr, th.AnimateBool(gtx, hd, slotFocus, th.keyFocus(gtx, hd), th.Motion.Fast))
	co := opOffset(gtx, image.Pt(startX(gtx, w, handleW, w-handleW), 0))
	call.Add(gtx.Ops)
	co.Pop()
	st.Pop()
}

// Swipe is the state of a row that can be swiped away.
type Swipe struct {
	drag      gesture.Drag
	startX    float32
	dx        float32
	dragging  bool
	gone      bool
	dismissed bool
	width     int
}

// Dismissed reports, once, that the user swiped the row away.
func (s *Swipe) Dismissed() bool {
	d := s.dismissed
	s.dismissed = false
	return d
}

// Reset brings a dismissed row back.
func (s *Swipe) Reset() { s.gone, s.dx = false, 0 }

// SwipeStyle draws content that the user can drag sideways; past
// Threshold of its width it slides away and reports Dismissed. The
// background, revealed while dragging, shows what the swipe does.
type SwipeStyle struct {
	State      *Swipe
	Content    layout.Widget
	Background layout.Widget
	// Threshold is the fraction of the width that dismisses, 0.35 by
	// default.
	Threshold float32
	th        *Theme
}

// SwipeToDismiss returns a swipeable row. A nil background draws a red
// band with a trash icon.
func SwipeToDismiss(th *Theme, s *Swipe, content layout.Widget) SwipeStyle {
	return SwipeStyle{State: s, Content: content, Threshold: 0.35, th: th}
}

// Layout draws the row.
func (s SwipeStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	st := s.State
	for {
		ev, ok := st.drag.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			break
		}
		switch ev.Kind {
		case pointer.Press:
			st.dragging, st.startX = true, ev.Position.X-st.dx
		case pointer.Drag:
			st.dx = ev.Position.X - st.startX
		case pointer.Release, pointer.Cancel:
			st.dragging = false
			// A canceled swipe slides back.
			if ev.Kind == pointer.Release && st.width > 0 && abs32(st.dx) > s.Threshold*float32(st.width) {
				st.gone = true
				st.dismissed = true
			}
		}
	}
	target := float32(0)
	if st.gone {
		target = float32(st.width + gtx.Dp(24))
		if st.dx < 0 {
			target = -target
		}
	}
	var x float32
	if st.dragging {
		x = th.Animate(gtx, st, slotValue, st.dx, 0)
	} else {
		x = th.Animate(gtx, st, slotValue, target, th.Motion.Normal)
		if !st.gone {
			st.dx = x
		}
	}
	collapse := th.AnimateBool(gtx, st, slotOpen, st.gone, th.Motion.Slow)
	m := op.Record(gtx.Ops)
	d := s.Content(gtx)
	call := m.Stop()
	st.width = d.Size.X
	h := int(float32(d.Size.Y) * (1 - EaseInOutCubic(collapse)))
	size := image.Pt(d.Size.X, h)
	if h <= 0 {
		return layout.Dimensions{Size: image.Pt(d.Size.X, 0)}
	}
	cl := clip.Rect{Max: size}.Push(gtx.Ops)
	rect := image.Rectangle{Max: d.Size}
	rr := gtx.Dp(th.Radius.Md)
	if x != 0 {
		if s.Background != nil {
			s.Background(gtx)
		} else {
			p := clamp01(abs32(x) / (s.Threshold * float32(max(1, st.width))))
			fillRRect(gtx, rect, rr, Mix(sc.SurfaceSunken, sc.Danger.Base, p))
			gs := gtx.Dp(20)
			gx := gtx.Dp(20)
			if x < 0 {
				gx = d.Size.X - gx - gs
			}
			o := opOffset(gtx, image.Pt(gx, (d.Size.Y-gs)/2))
			scale := 0.8 + 0.2*p
			c := f32.Pt(float32(gs)/2, float32(gs)/2)
			tr := op.Affine(f32.Affine2D{}.Scale(c, f32.Pt(scale, scale))).Push(gtx.Ops)
			Glyph(GlyphTrash, 20, Mix(sc.TextMuted, sc.Danger.On, p))(gtx)
			tr.Pop()
			o.Pop()
		}
	}
	o := opOffset(gtx, image.Pt(int(x), 0))
	call.Add(gtx.Ops)
	o.Pop()
	// The drag area stays put so pointer positions don't shift with the
	// content.
	area := clip.Rect(rect).Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	st.drag.Add(gtx.Ops)
	pass.Pop()
	area.Pop()
	cl.Pop()
	return layout.Dimensions{Size: size}
}
