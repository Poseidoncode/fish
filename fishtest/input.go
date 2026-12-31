// SPDX-License-Identifier: Apache-2.0

package fishtest

import (
	"fmt"
	"image"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/clipboard"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/transfer"
)

// queue delivers events and runs frames, so handlers see them and the
// widgets update: the frame that delivers them, one more for state that
// widgets read at the start of a frame, and more while the window asks to
// be drawn again at once, as a window on the screen would be. In a live
// window the events go through the same router, ahead of what the person
// at the screen does.
func (w *Window) queue(evs ...event.Event) {
	w.t.Helper()
	w.router.Queue(evs...)
	w.Frame()
	w.Frame()
	for range 4 {
		t, ok := w.router.WakeupTime()
		if !ok || t.After(w.now.Add(w.cfg.step)) {
			break
		}
		w.Frame()
	}
}

func (w *Window) eventTime() time.Duration { return w.now.Sub(w.cfg.start) }

func (w *Window) ptr(kind pointer.Kind, p image.Point, buttons pointer.Buttons) pointer.Event {
	return pointer.Event{
		Kind:     kind,
		Source:   pointer.Mouse,
		Time:     w.eventTime(),
		Buttons:  buttons,
		Position: f32.Pt(float32(p.X), float32(p.Y)),
	}
}

// MoveTo moves the mouse to p, in pixels.
func (w *Window) MoveTo(p image.Point) {
	w.t.Helper()
	// The router turns a move with a pressed button into a drag.
	w.pos = p
	w.queue(w.ptr(pointer.Move, p, pointer.Buttons(w.buttons)))
}

// ClickAt clicks the primary mouse button at p, in pixels.
func (w *Window) ClickAt(p image.Point) {
	w.t.Helper()
	w.clickAt(p, pointer.ButtonPrimary, 1)
}

func (w *Window) clickAt(p image.Point, b pointer.Buttons, n int) {
	w.t.Helper()
	if p != w.pos {
		w.MoveTo(p)
	}
	for range n {
		w.queue(w.ptr(pointer.Press, p, b))
		w.queue(w.ptr(pointer.Release, p, 0))
	}
}

// DragFrom presses the primary button at from, moves to to in steps,
// a frame each, and releases it there.
func (w *Window) DragFrom(from, to image.Point) {
	w.t.Helper()
	if from != w.pos {
		w.MoveTo(from)
	}
	w.queue(w.ptr(pointer.Press, from, pointer.ButtonPrimary))
	w.buttons = int(pointer.ButtonPrimary)
	const steps = 8
	for i := 1; i <= steps; i++ {
		p := from.Add(to.Sub(from).Mul(i).Div(steps))
		w.MoveTo(p)
	}
	w.buttons = 0
	w.queue(w.ptr(pointer.Release, to, 0))
}

// ScrollAt scrolls by (dx, dy) pixels with the mouse at p; positive dy
// scrolls down.
func (w *Window) ScrollAt(p image.Point, dx, dy float32) {
	w.t.Helper()
	if p != w.pos {
		w.MoveTo(p)
	}
	e := w.ptr(pointer.Scroll, p, 0)
	e.Scroll = f32.Pt(dx, dy)
	w.queue(e)
}

// Press presses and releases keys, given as names joined by "+": "Enter",
// "Ctrl+S", "Shift+Tab", "Short+Z" (Ctrl, or ⌘ on Apple systems), "A",
// "Escape". The keys go to the focused control, or to shortcuts.
func (w *Window) Press(keys string) {
	w.t.Helper()
	name, mods, err := parseKeys(keys)
	if err != nil {
		w.t.Fatalf("fishtest: %v", err)
	}
	w.sendKey(key.Event{Name: name, Modifiers: mods, State: key.Press})
	w.Frame()
	w.queue(key.Event{Name: name, Modifiers: mods, State: key.Release})
}

// sendKey queues a key event as a window does: Tab and Shift+Tab move
// the focus unless a control takes them.
func (w *Window) sendKey(e key.Event) {
	dir := key.FocusDirection(-1)
	if e.State == key.Press && e.Name == key.NameTab {
		switch e.Modifiers {
		case 0:
			dir = key.FocusForward
		case key.ModShift:
			dir = key.FocusBackward
		}
	}
	if dir == -1 {
		w.router.Queue(e)
		return
	}
	w.router.Queue(input.SystemEvent{Event: e})
	if _, handled := w.router.WakeupTime(); !handled {
		w.router.MoveFocus(dir)
		w.router.RevealFocus(image.Rectangle{Max: w.Size()})
	}
}

// Type enters text into the focused editor, replacing its selection, as
// an input method does.
func (w *Window) Type(text string) {
	w.t.Helper()
	sel := w.router.EditorState().Selection.Range
	start, end := min(sel.Start, sel.End), max(sel.Start, sel.End)
	// An input method moves the caret after the new text itself.
	caret := start + utf8.RuneCountInString(text)
	w.queue(key.EditEvent{Range: key.Range{Start: start, End: end}, Text: text},
		key.SelectionEvent{Start: caret, End: caret})
}

// Paste pastes text into the focused control through the clipboard
// shortcut.
func (w *Window) Paste(text string) {
	w.t.Helper()
	w.PasteFormats(map[string]string{clipboard.Text: text})
}

// PasteHTML pastes styled text, which the clipboard offers as text/html
// and as plain text, as a browser's copy does.
func (w *Window) PasteHTML(fragment, plain string) {
	w.t.Helper()
	w.PasteFormats(map[string]string{"text/html": fragment, clipboard.Text: plain})
}

// PasteFormats pastes through the clipboard shortcut a clipboard that
// holds the given formats, by MIME type. A control that asks for a format
// the clipboard doesn't hold gets empty data.
func (w *Window) PasteFormats(formats map[string]string) {
	w.t.Helper()
	w.Press("Short+V")
	// A control may ask again, for plain text, once it finds no styled text.
	for range 4 {
		reads := w.router.ClipboardReads()
		if len(reads) == 0 {
			return
		}
		for _, typ := range reads {
			data := formats[clipboard.Kind(typ)]
			w.queue(transfer.DataEvent{
				Type: typ,
				Open: func() io.ReadCloser { return io.NopCloser(strings.NewReader(data)) },
			})
		}
	}
}

// Clipboard returns the text last copied to the clipboard by the window,
// such as after Press("Short+C").
func (w *Window) Clipboard() string {
	w.takeClipboard()
	return w.clipFormats[clipboard.Text]
}

// ClipboardFormat returns what the window last copied as one format, such
// as "text/html", and whether it copied that format.
func (w *Window) ClipboardFormat(typ string) (string, bool) {
	w.takeClipboard()
	s, ok := w.clipFormats[clipboard.Kind(typ)]
	return s, ok
}

// takeClipboard collects what the window copied since the last call.
// Each copy replaces the whole entry, as on a real clipboard.
func (w *Window) takeClipboard() {
	items := w.router.WriteClipboardItems()
	if len(items) == 0 {
		return
	}
	w.clipFormats = make(map[string]string, len(items))
	for _, it := range items {
		w.clipFormats[clipboard.Kind(it.Type)] = string(it.Data)
	}
}

// MoveFocus moves the keyboard focus forward or back, as Tab and
// Shift+Tab do.
func (w *Window) MoveFocus(forward bool) {
	w.t.Helper()
	if forward {
		w.Press("Tab")
	} else {
		w.Press("Shift+Tab")
	}
}

// Click clicks the middle of the control.
func (e *Element) Click() {
	e.w.t.Helper()
	e.w.ClickAt(e.mid())
}

// mid returns the middle of the control after scrolling it into view.
func (e *Element) mid() image.Point {
	e.w.t.Helper()
	e.ScrollIntoView()
	return e.Center()
}

// ScrollIntoView scrolls the control's container, with the mouse over the
// part of the control that shows, until the whole control is in the
// window or it can't move further.
func (e *Element) ScrollIntoView() {
	e.w.t.Helper()
	win := image.Rectangle{Max: e.w.Size()}
	margin := int(16 * e.w.Metric().PxPerDp)
	for range 50 {
		b := e.Bounds()
		if b.In(win) {
			return
		}
		var d image.Point
		switch {
		case b.Max.Y > win.Max.Y && b.Dy() <= win.Dy():
			d.Y = b.Max.Y - win.Max.Y + margin
		case b.Min.Y < 0:
			d.Y = b.Min.Y - margin
		}
		switch {
		case b.Max.X > win.Max.X && b.Dx() <= win.Dx():
			d.X = b.Max.X - win.Max.X + margin
		case b.Min.X < 0:
			d.X = b.Min.X - margin
		}
		if d == (image.Point{}) {
			return
		}
		seen := b.Intersect(win)
		e.w.ScrollAt(seen.Min.Add(seen.Max).Div(2), float32(d.X), float32(d.Y))
		if e.Bounds() == b {
			return
		}
	}
}

// DoubleClick clicks the middle of the control twice in quick succession.
func (e *Element) DoubleClick() {
	e.w.t.Helper()
	e.w.clickAt(e.mid(), pointer.ButtonPrimary, 2)
}

// RightClick clicks the secondary button in the middle of the control.
func (e *Element) RightClick() {
	e.w.t.Helper()
	e.w.clickAt(e.mid(), pointer.ButtonSecondary, 1)
}

// ClickAt clicks a point given as a fraction of the control's width and
// height: (0, 0) is the top left corner, (1, 1) the bottom right.
func (e *Element) ClickAt(fx, fy float32) {
	e.w.t.Helper()
	e.ScrollIntoView()
	e.w.ClickAt(e.at(fx, fy))
}

func (e *Element) at(fx, fy float32) image.Point {
	b := e.Bounds()
	return image.Pt(b.Min.X+int(float32(b.Dx()-1)*fx+.5), b.Min.Y+int(float32(b.Dy()-1)*fy+.5))
}

// Hover moves the mouse over the control.
func (e *Element) Hover() {
	e.w.t.Helper()
	e.w.MoveTo(e.mid())
}

// Focus gives the control the keyboard focus by clicking it.
func (e *Element) Focus() {
	e.w.t.Helper()
	e.Click()
}

// Type clicks the control's editor and enters text at its caret. The
// editor is the control itself, one inside it or, for a field whose
// label is drawn apart from it, the editor of another control with the
// same name.
func (e *Element) Type(text string) {
	e.w.t.Helper()
	e.w.ClickAt(e.editorCenter())
	e.w.Type(text)
}

// SetText replaces the whole text of the control's editor.
func (e *Element) SetText(text string) {
	e.w.t.Helper()
	e.w.ClickAt(e.editorCenter())
	e.w.Press("Short+A")
	e.w.Type(text)
}

func (e *Element) editorCenter() image.Point {
	e.w.t.Helper()
	e.ScrollIntoView()
	isEditor := Role("editor")
	for _, n := range e.w.search(e.within, e.m, true) {
		if isEditor.match(&n) {
			return n.Desc.Bounds.Min.Add(n.Desc.Bounds.Max).Div(2)
		}
		if ed := e.w.search(n.ID, isEditor, false); len(ed) > 0 {
			b := ed[0].Desc.Bounds
			return b.Min.Add(b.Max).Div(2)
		}
	}
	return e.Center()
}

// Press focuses the control and presses keys, as Window.Press.
func (e *Element) Press(keys string) {
	e.w.t.Helper()
	e.Click()
	e.w.Press(keys)
}

// DragTo drags the control's middle to the middle of target.
func (e *Element) DragTo(target *Element) {
	e.w.t.Helper()
	e.w.DragFrom(e.mid(), target.mid())
}

// DragBy drags the control's middle by (dx, dy) pixels.
func (e *Element) DragBy(dx, dy int) {
	e.w.t.Helper()
	c := e.mid()
	e.w.DragFrom(c, c.Add(image.Pt(dx, dy)))
}

// Scroll scrolls by (dx, dy) pixels with the mouse over the control.
func (e *Element) Scroll(dx, dy float32) {
	e.w.t.Helper()
	e.w.ScrollAt(e.Center(), dx, dy)
}

var keyNames = map[string]key.Name{
	"enter": key.NameReturn, "return": key.NameReturn, "numpadenter": key.NameEnter,
	"escape": key.NameEscape, "esc": key.NameEscape,
	"tab": key.NameTab, "space": key.NameSpace,
	"backspace": key.NameDeleteBackward, "delete": key.NameDeleteForward, "del": key.NameDeleteForward,
	"left": key.NameLeftArrow, "right": key.NameRightArrow, "up": key.NameUpArrow, "down": key.NameDownArrow,
	"home": key.NameHome, "end": key.NameEnd, "pageup": key.NamePageUp, "pagedown": key.NamePageDown,
	"f1": key.NameF1, "f2": key.NameF2, "f3": key.NameF3, "f4": key.NameF4, "f5": key.NameF5, "f6": key.NameF6,
	"f7": key.NameF7, "f8": key.NameF8, "f9": key.NameF9, "f10": key.NameF10, "f11": key.NameF11, "f12": key.NameF12,
}

var modNames = map[string]key.Modifiers{
	"ctrl": key.ModCtrl, "control": key.ModCtrl, "shift": key.ModShift, "alt": key.ModAlt, "option": key.ModAlt,
	"super": key.ModSuper, "cmd": key.ModCommand, "command": key.ModCommand, "short": key.ModShortcut,
}

func parseKeys(s string) (key.Name, key.Modifiers, error) {
	parts := strings.Split(s, "+")
	if len(parts) > 1 && parts[len(parts)-1] == "" { // "Ctrl++"
		parts = append(parts[:len(parts)-2], "+")
	}
	var mods key.Modifiers
	for _, p := range parts[:len(parts)-1] {
		m, ok := modNames[strings.ToLower(strings.TrimSpace(p))]
		if !ok {
			return "", 0, fmt.Errorf("unknown modifier %q in %q", p, s)
		}
		mods |= m
	}
	last := strings.TrimSpace(parts[len(parts)-1])
	if n, ok := keyNames[strings.ToLower(last)]; ok {
		return n, mods, nil
	}
	if r := []rune(last); len(r) == 1 {
		return key.Name(strings.ToUpper(last)), mods, nil
	}
	return "", 0, fmt.Errorf("unknown key %q in %q", last, s)
}

// keyString is the inverse of parseKeys, for recorded scripts.
func keyString(n key.Name, m key.Modifiers) string {
	var b strings.Builder
	for _, mm := range []struct {
		m    key.Modifiers
		name string
	}{{key.ModShortcut, "Short"}, {key.ModCtrl, "Ctrl"}, {key.ModCommand, "Cmd"}, {key.ModAlt, "Alt"}, {key.ModShift, "Shift"}, {key.ModSuper, "Super"}} {
		if m&mm.m != 0 {
			b.WriteString(mm.name + "+")
			m &^= mm.m
		}
	}
	for k, v := range keyNames {
		if v == n && k != "return" && k != "esc" && k != "del" && k != "control" {
			return b.String() + strings.ToUpper(k[:1]) + k[1:]
		}
	}
	return b.String() + string(n)
}
