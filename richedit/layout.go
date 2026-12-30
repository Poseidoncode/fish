// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"image/color"
	"slices"
	"strconv"
	"unicode"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"
	"golang.org/x/image/math/fixed"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/fonts"
)

// run is a stretch of a paragraph in one style, shaped as one line.
type run struct {
	start, end int // rune offsets in the paragraph
	marks      Inline
	glyphs     []text.Glyph
	first      []int // the rune offset each glyph's cluster starts at
	ascent     int
	descent    int
	// slant draws the run leaning, for italic text in a font without an
	// italic face.
	slant bool
}

// seg is the part of a run on one line.
type seg struct {
	run        int
	g0, g1     int // glyphs of the run
	start, end int // rune offsets
	x, w       int // pixels from the line's start
}

type line struct {
	start, end      int
	top, height     int // within the paragraph
	baseline        int
	ascent, descent int
	segs            []seg
}

type paraView struct {
	runs   []run
	adv    []fixed.Int26_6 // each rune's advance
	lines  []line
	top    int // within the document
	height int
	indent int
	marker string
	block  Block
	// markerGlyphs are the list marker, shaped; markerFor is the marker
	// they show.
	markerGlyphs []text.Glyph
	markerFor    string
	// src, srcMarks and srcBlock are the paragraph laid out, and valid
	// reports that the layout is current. A paragraph's text and marks
	// are never changed in place: an edit gives it new slices. So a
	// paragraph whose slices and kind are these needs no new layout. The
	// slices are kept, so their memory can't be reused for other text.
	src      []rune
	srcMarks []Inline
	srcBlock Block
	valid    bool
}

// current reports whether pv is the layout of p.
func (pv *paraView) current(p *para) bool {
	return pv.valid && pv.srcBlock == p.block && sameSlice(pv.src, p.text) && sameSlice(pv.srcMarks, p.marks)
}

func sameSlice[T any](a, b []T) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

// layoutKey is what every paragraph's layout depends on besides the
// paragraph itself.
type layoutKey struct {
	width  int
	px     unit.Metric
	theme  *fish.Theme
	shaper *text.Shaper
	face   font.Typeface
	types  [len(fish.Theme{}.Type)]fish.TextSpec
	locale system.Locale
}

// view is the laid-out text and the editor's widget state.
type view struct {
	paras    []paraView
	height   int
	width    int
	version  int
	layoutOK bool
	pxPerDp  float32
	theme    *fish.Theme
	key      layoutKey

	scrollY       int
	scrollToCaret bool
	desiredX      int
	hasDesired    bool

	// Input method state.
	snippet key.Snippet
	ime     imeState
}

type imeState struct {
	rng   key.Range
	caret key.Caret
}

// spec returns the font, size and line height of text in a block.
func spec(th *fish.Theme, b Block, m Inline) (font.Font, unit.Sp, float32) {
	role := fish.Body
	switch b {
	case Heading1:
		role = fish.Title
	case Heading2:
		role = fish.Heading
	case Heading3:
		role = fish.Subheading
	}
	ts := th.Type[role]
	f := font.Font{Typeface: th.Face, Weight: ts.Weight}
	if m&Bold != 0 {
		f.Weight = font.Bold
	}
	if m&Italic != 0 {
		f.Style = font.Italic
	}
	size := ts.Size
	if m&Code != 0 {
		f.Typeface = fonts.Mono
		size = size * 0.92
	}
	lh := ts.LineHeight
	if lh == 0 {
		lh = 1.4
	}
	return f, size, lh
}

func isCJK(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) ||
		unicode.Is(unicode.Hangul, r) || r >= 0x3000 && r <= 0x303f || r >= 0xff00 && r <= 0xffef
}

func canBreakAfter(t []rune, i int) bool {
	r := t[i]
	if r == ' ' || r == '\t' || r == '-' {
		return true
	}
	return isCJK(r) || i+1 < len(t) && isCJK(t[i+1])
}

// layout lays the text out for width pixels, when the text, width or
// metric changed.
func (e *Editor) layout(gtx layout.Context, th *fish.Theme, width int) {
	v := &e.view
	if v.layoutOK && v.version == e.version && v.width == width && v.pxPerDp == gtx.Metric.PxPerDp && v.theme == th {
		return
	}
	v.layoutOK, v.version, v.width, v.pxPerDp, v.theme = true, e.version, width, gtx.Metric.PxPerDp, th
	e.init()
	key := layoutKey{width: width, px: gtx.Metric, theme: th, shaper: th.Shaper, face: th.Face, types: th.Type, locale: gtx.Locale}
	if key != v.key {
		v.key = key
		for i := range v.paras {
			pv := &v.paras[i]
			pv.valid, pv.markerFor, pv.markerGlyphs = false, "", pv.markerGlyphs[:0]
		}
	}
	e.reuseViews()
	y := 0
	num := 0
	for i := range e.paras {
		p := &e.paras[i]
		pv := &v.paras[i]
		if p.block == Numbered {
			num++
		} else {
			num = 0
		}
		pv.block = p.block
		pv.indent, pv.marker = 0, ""
		switch p.block {
		case Bullet:
			pv.indent, pv.marker = gtx.Dp(24), "•"
		case Numbered:
			pv.indent, pv.marker = gtx.Dp(28), strconv.Itoa(num)+"."
		case Quote:
			pv.indent = gtx.Dp(16)
		}
		if i > 0 {
			switch p.block {
			case Heading1:
				y += gtx.Dp(14)
			case Heading2:
				y += gtx.Dp(10)
			case Heading3:
				y += gtx.Dp(6)
			}
		}
		if !pv.current(p) {
			e.layoutPara(gtx, th, p, pv, max(1, width-pv.indent))
			pv.src, pv.srcMarks, pv.srcBlock, pv.valid = p.text, p.marks, p.block, true
		}
		if pv.marker != pv.markerFor {
			pv.markerFor = pv.marker
			pv.markerGlyphs = pv.markerGlyphs[:0]
		}
		if pv.marker != "" && len(pv.markerGlyphs) == 0 {
			f, size, _ := spec(th, Paragraph, 0)
			th.Shaper.LayoutString(text.Parameters{Font: f, PxPerEm: fixed.I(gtx.Sp(size)), MaxWidth: 1 << 28}, pv.marker)
			for {
				g, ok := th.Shaper.NextGlyph()
				if !ok {
					break
				}
				pv.markerGlyphs = append(pv.markerGlyphs, g)
			}
		}
		pv.top = y
		y += pv.height
		if i+1 < len(e.paras) {
			next := e.paras[i+1].block
			if isList(p.block) && isList(next) {
				y += gtx.Dp(2)
			} else {
				y += gtx.Dp(8)
			}
		}
	}
	v.height = y
}

// reuseViews lines the paragraph views up with the paragraphs: the
// views of paragraphs unchanged before and after the edited ones keep
// their layout, and move when paragraphs were added or removed between
// them. The views between are made anew. Typing in a long text thus lays
// out one paragraph, not all of them.
func (e *Editor) reuseViews() {
	v := &e.view
	n, m := len(e.paras), len(v.paras)
	pre := 0
	for pre < n && pre < m && v.paras[pre].current(&e.paras[pre]) {
		pre++
	}
	suf := 0
	for suf < n-pre && suf < m-pre && v.paras[m-1-suf].current(&e.paras[n-1-suf]) {
		suf++
	}
	if n == m {
		return // the views between are laid out again in place
	}
	if n > m {
		v.paras = slices.Grow(v.paras, n-m)[:n]
	}
	copy(v.paras[n-suf:n], v.paras[m-suf:m])
	if n < m {
		clear(v.paras[n:m])
		v.paras = v.paras[:n]
	}
	// The views between may share memory with the ones moved.
	clear(v.paras[pre : n-suf])
}

func (e *Editor) layoutPara(gtx layout.Context, th *fish.Theme, p *para, pv *paraView, width int) {
	// Runs of one style, shaped.
	pv.runs = pv.runs[:0]
	if cap(pv.adv) < len(p.text) {
		pv.adv = make([]fixed.Int26_6, len(p.text))
	}
	pv.adv = pv.adv[:len(p.text)]
	for start := 0; start < len(p.text); {
		end := start + 1
		for end < len(p.text) && p.marks[end] == p.marks[start] {
			end++
		}
		pv.runs = append(pv.runs, e.shape(gtx, th, p, start, end, pv.adv))
		start = end
	}
	// Lines, broken at spaces and around Chinese, Japanese and Korean.
	maxW := fixed.I(width)
	pv.lines = pv.lines[:0]
	start, x, lastBreak := 0, fixed.Int26_6(0), -1
	for i := 0; i < len(p.text); i++ {
		w := pv.adv[i]
		if x+w > maxW && i > start && p.text[i] != ' ' {
			cut := i
			if lastBreak >= start {
				cut = lastBreak + 1
			}
			pv.lines = append(pv.lines, line{start: start, end: cut})
			start = cut
			x, lastBreak = 0, -1
			for j := start; j < i; j++ {
				x += pv.adv[j]
				if canBreakAfter(p.text, j) {
					lastBreak = j
				}
			}
		}
		x += w
		if canBreakAfter(p.text, i) {
			lastBreak = i
		}
	}
	pv.lines = append(pv.lines, line{start: start, end: len(p.text)})
	// Each line's segments and height.
	f, size, lh := spec(th, p.block, 0)
	minH := int(float32(gtx.Sp(size))*lh + 0.5)
	emptyAsc, emptyDesc := e.metrics(gtx, th, f, size)
	y := 0
	for li := range pv.lines {
		l := &pv.lines[li]
		l.segs = l.segs[:0]
		l.ascent, l.descent = 0, 0
		for ri, r := range pv.runs {
			s, en := max(l.start, r.start), min(l.end, r.end)
			if s >= en {
				continue
			}
			g0, g1 := -1, -1
			for gi, fr := range r.first {
				if fr >= s && fr < en {
					if g0 < 0 {
						g0 = gi
					}
					g1 = gi + 1
				}
			}
			w := fixed.Int26_6(0)
			for j := s; j < en; j++ {
				w += pv.adv[j]
			}
			sx := fixed.Int26_6(0)
			for j := l.start; j < s; j++ {
				sx += pv.adv[j]
			}
			if g0 < 0 {
				g0, g1 = 0, 0
			}
			l.segs = append(l.segs, seg{run: ri, g0: g0, g1: g1, start: s, end: en, x: sx.Round(), w: w.Round()})
			l.ascent, l.descent = max(l.ascent, r.ascent), max(l.descent, r.descent)
		}
		if len(l.segs) == 0 {
			l.ascent, l.descent = emptyAsc, emptyDesc
		}
		l.height = max(minH, l.ascent+l.descent)
		l.top = y
		l.baseline = y + (l.height-l.ascent-l.descent)/2 + l.ascent
		y += l.height
	}
	pv.height = y
}

// shape shapes runes start to end of p as one line, and stores each
// rune's advance in adv.
func (e *Editor) shape(gtx layout.Context, th *fish.Theme, p *para, start, end int, adv []fixed.Int26_6) run {
	m := p.marks[start]
	f, size, _ := spec(th, p.block, m)
	r := run{start: start, end: end, marks: m, slant: m&Italic != 0 && !hasItalic(th, f)}
	th.Shaper.LayoutString(text.Parameters{
		Font: f, PxPerEm: fixed.I(gtx.Sp(size)), MaxWidth: 1 << 28, Locale: gtx.Locale, DisableSpaceTrim: true,
	}, string(p.text[start:end]))
	off := start
	pending := 0
	var clusterAdv fixed.Int26_6
	for {
		g, ok := th.Shaper.NextGlyph()
		if !ok {
			break
		}
		r.glyphs = append(r.glyphs, g)
		r.first = append(r.first, off)
		r.ascent = max(r.ascent, g.Ascent.Ceil())
		r.descent = max(r.descent, g.Descent.Ceil())
		pending++
		clusterAdv += g.Advance
		if g.Flags&text.FlagClusterBreak == 0 {
			continue
		}
		n := int(g.Runes)
		for k := range pending {
			r.first[len(r.first)-1-k] = off
		}
		if n > 0 {
			each := clusterAdv / fixed.Int26_6(n)
			for k := range n {
				if off+k < end {
					adv[off+k] = each
				}
			}
			if off+n-1 < end {
				adv[off+n-1] += clusterAdv - each*fixed.Int26_6(n)
			}
		}
		off += n
		pending, clusterAdv = 0, 0
	}
	return r
}

type italicKey struct {
	shaper *text.Shaper
	f      font.Font
}

var italicCache = map[italicKey]bool{}

// hasItalic reports whether the shaper has an italic face for f, by
// comparing the glyphs it picks with and without italic.
func hasItalic(th *fish.Theme, f font.Font) bool {
	k := italicKey{th.Shaper, f}
	if v, ok := italicCache[k]; ok {
		return v
	}
	id := func(f font.Font) text.GlyphID {
		th.Shaper.LayoutString(text.Parameters{Font: f, PxPerEm: fixed.I(16), MaxWidth: 1 << 28}, "a")
		g, _ := th.Shaper.NextGlyph()
		for {
			if _, ok := th.Shaper.NextGlyph(); !ok {
				break
			}
		}
		return g.ID
	}
	up := f
	up.Style = font.Regular
	v := id(f) != id(up)
	italicCache[k] = v
	return v
}

type metricKey struct {
	f    font.Font
	size unit.Sp
	px   float32
}

var metricCache = map[metricKey][2]int{}

// metrics returns the ascent and descent of a font, for empty lines.
func (e *Editor) metrics(gtx layout.Context, th *fish.Theme, f font.Font, size unit.Sp) (int, int) {
	k := metricKey{f, size, gtx.Metric.PxPerSp}
	if m, ok := metricCache[k]; ok {
		return m[0], m[1]
	}
	th.Shaper.LayoutString(text.Parameters{Font: f, PxPerEm: fixed.I(gtx.Sp(size)), MaxWidth: 1 << 28}, "M")
	a, d := 0, 0
	for {
		g, ok := th.Shaper.NextGlyph()
		if !ok {
			break
		}
		a, d = max(a, g.Ascent.Ceil()), max(d, g.Descent.Ceil())
	}
	metricCache[k] = [2]int{a, d}
	return a, d
}

// caretRect returns where the caret goes for a position, in document
// coordinates: x, the line's top and its height, and its baseline.
func (e *Editor) caretAt(pos int) (x, top, height, baseline int) {
	pi, off := e.locate(pos)
	pv := &e.view.paras[pi]
	li := lineOf(pv, off)
	l := &pv.lines[li]
	x = pv.indent
	var w fixed.Int26_6
	for j := l.start; j < off && j < len(pv.adv); j++ {
		w += pv.adv[j]
	}
	return x + w.Round(), pv.top + l.top, l.height, pv.top + l.baseline
}

// lineOf returns the line holding an offset: the line it starts, or the
// last line for the paragraph's end.
func lineOf(pv *paraView, off int) int {
	for i := range pv.lines {
		if off < pv.lines[i].end || i == len(pv.lines)-1 {
			return i
		}
	}
	return 0
}

// hit returns the position nearest a point in document coordinates.
func (e *Editor) hit(pt image.Point) int {
	v := &e.view
	pi := len(v.paras) - 1
	for i := range v.paras {
		if pt.Y < v.paras[i].top+v.paras[i].height {
			pi = i
			break
		}
		if i+1 < len(v.paras) && pt.Y < v.paras[i+1].top {
			pi = i
			break
		}
	}
	pv := &v.paras[pi]
	li := len(pv.lines) - 1
	for i := range pv.lines {
		if pt.Y-pv.top < pv.lines[i].top+pv.lines[i].height {
			li = i
			break
		}
	}
	return e.position(pi, offsetAtX(pv, li, pt.X-pv.indent))
}

// offsetAtX returns the offset on a line nearest x.
func offsetAtX(pv *paraView, li, x int) int {
	l := &pv.lines[li]
	end := l.end
	// A wrapped line's caret can't sit after its last rune; that is the
	// next line's start.
	if li < len(pv.lines)-1 && end > l.start {
		end--
	}
	var at fixed.Int26_6
	fx := fixed.I(x)
	for j := l.start; j < end; j++ {
		if fx < at+pv.adv[j]/2 {
			return j
		}
		at += pv.adv[j]
	}
	return end
}

// draw paints the text, the selection and the caret, with the document
// shifted up by the scroll offset.
func (e *Editor) draw(gtx layout.Context, th *fish.Theme, size image.Point, showCaret bool) {
	v := &e.view
	sc := &th.Scheme
	start, end := e.Selection()
	selStart, selEnd := -1, -1
	if start != end {
		selStart, selEnd = start, end
	}
	defer op.Offset(image.Pt(0, -v.scrollY)).Push(gtx.Ops).Pop()
	pos := 0
	for pi := range v.paras {
		pv := &v.paras[pi]
		p := &e.paras[pi]
		visible := pv.top+pv.height >= v.scrollY && pv.top <= v.scrollY+size.Y
		if visible {
			e.drawPara(gtx, th, p, pv, pos, selStart, selEnd)
		}
		pos += len(p.text) + 1
	}
	if showCaret {
		x, top, h, _ := e.caretAt(e.caret)
		w := max(1, gtx.Dp(1.5))
		paint.FillShape(gtx.Ops, sc.Primary.Base, clip.Rect{Min: image.Pt(x, top), Max: image.Pt(x+w, top+h)}.Op())
	}
}

func (e *Editor) drawPara(gtx layout.Context, th *fish.Theme, p *para, pv *paraView, pos, selStart, selEnd int) {
	sc := &th.Scheme
	defer op.Offset(image.Pt(0, pv.top)).Push(gtx.Ops).Pop()
	if pv.block == Quote {
		paint.FillShape(gtx.Ops, sc.BorderStrong, clip.Rect{Max: image.Pt(gtx.Dp(3), pv.height)}.Op())
	}
	if len(pv.markerGlyphs) > 0 && len(pv.lines) > 0 {
		drawGlyphs(gtx, th, pv.markerGlyphs, image.Pt(gtx.Dp(6), pv.lines[0].baseline), sc.TextMuted)
	}
	for li := range pv.lines {
		l := &pv.lines[li]
		// The selection behind the line.
		if selStart >= 0 {
			a, b := max(selStart-pos, l.start), min(selEnd-pos, l.end)
			// A selected paragraph end shows as a little space.
			endsPara := li == len(pv.lines)-1 && selEnd-pos > l.end
			if a < b || endsPara && selStart-pos <= l.end {
				var x0, x1 fixed.Int26_6
				for j := l.start; j < a; j++ {
					x0 += pv.adv[j]
				}
				x1 = x0
				for j := a; j < b; j++ {
					x1 += pv.adv[j]
				}
				r := image.Rect(pv.indent+x0.Round(), l.top, pv.indent+x1.Round(), l.top+l.height)
				if endsPara {
					r.Max.X += gtx.Dp(6)
				}
				paint.FillShape(gtx.Ops, fish.WithAlpha(sc.Primary.Base, 0.25), clip.Rect(r).Op())
			}
		}
		for _, s := range l.segs {
			r := &pv.runs[s.run]
			x := pv.indent + s.x
			col := sc.Text
			if r.marks&Code != 0 {
				pad := gtx.Dp(2)
				rr := clip.UniformRRect(image.Rect(x-pad, l.baseline-r.ascent-pad/2, x+s.w+pad, l.baseline+r.descent+pad/2), gtx.Dp(3))
				paint.FillShape(gtx.Ops, sc.SurfaceSunken, rr.Op(gtx.Ops))
			}
			if s.g1 > s.g0 {
				if r.slant {
					o := f32.Pt(float32(x), float32(l.baseline))
					t := op.Affine(f32.AffineId().Shear(o, -0.2, 0)).Push(gtx.Ops)
					drawGlyphs(gtx, th, r.glyphs[s.g0:s.g1], image.Pt(x, l.baseline), col)
					t.Pop()
				} else {
					drawGlyphs(gtx, th, r.glyphs[s.g0:s.g1], image.Pt(x, l.baseline), col)
				}
			}
			thick := max(1, gtx.Dp(1))
			if r.marks&Underline != 0 {
				y := l.baseline + max(thick, r.descent/3)
				paint.FillShape(gtx.Ops, col, clip.Rect{Min: image.Pt(x, y), Max: image.Pt(x+s.w, y+thick)}.Op())
			}
			if r.marks&Strike != 0 {
				y := l.baseline - r.ascent*3/10
				paint.FillShape(gtx.Ops, col, clip.Rect{Min: image.Pt(x, y), Max: image.Pt(x+s.w, y+thick)}.Op())
			}
		}
	}
}

// drawGlyphs draws glyphs of one line with their dot at at.
func drawGlyphs(gtx layout.Context, th *fish.Theme, gs []text.Glyph, at image.Point, col color.NRGBA) {
	t := op.Affine(f32.AffineId().Offset(f32.Pt(float32(at.X), float32(at.Y)))).Push(gtx.Ops)
	outline := clip.Outline{Path: th.Shaper.Shape(gs)}.Op().Push(gtx.Ops)
	paint.ColorOp{Color: col}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	outline.Pop()
	if call := th.Shaper.Bitmaps(gs); call != (op.CallOp{}) {
		call.Add(gtx.Ops)
	}
	t.Pop()
}
