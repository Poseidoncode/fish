// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// NumberField is the state of a number input that the user drags
// sideways to change, as in the panels of drawing and design programs,
// or clicks to type a value into. Typed values may be sums such as
// "120/2" or "64+8".
//
// Experimental: NumberField and NumberInput may change or be removed in
// any minor release of Fish v1; the v1 compatibility promise does not
// cover them. See docs/rfc/creative-tools.md.
type NumberField struct {
	Value float64

	drag       gesture.Drag
	focusKey   int
	editor     widget.Editor
	editing    bool
	dragging   bool // moved past the slop since the press
	pressed    bool
	startX     float32 // pointer position where the value was startValue
	startValue float64
	lastMods   key.Modifiers
	changed    bool
	text       string // Value as shown
	textV      float64
	textDec    int
	textMarks  NumberFormat
	textOK     bool
}

// Changed reports whether the user changed Value since the last call.
// While a drag goes on it reports each step.
func (n *NumberField) Changed() bool {
	c := n.changed
	n.changed = false
	return c
}

// Dragging reports whether the value is being dragged.
func (n *NumberField) Dragging() bool { return n.dragging }

// Editing reports whether the value is being typed.
func (n *NumberField) Editing() bool { return n.editing }

// NumberInputStyle draws a NumberField: a compact box with a label and
// the value. Dragging sideways changes the value one Step per
// DragDistance, ten times as fast with Shift and ten times as slow with
// Alt; a drag leaves the keyboard focus where it was. A click, Enter or
// typing a digit edits the value as text; Enter or leaving the field
// keeps it and Escape restores the old one. The arrow keys step the
// value, Shift ten steps at a time, and Home and End go to Min and Max.
// Space is left to shortcuts.
type NumberInputStyle struct {
	State *NumberField
	// Label is shown before the value, short as in "W" or "Opacity".
	Label string
	// Min and Max bound the value; when both are zero it is unbounded.
	Min, Max float64
	// Step is the change of one arrow key press; zero means 1.
	Step float64
	// Decimals is the number of digits shown after the decimal mark.
	// Values are rounded to it.
	Decimals int
	// Unit is shown after the value, as in "px", "%" or "°"; typed
	// values may end with it.
	Unit string
	// DragDistance is how far the pointer moves for one Step; zero
	// means 4 dp.
	DragDistance unit.Dp
	th           *Theme
}

// NumberInput returns a number input for n. Experimental, like
// NumberField.
func NumberInput(th *Theme, n *NumberField, label string) NumberInputStyle {
	return NumberInputStyle{State: n, Label: label, th: th}
}

func (s NumberInputStyle) bounded() bool { return s.Min != 0 || s.Max != 0 }

// clamp bounds v and rounds it to the shown decimals.
func (s NumberInputStyle) clamp(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return s.State.Value
	}
	p := math.Pow(10, float64(max(0, s.Decimals)))
	v = math.Round(v*p) / p
	if s.bounded() {
		v = max(s.Min, min(s.Max, v))
	}
	if v == 0 {
		v = 0 // no negative zero
	}
	return v
}

func (s NumberInputStyle) step() float64 {
	if s.Step > 0 {
		return s.Step
	}
	return 1
}

func (s NumberInputStyle) set(v float64) {
	n := s.State
	v = s.clamp(v)
	if v != n.Value {
		n.Value = v
		n.changed = true
	}
}

// display returns Value as shown, formatted only when it changes.
// Typed values have no group marks, so the shown one has none either.
func (n *NumberField) display(v float64, dec int, f NumberFormat) string {
	if !n.textOK || v != n.textV || dec != n.textDec || f != n.textMarks {
		var buf [48]byte
		n.text = string(f.appendPlain(buf[:0], v, dec))
		n.textV, n.textDec, n.textMarks, n.textOK = v, dec, f, true
	}
	return n.text
}

// appendPlain is Append without group marks.
func (f NumberFormat) appendPlain(b []byte, v float64, decimals int) []byte {
	var tmp [40]byte
	num := strconv.AppendFloat(tmp[:0], v, 'f', max(0, decimals), 64)
	dec, _ := f.Marks()
	for _, ch := range string(num) {
		if ch == '.' {
			b = utf8.AppendRune(b, dec)
		} else {
			b = utf8.AppendRune(b, ch)
		}
	}
	return b
}

func (s NumberInputStyle) startEditing(gtx layout.Context, text string, selectAll bool) {
	n := s.State
	n.editing = true
	n.editor.SingleLine = true
	n.editor.Submit = true
	n.editor.SetText(text)
	if selectAll {
		n.editor.SetCaret(n.editor.Len(), 0)
	} else {
		n.editor.SetCaret(n.editor.Len(), n.editor.Len())
	}
	gtx.Execute(key.FocusCmd{Tag: &n.editor})
}

// finishEditing keeps the typed value if it reads as a number.
func (s NumberInputStyle) finishEditing(gtx layout.Context, keep bool) {
	n := s.State
	if !n.editing {
		return
	}
	n.editing = false
	if keep {
		dec, grp := s.th.Strings.Numbers.Marks()
		if v, ok := evalNumber(n.editor.Text(), dec, grp, s.Unit); ok {
			s.set(v)
		}
	}
	if gtx.Focused(&n.editor) {
		gtx.Execute(key.FocusCmd{Tag: &n.focusKey})
	}
}

// Layout draws the input across the available width.
func (s NumberInputStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	n := s.State
	en := gtx.Enabled()
	if n.Value != s.clamp(n.Value) {
		n.Value = s.clamp(n.Value)
	}

	// Typing.
	if n.editing {
		for {
			ev, ok := n.editor.Update(gtx)
			if !ok {
				break
			}
			if _, ok := ev.(widget.SubmitEvent); ok {
				s.finishEditing(gtx, true)
			}
		}
		for {
			ev, ok := gtx.Event(
				key.Filter{Focus: &n.editor, Name: key.NameEscape},
				key.FocusFilter{Target: &n.editor},
			)
			if !ok {
				break
			}
			switch e := ev.(type) {
			case key.Event:
				if e.State == key.Press {
					s.finishEditing(gtx, false)
				}
			case key.FocusEvent:
				if !e.Focus {
					s.finishEditing(gtx, true)
				}
			}
		}
	}

	// Dragging.
	dragDist := float32(gtx.Dp(dpOr(s.DragDistance, 4)))
	slop := float32(gtx.Dp(3))
	for {
		e, ok := n.drag.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			break
		}
		if !en {
			continue
		}
		x := e.Position.X
		switch e.Kind {
		case pointer.Press:
			if n.editing {
				break // the editor places the caret
			}
			n.pressed, n.dragging = true, false
			// Focus stays where it was, such as on a canvas, so a drag
			// leaves its keys alone; a click edits, which takes focus.
			n.startX, n.startValue, n.lastMods = x, n.Value, e.Modifiers
		case pointer.Drag:
			if !n.pressed {
				break
			}
			if !n.dragging && abs32(x-n.startX) <= slop {
				break
			}
			n.dragging = true
			if e.Modifiers != n.lastMods {
				// A new speed starts where the old one left the value.
				n.startX, n.startValue, n.lastMods = x, n.Value, e.Modifiers
			}
			steps := float64((x - n.startX) / dragDist)
			if isRTL(gtx) {
				steps = -steps
			}
			st := s.step()
			switch {
			case e.Modifiers.Contain(key.ModShift):
				st *= 10
			case e.Modifiers.Contain(key.ModAlt):
				st /= 10
			}
			s.set(n.startValue + math.Trunc(steps)*st)
		case pointer.Release:
			if n.pressed && !n.dragging {
				s.startEditing(gtx, n.display(n.Value, s.Decimals, th.Strings.Numbers), true)
			}
			n.pressed, n.dragging = false, false
		case pointer.Cancel:
			n.pressed, n.dragging = false, false
		}
	}

	// Keys while the field, not its editor, has focus.
	if !n.editing && en {
		// A digit, sign or decimal mark typed into the field starts
		// editing with it.
		if gtx.Focused(&n.focusKey) {
			for {
				ev, ok := gtx.Event(key.FocusFilter{Target: &n.focusKey})
				if !ok {
					break
				}
				if e, ok := ev.(key.EditEvent); ok && startsNumber(e.Text, th.Strings.Numbers) {
					s.startEditing(gtx, e.Text, false)
					break
				}
			}
		}
		for _, m := range enterKeys(gtx, &n.focusKey) {
			st := s.step()
			if m.Big || m.Page != 0 {
				st *= 10
			}
			x := m.X
			if isRTL(gtx) {
				x = -x
			}
			switch {
			case m.Activate:
				s.startEditing(gtx, n.display(n.Value, s.Decimals, th.Strings.Numbers), true)
			case m.Home && s.bounded():
				s.set(s.Min)
			case m.End && s.bounded():
				s.set(s.Max)
			case x > 0, m.Y < 0, m.Page < 0:
				s.set(n.Value + st)
			case x < 0, m.Y > 0, m.Page > 0:
				s.set(n.Value - st)
			}
		}
	}

	return s.draw(gtx)
}

func (s NumberInputStyle) draw(gtx layout.Context) layout.Dimensions {
	th := s.th
	n := s.State
	sc := &th.Scheme
	en := gtx.Enabled()
	h := gtx.Dp(th.dense(32))
	w := gtx.Constraints.Max.X
	if w == 0 || w > gtx.Dp(100000) {
		w = gtx.Dp(120)
	}
	w = max(w, gtx.Constraints.Min.X)
	size := image.Pt(w, h)
	rect := image.Rectangle{Max: size}
	rr := gtx.Dp(th.Radius.Sm)

	editFocus := n.editing && th.editorFocus(gtx, &n.editor)
	g := th.gestures(gtx, n)
	hover := th.AnimateBool(gtx, n, slotHover, en && (g.hovered || n.dragging), th.Motion.Fast)
	focus := th.AnimateBool(gtx, n, slotFocus, en && (editFocus || th.keyFocus(gtx, &n.focusKey)), th.Motion.Fast)
	active := th.AnimateBool(gtx, n, slotPress, en && n.dragging, th.Motion.Fast)

	bg := Mix(sc.SurfaceSunken, sc.Surface, 0.35*hover)
	if !en {
		bg = sc.SurfaceSunken
	}
	fillRRect(gtx, rect, rr, bg)
	// A bounded value shows where it sits in its range; a range around
	// zero fills from zero.
	if s.bounded() && s.Max > s.Min && !n.editing {
		pos := func(v float64) int { return int(float64(w)*float64(clamp01(float32((v-s.Min)/(s.Max-s.Min)))) + 0.5) }
		from := 0
		if s.Min < 0 && s.Max > 0 {
			from = pos(0)
		}
		a, b := from, pos(n.Value)
		if a > b {
			a, b = b, a
		}
		if b > a {
			if isRTL(gtx) {
				a, b = w-b, w-a
			}
			c := clip.UniformRRect(rect, rr).Push(gtx.Ops)
			fillRRect(gtx, image.Rect(a, 0, b, h), 0, WithAlpha(sc.Primary.Base, 0.12+0.08*active))
			c.Pop()
		}
	}
	border := Mix(sc.Border, sc.Primary.Base, max(focus, active))
	strokeRRect(gtx, rect, rr, float32(gtx.Dp(1)), WithAlpha(border, 0.4+0.6*max(hover, focus)))

	padX := gtx.Dp(8)
	spec := th.Type[Body]
	textCol := sc.Text
	if !en {
		textCol = sc.TextDisabled
	}

	// Input: the whole box drags, except while typing, when the editor
	// on top takes the pointer.
	{
		a := clip.Rect(rect).Push(gtx.Ops)
		if !n.editing {
			n.drag.Add(gtx.Ops)
			pointer.CursorEastWestResize.Add(gtx.Ops)
		}
		event.Op(gtx.Ops, &n.focusKey)
		semantic.LabelOp(s.Label).Add(gtx.Ops)
		semantic.DescriptionOp(n.display(n.Value, s.Decimals, th.Strings.Numbers)).Add(gtx.Ops)
		a.Pop()
	}

	// The label, then the value or its editor.
	cgtx := gtx
	cgtx.Constraints = layout.Constraints{Max: image.Pt(max(0, w-2*padX), h)}
	labelW := 0
	if s.Label != "" {
		m := op.Record(gtx.Ops)
		d := Text(th, LabelText, s.Label).Muted().Layout(cgtx)
		call := m.Stop()
		labelW = d.Size.X + gtx.Dp(6)
		at := padX
		if isRTL(gtx) {
			at = w - padX - d.Size.X
		}
		o := op.Offset(image.Pt(at, (h-d.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		o.Pop()
	}
	vgtx := cgtx
	vgtx.Constraints.Max.X = max(0, cgtx.Constraints.Max.X-labelW)
	m := op.Record(gtx.Ops)
	var vd layout.Dimensions
	if n.editing {
		vgtx.Constraints.Min.X = vgtx.Constraints.Max.X
		th.TakesText(gtx, &n.editor)
		vd = n.editor.Layout(vgtx, th.Shaper, th.font(spec.Weight), spec.Size, colorMacro(gtx, textCol), colorMacro(gtx, WithAlpha(sc.Primary.Base, 0.28)))
	} else {
		v := n.display(n.Value, s.Decimals, th.Strings.Numbers)
		v += unitSuffix(s.Unit)
		vd = Text(th, Body, v).WithColor(textCol).Layout(vgtx)
	}
	call := m.Stop()
	at := padX + labelW
	if isRTL(gtx) {
		at = w - padX - labelW - vd.Size.X
	}
	o := op.Offset(image.Pt(at, (h-vd.Size.Y)/2)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	if n.editing {
		th.editorTouch(gtx, &n.editor, vd.Size)
		a := clip.Rect{Max: vd.Size}.Push(gtx.Ops)
		pointer.CursorText.Add(gtx.Ops)
		a.Pop()
	}
	o.Pop()
	focusRing(gtx, th, rect, rr, focus)
	th.trackHover(gtx, n, size)
	return layout.Dimensions{Size: size, Baseline: (h + vd.Size.Y) / 2}
}

// unitSuffix returns the unit as written after a number: "%" and
// degree signs follow it directly, other units after a space.
func unitSuffix(u string) string {
	switch u {
	case "":
		return ""
	case "%", "°", "′", "″":
		return u
	}
	return " " + u
}

// startsNumber reports whether typed text can begin a number.
func startsNumber(t string, f NumberFormat) bool {
	r, _ := utf8.DecodeRuneInString(t)
	dec, _ := f.Marks()
	return r >= '0' && r <= '9' || r == '-' || r == '+' || r == '.' || r == dec || r == '('
}

// evalNumber reads a typed number, which may be a sum of numbers with
// + - * / and parentheses, written with the decimal and group marks of
// the theme's language. A trailing unit is ignored.
func evalNumber(s string, dec, grp rune, unit string) (float64, bool) {
	// Nobody types a sum this long; refusing it keeps a huge paste from
	// costing time and memory.
	if len(s) > maxExprLen {
		return 0, false
	}
	s = strings.TrimSpace(s)
	if unit != "" {
		s = strings.TrimSpace(strings.TrimSuffix(s, unit))
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == ' ' || r == '\u00a0' || r == '\u202f' || r == '\'':
		case r == dec:
			b.WriteByte('.')
		case r == grp && grp != dec:
			// Group marks carry nothing.
		case r == '×':
			b.WriteByte('*')
		case r == '÷':
			b.WriteByte('/')
		case r == '−':
			b.WriteByte('-')
		default:
			b.WriteRune(r)
		}
	}
	p := exprParser{s: b.String()}
	v, ok := p.sum()
	if !ok || p.i != len(p.s) || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

// maxExprLen is the longest text a number field evaluates, and
// maxExprDepth the deepest nesting of signs and parentheses. Without
// the limits, a long run of "(" or "-" pasted into a field recursed
// until the stack overflowed, which ends the program.
const (
	maxExprLen   = 4096
	maxExprDepth = 64
)

type exprParser struct {
	s     string
	i     int
	depth int
}

func (p *exprParser) peek() byte {
	if p.i < len(p.s) {
		return p.s[p.i]
	}
	return 0
}

func (p *exprParser) sum() (float64, bool) {
	v, ok := p.product()
	for ok {
		switch p.peek() {
		case '+':
			p.i++
			w, k := p.product()
			v, ok = v+w, k
		case '-':
			p.i++
			w, k := p.product()
			v, ok = v-w, k
		default:
			return v, true
		}
	}
	return 0, false
}

func (p *exprParser) product() (float64, bool) {
	v, ok := p.unary()
	for ok {
		switch p.peek() {
		case '*':
			p.i++
			w, k := p.unary()
			v, ok = v*w, k
		case '/':
			p.i++
			w, k := p.unary()
			if w == 0 {
				return 0, false
			}
			v, ok = v/w, k
		default:
			return v, true
		}
	}
	return 0, false
}

func (p *exprParser) unary() (float64, bool) {
	if p.depth >= maxExprDepth {
		return 0, false
	}
	p.depth++
	defer func() { p.depth-- }()
	switch p.peek() {
	case '-':
		p.i++
		v, ok := p.unary()
		return -v, ok
	case '+':
		p.i++
		return p.unary()
	case '(':
		p.i++
		v, ok := p.sum()
		if !ok || p.peek() != ')' {
			return 0, false
		}
		p.i++
		return v, true
	}
	start := p.i
	for p.i < len(p.s) && (p.s[p.i] >= '0' && p.s[p.i] <= '9' || p.s[p.i] == '.') {
		p.i++
	}
	if start == p.i {
		return 0, false
	}
	v, err := strconv.ParseFloat(p.s[start:p.i], 64)
	return v, err == nil
}
