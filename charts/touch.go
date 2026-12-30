// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"math"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
)

// longPress is how long a finger rests before the chart shows its
// crosshair and tooltip.
const longPress = 500 * time.Millisecond

// touchState follows up to two fingers: one finger pans, two pinch to
// zoom, and a finger that rests shows the tooltip until it lifts.
type touchState struct {
	ids     [2]pointer.ID
	pos     [2]f32.Point
	n       int
	pressAt f32.Point
	pressT  time.Time
	waiting bool // one finger is down and has not moved far
	holding bool // a long press: the finger moves the crosshair
}

func (t *touchState) index(id pointer.ID) int {
	for i := 0; i < t.n; i++ {
		if t.ids[i] == id {
			return i
		}
	}
	return -1
}

// spread is the horizontal distance between two fingers, at least min.
func spread(a, b f32.Point, min float32) float32 {
	return float32(math.Max(float64(min), math.Abs(float64(a.X-b.X))))
}

func (c *Chart) touchEvent(gtx layout.Context, e pointer.Event) {
	t := &c.touch
	switch e.Kind {
	case pointer.Press:
		if t.n == len(t.ids) {
			return
		}
		t.ids[t.n], t.pos[t.n] = e.PointerID, e.Position
		t.n++
		if t.n == 1 {
			t.holding = false
			if c.doubled(gtx) {
				t.waiting, c.dragging = false, false
				return
			}
			c.dragging, c.dragX = true, e.Position.X
			t.waiting, t.pressAt, t.pressT = true, e.Position, gtx.Now
			return
		}
		// A second finger starts a pinch and ends a long press.
		c.lastPress = time.Time{}
		if t.holding {
			c.boundary.Invalidate()
		}
		t.waiting, t.holding = false, false
		c.dragging, c.hovering = false, false
	case pointer.Drag:
		i := t.index(e.PointerID)
		if i < 0 {
			return
		}
		if t.n == 2 {
			minD := float32(gtx.Dp(24))
			oldMid := t.pos[0].Add(t.pos[1]).Mul(0.5)
			oldD := spread(t.pos[0], t.pos[1], minD)
			t.pos[i] = e.Position
			mid := t.pos[0].Add(t.pos[1]).Mul(0.5)
			c.pan(mid.X - oldMid.X)
			c.zoom(mid.X, float64(oldD/spread(t.pos[0], t.pos[1], minD)))
			return
		}
		t.pos[i] = e.Position
		if t.holding {
			c.hover = e.Position
			return
		}
		if t.waiting {
			d := e.Position.Sub(t.pressAt)
			if slop := float32(gtx.Dp(8)); d.X*d.X+d.Y*d.Y > slop*slop {
				t.waiting = false
			}
		}
		if c.dragging {
			c.pan(e.Position.X - c.dragX)
			c.dragX = e.Position.X
		}
	case pointer.Release, pointer.Cancel:
		i := t.index(e.PointerID)
		if i < 0 {
			return
		}
		t.n--
		if i == 0 {
			t.ids[0], t.pos[0] = t.ids[1], t.pos[1]
		}
		if t.holding {
			c.hovering = false
			c.boundary.Invalidate()
		}
		t.waiting, t.holding = false, false
		// The finger left after a pinch pans on.
		c.dragging = t.n == 1 && e.Kind == pointer.Release
		if c.dragging {
			c.dragX = t.pos[0].X
		}
	}
}

// touchTimer turns a resting finger into a long press, and asks for a
// frame at the moment it will.
func (c *Chart) touchTimer(gtx layout.Context) {
	t := &c.touch
	if !t.waiting {
		return
	}
	at := t.pressT.Add(longPress)
	if gtx.Now.Before(at) {
		gtx.Execute(op.InvalidateCmd{At: at})
		return
	}
	t.waiting, t.holding = false, true
	c.dragging = false
	c.lastPress = time.Time{}
	c.hover, c.hovering = t.pressAt, true
	c.boundary.Invalidate()
}
