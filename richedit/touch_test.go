// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/io/pointer"
)

// button returns the middle of the bar's button of that name.
func (w *window) button(label string) (image.Point, bool) {
	for _, n := range w.router.AppendSemantics(nil) {
		if n.Desc.Label == label {
			b := n.Desc.Bounds
			return b.Min.Add(b.Max).Div(2), true
		}
	}
	return image.Point{}, false
}

// at returns the middle of the caret at pos, in window coordinates.
func (w *window) at(pos int) (float32, float32) {
	r := touchText{w.ed}.CaretBounds(pos).Add(w.ed.input.origin)
	return float32(r.Min.X), float32(r.Min.Y+r.Max.Y) / 2
}

func (w *window) tap(p image.Point) {
	w.point(pointer.Press, pointer.Touch, float32(p.X), float32(p.Y))
	w.point(pointer.Release, pointer.Touch, float32(p.X), float32(p.Y))
	w.frame()
}

func (w *window) hold(x, y float32) {
	w.point(pointer.Press, pointer.Touch, x, y)
	w.wait(600 * time.Millisecond)
	w.frame()
	w.point(pointer.Release, pointer.Touch, x, y)
	w.frame()
}

// dragHandle drags the handle of the end at from until that end is at to.
// The handle hangs under the caret, to the left of the start and to the
// right of the end.
func (w *window) dragHandle(from, to int, side float32) {
	fx, _ := w.at(from)
	r := touchText{w.ed}.CaretBounds(from).Add(w.ed.input.origin)
	x, y := fx+9*side, float32(r.Max.Y)+9
	ax, ay := w.at(from)
	bx, by := w.at(to)
	w.point(pointer.Press, pointer.Touch, x, y)
	w.point(pointer.Move, pointer.Touch, x+(bx-ax)/2, y+(by-ay)/2)
	w.point(pointer.Move, pointer.Touch, x+bx-ax, y+by-ay)
	w.point(pointer.Release, pointer.Touch, x+bx-ax, y+by-ay)
	w.frame()
}

func touchWindow(t *testing.T, md string) (*Editor, *window) {
	t.Helper()
	e := new(Editor)
	e.SetMarkdown(md)
	e.SetCaret(0, 0)
	return e, newWindow(e, image.Pt(400, 300))
}

func selected(e *Editor) string {
	a, b := e.Selection()
	return e.plain(a, b, false)
}

func TestHoldSelectsAWord(t *testing.T) {
	e, w := touchWindow(t, "first\n\nalpha beta gamma\n\n中文段落\n")
	if _, ok := w.button(w.th.Strings.Copy); ok {
		t.Fatal("a bar with nothing held")
	}
	w.hold(w.at(8)) // in "alpha"
	if got := selected(e); got != "alpha" {
		t.Errorf("held on the second paragraph: selected %q, want alpha", got)
	}
	for _, label := range []string{w.th.Strings.Cut, w.th.Strings.Copy, w.th.Strings.Paste, w.th.Strings.SelectAll} {
		if _, ok := w.button(label); !ok {
			t.Errorf("the bar has no %q", label)
		}
	}
	// Han is written without spaces: one character is held at a time.
	at := strings.Index(e.plain(0, e.Len(), false), "中")
	at = len([]rune(e.plain(0, e.Len(), false)[:at]))
	w.tap(image.Pt(380, 280))
	x, y := w.at(at)
	w.hold(x+2, y)
	if got := selected(e); got != "中" {
		t.Errorf("held on Chinese: selected %q, want 中", got)
	}
}

func TestMouseShowsNoHandles(t *testing.T) {
	e, w := touchWindow(t, "alpha beta gamma\n")
	x, y := w.at(2)
	w.point(pointer.Press, pointer.Mouse, x, y)
	w.wait(600 * time.Millisecond)
	w.frame()
	w.point(pointer.Release, pointer.Mouse, x, y)
	w.frame()
	if got := selected(e); got != "" {
		t.Errorf("a held mouse selected %q", got)
	}
	e.SetCaret(5, 0)
	w.frame()
	w.frame()
	if e.input.touch.Shown() {
		t.Error("handles for a mouse's selection")
	}
}

func TestDragHandles(t *testing.T) {
	e, w := touchWindow(t, "alpha beta gamma\n\ndelta epsilon\n")
	w.hold(w.at(8)) // "beta"
	if got := selected(e); got != "beta" {
		t.Fatalf("selected %q, want beta", got)
	}
	w.dragHandle(10, 16, 1)
	if got := selected(e); got != "beta gamma" {
		t.Errorf("the end dragged on: selected %q, want %q", got, "beta gamma")
	}
	w.dragHandle(6, 0, -1)
	if got := selected(e); got != "alpha beta gamma" {
		t.Errorf("the start dragged back: selected %q", got)
	}
	// Down into the next paragraph.
	w.dragHandle(16, 22, 1)
	if a, b := e.Selection(); a != 0 || b != 22 {
		t.Errorf("the end dragged down: %d to %d, want 0 to 22", a, b)
	}
	// An end is not dragged onto the other.
	w.dragHandle(22, 0, 1)
	if a, b := e.Selection(); a == b {
		t.Errorf("the ends met at %d", a)
	}
}

func TestTouchBar(t *testing.T) {
	e, w := touchWindow(t, "alpha **beta** gamma\n")
	press := func(label string) {
		t.Helper()
		p, ok := w.button(label)
		if !ok {
			t.Fatalf("no button %q", label)
		}
		w.tap(p)
	}
	copied := func() map[string]string {
		m := map[string]string{}
		for _, it := range w.router.WriteClipboardItems() {
			m[it.Type] = string(it.Data)
		}
		return m
	}

	w.hold(w.at(8))
	press(w.th.Strings.Copy)
	c := copied()
	if c["application/text"] != "beta" || !strings.Contains(c["text/html"], "beta</") {
		t.Errorf("copied %q", c)
	}
	if got := selected(e); got != "" {
		t.Errorf("%q still selected after Copy", got)
	}
	if _, ok := w.button(w.th.Strings.Copy); ok {
		t.Error("the bar stayed after Copy")
	}

	w.tap(image.Pt(380, 280))
	w.hold(w.at(8))
	press(w.th.Strings.Cut)
	if got := e.plain(0, e.Len(), false); got != "alpha  gamma" {
		t.Errorf("after Cut: %q", got)
	}
	if !e.Changed() {
		t.Error("Cut reported no change")
	}

	w.tap(image.Pt(380, 280))
	w.hold(w.at(2))
	press(w.th.Strings.SelectAll)
	if got := selected(e); got != "alpha  gamma" {
		t.Errorf("Select all selected %q", got)
	}
	if _, ok := w.button(w.th.Strings.Copy); !ok {
		t.Error("the bar left after Select all")
	}
}
