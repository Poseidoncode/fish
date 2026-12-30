// SPDX-License-Identifier: Apache-2.0

package fishtest

import (
	"image"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/pointer"
)

// touch returns a touch event of one finger, as phones send them: no
// buttons, a pointer ID.
func (w *Window) touch(kind pointer.Kind, p image.Point) pointer.Event {
	return pointer.Event{
		Kind:      kind,
		Source:    pointer.Touch,
		PointerID: 1,
		Time:      w.eventTime(),
		Position:  f32.Pt(float32(p.X), float32(p.Y)),
	}
}

// TapAt taps p, in pixels, with a finger.
func (w *Window) TapAt(p image.Point) {
	w.t.Helper()
	w.queue(w.touch(pointer.Press, p), w.touch(pointer.Release, p))
}

// SwipeFrom moves a finger from one point to another in steps and lifts
// it, as a phone reports a swipe; it takes about a quarter of a second
// of the window's clock, slow enough not to fling a list.
func (w *Window) SwipeFrom(from, to image.Point) {
	w.t.Helper()
	w.queue(w.touch(pointer.Press, from))
	const steps = 10
	for i := 1; i <= steps; i++ {
		w.Advance(25 * time.Millisecond)
		w.queue(w.touch(pointer.Move, from.Add(to.Sub(from).Mul(i).Div(steps))))
	}
	w.Advance(100 * time.Millisecond) // a pause stops a fling
	w.queue(w.touch(pointer.Move, to), w.touch(pointer.Release, to))
}

// KeyboardShown reports whether the window asked to show the soft
// keyboard, as a phone does when a text field takes the focus.
func (w *Window) KeyboardShown() bool {
	return w.router.TextInputState() == input.TextInputOpen
}

// Tap taps the middle of the control with a finger; for a text field,
// the middle of its editor, as Type does.
func (e *Element) Tap() {
	e.w.t.Helper()
	e.w.TapAt(e.editorCenter())
}

// Swipe moves a finger from the middle of the control by (dx, dy)
// pixels.
func (e *Element) Swipe(dx, dy int) {
	e.w.t.Helper()
	m := e.mid()
	e.w.SwipeFrom(m, m.Add(image.Pt(dx, dy)))
}
