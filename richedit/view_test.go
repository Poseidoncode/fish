// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"fmt"
	"image"
	"math/rand/v2"
	"sync"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gesture"
	ioinput "github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// window drives an editor the way a program's window does, with every
// event queued arriving in the next frame.
type window struct {
	router ioinput.Router
	ops    op.Ops
	th     *fish.Theme
	ed     *Editor
	size   image.Point
	metric unit.Metric
	now    time.Time
	again  bool // the last frame asked for another at once

	disabled bool
	open     func(string) // EditorStyle.OpenLink
}

func newWindow(ed *Editor, size image.Point) *window {
	w := &window{th: fish.NewTheme(fish.WithSystemFonts(false)), ed: ed, size: size,
		metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, now: time.Unix(1000, 0)}
	w.frame()
	w.router.Source().Execute(key.FocusCmd{Tag: ed})
	w.frame()
	return w
}

func (w *window) frame() {
	w.router.WakeupTime() // forget what earlier frames asked for
	w.ops.Reset()
	gtx := layout.Context{
		Ops: &w.ops, Source: w.router.Source(),
		Constraints: layout.Exact(w.size),
		Metric:      w.metric,
		Now:         w.now,
	}
	if w.disabled {
		gtx = gtx.Disabled()
	}
	st := RichEditor(w.th, w.ed, "Notes")
	st.OpenLink = w.open
	st.Layout(gtx)
	w.router.Frame(&w.ops)
	at, ok := w.router.WakeupTime()
	w.again = ok && !at.After(w.now)
}

func (w *window) press(names ...key.Name) {
	for _, n := range names {
		w.router.Queue(key.Event{Name: n, State: key.Press}, key.Event{Name: n, State: key.Release})
	}
	w.frame()
}

// shortcut presses a key along with Ctrl, or Command on a Mac.
func (w *window) shortcut(n key.Name) { w.chord(n, key.ModShortcut) }

// chord presses a key along with modifiers.
func (w *window) chord(n key.Name, mods key.Modifiers) {
	w.router.Queue(key.Event{Name: n, Modifiers: mods, State: key.Press},
		key.Event{Name: n, Modifiers: mods, State: key.Release})
	w.frame()
}

// input types s in place of the selection, as an input method does.
func (w *window) input(s string) {
	a, b := w.ed.Selection()
	w.router.Queue(key.EditEvent{Range: key.Range{Start: a, End: b}, Text: s})
	w.frame()
}

// wheel turns the mouse wheel over the text by dy pixels.
func (w *window) wheel(dy int) {
	w.router.Queue(pointer.Event{
		Kind: pointer.Scroll, Source: pointer.Mouse, Scroll: f32.Pt(0, float32(dy)),
		Position: f32.Pt(float32(w.size.X)/2, float32(w.size.Y)/2),
	})
	w.frame()
}

// point sends an event of the mouse or a finger, 16 ms after the last
// frame.
func (w *window) point(k pointer.Kind, src pointer.Source, x, y float32) {
	ev := pointer.Event{Kind: k, Source: src, Position: f32.Pt(x, y), Time: w.wait(16 * time.Millisecond)}
	if src == pointer.Mouse && k != pointer.Release {
		ev.Buttons = pointer.ButtonPrimary
	}
	w.router.Queue(ev)
	w.frame()
}

// wait lets time pass and returns how much has passed in all.
func (w *window) wait(d time.Duration) time.Duration {
	w.now = w.now.Add(d)
	return w.now.Sub(time.Unix(1000, 0))
}

// first returns the first paragraph with a part in view.
func (w *window) first() int {
	v := &w.ed.view
	for i := range v.paras {
		if v.paras[i].top+v.paras[i].height > v.scrollY {
			return i
		}
	}
	return len(v.paras) - 1
}

// place returns where paragraph i is on the screen.
func (w *window) place(i int) int { return w.ed.view.paras[i].top - w.ed.view.scrollY }

// check fails unless the view is in order after a frame: paragraphs one
// below the other, the view within the text, and everything in it laid
// out as a new layout of the same text is.
func (w *window) check(t *testing.T, did string) {
	t.Helper()
	e, v := w.ed, &w.ed.view
	if len(v.paras) != len(e.paras) {
		t.Fatalf("after %s: a view of %d paragraphs, the text has %d", did, len(v.paras), len(e.paras))
	}
	// The cells of a row are side by side: they share its top and span.
	y, top, span, num := 0, 0, 0, int32(0)
	for i := range v.paras {
		p, pv := &e.paras[i], &v.paras[i]
		if p.cell.col == 0 {
			if i > 0 {
				y = top + span + v.gap(sourceOf(&e.paras[i-1]), sourceOf(p))
			}
			top, span = y, 0
			for j := i; j < len(v.paras) && (j == i || e.paras[j].cell.col > 0); j++ {
				span = max(span, v.paras[j].height)
			}
		}
		if num++; p.block != Numbered {
			num = 0
		}
		if !pv.current(p) {
			t.Fatalf("after %s: the view of paragraph %d is for another text", did, i)
		}
		if pv.top != top || pv.span != span || pv.num != num {
			t.Fatalf("after %s: paragraph %d is at %d, %d high, with number %d, want %d, %d and %d", did, i, pv.top, pv.span, pv.num, top, span, num)
		}
	}
	y = top + span
	if v.height != y {
		t.Fatalf("after %s: the text is %d high, want %d", did, v.height, y)
	}
	if v.scrollY < 0 || v.scrollY > max(0, v.height-v.viewH) {
		t.Fatalf("after %s: scrolled to %d of %d with %d in view", did, v.scrollY, v.height, v.viewH)
	}
	for i := w.first(); i < len(v.paras) && w.place(i) < v.viewH; i++ {
		fresh := paraView{lay: new(paraLayout)}
		fresh.height = e.layoutPara(&e.paras[i], fresh.lay)
		if msg := samePara(&v.paras[i], &fresh); msg != "" {
			t.Fatalf("after %s: paragraph %d, in view: %s", did, i, msg)
		}
	}
}

// caretShows fails unless the caret is in view.
func (w *window) caretShows(t *testing.T, did string) {
	t.Helper()
	v := &w.ed.view
	_, y, h, _ := w.ed.caretAt(w.ed.caret)
	if y < v.scrollY || y+h > v.scrollY+max(v.viewH, h) {
		t.Fatalf("after %s: the caret is at %d, %d high, with %d to %d in view", did, y, h, v.scrollY, v.scrollY+v.viewH)
	}
}

// Keys can arrive faster than frames are drawn. Each must act on the
// text as the one before left it.
func TestSeveralKeysInOneFrame(t *testing.T) {
	for _, keys := range [][]key.Name{
		{key.NameReturn, key.NameDownArrow},
		{key.NameReturn, key.NameUpArrow, key.NameEnd},
		{key.NameReturn, key.NameReturn, key.NameHome, key.NameUpArrow},
		{key.NameDeleteBackward, key.NameUpArrow, key.NameHome},
	} {
		var fast, slow Editor
		for _, e := range []*Editor{&fast, &slow} {
			e.SetMarkdown("one\n\ntwo\n\nthree")
			e.SetCaret(e.Len(), e.Len())
		}
		size := image.Pt(400, 300)
		newWindow(&fast, size).press(keys...)
		w := newWindow(&slow, size)
		for _, k := range keys {
			w.press(k)
		}
		if fast.Text() != slow.Text() || fast.Caret() != slow.Caret() {
			t.Errorf("%q in one frame: %q, caret %d; in a frame each: %q, caret %d",
				keys, fast.Text(), fast.Caret(), slow.Text(), slow.Caret())
		}
	}
}

// Two windows with an editor each run in two goroutines.
func TestTwoEditorsAtOnce(t *testing.T) {
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 20 {
				var e Editor
				e.SetMarkdown(reDocSmall(12))
				w := newWindow(&e, image.Pt(400, 300))
				w.press(key.NameReturn)
			}
		})
	}
	wg.Wait()
}

// Down and Up go from line to line, across the space between
// paragraphs, and keep to the column they started in.
func TestUpAndDownBetweenParagraphs(t *testing.T) {
	var e Editor
	e.SetMarkdown("# one\n\ntwo\n\n- three\n- four\n\nfive")
	e.SetCaret(0, 0)
	w := newWindow(&e, image.Pt(400, 600))
	starts := []int{0, 4, 8, 14, 19}
	for _, want := range append(starts[1:], e.Len()) {
		if w.press(key.NameDownArrow); e.Caret() != want {
			t.Fatalf("Down: caret at %d, want %d", e.Caret(), want)
		}
	}
	for _, want := range []int{14, 8, 4, 0, 0} {
		if w.press(key.NameUpArrow); e.Caret() != want {
			t.Fatalf("Up: caret at %d, want %d", e.Caret(), want)
		}
	}
}

// Only the text near the view is laid out. Whatever is done to a long
// text, what is in view must be as if all of it were, and must not move
// when the rest turns out higher or lower than estimated.
func TestViewOfLongText(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	for range 8 {
		var e Editor
		e.SetMarkdown(reDocSmall(2000))
		w := newWindow(&e, image.Pt(200+r.IntN(500), 100+r.IntN(500)))
		w.check(t, "opening")
		for range 150 {
			w.walk(t, r)
		}
	}
}

func (w *window) walk(t *testing.T, r *rand.Rand) {
	t.Helper()
	e, v := w.ed, &w.ed.view
	first := w.first()
	at := w.place(first)
	switch k := r.IntN(14); {
	case k < 5:
		dy := r.IntN(2*v.viewH+1) - v.viewH
		want := min(max(dy, -v.scrollY), max(0, v.height-v.viewH)-v.scrollY)
		w.wheel(dy)
		did := fmt.Sprintf("a wheel turn by %d", dy)
		w.check(t, did)
		if got := at - w.place(first); got != want {
			t.Fatalf("%s moved the text by %d, want %d", did, got, want)
		}
	case k < 6:
		w.size.X = 150 + r.IntN(600)
		w.frame()
		w.check(t, "a new width")
		if got := w.first(); got != first && v.scrollY < v.height-v.viewH {
			t.Fatalf("a new width moved the view from paragraph %d to %d", first, got)
		}
	case k < 9:
		keys := []key.Name{
			key.NameUpArrow, key.NameDownArrow, key.NamePageUp, key.NamePageDown, key.NameHome, key.NameEnd,
			key.NameReturn, key.NameDeleteBackward, key.NameDeleteForward,
		}
		n := keys[r.IntN(len(keys))]
		w.press(n)
		w.check(t, string(n))
		w.caretShows(t, string(n))
	case k < 10:
		n := []key.Name{key.NameHome, key.NameEnd}[r.IntN(2)]
		w.shortcut(n)
		w.check(t, "Ctrl+"+string(n))
		w.caretShows(t, "Ctrl+"+string(n))
	case k < 12:
		s := []string{"x", "a word or two ", "two\nlines", "\n\n\n"}[r.IntN(4)]
		n := e.Len()
		a, b := e.Selection()
		w.input(s)
		if got, want := e.Len(), n-(b-a)+len(s); got != want {
			t.Fatalf("after typing %q: %d characters, want %d", s, got, want)
		}
		w.check(t, "typing")
		w.caretShows(t, "typing")
	case k < 13:
		pos := r.IntN(e.Len() + 1)
		e.SetCaret(pos, min(e.Len(), pos+r.IntN(4000)))
		w.frame()
		w.check(t, "a selection")
		w.caretShows(t, "a selection")
	default:
		switch r.IntN(3) {
		case 0:
			e.ToggleStyle([]Inline{Bold, Italic, Code}[r.IntN(3)])
		case 1:
			e.SetBlock([]Block{Paragraph, Bullet, Numbered, Heading1, Quote}[r.IntN(5)])
		case 2:
			e.Undo()
		}
		w.frame()
		w.check(t, "a change of style")
	}
}

// Typing leaves the text above the caret where it is, and the text below
// it too until a line is added.
func TestTypingMovesNothing(t *testing.T) {
	var e Editor
	e.SetMarkdown(reDocSmall(3000))
	w := newWindow(&e, image.Pt(500, 600))
	e.SetCaret(e.Len()/2, e.Len()/2)
	w.frame()
	w.wheel(250) // the caret was at an edge of the view
	pi, _ := e.locate(e.caret)
	first := w.first()
	if first >= pi {
		w.wheel(-500)
		first = w.first()
	}
	w.caretShows(t, "a wheel turn")
	above, below, h := w.place(first), w.place(pi+1), e.view.paras[pi].height
	for i := range 100 {
		w.input("x")
		if got := w.place(first); got != above {
			t.Fatalf("letter %d moved the text above it by %d", i, got-above)
		}
		grown := e.view.paras[pi].height - h
		if got := w.place(pi + 1); got != below+grown {
			t.Fatalf("letter %d moved the text below it by %d, and the paragraph grew by %d", i, got-below, grown)
		}
	}
	w.check(t, "typing")
}

// Page Down and Page Up go through the text a view less a line at a
// time, to its very ends.
func TestPageMoves(t *testing.T) {
	var e Editor
	e.SetMarkdown(reDocSmall(300))
	e.SetCaret(0, 0)
	w := newWindow(&e, image.Pt(500, 400))
	v := &e.view
	for _, n := range []key.Name{key.NamePageDown, key.NamePageUp} {
		end := e.Len()
		if n == key.NamePageUp {
			end = 0
		}
		for pages := 0; e.Caret() != end; pages++ {
			if pages > 300 {
				t.Fatalf("%s doesn't get to the end: caret at %d of %d", n, e.Caret(), e.Len())
			}
			_, y, _, _ := e.caretAt(e.caret)
			pi, _ := e.locate(e.caret)
			from := v.paras[pi].top
			w.press(n)
			w.check(t, string(n))
			w.caretShows(t, string(n))
			_, to, _, _ := e.caretAt(e.caret)
			moved := to - y - (v.paras[pi].top - from) // without what estimates changed above
			if n == key.NamePageUp {
				moved = -moved
			}
			if e.Caret() != end && (moved <= v.viewH/2 || moved > v.viewH) {
				t.Fatalf("%s moved the caret by %d, in a view %d high", n, moved, v.viewH)
			}
		}
	}
}

// Systems let users choose the size of text apart from the scale of
// everything else.
func TestTextScale(t *testing.T) {
	var e Editor
	e.SetMarkdown(reDocSmall(20))
	w := newWindow(&e, image.Pt(400, 300))
	h := e.view.height
	w.metric.PxPerSp = 2
	w.frame()
	w.check(t, "a larger text size")
	if e.view.height < h*3/2 {
		t.Errorf("text of twice the size is %d high, and was %d", e.view.height, h)
	}
}

// A window can be made so small that no text fits.
func TestTinyView(t *testing.T) {
	for _, md := range []string{"", "one", reDocSmall(40), reDocSmall(2000)} {
		var e Editor
		e.SetMarkdown(md)
		w := newWindow(&e, image.Pt(400, 300))
		for _, n := range []key.Name{key.NameEnd, key.NameHome} {
			for _, size := range []image.Point{
				{}, {X: 400, Y: 300}, {X: 1, Y: 1}, {X: 400, Y: 24}, {X: 300, Y: 24}, {X: 24, Y: 400},
				{X: 25, Y: 25}, {X: 30, Y: 30}, {X: 400, Y: 30}, {X: 30, Y: 400}, {X: 400, Y: 300},
			} {
				w.size = size
				w.frame()
				w.check(t, fmt.Sprint("size ", size))
				w.shortcut(n)
				w.input("x")
				w.press(key.NameDownArrow, key.NamePageUp, key.NameReturn, key.NameUpArrow, key.NamePageDown)
				w.wheel(50)
				w.check(t, fmt.Sprint("keys at size ", size))
			}
		}
	}
}

// A finger that moves scrolls the text, whichever way it starts, and
// selects nothing. Only a tap sets the caret.
func TestFinger(t *testing.T) {
	for _, dx := range []float32{0, 5, 10, 20} {
		var e Editor
		e.SetMarkdown(reDocSmall(200))
		e.SetCaret(3, 3)
		w := newWindow(&e, image.Pt(400, 300))
		v := &e.view
		w.point(pointer.Press, pointer.Touch, 100, 250)
		for i := range 10 {
			w.point(pointer.Move, pointer.Touch, 100+dx*float32(i+1), 240-10*float32(i))
		}
		if a, b := e.Selection(); v.scrollY != 100 || a != 3 || b != 3 {
			t.Errorf("a finger moved by %v, -100: scrolled by %d, selected %d to %d, want 100 and 3 to 3", 10*dx, v.scrollY, a, b)
		}

		// Let go in motion, the text goes on by itself and comes to rest.
		w.point(pointer.Release, pointer.Touch, 100+10*dx, 150)
		n := 0
		for ; w.again && n < 1000; n++ {
			w.wait(16 * time.Millisecond)
			w.frame()
		}
		if v.scrollY <= 100 || n == 1000 {
			t.Errorf("let go at %v px a frame, the text came to rest at %d after %d frames", 10, v.scrollY, n)
		}
		w.check(t, "a swipe")

		w.point(pointer.Press, pointer.Touch, 60, 100)
		if got := e.Caret(); got != 3 {
			t.Errorf("a finger put down set the caret to %d", got)
		}
		w.point(pointer.Release, pointer.Touch, 60, 100)
		want := e.hit(image.Pt(60, 100).Sub(e.input.origin))
		if got := e.Caret(); got != want || want == 3 {
			t.Errorf("a tap set the caret to %d, want %d", got, want)
		}
		w.point(pointer.Press, pointer.Touch, 60, 100)
		w.point(pointer.Release, pointer.Touch, 60, 100)
		if a, b := e.Selection(); a == b {
			t.Error("a second tap selected no word")
		}
	}
}

// A swipe that reaches the end stops there.
func TestFingerAtTheEnd(t *testing.T) {
	var e Editor
	e.SetMarkdown(reDocSmall(30))
	e.SetCaret(0, 0)
	w := newWindow(&e, image.Pt(400, 300))
	v := &e.view
	for range 50 {
		w.point(pointer.Press, pointer.Touch, 100, 280)
		for i := range 5 {
			w.point(pointer.Move, pointer.Touch, 100, 240-50*float32(i))
		}
		w.point(pointer.Release, pointer.Touch, 100, 40)
	}
	w.wait(16 * time.Millisecond)
	w.frame()
	if v.scrollY != v.height-v.viewH {
		t.Errorf("scrolled to %d, the end is at %d", v.scrollY, v.height-v.viewH)
	}
	if st := e.input.scroll.State(); st != gesture.StateIdle {
		t.Errorf("at the end the scroll gesture is in state %v", st)
	}
}

// A mouse selects as it moves. Held beyond the edge it goes on, slowly
// near the edge and faster farther off, until the text ends.
func TestMouseSelects(t *testing.T) {
	var e Editor
	e.SetMarkdown(reDocSmall(60))
	e.SetCaret(0, 0)
	w := newWindow(&e, image.Pt(400, 300))
	v := &e.view
	o := e.input.origin
	w.point(pointer.Press, pointer.Mouse, 60, 40)
	from := e.hit(image.Pt(60, 40).Sub(o))
	w.point(pointer.Move, pointer.Mouse, 90, 120)
	to := e.hit(image.Pt(90, 120).Sub(o))
	if a, b := e.Selection(); a != from || b != to || from == to {
		t.Fatalf("the mouse selected %d to %d, want %d to %d", a, b, from, to)
	}
	w.frame() // the other gestures learn that the mouse is taken
	if w.frame(); w.again {
		t.Error("a mouse held still in the text asks for frames")
	}

	// hold keeps the mouse where it is for a time and returns how far
	// the text moved.
	hold := func(d time.Duration) int {
		y := v.scrollY
		for ; d > 0; d -= 16 * time.Millisecond {
			w.wait(16 * time.Millisecond)
			w.frame()
			w.check(t, "a mouse held beyond the edge")
			if a, _ := e.Selection(); a != from {
				t.Fatalf("the selection starts at %d, want %d", a, from)
			}
		}
		return v.scrollY - y
	}
	bottom := float32(o.Y + v.viewH)
	w.point(pointer.Move, pointer.Mouse, 90, bottom+5)
	near := hold(time.Second / 2)
	w.point(pointer.Move, pointer.Mouse, 90, bottom+30)
	far := hold(time.Second / 2)
	if near < 30 || near > 80 || far < 250 || far > 350 {
		t.Errorf("in half a second the text moved by %d with the mouse near and by %d with it farther off", near, far)
	}
	w.caretShows(t, "a mouse held beyond the edge")
	if !w.again {
		t.Error("a mouse held beyond the edge asks for no frames")
	}

	// At the end it stops, with the selection up to the last line.
	w.point(pointer.Move, pointer.Mouse, 390, bottom+300)
	hold(2 * time.Second)
	if v.scrollY != v.height-v.viewH || e.Caret() != e.Len() {
		t.Errorf("at %d of %d with the caret at %d, want the end, %d", v.scrollY, v.height-v.viewH, e.Caret(), e.Len())
	}
	if w.again {
		t.Error("at the end it still asks for frames")
	}

	// Up again, above the start: the same letters to the other side.
	from = e.anchor
	w.point(pointer.Move, pointer.Mouse, 0, -200)
	for range 200 {
		w.wait(16 * time.Millisecond)
		w.frame()
	}
	if v.scrollY != 0 || e.Caret() != 0 || e.anchor != from {
		t.Errorf("above the text: scrolled to %d, selected %d to %d, want 0, %d to 0", v.scrollY, e.anchor, e.Caret(), from)
	}

	// Let go, nothing moves any more.
	w.point(pointer.Move, pointer.Mouse, 90, bottom+30)
	w.point(pointer.Release, pointer.Mouse, 90, bottom+30)
	y := v.scrollY
	w.wait(time.Second)
	w.frame()
	w.wait(time.Second)
	w.frame()
	if v.scrollY != y || w.again {
		t.Errorf("after the button was let go the text moved by %d", v.scrollY-y)
	}

	// The button may be let go where the editor doesn't learn of it.
	for _, tc := range []struct {
		name string
		away func()
	}{
		{"disabled", func() { w.disabled = true; w.frame(); w.point(pointer.Release, pointer.Mouse, 90, 90) }},
		{"not shown", func() { w.router.Frame(new(op.Ops)); w.router.Frame(new(op.Ops)) }},
	} {
		w.point(pointer.Press, pointer.Mouse, 90, 90)
		from = e.anchor
		w.point(pointer.Move, pointer.Mouse, 90, bottom+30)
		tc.away()
		w.disabled = false
		if d := hold(time.Second); d != 0 {
			t.Errorf("let go while it was %s, the text moved by %d", tc.name, d)
		}
	}
}
