// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"math"
	"sort"
	"unicode"

	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/widget"
	"github.com/Poseidoncode/loaves/x/richtext"
	fix "golang.org/x/image/math/fixed"
	"golang.org/x/text/unicode/bidi"
)

// layoutStyles draws rich text. Gio's richtext package only places spans
// from left to right, so right-to-left layouts use rtlText.
func (r *RichTextState) layoutStyles(gtx layout.Context, sh *text.Shaper, styles []richtext.SpanStyle, scale float32) layout.Dimensions {
	if !isRTL(gtx) {
		t := richtext.Text(&r.text, sh, styles...)
		t.LineHeightScale = scale
		return t.Layout(gtx)
	}
	return newRTLText(gtx, sh, r, styles, scale).layout()
}

// rtlText lays out spans of text in right-to-left paragraphs. Runs of
// left-to-right text inside them keep their own order.
type rtlText struct {
	gtx    layout.Context
	sh     *text.Shaper
	styles []richtext.SpanStyle
	scale  float32
	links  []*richtext.InteractiveSpan // by span; nil for plain text

	runes []rune
	span  []int  // the span of each rune
	ltr   []bool // the direction of each rune

	size image.Point
}

func newRTLText(gtx layout.Context, sh *text.Shaper, r *RichTextState, styles []richtext.SpanStyle, scale float32) *rtlText {
	t := &rtlText{gtx: gtx, sh: sh, styles: styles, scale: scale, links: make([]*richtext.InteractiveSpan, len(styles))}
	// Lay the links out once without drawing them: this is the only way to
	// give their state the URLs.
	var links []richtext.SpanStyle
	for _, s := range styles {
		if s.Interactive {
			links = append(links, s)
		}
	}
	rec := op.Record(gtx.Ops)
	richtext.Text(&r.text, sh, links...).Layout(gtx)
	rec.Stop()
	n := 0
	for i, s := range styles {
		if s.Interactive {
			t.links[i] = &r.text.Spans[n]
			n++
		}
		for _, c := range s.Content {
			t.runes = append(t.runes, c)
			t.span = append(t.span, i)
		}
	}
	t.ltr = make([]bool, len(t.runes))
	return t
}

func (t *rtlText) layout() layout.Dimensions {
	// Lines are drawn to the left of x = 0 and moved once the width is known.
	rec := op.Record(t.gtx.Ops)
	for start := 0; start < len(t.runes); {
		end := start
		for end < len(t.runes) && t.runes[end] != '\n' {
			end++
		}
		if end == start {
			t.blank(start)
		} else {
			t.paragraph(start, end)
		}
		start = end + 1
	}
	call := rec.Stop()
	size := t.gtx.Constraints.Constrain(t.size)
	defer op.Offset(image.Pt(size.X, 0)).Push(t.gtx.Ops).Pop()
	call.Add(t.gtx.Ops)
	return layout.Dimensions{Size: size}
}

// blank adds an empty line in the style of rune i.
func (t *rtlText) blank(i int) {
	rec := op.Record(t.gtx.Ops)
	d := t.draw(t.span[i], false, " ")
	rec.Stop()
	t.size.Y += int(float32(d.Size.Y) * t.scale)
}

// paragraph breaks the runes from start to end into lines.
func (t *rtlText) paragraph(start, end int) {
	var p bidi.Paragraph
	p.SetString(string(t.runes[start:end]), bidi.DefaultDirection(bidi.RightToLeft))
	if o, err := p.Order(); err == nil {
		for i := range o.NumRuns() {
			run := o.Run(i)
			a, b := run.Pos()
			for k := a; k <= b && start+k < end; k++ {
				t.ltr[start+k] = run.Direction() == bidi.LeftToRight
			}
		}
	}
	maxW := t.gtx.Constraints.Max.X
	line := start
	for i := start; i < end; {
		// The next word, and the spaces after it.
		word := i
		for word < end && !unicode.IsSpace(t.runes[word]) {
			word++
		}
		next := word
		for next < end && unicode.IsSpace(t.runes[next]) {
			next++
		}
		if t.width(line, word) > maxW {
			if i > line {
				t.line(line, i)
				line = i
				continue
			}
			// The word is wider than a line: break it.
			if n := sort.Search(word-line, func(n int) bool { return t.width(line, line+n+1) > maxW }); n < word-line {
				i = line + max(n, 1)
				t.line(line, i)
				line = i
				continue
			}
		}
		i = next
	}
	if line < end {
		t.line(line, end)
	}
}

// pieces calls f for each part of the runes from a to b that has one style
// and one direction.
func (t *rtlText) pieces(a, b int, f func(span int, ltr bool, s string)) {
	for a < b {
		e := a + 1
		for e < b && t.span[e] == t.span[a] && t.ltr[e] == t.ltr[a] {
			e++
		}
		f(t.span[a], t.ltr[a], string(t.runes[a:e]))
		a = e
	}
}

func (t *rtlText) locale(ltr bool) system.Locale {
	l := t.gtx.Locale
	if ltr {
		l.Direction = system.LTR
	}
	return l
}

// width measures the runes from a to b on one line.
func (t *rtlText) width(a, b int) int {
	w := 0
	t.pieces(a, b, func(span int, ltr bool, s string) {
		st := &t.styles[span]
		t.sh.LayoutString(text.Parameters{
			Font:     st.Font,
			PxPerEm:  fix.I(t.gtx.Sp(st.Size)),
			MaxLines: 1,
			MaxWidth: 1 << 20,
			Locale:   t.locale(ltr),
		}, s)
		var adv fix.Int26_6
		for g, ok := t.sh.NextGlyph(); ok; g, ok = t.sh.NextGlyph() {
			adv += g.Advance
		}
		w += adv.Ceil()
	})
	return w
}

// draw draws one piece of text.
func (t *rtlText) draw(span int, ltr bool, s string) layout.Dimensions {
	st := &t.styles[span]
	gtx := t.gtx
	gtx.Locale = t.locale(ltr)
	gtx.Constraints = layout.Constraints{Max: image.Pt(1<<20, math.MaxInt32)}
	return widget.Label{MaxLines: 1}.Layout(gtx, t.sh, st.Font, st.Size, s, colorMacro(gtx, st.Color))
}

// line draws the runes from a to b, the first at the right.
func (t *rtlText) line(a, b int) {
	for b > a && unicode.IsSpace(t.runes[b-1]) {
		b--
	}
	type piece struct {
		span int
		ltr  bool
		d    layout.Dimensions
		call op.CallOp
	}
	var ps []piece
	ascent, height := 0, 0
	t.pieces(a, b, func(span int, ltr bool, s string) {
		rec := op.Record(t.gtx.Ops)
		d := t.draw(span, ltr, s)
		ps = append(ps, piece{span, ltr, d, rec.Stop()})
		ascent = max(ascent, d.Size.Y-d.Baseline)
		height = max(height, d.Size.Y)
	})
	put := func(p piece, x int) {
		defer op.Offset(image.Pt(x, t.size.Y+ascent-(p.d.Size.Y-p.d.Baseline))).Push(t.gtx.Ops).Pop()
		p.call.Add(t.gtx.Ops)
		if l := t.links[p.span]; l != nil {
			gtx := t.gtx
			gtx.Constraints = layout.Constraints{Max: p.d.Size}
			l.Layout(gtx)
		}
	}
	x := 0
	for i := 0; i < len(ps); {
		// Left-to-right pieces that follow each other keep their order.
		e, w := i+1, ps[i].d.Size.X
		for ps[i].ltr && e < len(ps) && ps[e].ltr {
			w += ps[e].d.Size.X
			e++
		}
		x -= w
		at := x
		for ; i < e; i++ {
			put(ps[i], at)
			at += ps[i].d.Size.X
		}
	}
	t.size.X = max(t.size.X, -x)
	t.size.Y += int(float32(height) * t.scale)
}
