// SPDX-License-Identifier: Apache-2.0

package canvas

import (
	"testing"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/pointer"
)

// Pens draw with their pressure, tilt and eraser.
func TestPenEvents(t *testing.T) {
	if !PenPressure() {
		t.Fatal("PenPressure is false")
	}
	h := newViewHarness(1000, 500)
	h.frame()
	at := f32.Pt(300, 300)
	h.send(
		pointer.Event{Kind: pointer.Move, Source: pointer.Pen, Position: at.Sub(f32.Pt(5, 0))},
		pointer.Event{Kind: pointer.Press, Source: pointer.Pen, Buttons: pointer.ButtonPrimary, Position: at, Pressure: 0.2},
		pointer.Event{Kind: pointer.Move, Source: pointer.Pen, Buttons: pointer.ButtonPrimary, Position: at.Add(f32.Pt(10, 0)), Pressure: 0.7, Tilt: f32.Pt(30, -10), Twist: 90, Eraser: true},
		pointer.Event{Kind: pointer.Release, Source: pointer.Pen, Position: at.Add(f32.Pt(10, 0))},
	)
	if len(h.events) != 4 {
		t.Fatalf("%d events: %+v", len(h.events), h.events)
	}
	hover, press, drag, release := h.events[0], h.events[1], h.events[2], h.events[3]
	if hover.Kind != pointer.Move || !hover.Pen || hover.Pressure != 0 {
		t.Errorf("hover %+v", hover)
	}
	if press.Pressure != 0.2 || !press.Pen {
		t.Errorf("press %+v", press)
	}
	if drag.Pressure != 0.7 || drag.Tilt != f32.Pt(30, -10) || drag.Twist != 90 || !drag.Eraser {
		t.Errorf("drag %+v", drag)
	}
	if release.Pressure != 0 {
		t.Errorf("release %+v", release)
	}
}
