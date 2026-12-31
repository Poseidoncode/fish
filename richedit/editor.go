// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"io"
	"strings"
	"unicode"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/clipboard"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/io/transfer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// input is the editor's gesture state, kept apart from the document.
type input struct {
	click    gesture.Click
	drag     gesture.Drag
	scroll   gesture.Scroll
	dragging bool
	origin   image.Point // the text's origin in the editor's area
	filters  []event.Filter
}

// EditorStyle draws an Editor in a bordered box.
type EditorStyle struct {
	State *Editor
	// Label names the editor for screen readers.
	Label string
	// Hint is shown while the editor is empty.
	Hint string
	// MinHeight is the box's least height; zero means 120 dp.
	MinHeight unit.Dp
	th        *fish.Theme
}

// RichEditor returns an editor for e, named label for screen readers.
func RichEditor(th *fish.Theme, e *Editor, label string) EditorStyle {
	return EditorStyle{State: e, Label: label, th: th}
}

// filters returns the editor's key filters, made once: putting them in
// interfaces every frame would allocate.
func (e *Editor) filters() []event.Filter {
	if e.input.filters != nil {
		return e.input.filters
	}
	e.input.filters = []event.Filter{
		key.FocusFilter{Target: e},
		transfer.TargetFilter{Target: e, Type: "application/text"},
		transfer.TargetFilter{Target: e, Type: "text/html"},
		key.Filter{Focus: e, Name: key.NameReturn, Optional: key.ModShift},
		key.Filter{Focus: e, Name: key.NameEnter, Optional: key.ModShift},
		key.Filter{Focus: e, Name: "Z", Required: key.ModShortcut, Optional: key.ModShift},
		key.Filter{Focus: e, Name: "Y", Required: key.ModShortcut},
		key.Filter{Focus: e, Name: "C", Required: key.ModShortcut},
		key.Filter{Focus: e, Name: "V", Required: key.ModShortcut},
		key.Filter{Focus: e, Name: "X", Required: key.ModShortcut},
		key.Filter{Focus: e, Name: "A", Required: key.ModShortcut},
		key.Filter{Focus: e, Name: "B", Required: key.ModShortcut},
		key.Filter{Focus: e, Name: "I", Required: key.ModShortcut},
		key.Filter{Focus: e, Name: "U", Required: key.ModShortcut},
		key.Filter{Focus: e, Name: key.NameDeleteBackward, Optional: key.ModShortcutAlt | key.ModShift},
		key.Filter{Focus: e, Name: key.NameDeleteForward, Optional: key.ModShortcutAlt | key.ModShift},
		key.Filter{Focus: e, Name: key.NameHome, Optional: key.ModShortcut | key.ModShift},
		key.Filter{Focus: e, Name: key.NameEnd, Optional: key.ModShortcut | key.ModShift},
		key.Filter{Focus: e, Name: key.NamePageDown, Optional: key.ModShift},
		key.Filter{Focus: e, Name: key.NamePageUp, Optional: key.ModShift},
		key.Filter{Focus: e, Name: key.NameLeftArrow, Optional: key.ModShortcutAlt | key.ModShift},
		key.Filter{Focus: e, Name: key.NameRightArrow, Optional: key.ModShortcutAlt | key.ModShift},
		key.Filter{Focus: e, Name: key.NameUpArrow, Optional: key.ModShift},
		key.Filter{Focus: e, Name: key.NameDownArrow, Optional: key.ModShift},
		key.Filter{Focus: e, Name: key.NameEscape},
	}
	return e.input.filters
}

// Layout draws the editor across the available width.
func (s EditorStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	e := s.State
	e.init()
	in := &e.input
	pad := gtx.Dp(12)
	w := gtx.Constraints.Max.X
	textW := max(1, w-2*pad)
	e.layout(gtx, th, textW)
	e.events(gtx, th)
	e.layout(gtx, th, textW) // edits above change the text
	v := &e.view

	minH := gtx.Dp(s.MinHeight)
	if s.MinHeight == 0 {
		minH = gtx.Dp(120)
	}
	h := max(minH, gtx.Constraints.Min.Y, v.height+2*pad)
	h = min(h, max(gtx.Constraints.Max.Y, minH))
	size := image.Pt(w, h)
	viewH := h - 2*pad

	// Scrolling.
	maxScroll := max(0, v.height-viewH)
	sd := in.scroll.Update(gtx.Metric, gtx.Source, gtx.Now, gesture.Vertical,
		pointer.ScrollRange{}, pointer.ScrollRange{Min: -v.scrollY, Max: maxScroll - v.scrollY})
	v.scrollY += sd
	if v.scrollToCaret {
		v.scrollToCaret = false
		_, top, lh, _ := e.caretAt(e.caret)
		if top < v.scrollY {
			v.scrollY = top
		} else if top+lh > v.scrollY+viewH {
			v.scrollY = top + lh - viewH
		}
	}
	v.scrollY = max(0, min(v.scrollY, maxScroll))

	// The box.
	focused := gtx.Focused(e)
	rr := gtx.Dp(th.Radius.Md)
	rect := image.Rectangle{Max: size}
	border := sc.Border
	if focused {
		border = sc.Primary.Base
	}
	paint.FillShape(gtx.Ops, sc.Surface, clip.UniformRRect(rect, rr).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, border, clip.Stroke{Path: clip.UniformRRect(rect, rr).Path(gtx.Ops), Width: float32(max(1, gtx.Dp(1)))}.Op())

	// Input over the whole box.
	area := clip.Rect(rect).Push(gtx.Ops)
	pointer.CursorText.Add(gtx.Ops)
	event.Op(gtx.Ops, e)
	key.InputHintOp{Tag: e, Hint: key.HintText}.Add(gtx.Ops)
	in.scroll.Add(gtx.Ops)
	in.click.Add(gtx.Ops)
	in.drag.Add(gtx.Ops)
	semantic.Editor.Add(gtx.Ops)
	if s.Label != "" {
		semantic.LabelOp(s.Label).Add(gtx.Ops)
	}
	area.Pop()

	// The text.
	in.origin = image.Pt(pad, pad)
	off := op.Offset(in.origin).Push(gtx.Ops)
	cl := clip.Rect{Min: image.Pt(-pad, 0), Max: image.Pt(textW+pad, viewH)}.Push(gtx.Ops)
	if e.Len() == 0 && s.Hint != "" {
		l := fish.Text(th, fish.Body, s.Hint)
		l.Color = sc.TextSubtle
		cg := gtx
		cg.Constraints = layout.Constraints{Max: image.Pt(textW, viewH)}
		l.Layout(cg)
	}
	e.draw(gtx, th, image.Pt(textW, viewH), focused)
	cl.Pop()
	off.Pop()
	if focused {
		e.updateIME(gtx)
	}
	return layout.Dimensions{Size: size}
}

// events handles the pointer, the keyboard and the input method.
func (e *Editor) events(gtx layout.Context, th *fish.Theme) {
	in := &e.input
	v := &e.view
	toDoc := func(p f32.Point) image.Point {
		return image.Pt(int(p.X+.5)-in.origin.X, int(p.Y+.5)-in.origin.Y+v.scrollY)
	}
	for {
		ev, ok := in.click.Update(gtx.Source)
		if !ok {
			break
		}
		if ev.Kind != gesture.KindPress {
			continue
		}
		gtx.Execute(key.FocusCmd{Tag: e})
		gtx.Execute(key.SoftKeyboardCmd{Show: true})
		pos := e.hit(toDoc(layoutFPt(ev.Position)))
		switch {
		case ev.NumClicks == 2:
			a, b := e.wordAt(pos)
			e.SetCaret(b, a)
		case ev.NumClicks >= 3:
			pi, _ := e.locate(pos)
			e.SetCaret(e.position(pi, len(e.paras[pi].text)), e.position(pi, 0))
		case ev.Modifiers.Contain(key.ModShift):
			e.SetCaret(pos, e.anchor)
		default:
			e.SetCaret(pos, pos)
		}
		in.dragging = ev.NumClicks == 1
		v.hasDesired = false
	}
	for {
		ev, ok := in.drag.Update(gtx.Metric, gtx.Source, gesture.Both)
		if !ok {
			break
		}
		switch ev.Kind {
		case pointer.Drag:
			if in.dragging {
				e.SetCaret(e.hit(toDoc(ev.Position)), e.anchor)
			}
		case pointer.Release, pointer.Cancel:
			in.dragging = false
		}
	}
	filters := e.filters()
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		switch ev := ev.(type) {
		case key.FocusEvent:
			v.ime = imeState{}
			v.snippet = key.Snippet{}
			if ev.Focus {
				gtx.Execute(key.SoftKeyboardCmd{Show: true})
			}
		case key.Event:
			if ev.State == key.Press {
				e.command(gtx, ev)
			}
		case key.SnippetEvent:
			e.updateSnippet(gtx, ev.Start, ev.End)
		case key.EditEvent:
			if ev.Range.Start != ev.Range.End || ev.Text != "" {
				kind := "type"
				if strings.ContainsAny(ev.Text, " \n") {
					kind = "" // a word ends an undo step
				}
				e.record(kind)
				e.lastEdit = kind
				e.replace(ev.Range.Start, ev.Range.End, ev.Text, e.marksAt())
				e.lastEdit = kind
				v.hasDesired = false
			}
		case key.SelectionEvent:
			e.caret, e.anchor = max(0, min(e.Len(), ev.End)), max(0, min(e.Len(), ev.Start))
			v.scrollToCaret = true
		case transfer.DataEvent:
			var b []byte
			if r := ev.Open(); r != nil {
				var err error
				b, err = io.ReadAll(r)
				r.Close()
				if err != nil {
					break
				}
			}
			if ev.Type == "text/html" {
				// Styled text wins; without any, ask for plain text.
				if ps := parseHTML(string(b)); len(ps) > 0 {
					e.insertParas(ps)
				} else {
					gtx.Execute(clipboard.ReadCmd{Tag: e})
				}
				break
			}
			e.Insert(string(b))
		}
	}
}

// command handles a key press.
func (e *Editor) command(gtx layout.Context, k key.Event) {
	v := &e.view
	shift := k.Modifiers.Contain(key.ModShift)
	word := k.Modifiers.Contain(key.ModShortcutAlt)
	move := func(pos int) {
		if shift {
			e.SetCaret(pos, e.anchor)
		} else {
			e.SetCaret(pos, pos)
		}
	}
	vertical := false
	switch k.Name {
	case "A":
		e.SetCaret(e.Len(), 0)
	case "B":
		e.ToggleStyle(Bold)
	case "I":
		e.ToggleStyle(Italic)
	case "U":
		e.ToggleStyle(Underline)
	case "Z":
		if shift {
			e.Redo()
		} else {
			e.Undo()
		}
	case "Y":
		e.Redo()
	case "C", "X":
		start, end := e.Selection()
		if start == end {
			break
		}
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(e.textRange(start, end)))})
		gtx.Execute(clipboard.WriteCmd{Type: "text/html", Data: io.NopCloser(strings.NewReader(e.htmlRange(start, end)))})
		if k.Name == "X" {
			e.record("")
			e.replace(start, end, "", 0)
		}
	case "V":
		gtx.Execute(clipboard.ReadCmd{Tag: e, Type: "text/html"})
	case key.NameReturn, key.NameEnter:
		e.enter()
	case key.NameDeleteBackward, key.NameDeleteForward:
		start, end := e.Selection()
		if start == end {
			back := k.Name == key.NameDeleteBackward
			pi, off := e.locate(start)
			// Backspace at the start of a list item or quote makes it a
			// plain paragraph first.
			if back && off == 0 && e.paras[pi].block != Paragraph {
				e.record("")
				e.paras[pi].block = Paragraph
				e.edited()
				return
			}
			switch {
			case back && word:
				start = e.wordStart(start)
			case back:
				start = e.prevCluster(start)
			case word:
				end = e.wordEnd(end)
			default:
				end = e.nextCluster(end)
			}
		}
		if start != end {
			e.record("delete")
			e.lastEdit = "delete"
			e.replace(start, end, "", 0)
			e.lastEdit = "delete"
		}
	case key.NameLeftArrow:
		start, end := e.Selection()
		switch {
		case !shift && start != end:
			move(start)
		case word:
			move(e.wordStart(e.caret))
		default:
			move(e.prevCluster(e.caret))
		}
	case key.NameRightArrow:
		start, end := e.Selection()
		switch {
		case !shift && start != end:
			move(end)
		case word:
			move(e.wordEnd(e.caret))
		default:
			move(e.nextCluster(e.caret))
		}
	case key.NameHome:
		if k.Modifiers.Contain(key.ModShortcut) {
			move(0)
		} else {
			pi, off := e.locate(e.caret)
			pv := &v.paras[pi]
			move(e.position(pi, pv.lines[lineOf(pv, off)].start))
		}
	case key.NameEnd:
		if k.Modifiers.Contain(key.ModShortcut) {
			move(e.Len())
		} else {
			pi, off := e.locate(e.caret)
			pv := &v.paras[pi]
			li := lineOf(pv, off)
			move(e.position(pi, offsetAtX(pv, li, 1<<24)))
		}
	case key.NameUpArrow, key.NameDownArrow, key.NamePageUp, key.NamePageDown:
		vertical = true
		x, top, h, _ := e.caretAt(e.caret)
		if !v.hasDesired {
			v.desiredX, v.hasDesired = x, true
		}
		dy := -1
		switch k.Name {
		case key.NameDownArrow:
			dy = h + 1
		case key.NamePageUp:
			dy = -gtx.Dp(300)
		case key.NamePageDown:
			dy = gtx.Dp(300)
		}
		y := top + dy
		if k.Name == key.NameDownArrow {
			y = top + h + 1
		}
		switch {
		case y < 0:
			move(0)
		case y >= v.height:
			move(e.Len())
		default:
			move(e.hit(image.Pt(v.desiredX, y)))
		}
	case key.NameEscape:
		if e.caret != e.anchor {
			e.SetCaret(e.caret, e.caret)
		}
	}
	if !vertical {
		v.hasDesired = false
	}
}

// enter starts a new paragraph at the caret. On an empty list item or
// quote it ends the list instead; after a heading the new paragraph is
// plain.
func (e *Editor) enter() {
	start, end := e.Selection()
	pi, _ := e.locate(start)
	p := &e.paras[pi]
	e.record("")
	if start == end && len(p.text) == 0 && p.block != Paragraph {
		p.block = Paragraph
		e.edited()
		return
	}
	_, off := e.locate(start)
	atEnd := off == len(p.text)
	heading := p.block == Heading1 || p.block == Heading2 || p.block == Heading3
	e.replace(start, end, "\n", e.marksAt())
	if heading && atEnd {
		ni, _ := e.locate(e.caret)
		e.paras[ni].block = Paragraph
	}
}

func layoutFPt(p image.Point) f32.Point { return f32.Pt(float32(p.X), float32(p.Y)) }

// prevCluster and nextCluster return the position one user-perceived
// character before or after pos. A paragraph break counts as one.
func (e *Editor) prevCluster(pos int) int {
	if pos <= 0 {
		return 0
	}
	pi, off := e.locate(pos)
	if off == 0 {
		return pos - 1
	}
	return e.position(pi, clusterBefore(e.paras[pi].text, off))
}

func (e *Editor) nextCluster(pos int) int {
	pi, off := e.locate(pos)
	t := e.paras[pi].text
	if off >= len(t) {
		return min(e.Len(), pos+1)
	}
	return e.position(pi, clusterAfter(t, off))
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }

// wordStart and wordEnd return where the word before or after pos
// starts or ends, as Ctrl or Alt with the arrows moves.
func (e *Editor) wordStart(pos int) int {
	pi, off := e.locate(pos)
	t := e.paras[pi].text
	if off == 0 {
		return max(0, pos-1)
	}
	i := off
	for i > 0 && !isWordRune(t[i-1]) {
		i--
	}
	for i > 0 && isWordRune(t[i-1]) {
		i--
	}
	return e.position(pi, i)
}

func (e *Editor) wordEnd(pos int) int {
	pi, off := e.locate(pos)
	t := e.paras[pi].text
	if off == len(t) {
		return min(e.Len(), pos+1)
	}
	i := off
	for i < len(t) && !isWordRune(t[i]) {
		i++
	}
	for i < len(t) && isWordRune(t[i]) {
		i++
	}
	return e.position(pi, i)
}

// wordAt returns the word around pos, for a double click.
func (e *Editor) wordAt(pos int) (int, int) {
	pi, off := e.locate(pos)
	t := e.paras[pi].text
	a, b := off, off
	for a > 0 && isWordRune(t[a-1]) {
		a--
	}
	for b < len(t) && isWordRune(t[b]) {
		b++
	}
	return e.position(pi, a), e.position(pi, b)
}

// updateSnippet answers an input method that asks for text.
func (e *Editor) updateSnippet(gtx layout.Context, start, end int) {
	n := e.Len()
	start, end = max(0, min(n, start)), max(0, min(n, end))
	if start > end {
		start, end = end, start
	}
	s := key.Snippet{Range: key.Range{Start: start, End: end}, Text: e.textRange(start, end)}
	if s == e.view.snippet {
		return
	}
	e.view.snippet = s
	gtx.Execute(key.SnippetCmd{Tag: e, Snippet: s})
}

// updateIME tells the input method where the selection and caret are.
func (e *Editor) updateIME(gtx layout.Context) {
	v := &e.view
	in := &e.input
	x, _, _, base := e.caretAt(e.caret)
	asc, desc := e.lineMetrics(e.caret)
	st := imeState{
		rng:   key.Range{Start: e.anchor, End: e.caret},
		caret: key.Caret{Pos: f32.Pt(float32(x+in.origin.X), float32(base+in.origin.Y-v.scrollY)), Ascent: float32(asc), Descent: float32(desc)},
	}
	if st != v.ime {
		v.ime = st
		gtx.Execute(key.SelectionCmd{Tag: e, Range: st.rng, Caret: st.caret})
	}
	// Keep the snippet around the caret current.
	if v.snippet != (key.Snippet{}) {
		e.updateSnippet(gtx, v.snippet.Start, v.snippet.End)
	}
}

func (e *Editor) lineMetrics(pos int) (int, int) {
	pi, off := e.locate(pos)
	pv := &e.view.paras[pi]
	l := &pv.lines[lineOf(pv, off)]
	return l.ascent, l.descent
}
