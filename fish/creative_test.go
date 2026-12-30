// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/widget"
)

// numberAt lays out one number input in a 200 px wide box.
func numberAt(h *harness, st *NumberInputStyle) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return h.th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = 200
			return st.Layout(gtx)
		})
	}
}

func dragX(h *harness, w layout.Widget, from, to float32, mods key.Modifiers) {
	y := float32(10)
	h.router.Queue(
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(from, y)},
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(from, y), Modifiers: mods},
	)
	h.frame(w)
	for x := from; ; {
		step := float32(5)
		if to < from {
			step = -5
		}
		x += step
		if (step > 0 && x > to) || (step < 0 && x < to) {
			x = to
		}
		h.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y), Modifiers: mods})
		h.frame(w)
		if x == to {
			break
		}
	}
	h.router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(to, y), Modifiers: mods})
	h.frame(w)
}

func TestNumberInputDrag(t *testing.T) {
	h := newHarness(false)
	n := NumberField{Value: 50}
	st := NumberInput(h.th, &n, "Size")
	st.Min, st.Max, st.Unit = 1, 500, "px"
	w := numberAt(h, &st)
	h.frames(2, w)
	// One step per 4 px.
	dragX(h, w, 100, 143, 0)
	if n.Value != 60 || !n.Changed() || n.Dragging() || n.Editing() {
		t.Fatalf("after 43 px: value %v, want 60 (dragging %v, editing %v)", n.Value, n.Dragging(), n.Editing())
	}
	dragX(h, w, 100, 80, key.ModShift)
	if n.Value != 10 {
		t.Fatalf("after 20 px left with Shift: %v, want 10", n.Value)
	}
	dragX(h, w, 100, 0, key.ModShift)
	if n.Value != 1 {
		t.Fatalf("dragging past Min: %v, want 1", n.Value)
	}
	st.Decimals = 1
	dragX(h, w, 100, 125, key.ModAlt)
	if math.Abs(n.Value-1.6) > 1e-9 {
		t.Fatalf("after 25 px with Alt: %v, want 1.6", n.Value)
	}
}

func TestNumberInputTyping(t *testing.T) {
	h := newHarness(false)
	n := NumberField{Value: 12}
	st := NumberInput(h.th, &n, "W")
	w := numberAt(h, &st)
	h.frames(2, w)
	// A click without moving edits the value as text, all of it selected.
	h.click(image.Pt(100, 10))
	h.frames(2, w)
	if !n.Editing() || !h.focused(&n.editor) {
		t.Fatalf("a click did not start editing")
	}
	if s, e := n.editor.Selection(); min(s, e) != 0 || max(s, e) != 2 {
		t.Fatalf("selection %d..%d, want all of \"12\"", s, e)
	}
	n.editor.SetText("120/2+4")
	h.router.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	h.frames(2, w)
	if n.Value != 64 || n.Editing() || !n.Changed() {
		t.Fatalf("after typing 120/2+4: %v (editing %v), want 64", n.Value, n.Editing())
	}
	if !h.focused(&n.focusKey) {
		t.Fatalf("focus left the field after Enter")
	}
	// Escape restores the old value.
	h.router.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	h.frames(2, w)
	n.editor.SetText("999")
	h.router.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	h.frames(2, w)
	if n.Value != 64 || n.Editing() {
		t.Fatalf("Escape: %v, want 64 kept", n.Value)
	}
	// Arrow keys step, Shift ten steps.
	h.router.Queue(key.Event{Name: key.NameUpArrow, State: key.Press}, key.Event{Name: key.NameRightArrow, Modifiers: key.ModShift, State: key.Press})
	h.frames(2, w)
	if n.Value != 75 {
		t.Fatalf("after Up and Shift+Right: %v, want 75", n.Value)
	}
	// Typing a digit into the focused field starts editing with it.
	h.router.Queue(key.EditEvent{Text: "3"})
	h.frames(2, w)
	if !n.Editing() || n.editor.Text() != "3" {
		t.Fatalf("typing 3: editing %v, text %q", n.Editing(), n.editor.Text())
	}
	// Leaving the field keeps what was typed; nonsense is ignored.
	n.editor.SetText("abc")
	h.router.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	h.frames(2, w)
	if n.Value != 75 || n.Editing() {
		t.Fatalf("after typing abc: %v, want 75 kept", n.Value)
	}
}

// TestEvalNumberRefusesHugeInput checks that a long paste is refused
// instead of overflowing the stack, which would end the program.
func TestEvalNumberRefusesHugeInput(t *testing.T) {
	for _, s := range []string{
		strings.Repeat("-", 5_000_000) + "1",
		strings.Repeat("(", 100) + "1" + strings.Repeat(")", 100),
		strings.Repeat("-", 100) + "1",
		strings.Repeat("1+", 10_000) + "1",
	} {
		if _, ok := evalNumber(s, '.', ',', ""); ok {
			t.Errorf("a %d-byte expression was accepted", len(s))
		}
	}
	// Ordinary nesting still works.
	if v, ok := evalNumber(strings.Repeat("(", 20)+"2*3"+strings.Repeat(")", 20)+"--1", '.', ',', ""); !ok || v != 7 {
		t.Errorf("nested sum = %v, %v; want 7", v, ok)
	}
}

func TestEvalNumber(t *testing.T) {
	for _, c := range []struct {
		in       string
		dec, grp rune
		unit     string
		want     float64
		ok       bool
	}{
		{"12", '.', ',', "", 12, true},
		{"-3.5", '.', ',', "", -3.5, true},
		{"12,345.5", '.', ',', "", 12345.5, true},
		{"1.234,5", ',', '.', "", 1234.5, true},
		{"2*(3+4)", '.', ',', "", 14, true},
		{" 50 px ", '.', ',', "px", 50, true},
		{"10÷4", '.', ',', "", 2.5, true},
		{"--2", '.', ',', "", 2, true},
		{"1/0", '.', ',', "", 0, false},
		{"2+", '.', ',', "", 0, false},
		{"(2", '.', ',', "", 0, false},
		{"", '.', ',', "", 0, false},
		{"abc", '.', ',', "", 0, false},
	} {
		got, ok := evalNumber(c.in, c.dec, c.grp, c.unit)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("evalNumber(%q) = %v, %v; want %v, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestNumberInputSteadyAllocs(t *testing.T) {
	h := newHarness(false)
	n := NumberField{Value: 50}
	st := NumberInput(h.th, &n, "Size")
	st.Unit = "px"
	w := numberAt(h, &st)
	h.frames(3, w)
	if a := testing.AllocsPerRun(20, func() { h.frame(w) }); a > 12 {
		t.Errorf("%v allocations per steady frame", a)
	}
}

// shortcutFrames lays out a window with a text field and a button, then
// runs the shortcuts, recording their events.
type shortcutApp struct {
	h      *harness
	keys   Shortcuts
	field  widget.Editor
	button widget.Clickable
	got    []ShortcutEvent
}

func (a *shortcutApp) layout(gtx layout.Context) layout.Dimensions {
	return a.h.th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
		d := Column(gtx, 8,
			TextField(a.h.th, &a.field, "Name", "").Layout,
			Button(a.h.th, &a.button, "OK").Layout,
		)
		a.got = append(a.got, a.keys.Update(gtx, a.h.th)...)
		return d
	})
}

func (a *shortcutApp) take() []ShortcutEvent {
	g := a.got
	a.got = nil
	return g
}

func ev(id string, k ShortcutKind) ShortcutEvent { return ShortcutEvent{ID: id, Kind: k} }

func TestShortcutsCommands(t *testing.T) {
	a := &shortcutApp{h: newHarness(false)}
	a.field.SingleLine = true
	a.keys.Add("undo", Shortcut{key.ModShortcut, "Z"})
	a.keys.Add("redo", Shortcut{key.ModShortcut | key.ModShift, "Z"}, Shortcut{key.ModShortcut, "Y"})
	a.keys.Add("brush", Shortcut{Name: "B"})
	w := a.layout
	a.h.frames(2, w)
	a.h.router.Queue(
		key.Event{Name: "Z", Modifiers: key.ModShortcut, State: key.Press},
		key.Event{Name: "Z", Modifiers: key.ModShortcut, State: key.Press}, // a repeat
		key.Event{Name: "Z", Modifiers: key.ModShortcut | key.ModShift, State: key.Press},
		key.Event{Name: "Y", Modifiers: key.ModShortcut, State: key.Press},
		key.Event{Name: "B", State: key.Press},
		key.Event{Name: "B", Modifiers: key.ModShift, State: key.Press}, // not bound
	)
	a.h.frames(2, w)
	want := []ShortcutEvent{ev("undo", ShortcutPress), ev("undo", ShortcutPress), ev("redo", ShortcutPress), ev("redo", ShortcutPress), ev("brush", ShortcutPress)}
	if got := a.take(); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	// While the text field has focus, B is typing; Ctrl+Z still runs.
	a.h.click(image.Pt(100, 40))
	a.h.frames(2, w)
	if !a.h.focused(&a.field) {
		t.Fatal("the text field did not take focus")
	}
	a.take()
	a.h.router.Queue(
		key.Event{Name: "B", State: key.Press},
		key.Event{Name: "Y", Modifiers: key.ModShortcut, State: key.Press},
	)
	a.h.frames(2, w)
	if got := a.take(); !slices.Equal(got, []ShortcutEvent{ev("redo", ShortcutPress)}) {
		t.Fatalf("with the field focused: %v, want only redo", got)
	}
	if got := a.keys.Label("redo"); got != "Ctrl+Shift+Z" && got != "⇧⌘Z" {
		t.Errorf("Label(redo) = %q", got)
	}
	if got := (Shortcut{key.ModShortcut, key.NameDeleteBackward}).String(); got != "Ctrl+Backspace" && got != "⌘⌫" {
		t.Errorf("String = %q", got)
	}
}

func TestShortcutsSpring(t *testing.T) {
	a := &shortcutApp{h: newHarness(false)}
	a.keys.AddSpring("hand", Shortcut{Name: key.NameSpace})
	w := a.layout
	a.h.frames(2, w)
	press := key.Event{Name: key.NameSpace, State: key.Press}
	release := key.Event{Name: key.NameSpace, State: key.Release}

	// A tap: down and up within TapTime.
	a.h.router.Queue(press)
	a.h.frame(w)
	if !a.keys.Held("hand") {
		t.Fatal("not held after the press")
	}
	a.h.router.Queue(release)
	a.h.frames(4, w)
	if got := a.take(); !slices.Equal(got, []ShortcutEvent{ev("hand", ShortcutHold), ev("hand", ShortcutTap)}) {
		t.Fatalf("tap: %v", got)
	}

	// A hold, with keyboard repeats as Windows and macOS send them
	// (presses), as X11 sends them (release-press pairs), and Shift
	// pressed on the way.
	a.h.router.Queue(press)
	a.h.frame(w)
	for i := 0; i < 20; i++ {
		e := press
		if i == 10 {
			e.Modifiers = key.ModShift
		}
		if i%2 == 0 {
			a.h.router.Queue(release, e)
		} else {
			a.h.router.Queue(e)
		}
		a.h.frame(w)
	}
	if !a.keys.Held("hand") {
		t.Fatal("repeats ended the hold")
	}
	a.h.router.Queue(key.Event{Name: key.NameSpace, State: key.Release, Modifiers: key.ModShift})
	a.h.frames(4, w)
	if got := a.take(); !slices.Equal(got, []ShortcutEvent{ev("hand", ShortcutHold), ev("hand", ShortcutRelease)}) {
		t.Fatalf("hold: %v", got)
	}

	// Reset ends a hold whose release never comes.
	a.h.router.Queue(press)
	a.h.frame(w)
	a.keys.Reset()
	a.h.frame(w)
	if got := a.take(); !slices.Equal(got, []ShortcutEvent{ev("hand", ShortcutHold), ev("hand", ShortcutRelease)}) || a.keys.Held("hand") {
		t.Fatalf("reset: %v", got)
	}

	// A focused button keeps Space for itself.
	a.h.router.Source().Execute(key.FocusCmd{Tag: &a.button})
	a.h.frames(2, w)
	a.take()
	if !a.h.focused(&a.button) {
		t.Fatal("the button did not take focus")
	}
	a.h.router.Queue(press, release)
	a.h.frames(4, w)
	if got := a.take(); len(got) != 0 {
		t.Fatalf("Space on a focused button reached the shortcuts: %v", got)
	}
}

func TestShortcutsTapTime(t *testing.T) {
	a := &shortcutApp{h: newHarness(false)}
	a.keys.AddSpring("hand", Shortcut{Name: key.NameSpace})
	a.keys.TapTime = time.Second
	w := a.layout
	a.h.frames(2, w)
	a.h.router.Queue(key.Event{Name: key.NameSpace, State: key.Press})
	a.h.frames(30, w) // 480 ms
	a.h.router.Queue(key.Event{Name: key.NameSpace, State: key.Release})
	a.h.frames(4, w)
	if got := a.take(); !slices.Equal(got, []ShortcutEvent{ev("hand", ShortcutHold), ev("hand", ShortcutTap)}) {
		t.Fatalf("got %v", got)
	}
	a.keys.Remove("hand")
	if a.keys.Keys("hand") != nil || a.keys.Label("hand") != "" {
		t.Fatal("Remove left the key")
	}
}

// A number field that was dragged, or typed into, leaves Space to a
// spring-loaded shortcut.
func TestNumberInputLeavesSpace(t *testing.T) {
	a := &shortcutApp{h: newHarness(false)}
	a.keys.AddSpring("hand", Shortcut{Name: key.NameSpace})
	n := NumberField{Value: 5}
	st := NumberInput(a.h.th, &n, "Size")
	w := func(gtx layout.Context) layout.Dimensions {
		return a.h.th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = 200
			d := st.Layout(gtx)
			a.got = append(a.got, a.keys.Update(gtx, a.h.th)...)
			return d
		})
	}
	a.h.frames(2, w)
	dragX(a.h, w, 100, 120, 0)
	if n.Value != 10 || a.h.focused(&n.focusKey) || a.h.focused(&n.editor) {
		t.Fatalf("after a drag: value %v, field focused %v", n.Value, a.h.focused(&n.focusKey))
	}
	a.h.click(image.Pt(100, 10))
	a.h.frames(2, w)
	a.h.router.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	a.h.frames(2, w)
	if !a.h.focused(&n.focusKey) {
		t.Fatal("the field lost focus after Enter")
	}
	a.take()
	a.h.router.Queue(key.Event{Name: key.NameSpace, State: key.Press})
	a.h.frames(2, w)
	if !a.keys.Held("hand") || n.Editing() {
		t.Fatalf("Space with the field focused: held %v, editing %v", a.keys.Held("hand"), n.Editing())
	}
	// While typing, Space is typing.
	a.h.router.Queue(key.Event{Name: key.NameSpace, State: key.Release})
	a.h.frames(4, w)
	a.h.router.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	a.h.frames(2, w)
	if !n.Editing() {
		t.Fatal("Enter did not start editing")
	}
	a.take()
	a.h.router.Queue(key.Event{Name: key.NameSpace, State: key.Press})
	a.h.frames(2, w)
	if got := a.take(); len(got) != 0 {
		t.Fatalf("Space while typing reached the shortcuts: %v", got)
	}
}
