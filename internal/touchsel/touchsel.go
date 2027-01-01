// SPDX-License-Identifier: Apache-2.0

// Package touchsel gives a text that a finger selects in its handles and
// its bar of commands, for the editors of Fish.
//
// A double tap selects a word, as Loaves does it; holding the finger still
// selects the word under it, or opens the bar where there is none. Both
// ends of a selection have a handle to drag. A mouse gets none of this.
package touchsel

import (
	"image"
	"image/color"
	"time"
	"unicode"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// Text is a text with a selection. Positions count runes, and points and
// rectangles are relative to where the text is laid out.
type Text interface {
	// Selection returns the ends of the selection, in either order.
	Selection() (a, b int)
	// SetCaret selects from anchor to caret.
	SetCaret(caret, anchor int)
	// Hit returns the position closest to pt.
	Hit(pt image.Point) int
	// CaretBounds returns where a caret at pos stands: a rectangle of no
	// width, as high as the line.
	CaretBounds(pos int) image.Rectangle
}

// Commands are what the bar offers. A nil one is not offered.
type Commands struct {
	Cut, Copy, Paste, SelectAll func(gtx layout.Context)
	// Focus gives the text the keyboard, as a tap does.
	Focus func(gtx layout.Context)
	// Word returns the word at pos, for a finger held still.
	Word func(pos int) (a, b int)
}

// Style is how the handles and the bar look.
type Style struct {
	Handle, Panel, Border, Text color.NRGBA
	Shaper                      *text.Shaper
	Font                        font.Font
	Size                        unit.Sp
	// The words on the buttons.
	Cut, Copy, Paste, SelectAll string
	RTL                         bool
}

// Window returns where the pointer was pressed in the window that theme
// draws, and the window's size, if theme saw a press at now: it sees none
// over popups and dialogs. Package fish sets it.
var Window func(theme any, now time.Time) (pointer f32.Point, size image.Point, ok bool)

const (
	holdTime = 500 * time.Millisecond
	// In dp.
	holdSlop     = 8
	handleRadius = 9
	handleTouch  = 44
	barHeight    = 40
	barGap       = 8
)

// State is the selection of one text. The zero value is ready to use.
type State struct {
	// finger is true when a finger made the latest press.
	finger bool
	hold   struct {
		on    bool
		id    pointer.ID
		at    f32.Point
		since time.Time
	}
	// open keeps the bar up without a selection, at the position at.
	open bool
	at   int
	// drag is the handle held, 1 or 2, and 0 for none.
	drag   int
	anchor int
	// grab leads from the finger to the middle of the line of the end it
	// drags.
	grab image.Point
	// origin is where the text stood in the window, at the latest press.
	origin, winSize image.Point
	placed          bool

	ends    [2]int // only their addresses are used, as event tags
	area    int
	buttons [4]widget.Clickable
}

// Shown reports whether handles or the bar are up.
func (s *State) Shown() bool { return s.finger && (s.open || s.placed) }

// Layout watches the text laid out at the current offset with the size
// view, and draws the handles and the bar above everything else. Call it
// after the text itself. theme is what Window is asked about.
func (s *State) Layout(gtx layout.Context, t Text, view image.Point, focused bool, theme any, st Style, cmd Commands) {
	s.watch(gtx, t, theme, cmd)

	area := clip.Rect{Max: view}.Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.area)
	pass.Pop()
	area.Pop()

	s.dragEnds(gtx, t)
	s.run(gtx, t, cmd)

	a, b := t.Selection()
	a, b = min(a, b), max(a, b)
	if a != b || a != s.at {
		s.open = s.open && a != b
	}
	s.placed = s.finger && focused && (a != b || s.open)
	if !s.placed {
		s.drag = 0
		return
	}
	m := op.Record(gtx.Ops)
	ra, rb := t.CaretBounds(a), t.CaretBounds(b)
	if a != b {
		s.handle(gtx, 0, ra, view, st, !st.RTL)
		s.handle(gtx, 1, rb, view, st, st.RTL)
	}
	if s.drag == 0 && !s.hold.on {
		s.bar(gtx, ra, rb, view, st, cmd, a != b)
	}
	op.Defer(gtx.Ops, m.Stop())
}

// note records where the text stands in the window, from a press on it at
// pos. Handles and bar lie above what Window watches, so presses on them
// say nothing. Where the window's place is unknown, the bar isn't held
// inside it.
func (s *State) note(theme any, now time.Time, pos f32.Point) {
	s.origin, s.winSize = image.Point{}, image.Point{}
	if Window == nil {
		return
	}
	if p, size, ok := Window(theme, now); ok {
		s.origin, s.winSize = p.Sub(pos).Round(), size
	}
}

// watch follows the presses on the text, which the text handles itself.
func (s *State) watch(gtx layout.Context, t Text, theme any, cmd Commands) {
	slop := float32(gtx.Dp(holdSlop))
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &s.area, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch e.Kind {
		case pointer.Press:
			s.finger = e.Source == pointer.Touch
			s.open = false
			s.hold.on = s.finger
			s.hold.id, s.hold.at, s.hold.since = e.PointerID, e.Position, gtx.Now
			s.note(theme, gtx.Now, e.Position)
			if s.hold.on {
				gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(holdTime)})
			}
		case pointer.Drag:
			if d := e.Position.Sub(s.hold.at); s.hold.on && d.X*d.X+d.Y*d.Y > slop*slop {
				s.hold.on = false
			}
		default:
			s.hold.on = false
		}
	}
	if !s.hold.on {
		return
	}
	if gtx.Now.Sub(s.hold.since) < holdTime {
		gtx.Execute(op.InvalidateCmd{At: s.hold.since.Add(holdTime)})
		return
	}
	s.hold.on = false
	// The text must not take the lift of the finger for a tap.
	gtx.Execute(pointer.GrabCmd{Tag: &s.area, ID: s.hold.id})
	if cmd.Focus != nil {
		cmd.Focus(gtx)
	}
	pos := t.Hit(s.hold.at.Round())
	a, b := t.Selection()
	if a == b || pos < min(a, b) || pos > max(a, b) {
		a, b = pos, pos
		if cmd.Word != nil {
			a, b = cmd.Word(pos)
		}
		t.SetCaret(b, a)
	}
	s.open, s.at = true, min(a, b)
	gtx.Execute(op.InvalidateCmd{})
}

// dragEnds moves the end of the selection whose handle is held.
func (s *State) dragEnds(gtx layout.Context, t Text) {
	for i := range s.ends {
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: &s.ends[i], Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel})
			if !ok {
				break
			}
			e, ok := ev.(pointer.Event)
			if !ok {
				continue
			}
			switch e.Kind {
			case pointer.Press:
				a, b := t.Selection()
				a, b = min(a, b), max(a, b)
				end, other := a, b
				if i == 1 {
					end, other = b, a
				}
				r := t.CaretBounds(end)
				s.drag, s.anchor = i+1, other
				s.grab = image.Pt(r.Min.X, (r.Min.Y+r.Max.Y)/2).Sub(e.Position.Round())
				// A scrollable area around must not take the drag.
				gtx.Execute(pointer.GrabCmd{Tag: &s.ends[i], ID: e.PointerID})
			case pointer.Drag:
				if s.drag != i+1 {
					continue
				}
				// Never onto the other end: the handles would be gone.
				if pos := t.Hit(e.Position.Round().Add(s.grab)); pos != s.anchor {
					t.SetCaret(pos, s.anchor)
					gtx.Execute(op.InvalidateCmd{})
				}
			default:
				if s.drag == i+1 {
					s.drag = 0
					gtx.Execute(op.InvalidateCmd{})
				}
			}
		}
	}
}

// handle draws the handle of one end: a drop that points at the line from
// below, to the left or the right of it.
func (s *State) handle(gtx layout.Context, i int, caret image.Rectangle, view image.Point, st Style, left bool) {
	// A handle held stays, whatever is scrolled, or the drag would end.
	slack := gtx.Dp(2)
	if s.drag == 0 && (caret.Max.Y <= 0 || caret.Min.Y >= view.Y || caret.Min.X < -slack || caret.Min.X > view.X+slack) {
		return
	}
	r := gtx.Dp(handleRadius)
	tip := image.Pt(caret.Min.X, caret.Max.Y)
	drop := image.Rect(tip.X, tip.Y, tip.X+2*r, tip.Y+2*r)
	// The corner at the tip stays square.
	radii := clip.RRect{NE: r, SE: r, SW: r}
	if left {
		drop = drop.Sub(image.Pt(2*r, 0))
		radii = clip.RRect{NW: r, SE: r, SW: r}
	}
	radii.Rect = drop
	paint.FillShape(gtx.Ops, st.Handle, radii.Op(gtx.Ops))

	c := drop.Min.Add(image.Pt(r, r))
	half := gtx.Dp(handleTouch) / 2
	touch := clip.Rect{Min: c.Sub(image.Pt(half, half)), Max: c.Add(image.Pt(half, half))}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.ends[i])
	touch.Pop()
}

type button struct {
	label string
	click *widget.Clickable
	run   func(gtx layout.Context)
}

func (s *State) commands(st Style, cmd Commands, selected bool) []button {
	var l []button
	add := func(i int, label string, run func(layout.Context), ok bool) {
		if run != nil && ok {
			l = append(l, button{label, &s.buttons[i], run})
		}
	}
	add(0, st.Cut, cmd.Cut, selected)
	add(1, st.Copy, cmd.Copy, selected)
	add(2, st.Paste, cmd.Paste, true)
	add(3, st.SelectAll, cmd.SelectAll, true)
	return l
}

// run does what the buttons clicked ask.
func (s *State) run(gtx layout.Context, t Text, cmd Commands) {
	for i, run := range []func(layout.Context){cmd.Cut, cmd.Copy, cmd.Paste, cmd.SelectAll} {
		for s.buttons[i].Clicked(gtx) {
			if run == nil {
				continue
			}
			run(gtx)
			switch i {
			case 1: // A copy ends the selection.
				a, b := t.Selection()
				t.SetCaret(max(a, b), max(a, b))
				s.open = false
			case 3:
				a, b := t.Selection()
				s.open, s.at = true, min(a, b)
			default:
				s.open = false
			}
			gtx.Execute(op.InvalidateCmd{})
		}
	}
}

// bar draws the buttons over the selection, or under it where the window
// has no room above.
func (s *State) bar(gtx layout.Context, ra, rb image.Rectangle, view image.Point, st Style, cmd Commands, selected bool) {
	buttons := s.commands(st, cmd, selected)
	// Nothing to show for a selection scrolled out of sight.
	if len(buttons) == 0 || rb.Max.Y <= 0 || ra.Min.Y >= view.Y {
		return
	}
	h, pad := gtx.Dp(barHeight), gtx.Dp(12)
	color := op.Record(gtx.Ops)
	paint.ColorOp{Color: st.Text}.Add(gtx.Ops)
	ink := color.Stop()
	widths := make([]int, len(buttons))
	labels := make([]op.CallOp, len(buttons))
	heights := make([]int, len(buttons))
	total := 0
	for i, b := range buttons {
		cg := gtx
		cg.Constraints = layout.Constraints{Max: image.Pt(1<<20, h)}
		m := op.Record(gtx.Ops)
		d := widget.Label{MaxLines: 1}.Layout(cg, st.Shaper, st.Font, st.Size, b.label, ink)
		labels[i] = m.Stop()
		widths[i], heights[i] = d.Size.X+2*pad, d.Size.Y
		total += widths[i]
	}

	x := view.X/2 - total/2
	if ra.Min.Y == rb.Min.Y {
		x = (ra.Min.X+rb.Min.X)/2 - total/2
	}
	gap := gtx.Dp(barGap)
	y := max(ra.Min.Y, 0) - gap - h
	if s.winSize.X <= 0 {
		// Without the window's place, keep the bar with the text.
		x = max(min(x, view.X-total), 0)
	} else {
		x = max(min(x, s.winSize.X-s.origin.X-total-gap), gap-s.origin.X)
		if s.origin.Y+y < 0 {
			y = min(rb.Max.Y, view.Y) + 2*gtx.Dp(handleRadius) + gap
		}
	}

	defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
	panel := image.Rect(0, 0, total, h)
	radius := gtx.Dp(8)
	paint.FillShape(gtx.Ops, st.Border, clip.UniformRRect(panel.Inset(-max(1, gtx.Dp(1))), radius+1).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, st.Panel, clip.UniformRRect(panel, radius).Op(gtx.Ops))
	// A press between the buttons stays with the bar.
	under := clip.Rect(panel).Push(gtx.Ops)
	event.Op(gtx.Ops, &s.open)
	under.Pop()
	at := 0
	for i := range buttons {
		j := i
		if st.RTL {
			j = len(buttons) - 1 - i
		}
		b := buttons[j]
		o := op.Offset(image.Pt(at, 0)).Push(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(widths[j], h))
		b.click.Layout(cg, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			semantic.LabelOp(b.label).Add(gtx.Ops)
			t := op.Offset(image.Pt(pad, (h-heights[j])/2)).Push(gtx.Ops)
			labels[j].Add(gtx.Ops)
			t.Pop()
			return layout.Dimensions{Size: gtx.Constraints.Min}
		})
		o.Pop()
		at += widths[j]
	}
}

// Word returns the word of s at the rune pos: letters, digits and marks
// around it. A character of a script written without spaces is a word of
// its own.
func Word(s string, pos int) (int, int) {
	r := []rune(s)
	pos = max(0, min(pos, len(r)))
	apart := func(c rune) bool {
		return unicode.In(c, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai)
	}
	inWord := func(c rune) bool {
		return !apart(c) && (unicode.IsLetter(c) || unicode.IsDigit(c) || unicode.IsMark(c) || c == '_')
	}
	if pos < len(r) && apart(r[pos]) {
		return pos, pos + 1
	}
	a, b := pos, pos
	for a > 0 && inWord(r[a-1]) {
		a--
	}
	for b < len(r) && inWord(r[b]) {
		b++
	}
	return a, b
}
