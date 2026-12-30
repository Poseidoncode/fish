// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"math"

	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
)

// Split is the state of a split view: two panes with a divider between
// them that the user drags, or moves with the arrow keys once it has
// focus. A zero Split shows the panes at equal size.
type Split struct {
	// Ratio is the first pane's share of the space, from 0 to 1. Zero
	// means half.
	Ratio float32

	drag      gesture.Drag
	dragging  bool
	startPos  float32 // pointer position at the press, in split space
	startSize int     // first pane size at the press
	offset    int     // divider position in the last frame
	avail     int     // space shared by the panes in the last frame
	changed   bool
	focusKey  int
	semDescr  string
	semDescrR float32
}

// Changed reports whether the user moved the divider since the last call.
func (s *Split) Changed() bool {
	c := s.changed
	s.changed = false
	return c
}

// Dragging reports whether the divider is being dragged.
func (s *Split) Dragging() bool { return s.dragging }

// SplitStyle draws a Split.
type SplitStyle struct {
	State *Split
	// Axis is Horizontal for panes side by side, in reading direction,
	// and Vertical for one pane above the other.
	Axis layout.Axis
	// MinFirst and MinSecond are the smallest sizes of the panes; zero
	// means 48 dp. When the space is too small for both, the second
	// pane gives way first.
	MinFirst, MinSecond unit.Dp
	// Step is how far one arrow key press moves the divider, as a share
	// of the space; zero means 0.02. Shift moves five times as far, and
	// Home and End move to the limits.
	Step float32
	// Label names the divider for screen readers, such as "Resize
	// sidebar".
	Label  string
	first  layout.Widget
	second layout.Widget
	th     *Theme
}

// SplitOf returns a split view of first and second, side by side. Set
// Axis to Vertical to stack them. Splits nest: a pane may be a split.
func SplitOf(th *Theme, s *Split, first, second layout.Widget) SplitStyle {
	return SplitStyle{State: s, first: first, second: second, th: th}
}

// splitBar is the divider's visible width; splitGrip the width of its
// pointer and touch area.
const (
	splitBar  unit.Dp = 1
	splitGrip unit.Dp = 8
)

// Layout fills the space offered by gtx with the panes and the divider.
func (st SplitStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := st.th
	s := st.State
	sc := &th.Scheme
	size := gtx.Constraints.Max
	horiz := st.Axis == layout.Horizontal
	along := func(p image.Point) int {
		if horiz {
			return p.X
		}
		return p.Y
	}
	pt := func(a, cross int) image.Point {
		if horiz {
			return image.Pt(a, cross)
		}
		return image.Pt(cross, a)
	}
	total := along(size)
	cross := size.X + size.Y - total
	bar := max(1, gtx.Dp(splitBar))
	avail := max(0, total-bar)
	minA, minB := gtx.Dp(dpOr(st.MinFirst, 48)), gtx.Dp(dpOr(st.MinSecond, 48))
	// In a right-to-left window the first pane of a side-by-side split
	// is on the right, so positions along X are mirrored.
	rtl := horiz && isRTL(gtx)
	mirror := func(v float32) float32 {
		if rtl {
			return float32(total) - v
		}
		return v
	}

	ratio := s.Ratio
	if ratio <= 0 {
		ratio = 0.5
	}
	clampSize := func(a int) int {
		a = min(a, avail-minB)
		return max(0, min(max(a, minA), avail))
	}
	firstSize := clampSize(int(float32(avail)*ratio + 0.5))
	setSize := func(a int) {
		a = clampSize(a)
		if a != firstSize && avail > 0 {
			firstSize = a
			s.Ratio = float32(a) / float32(avail)
			s.changed = true
		}
	}

	// The drag: positions arrive in the coordinates of the divider's area
	// as it was laid out in the last frame.
	for {
		e, ok := s.drag.Update(gtx.Metric, gtx.Source, gesture.Axis(st.Axis))
		if !ok {
			break
		}
		pos := mirror(float32(s.offset) + float32(along(image.Pt(int(e.Position.X), int(e.Position.Y)))))
		switch e.Kind {
		case pointer.Press:
			s.dragging, s.startPos, s.startSize = true, pos, firstSize
			gtx.Execute(key.FocusCmd{Tag: &s.focusKey})
		case pointer.Drag:
			if s.dragging {
				setSize(s.startSize + int(pos-s.startPos))
			}
		case pointer.Release, pointer.Cancel:
			s.dragging = false
		}
	}
	// Arrow keys along the axis; in a right-to-left window Left grows the
	// first pane, which is on the right.
	for _, m := range navKeys(gtx, &s.focusKey) {
		step := st.Step
		if step <= 0 {
			step = 0.02
		}
		if m.Big {
			step *= 5
		}
		d := m.Y
		if horiz {
			d = m.X
			if rtl {
				d = -d
			}
		}
		switch {
		case m.Home:
			setSize(0)
		case m.End:
			setSize(avail)
		case d != 0:
			setSize(firstSize + int(math.Round(float64(float32(d)*step*float32(avail)))))
		}
	}
	s.avail = avail

	// The panes.
	firstPos, secondPos := 0, firstSize+bar
	if rtl {
		firstPos, secondPos = total-firstSize, 0
	}
	place := func(w layout.Widget, at, length int) {
		cg := gtx
		cg.Constraints = layout.Exact(pt(length, cross))
		t := opOffset(gtx, pt(at, 0))
		c := clip.Rect{Max: pt(length, cross)}.Push(gtx.Ops)
		w(cg)
		c.Pop()
		t.Pop()
	}
	place(st.first, firstPos, firstSize)
	place(st.second, secondPos, avail-firstSize)

	// The divider: a hairline, a wider grip for the pointer, and a focus
	// ring when the keyboard moves it.
	divAt := firstSize
	if rtl {
		divAt = total - firstSize - bar
	}
	focus := th.AnimateBool(gtx, &s.focusKey, slotFocus, th.keyFocus(gtx, &s.focusKey), th.Motion.Fast)
	hover := th.AnimateBool(gtx, &s.focusKey, slotHover, s.dragging || s.drag.Dragging(), th.Motion.Fast)
	line := image.Rectangle{Min: pt(divAt, 0), Max: pt(divAt+bar, cross)}
	fillRRect(gtx, line, 0, Mix(sc.Border, sc.Primary.Base, hover))
	grip := gtx.Dp(splitGrip)
	gripR := image.Rectangle{Min: pt(divAt+bar/2-grip/2, 0), Max: pt(divAt+bar/2-grip/2+grip, cross)}
	{
		a := clip.Rect(gripR).Push(gtx.Ops)
		s.drag.Add(gtx.Ops)
		event.Op(gtx.Ops, &s.focusKey)
		if horiz {
			pointer.CursorColResize.Add(gtx.Ops)
		} else {
			pointer.CursorRowResize.Add(gtx.Ops)
		}
		if st.Label != "" {
			semantic.LabelOp(st.Label).Add(gtx.Ops)
		}
		semantic.DescriptionOp(s.describe(firstSize, avail)).Add(gtx.Ops)
		a.Pop()
	}
	// Drag positions arrive relative to the grip.
	s.offset = along(gripR.Min)
	if focus > 0 {
		knob := image.Rectangle{Min: pt(divAt+bar/2-gtx.Dp(3), cross/2-gtx.Dp(16)), Max: pt(divAt+bar/2+gtx.Dp(3), cross/2+gtx.Dp(16))}
		focusRing(gtx, th, knob, gtx.Dp(3), focus)
	}
	return layout.Dimensions{Size: size}
}

// describe returns the first pane's share as a percentage, for screen
// readers, formatted only when it changes.
func (s *Split) describe(first, avail int) string {
	r := float32(0)
	if avail > 0 {
		r = float32(first) / float32(avail)
	}
	if s.semDescr == "" || r != s.semDescrR {
		s.semDescr, s.semDescrR = percent(r), r
	}
	return s.semDescr
}

func dpOr(v, def unit.Dp) unit.Dp {
	if v == 0 {
		return def
	}
	return v
}
