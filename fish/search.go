// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"strings"

	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/widget"
)

// Search is the state of a search bar with a suggestion list.
type Search struct {
	Editor widget.Editor
	Popup  Popup

	clear     widget.Clickable
	rows      []widget.Clickable
	highlight int // suggestion picked with the arrow keys, or -1
	submitted string
	has       bool
	changed   bool
	init      bool
}

// Submitted reports a query the user submitted, by pressing Enter or
// picking a suggestion, since the last call.
func (s *Search) Submitted() (string, bool) {
	q, ok := s.submitted, s.has
	s.has = false
	return q, ok
}

// Changed reports whether the text changed since the last call, by
// typing, clearing or picking a suggestion. Use it to filter live, as the
// user types; Submitted reports only Enter and picked suggestions.
func (s *Search) Changed() bool {
	c := s.changed
	s.changed = false
	return c
}

// SearchBarStyle draws a pill-shaped search field that shows matching
// suggestions in a list below it while focused. The Up and Down keys move
// through the suggestions and Enter picks one.
type SearchBarStyle struct {
	State       *Search
	Placeholder string
	// Suggestions are filtered by the text typed so far.
	Suggestions []string
	// MaxResults limits the suggestion list.
	MaxResults int
	// Trailing is drawn at the end of the bar, for example an Avatar.
	Trailing layout.Widget
	th       *Theme
}

// SearchBar returns a search bar for s.
func SearchBar(th *Theme, s *Search, placeholder string, suggestions ...string) SearchBarStyle {
	return SearchBarStyle{State: s, Placeholder: placeholder, Suggestions: suggestions, MaxResults: 6, th: th}
}

func (b SearchBarStyle) matches() []string {
	q := strings.ToLower(strings.TrimSpace(b.State.Editor.Text()))
	var out []string
	for _, s := range b.Suggestions {
		if q == "" || strings.Contains(strings.ToLower(s), q) {
			out = append(out, s)
			if len(out) == b.MaxResults {
				break
			}
		}
	}
	return out
}

// Layout draws the bar across the available width.
func (b SearchBarStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := b.th
	sc := &th.Scheme
	st := b.State
	e := &st.Editor
	if !st.init {
		st.init = true
		e.SingleLine, e.Submit = true, true
		st.highlight = -1
	}
	results := b.matches()
	pick := func(q string) {
		e.SetText(q)
		e.SetCaret(e.Len(), e.Len())
		st.submitted, st.has = q, true
		st.changed = true
		st.highlight = -1
		st.Popup.Close()
	}
	// Arrow keys move the highlight before the editor sees them.
	for {
		ev, ok := gtx.Event(
			key.Filter{Focus: e, Name: key.NameUpArrow},
			key.Filter{Focus: e, Name: key.NameDownArrow},
		)
		if !ok {
			break
		}
		ke, ok := ev.(key.Event)
		if !ok || ke.State != key.Press || len(results) == 0 {
			continue
		}
		if !st.Popup.IsOpen() {
			st.highlight = -1
			st.Popup.Open()
		}
		if ke.Name == key.NameDownArrow {
			st.highlight = (st.highlight + 1) % len(results)
		} else {
			st.highlight = (max(st.highlight, 0) - 1 + len(results)) % len(results)
		}
	}
	for {
		ev, ok := e.Update(gtx)
		if !ok {
			break
		}
		switch ev := ev.(type) {
		case widget.SubmitEvent:
			if st.Popup.IsOpen() && st.highlight >= 0 && st.highlight < len(results) {
				pick(results[st.highlight])
				break
			}
			st.submitted, st.has = ev.Text, true
			st.Popup.Close()
		case widget.ChangeEvent:
			st.changed = true
			st.highlight = -1
			st.Popup.Open()
		}
	}
	if st.clear.Clicked(gtx) {
		e.SetText("")
		st.changed = true
		st.highlight = -1
		gtx.Execute(key.FocusCmd{Tag: e})
	}
	results = b.matches()
	if len(st.rows) < len(results) {
		st.rows = append(st.rows, make([]widget.Clickable, len(results)-len(st.rows))...)
	}
	for i, r := range results {
		if st.rows[i].Clicked(gtx) {
			pick(r)
		}
	}
	focused := th.editorFocus(gtx, e)
	g := th.gestures(gtx, e)
	for {
		ev, ok := g.click.Update(gtx.Source)
		if !ok {
			break
		}
		if ev.Kind == gesture.KindPress {
			gtx.Execute(key.FocusCmd{Tag: e})
			if !st.Popup.IsOpen() {
				st.highlight = -1
				st.Popup.Open()
			}
		}
	}
	f := th.AnimateBool(gtx, e, slotFocus, focused || st.Popup.IsOpen(), th.Motion.Fast)
	hover := th.AnimateBool(gtx, e, slotHover, g.hovered, th.Motion.Fast)

	w := gtx.Constraints.Max.X
	h := gtx.Dp(48)
	size := image.Pt(w, h)
	rect := image.Rectangle{Max: size}
	rr := h / 2
	bg := Mix(sc.SurfaceSunken, sc.Surface, f)
	if sc.Dark {
		bg = Mix(sc.SurfaceRaised, sc.SurfaceSunken, f)
	}
	fillRRect(gtx, rect, rr, bg)
	fillRRect(gtx, rect, rr, WithAlpha(sc.Text, 0.04*hover*(1-f)))
	strokeRRect(gtx, rect, rr, float32(gtx.Dp(1)), WithAlpha(sc.Primary.Base, f))
	area := clip.Rect(rect).Push(gtx.Ops)
	pointer.CursorText.Add(gtx.Ops)
	g.click.Add(gtx.Ops)
	area.Pop()

	padL, padR := gtx.Dp(16), gtx.Dp(8)
	if isRTL(gtx) {
		padL, padR = padR, padL
	}
	cg := gtx
	cg.Constraints = layout.Constraints{Min: image.Pt(w-padL-padR, 0), Max: image.Pt(w-padL-padR, h)}
	m := op.Record(gtx.Ops)
	d := flexRow(cg, layout.Flex{Alignment: layout.Middle},
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return startInset(gtx, layout.Inset{Right: 10}).Layout(gtx, Glyph(GlyphSearch, 20, sc.TextSubtle))
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return TextFieldStyle{Editor: e, Placeholder: b.Placeholder, th: th}.editor(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if e.Len() == 0 {
				return layout.Dimensions{}
			}
			return startInset(gtx, layout.Inset{Left: 6}).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return closeButton(gtx, th, &st.clear, 30)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if b.Trailing == nil {
				return layout.Dimensions{}
			}
			return startInset(gtx, layout.Inset{Left: 6}).Layout(gtx, b.Trailing)
		}),
	)
	call := m.Stop()
	o := op.Offset(image.Pt(padL, (h-d.Size.Y)/2)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	o.Pop()
	th.trackHover(gtx, e, size)

	if len(results) == 0 {
		st.Popup.Close()
	}
	th.layoutPopup(gtx, &st.Popup, size, popupPlacement{MatchWidth: true, LiveAnchor: true, Gap: 6}, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			var rows []layout.Widget
			for i, r := range results {
				i, r := i, r
				rows = append(rows, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return suggestionRow(gtx, th, &st.rows[i], r, i == st.highlight)
				})
			}
			gtx.Constraints.Max.X = w - gtx.Dp(12)
			return Column(gtx, 0, rows...)
		})
	})
	return layout.Dimensions{Size: size}
}

func suggestionRow(gtx layout.Context, th *Theme, c *widget.Clickable, txt string, highlight bool) layout.Dimensions {
	sc := &th.Scheme
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.SelectedOp(highlight).Add(gtx.Ops)
		st := clickState(gtx, th, c)
		w, h := gtx.Constraints.Min.X, gtx.Dp(40)
		rect := image.Rectangle{Max: image.Pt(w, h)}
		if highlight {
			fillRRect(gtx, rect, gtx.Dp(th.Radius.Sm), sc.Primary.Soft)
		}
		fillRRect(gtx, rect, gtx.Dp(th.Radius.Sm), stateOverlay(sc.Text, st.hover, st.press))
		is := gtx.Dp(18)
		o := op.Offset(image.Pt(startX(gtx, w, gtx.Dp(10), is), (h-is)/2)).Push(gtx.Ops)
		drawGlyph(gtx, GlyphSearch, float32(is), sc.TextSubtle)
		o.Pop()
		m := op.Record(gtx.Ops)
		lg := gtx
		lg.Constraints = layout.Constraints{Max: image.Pt(w-gtx.Dp(48), h)}
		l := Text(th, Body, txt)
		l.MaxLines = 1
		if highlight {
			l.Color = sc.Primary.OnSoft
		}
		ld := l.Layout(lg)
		call := m.Stop()
		lo := op.Offset(image.Pt(startX(gtx, w, gtx.Dp(38), ld.Size.X), (h-ld.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		lo.Pop()
		focusRingInside(gtx, th, rect.Inset(gtx.Dp(2)), gtx.Dp(th.Radius.Sm), st.focus)
		return layout.Dimensions{Size: rect.Max}
	})
}
