// SPDX-License-Identifier: Apache-2.0

package studio

import (
	"testing"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/pointer"
)

// Light pressure paints a thinner line, and the eraser end erases.
func TestPenPressure(t *testing.T) {
	h := newHarness(false)
	h.frames(3)
	h.s.size.Value = 40
	h.s.hard.Value = 100
	h.s.flow.Value = 100
	h.frame()
	stroke := func(y, pressure float32, eraser bool) {
		a, b := h.canvasAt(f32.Pt(200, y)), h.canvasAt(f32.Pt(600, y))
		h.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Pen, Buttons: pointer.ButtonPrimary, Position: a, Pressure: pressure, Eraser: eraser})
		h.frame()
		for i := 1; i <= 8; i++ {
			h.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Pen, Buttons: pointer.ButtonPrimary, Position: a.Add(b.Sub(a).Mul(float32(i) / 8)), Pressure: pressure, Eraser: eraser})
			h.frame()
		}
		h.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Pen, Position: b, Eraser: eraser})
		h.frame()
	}
	width := func(y int) int {
		n := 0
		for dy := -30; dy <= 30; dy++ {
			if c := h.s.Image.RGBAAt(400, y+dy); c.R < 200 {
				n++
			}
		}
		return n
	}
	stroke(200, 1, false)
	stroke(400, 0.25, false)
	full, light := width(200), width(400)
	if full < 35 || light > full/2 || light == 0 {
		t.Fatalf("line widths %d at full pressure and %d at a quarter", full, light)
	}
	stroke(200, 1, true)
	if c := h.s.Image.RGBAAt(400, 200); c.A != 0 {
		t.Fatalf("the eraser end left %v", c)
	}
}
