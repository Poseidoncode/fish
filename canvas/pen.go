// SPDX-License-Identifier: Apache-2.0

package canvas

import (
	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/pointer"
)

// PenPressure reports whether this build reads pressure and tilt from
// pens, which Loaves always does. It is kept for programs written when
// Fish also ran on Gio, which has no pen fields.
func PenPressure() bool { return true }

// penFields returns the pen readings of e.
func penFields(e pointer.Event) (pressure float32, tilt f32.Point, twist float32, eraser, pen bool) {
	if e.Source != pointer.Pen {
		return 0, f32.Point{}, 0, false, false
	}
	return e.Pressure, e.Tilt, e.Twist, e.Eraser, true
}
