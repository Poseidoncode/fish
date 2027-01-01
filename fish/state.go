// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"github.com/Poseidoncode/fish/internal/touchsel"
	"github.com/Poseidoncode/loaves/io/event"
	"image"
	"time"

	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
)

// gestures holds pointer state that some styles need beyond what Gio's
// widget state offers, kept by the theme and keyed like animations.
type gestures struct {
	hover   gesture.Hover
	click   gesture.Click
	hovered bool
	since   time.Time
	seen    time.Time
	// touch is the finger's selection of an editor or selectable text.
	touch *touchsel.State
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

// KeyFocused reports whether tag has focus that came from the keyboard,
// so a custom widget shows a focus ring only then, as Fish's own do. It
// also makes tag focusable with Tab.
//
// Experimental: added for the dock package (v1.9); it may change or be
// removed in any minor release of Fish v1.
func (th *Theme) KeyFocused(gtx layout.Context, tag event.Tag) bool {
	return th.keyFocus(gtx, tag)
}

// FocusRing draws the theme's focus ring just outside r, with corners of
// the given radius in pixels.
//
// Experimental: added for the dock package (v1.9); it may change or be
// removed in any minor release of Fish v1.
func FocusRing(gtx layout.Context, th *Theme, r image.Rectangle, radius int) {
	focusRing(gtx, th, r, radius, 1)
}
