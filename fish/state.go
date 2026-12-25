// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// gestures holds pointer state that some styles need beyond what Gio's
// widget state offers, kept by the theme and keyed like animations.
type gestures struct {
	hover   gesture.Hover
	click   gesture.Click
	hovered bool
	since   time.Time
	seen    time.Time
}

func (th *Theme) gestures(gtx layout.Context, id any) *gestures {
	if th.states == nil {
		th.states = make(map[any]*gestures)
	}
	g, ok := th.states[id]
	if !ok {
		g = &gestures{}
		th.states[id] = g
	}
	g.seen = gtx.Now
	if len(th.states) > 64 && gtx.Now.Sub(th.statesSwept) > 10*time.Second {
		th.statesSwept = gtx.Now
		for k, v := range th.states {
			if gtx.Now.Sub(v.seen) > 30*time.Second {
				delete(th.states, k)
			}
		}
	}
	return g
}

// trackHover processes hover events for id and registers a pass-through
// hover area of the given size. It reports whether the pointer is inside,
// and since when.
func (th *Theme) trackHover(gtx layout.Context, id any, size image.Point) (bool, time.Time) {
	g := th.gestures(gtx, id)
	th.noteHover(id)
	h := g.hover.Update(gtx.Source)
	if h != g.hovered {
		g.hovered = h
		g.since = gtx.Now
		// The widget read the old state earlier in this frame.
		th.invalidate(gtx, op.InvalidateCmd{})
	}
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	g.hover.Add(gtx.Ops)
	return g.hovered, g.since
}

// Hovered reports whether the pointer is over a region of the given size at
// the current offset, for building custom hover effects. id must be stable
// across frames.
func (th *Theme) Hovered(gtx layout.Context, id any, size image.Point) bool {
	h, _ := th.trackHover(gtx, id, size)
	return h
}
