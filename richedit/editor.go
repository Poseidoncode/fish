// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"io"
	"slices"
	"strings"
	"time"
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
	"github.com/Poseidoncode/fish/internal/touchsel"
)

// input is the editor's gesture state, kept apart from the document.
type input struct {
	click    gesture.Click
	scroll   gesture.Scroll
	dragging bool        // the mouse selects; also the tag of its events
	mouse    image.Point // where it was last, in the text in view
	drifted  time.Time   // when drift last moved the text
	origin   image.Point // the text's origin in the editor's area
	filters  []event.Filter
	inTable  []event.Filter // filters, and Tab
	open     func(string)   // EditorStyle.OpenLink
	touch    touchsel.State // the handles of a finger's selection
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
	// OpenLink opens the link clicked with Ctrl, or Cmd on macOS. Only
	// http, https, mailto and tel addresses reach it. Nil means
	// fish.OpenURL.
	OpenLink func(url string)
	th       *fish.Theme
}

// RichEditor returns an editor for e, named label for screen readers.
func RichEditor(th *fish.Theme, e *Editor, label string) EditorStyle {
	return EditorStyle{State: e, Label: label, th: th}
}

// filters returns the editor's key filters, made once: putting them in
// interfaces every frame would allocate.
func (e *Editor) filters() []event.Filter {
	if e.input.filters == nil {
		e.input.filters = e.keyFilters()
		// Tab is the editor's only in a table; elsewhere it moves the
		// focus on.
		e.input.inTable = append(slices.Clip(e.input.filters), key.Filter{Focus: e, Name: key.NameTab, Optional: key.ModShift})
	}
	if e.InTable() {
		return e.input.inTable
	}
	return e.input.filters
}

func (e *Editor) keyFilters() []event.Filter {
	return []event.Filter{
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
}

// Layout draws the editor across the available width.
func (s EditorStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	e := s.State
	e.init()
	in := &e.input
	in.open = s.OpenLink
	pad := gtx.Dp(12)
	w := gtx.Constraints.Max.X
	textW := max(1, w-2*pad)
	e.layout(gtx, th, textW)
	v := &e.view
	// How far the next turn of the wheel may go is known only when the
	// view has its place, below.
	if d := in.scroll.Update(gtx.Metric, gtx.Source, gtx.Now, gesture.Vertical, pointer.ScrollRange{}, pointer.ScrollRange{}); d != 0 {
		v.scrollY += d
		if y := max(0, min(v.scrollY, v.height-v.viewH)); y != v.scrollY {
			v.scrollY = y
			in.scroll.Stop() // at the end
		}
	}
	e.events(gtx, th)
	e.layout(gtx, th, textW) // edits above change the text

	minH := gtx.Dp(s.MinHeight)
	if s.MinHeight == 0 {
		minH = gtx.Dp(120)
	}
	maxH := max(gtx.Constraints.Max.Y, minH)
	minH = max(minH, gtx.Constraints.Min.Y)
	if minH < maxH {
		e.fill(maxH - 2*pad) // the box is as high as the text
	}
	h := min(max(minH, v.height+2*pad), maxH)
	size := image.Pt(w, h)
	viewH := max(0, h-2*pad)
	v.viewH = viewH

	// Scrolling.
	e.drift(gtx)
	focused := gtx.Focused(e)
	if v.scrollToCaret {
		v.scrollToCaret = false
		pi, _ := e.locate(e.caret)
		e.around(pi, viewH)
		_, top, lh, _ := e.caretAt(e.caret)
		if top < v.scrollY {
			v.scrollY = top
		} else if top+lh > v.scrollY+viewH {
			v.scrollY = top + lh - viewH
		}
	}
	if focused {
		e.lineAt(e.caret) // for draw and updateIME, wherever it is
	}
	e.settle(viewH)
	// Asks for no events, only for the wheel's range to be this.
	gtx.Event(pointer.Filter{Target: &in.scroll, ScrollY: pointer.ScrollRange{Min: -v.scrollY, Max: max(0, v.height-viewH) - v.scrollY}})

	// The box.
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
	event.Op(gtx.Ops, &in.dragging)
	semantic.Editor.Add(gtx.Ops)
	if s.Label != "" {
		semantic.LabelOp(s.Label).Add(gtx.Ops)
	}
	area.Pop()

	// The text.
	in.origin = image.Pt(pad, pad)
	off := op.Offset(in.origin).Push(gtx.Ops)
	cl := clip.Rect{Min: image.Pt(-pad, 0), Max: image.Pt(textW+pad, viewH)}.Push(gtx.Ops)
	if s.Hint != "" && len(e.paras) == 1 && len(e.paras[0].text) == 0 {
		l := fish.Text(th, fish.Body, s.Hint)
		l.Color = sc.TextSubtle
		cg := gtx
		cg.Constraints = layout.Constraints{Max: image.Pt(textW, viewH)}
		l.Layout(cg)
	}
	e.draw(gtx, th, image.Pt(textW, viewH), focused)
	cl.Pop()
	e.touch(gtx, th, image.Pt(textW, viewH), focused)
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
	inView := func(p f32.Point) image.Point {
		return image.Pt(int(p.X+.5)-in.origin.X, int(p.Y+.5)-in.origin.Y)
	}
	for {
		ev, ok := in.click.Update(gtx.Source)
		if !ok {
			break
		}
		// A finger may go on to scroll, so it counts once it is lifted.
		finger := ev.Source == pointer.Touch
		if finger && ev.Kind != gesture.KindClick || !finger && ev.Kind != gesture.KindPress {
			continue
		}
		gtx.Execute(key.FocusCmd{Tag: e})
		gtx.Execute(key.SoftKeyboardCmd{Show: true})
		if ev.Modifiers.Contain(key.ModShortcut) && ev.NumClicks == 1 {
			if u := e.linkUnder(inView(layoutFPt(ev.Position))); safeURL(u) {
				e.openLink(u)
				continue
			}
		}
		pos := e.hit(inView(layoutFPt(ev.Position)))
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
		in.dragging = !finger && ev.NumClicks == 1
		in.mouse = inView(layoutFPt(ev.Position))
		v.hasDesired = false
	}
	// A gesture.Drag would take fingers away from in.scroll.
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &in.dragging, Kinds: pointer.Drag | pointer.Release | pointer.Cancel})
		if !ok {
			break
		}
		p, ok := ev.(pointer.Event)
		if !ok || p.Source == pointer.Touch || !in.dragging {
			continue
		}
		if p.Kind != pointer.Drag {
			in.dragging = false
			continue
		}
		if p.Priority < pointer.Grabbed {
			gtx.Execute(pointer.GrabCmd{Tag: &in.dragging, ID: p.PointerID})
		}
		in.mouse = inView(p.Position)
		e.selectTo(in.mouse)
	}
	for {
		// A key may take the caret into a table, and Tab with it.
		ev, ok := gtx.Event(e.filters()...)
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
				if ps := e.parseHTML(string(b)); len(ps) > 0 {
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

func (e *Editor) openLink(u string) {
	if e.input.open != nil {
		e.input.open(u)
		return
	}
	// A browser that won't start leaves the text as it was.
	_ = fish.OpenURL(u)
}

// selectTo moves the caret's end of the selection to pt, a point in the
// text in view. Beyond the edge that is the line at the edge; drift
// brings up the others.
func (e *Editor) selectTo(pt image.Point) {
	v := &e.view
	y := max(0, min(pt.Y, v.viewH-1))
	e.SetCaret(e.hit(image.Pt(pt.X, y)), e.anchor)
	if y != pt.Y {
		v.scrollToCaret = false
	}
}

// drift scrolls on while a mouse that selects is held beyond the edge,
// each second by 20 times as far as it is beyond.
func (e *Editor) drift(gtx layout.Context) {
	in, v := &e.input, &e.view
	if !gtx.Enabled() {
		in.dragging = false // it doesn't learn when the button is let go
	}
	past := in.mouse.Y - max(0, min(in.mouse.Y, v.viewH-1))
	if !in.dragging || past < 0 && v.scrollY <= 0 || past > 0 && v.scrollY >= v.height-v.viewH {
		past = 0
	}
	if past == 0 {
		in.drifted = time.Time{}
		return
	}
	if in.drifted.IsZero() {
		in.drifted = gtx.Now
	}
	dt := min(gtx.Now.Sub(in.drifted), time.Second/10)
	if d := int(float64(20*past) * dt.Seconds()); d != 0 {
		in.drifted = gtx.Now
		v.scrollY += d
		e.selectTo(in.mouse)
	}
	gtx.Execute(op.InvalidateCmd{})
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
	name := k.Name
	if name == key.NameLeftArrow || name == key.NameRightArrow {
		// In a paragraph that reads right to left, left is onward.
		e.sync()
		pi, _ := e.locate(e.caret)
		if _, base := bidiLevels(e.paras[pi].text); base == 1 {
			if name == key.NameLeftArrow {
				name = key.NameRightArrow
			} else {
				name = key.NameLeftArrow
			}
		}
	}
	switch name {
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
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(e.plain(start, end, true)))})
		gtx.Execute(clipboard.WriteCmd{Type: "text/html", Data: io.NopCloser(strings.NewReader(e.htmlRange(start, end)))})
		if k.Name == "X" {
			e.record("")
			e.replace(start, end, "", 0)
		}
	case "V":
		gtx.Execute(clipboard.ReadCmd{Tag: e, Type: "text/html"})
	case key.NameReturn, key.NameEnter:
		e.enter()
	case key.NameTab:
		e.tab(shift)
	case key.NameDeleteBackward, key.NameDeleteForward:
		v.scrollToCaret = true // even when there is nothing to delete
		start, end := e.Selection()
		if start == end {
			back := k.Name == key.NameDeleteBackward
			pi, off := e.locate(start)
			// Backspace at the start of a list item or quote makes it a
			// plain paragraph first.
			if b := e.paras[pi].block; back && off == 0 && b != Paragraph && b != TableCell {
				e.record("")
				e.setBlock(pi, pi+1, Paragraph)
				return
			}
			if e.tableDelete(back, pi, off) {
				break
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
			pi, _, li := e.lineAt(e.caret)
			move(e.position(pi, e.laid(pi).lines[li].start))
		}
	case key.NameEnd:
		if k.Modifiers.Contain(key.ModShortcut) {
			move(e.Len())
		} else {
			pi, _, li := e.lineAt(e.caret)
			move(e.position(pi, e.laid(pi).lineEnd(li)))
		}
	case key.NameUpArrow, key.NameDownArrow, key.NamePageUp, key.NamePageDown:
		vertical = true
		x, _, _, _ := e.caretAt(e.caret)
		if !v.hasDesired {
			v.desiredX, v.hasDesired = x, true
		}
		switch k.Name {
		case key.NameUpArrow:
			move(e.lineFrom(-1))
		case key.NameDownArrow:
			move(e.lineFrom(1))
		case key.NamePageUp:
			move(e.pageFrom(-1))
		case key.NamePageDown:
			move(e.pageFrom(1))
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

// lineFrom returns the position in the line above the caret's (by is -1)
// or below it (1), in the column the caret started from.
func (e *Editor) lineFrom(by int) int {
	pi, _, li := e.lineAt(e.caret)
	li += by
	if li < 0 || li >= len(e.laid(pi).lines) {
		switch pi = e.neighbor(pi, by, e.view.desiredX); {
		case pi < 0:
			return 0
		case pi >= len(e.paras):
			return e.Len()
		}
		li = 0
		if by < 0 {
			li = len(e.laid(pi).lines) - 1
		}
	}
	l := e.laid(pi)
	return e.position(pi, l.offsetAt(li, e.view.desiredX-l.indent))
}

// pageFrom returns the position a page above the caret (by is -1) or below
// it (1), in the column the caret started from. The text scrolls by as
// much, so the caret keeps its place in the view.
func (e *Editor) pageFrom(by int) int {
	v := &e.view
	pi, _ := e.locate(e.caret)
	e.around(pi, 2*v.viewH)
	_, top, h, _ := e.caretAt(e.caret)
	// A line of the old page stays in view.
	dy := by * max(h, v.viewH-h)
	switch y := top + dy; {
	case y < 0:
		return 0
	case y >= v.height:
		return e.Len()
	}
	v.scrollY += dy
	return e.hit(image.Pt(v.desiredX, top+dy-v.scrollY))
}

// enter starts a new paragraph at the caret; in a table see cellEnter. On an empty list item or
// quote it ends the list instead; after a heading the new paragraph is
// plain.
func (e *Editor) enter() {
	if e.InTable() {
		e.cellEnter()
		return
	}
	start, end := e.Selection()
	pi, off := e.locate(start)
	p := e.paras[pi]
	e.record("")
	if start == end && len(p.text) == 0 && p.block != Paragraph {
		e.setBlock(pi, pi+1, Paragraph)
		return
	}
	heading := p.block == Heading1 || p.block == Heading2 || p.block == Heading3
	e.replace(start, end, "\n", e.marksAt())
	if heading && off == len(p.text) {
		e.setBlock(pi+1, pi+2, Paragraph)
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
	pi, _, li := e.lineAt(pos)
	l := &e.laid(pi).lines[li]
	return l.ascent, l.descent
}
