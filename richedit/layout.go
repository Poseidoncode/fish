// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"image/color"
	"slices"
	"sort"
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
	marks      mark
	level      uint8 // odd if it reads right to left
	glyphs     []text.Glyph
	first      []int // the rune offset each glyph's cluster starts at
	ascent     int
	descent    int
	// slant draws the run leaning, for italic text in a font without an
	// italic face.
	slant bool

	// A picture's run has one rune: box is its size, img what it looks
	// like. Without img its glyphs say what it is, drop pixels above the
	// bottom of the box.
	box  image.Point
	img  paint.ImageOp
	drop int
}

// seg is the part of a run on one line.
type seg struct {
	run        int
	g0, g1     int // glyphs of the run
	start, end int // rune offsets
	x, w       int // pixels from the line's start
	at, adv    fixed.Int26_6
	level      uint8
}

type line struct {
	start, end      int
	top, height     int // within the paragraph
	baseline        int
	ascent, descent int
	segs            []seg
}

// paraLayout is a paragraph laid out.
type paraLayout struct {
	runs   []run
	adv    []fixed.Int26_6 // each rune's advance
	lines  []line
	indent int
	// rtl reports that the paragraph reads right to left: its lines end
	// at the right edge, width pixels from the left, and its marker is
	// beyond that.
	rtl   bool
	width int
	// marker is the list marker, shaped when it is first drawn, and
	// markerNum the number it shows.
	marker    []text.Glyph
	markerNum int32
}

// source is what a paragraph's layout is made from. A paragraph's runes
// and styles are never changed in place: an edit gives it new slices. So
// a paragraph with the same source needs no new layout. The pointers keep
// the slices' memory from being used for other text.
type source struct {
	text  *rune
	marks *mark
	n     int
	block Block
	cell  cell
}

func sourceOf(p *para) source {
	s := source{n: len(p.text), block: p.block, cell: p.cell}
	if s.n > 0 {
		s.text, s.marks = &p.text[0], &p.marks[0]
	}
	return s
}

// paraView is a paragraph's place in the view.
type paraView struct {
	top    int // within the document
	height int // an estimate while lay is nil
	// span is the height the paragraph takes: that of its row in a
	// table, else its own.
	span int
	lay  *paraLayout
	src  source
	num  int32 // the item's number in a numbered list
	// valid reports that height and lay are for src and the view's key. An
	// invalid view's lay is only memory to use again.
	valid bool
}

// current reports whether pv is the view of p.
func (pv *paraView) current(p *para) bool { return pv.valid && pv.src == sourceOf(p) }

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

// blockStyle is how the paragraphs of one kind look, in pixels.
type blockStyle struct {
	em        int // the size of the type
	minH      int // the least height of a line
	asc, desc int // of a line without text
	indent    int
	above     int // space above it, besides that between all paragraphs
}

// view is the laid-out text and the editor's widget state.
//
// A text of any length opens at once, because only the paragraphs in and
// near the view are laid out. The others have a height estimated from the
// length of their text. When one is laid out its real height takes the
// place of the estimate, and the text above or below it moves; hold does
// that so that what is on the screen stays there.
//
// Code that needs a paragraph's lines gets them from laid, and calls
// steady, hold or flow before it uses the tops of paragraphs again. Keys
// can change the text between two frames, so code that handles them calls
// sync before it uses the view.
type view struct {
	paras  []paraView
	height int
	// dirty is the first paragraph that may have to move, or len(paras).
	dirty int
	// version is the text's version the view is for, once synced is set.
	version int
	synced  bool
	// stale reports that a picture changed since the layout.
	stale  bool
	key    layoutKey
	blocks [TableCell + 1]blockStyle
	// italics and metrics keep what the shaper said about its fonts.
	italics map[font.Font]bool
	metrics map[metricKey][2]int

	scrollY       int
	viewH         int // the height of the text in view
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

// eager is how many runes are laid out without need, so that the height
// of a text of a few pages, or of what was typed or pasted, is right from
// the start. It takes a few milliseconds.
const eager = 1 << 13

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
	if r == ' ' || r == '\t' || r == '-' || r == pictureRune || i+1 < len(t) && t[i+1] == pictureRune {
		return true
	}
	return isCJK(r) || i+1 < len(t) && isCJK(t[i+1])
}

// layout brings the view up to date with the text, for lines of width
// pixels.
func (e *Editor) layout(gtx layout.Context, th *fish.Theme, width int) {
	v := &e.view
	k := layoutKey{width: width, px: gtx.Metric, theme: th, shaper: th.Shaper, face: th.Face, types: th.Type, locale: gtx.Locale}
	if k == v.key && !v.stale {
		e.sync()
		return
	}
	// Every paragraph gets a new layout. The one at the top of the view
	// stays there, scrolled as far as it was.
	v.steady()
	top, into, of := -1, 0, 1
	if v.synced && v.version == e.version && v.scrollY > 0 {
		top = v.at(v.scrollY)
		into, of = v.scrollY-v.paras[top].top, max(1, v.paras[top].span)
	}
	if k.shaper != v.key.shaper {
		v.italics, v.metrics = map[font.Font]bool{}, map[metricKey][2]int{}
	}
	v.key, v.stale = k, false
	v.styleBlocks()
	for i := range v.paras {
		v.paras[i].valid = false
	}
	v.synced = false
	e.sync()
	if top >= 0 {
		e.laid(top)
		v.flow()
		pv := &v.paras[top]
		if into < of {
			into = into * pv.span / of
		} else { // in the space below it, which doesn't grow with it
			into += pv.span - of
		}
		v.scrollY = pv.top + into
	}
}

// styleBlocks works out the look of each kind of paragraph.
func (v *view) styleBlocks() {
	px := v.key.px
	for b := range v.blocks {
		f, size, lh := spec(v.key.theme, Block(b), 0)
		st := blockStyle{em: px.Sp(size)}
		st.minH = int(float32(st.em)*lh + 0.5)
		st.asc, st.desc = v.fontMetrics(f, size)
		switch Block(b) {
		case Heading1:
			st.above = px.Dp(14)
		case Heading2:
			st.above = px.Dp(10)
		case Heading3:
			st.above = px.Dp(6)
		case Bullet:
			st.indent = px.Dp(24)
		case Numbered:
			st.indent = px.Dp(28)
		case Quote:
			st.indent = px.Dp(16)
		}
		v.blocks[b] = st
	}
}

// sync brings the view up to date with the text after edits. The
// paragraph at the top of the view stays there, if it is still one.
func (e *Editor) sync() {
	v := &e.view
	if v.synced && v.version == e.version {
		return
	}
	v.synced, v.version = true, e.version
	e.init()
	v.steady()
	held, top := v.at(v.scrollY), 0
	if held < len(v.paras) {
		top = v.paras[held].top
	}
	more := len(e.paras) - len(v.paras)
	from, to := e.reuseViews()
	stale := 0
	for i := from; i < to; i++ {
		stale += len(e.paras[i].text) + 1
	}
	for i := from; i < to; i++ {
		p, pv := &e.paras[i], &v.paras[i]
		if pv.current(p) {
			continue
		}
		pv.src, pv.valid = sourceOf(p), true
		// The first one is where the text was edited. With its real height,
		// what is below it in the view is in its place.
		if stale > eager && i > from {
			pv.lay, pv.height = nil, e.estimate(p)
			continue
		}
		if pv.lay == nil {
			pv.lay = new(paraLayout)
		}
		pv.height = e.layoutPara(p, pv.lay)
	}
	// Number the lists, up to where an edit changes nothing any more.
	num := int32(0)
	if from > 0 {
		num = v.paras[from-1].num
	}
	for i := from; i < len(v.paras); i++ {
		pv := &v.paras[i]
		if pv.src.block == Numbered {
			num++
		} else {
			num = 0
		}
		if i >= to && pv.num == num {
			break
		}
		pv.num = num
	}
	v.dirty = from
	v.flow()
	if held >= to-more {
		held += more // it is below what was edited
	} else if more != 0 {
		return // it is among what was edited, which has other paragraphs now
	}
	if held < len(v.paras) {
		v.scrollY += v.paras[held].top - top
	}
}

// reuseViews lines the paragraph views up with the paragraphs: the
// views of paragraphs unchanged before and after the edited ones keep
// their layout, and move when paragraphs were added or removed between
// them. Typing in a long text thus lays out one paragraph, not all of
// them. It returns the range of the paragraphs between, whose views are
// to be made.
func (e *Editor) reuseViews() (from, to int) {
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
		return pre, n - suf // laid out again in place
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
	return pre, n - suf
}

// estimate returns about how high a paragraph will be, without shaping
// its text: a Chinese, Japanese or Korean character is as wide as the
// type is high, and others on average a little more than half of that.
func (e *Editor) estimate(p *para) int {
	v := &e.view
	b := &v.blocks[p.block]
	width := max(1, v.key.width-b.indent)
	padY := 0
	if p.block == TableCell {
		x0, x1 := v.column(p.cell)
		var padX int
		padX, padY = v.cellPad()
		width = max(1, x1-x0-2*padX)
	}
	lines := 1
	if len(p.text)*b.em > width {
		w := 0
		for _, r := range p.text {
			if r >= 0x2e80 {
				w += 20
			} else {
				w += 11
			}
		}
		lines = max(1, (w*b.em/20+width-1)/width)
	}
	h := lines*max(b.minH, b.asc+b.desc) + 2*padY
	if len(e.pixels) > 0 {
		for _, m := range p.marks {
			if m.pic() == 0 {
				continue
			}
			if img, ok := e.pixels[e.picture(m).Src]; ok && img.Size() != (image.Point{}) {
				h += pictureSize(img.Size(), v.key.px, width).Y
			}
		}
	}
	return h
}

// laid returns paragraph i laid out. Its height may not be the estimate:
// see steady, hold and flow.
func (e *Editor) laid(i int) *paraLayout {
	v := &e.view
	pv := &v.paras[i]
	if pv.lay == nil {
		pv.lay = new(paraLayout)
		if h := e.layoutPara(&e.paras[i], pv.lay); h != pv.height {
			pv.height = h
			v.dirty = min(v.dirty, i)
		}
	}
	return pv.lay
}

// gap returns the space between paragraph a and paragraph b below it.
func (v *view) gap(a, b source) int {
	// A table's rows touch.
	if a.cell.cols > 0 && b.cell.cols > 0 && !b.cell.starts() {
		return 0
	}
	g := v.key.px.Dp(8)
	if isList(a.block) && isList(b.block) {
		g = v.key.px.Dp(2)
	}
	return g + v.blocks[b.block].above
}

// flow puts the paragraphs below one another again, from the first that
// may have to move.
func (v *view) flow() {
	n := len(v.paras)
	if v.dirty < n {
		// A row of a table at a time: its cells are side by side.
		for i := v.rowStart(v.dirty); i < n; {
			y := 0
			if i > 0 {
				prev := &v.paras[i-1]
				y = prev.top + prev.span + v.gap(prev.src, v.paras[i].src)
			}
			j, h := i+1, v.paras[i].height
			for ; j < n && v.paras[j].src.cell.col > 0; j++ {
				h = max(h, v.paras[j].height)
			}
			for ; i < j; i++ {
				v.paras[i].top, v.paras[i].span = y, h
			}
		}
	}
	v.dirty = n
	v.height = v.paras[n-1].top + v.paras[n-1].span
}

// hold is flow with the view scrolled along with paragraph i, which thus
// stays where it is on the screen.
func (v *view) hold(i int) {
	if v.dirty == len(v.paras) {
		return
	}
	top := v.paras[i].top
	v.flow()
	v.scrollY += v.paras[i].top - top
}

// steady is flow with what is at the top of the view staying there.
func (v *view) steady() { v.hold(v.at(v.scrollY)) }

// at returns the paragraph at y, which has the space below it too.
func (v *view) at(y int) int {
	return max(0, sort.Search(len(v.paras), func(i int) bool { return v.paras[i].top > y })-1)
}

// around lays out paragraph pi and the h pixels above and below it.
func (e *Editor) around(pi, h int) {
	v := &e.view
	e.laid(pi)
	for i, y := pi-1, 0; i >= 0 && y < h; i-- {
		e.laid(i)
		y += v.rowHeight(i)
	}
	for i, y := pi+1, 0; i < len(v.paras) && y < h; i++ {
		e.laid(i)
		y += v.rowHeight(i)
	}
	v.steady()
}

// fill lays out paragraphs from the top until they are h pixels high, so
// that the height of a text that isn't is right.
func (e *Editor) fill(h int) {
	v := &e.view
	for i, y := 0, 0; i < len(v.paras) && y < h; i++ {
		e.laid(i)
		y += v.rowHeight(i)
	}
	v.steady()
}

// rowHeight is what paragraph i adds to the height of those before it:
// the cells of a row are side by side, so only the first counts.
func (v *view) rowHeight(i int) int {
	if v.paras[i].src.cell.col > 0 {
		return 0
	}
	return v.paras[i].height
}

// settle keeps the view, h pixels high, inside the text, and lays out
// what it shows. It also lays out as much again above and below, so that
// scrolling finds its text ready, and its end where it is.
func (e *Editor) settle(h int) {
	v := &e.view
	for {
		v.steady()
		v.scrollY = max(0, min(v.scrollY, v.height-h))
		first := v.rowStart(v.at(v.scrollY))
		// What was on the screen before is laid out already; the rest
		// makes room around it.
		still := -1
		for i := v.rowStart(v.at(v.scrollY - h)); i < len(v.paras) && v.paras[i].top <= v.scrollY+2*h; i++ {
			if v.paras[i].lay == nil {
				e.laid(i)
			} else if still < 0 && i >= first {
				still = i
			}
		}
		if v.dirty == len(v.paras) {
			return
		}
		if still < 0 || v.paras[still].top > v.scrollY+h {
			still = first
		}
		v.hold(still)
	}
}

// layoutPara lays p out in l, and returns its height.
func (e *Editor) layoutPara(p *para, l *paraLayout) int {
	v := &e.view
	b := &v.blocks[p.block]
	levels, base := bidiLevels(p.text)
	l.indent, l.rtl, l.width = b.indent, base == 1, max(1, v.key.width-b.indent)
	if l.rtl {
		l.indent = 0
	}
	padY := 0
	if p.block == TableCell {
		x0, x1 := v.column(p.cell)
		var padX int
		padX, padY = v.cellPad()
		l.indent, l.width = x0+padX, max(1, x1-x0-2*padX)
	}
	level := func(i int) uint8 {
		if levels == nil {
			return 0
		}
		return levels[i]
	}
	l.marker = l.marker[:0]
	// Runs of one style, shaped.
	l.runs = l.runs[:0]
	if cap(l.adv) < len(p.text) {
		l.adv = make([]fixed.Int26_6, len(p.text))
	}
	l.adv = l.adv[:len(p.text)]
	for start := 0; start < len(p.text); {
		if p.marks[start].pic() != 0 {
			r := e.shapePicture(p, start, l.width, l.adv)
			r.level = level(start)
			l.runs = append(l.runs, r)
			start++
			continue
		}
		end := start + 1
		for end < len(p.text) && p.marks[end] == p.marks[start] && level(end) == level(start) {
			end++
		}
		l.runs = append(l.runs, v.shape(p, start, end, level(start), l.adv))
		start = end
	}
	// Lines, broken at spaces and around Chinese, Japanese and Korean.
	maxW := fixed.I(l.width)
	l.lines = l.lines[:0]
	start, x, lastBreak := 0, fixed.Int26_6(0), -1
	for i := 0; i < len(p.text); i++ {
		w := l.adv[i]
		if x+w > maxW && i > start && p.text[i] != ' ' {
			cut := i
			if lastBreak >= start {
				cut = lastBreak + 1
			}
			l.lines = append(l.lines, line{start: start, end: cut})
			start = cut
			x, lastBreak = 0, -1
			for j := start; j < i; j++ {
				x += l.adv[j]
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
	l.lines = append(l.lines, line{start: start, end: len(p.text)})
	// Each line's segments and height.
	y, r0 := padY, 0
	var order []int
	for li := range l.lines {
		ln := &l.lines[li]
		for r0 < len(l.runs) && l.runs[r0].end <= ln.start {
			r0++
		}
		// Spaces at a line's end follow the paragraph's direction.
		spaces := ln.end
		for levels != nil && spaces > ln.start && (p.text[spaces-1] == ' ' || p.text[spaces-1] == '\t') {
			spaces--
		}
		var total fixed.Int26_6
		for ri := r0; ri < len(l.runs) && l.runs[ri].start < ln.end; ri++ {
			r := &l.runs[ri]
			s, en := max(ln.start, r.start), min(ln.end, r.end)
			for s < en {
				to, lv := en, r.level
				if s >= spaces {
					lv = base
				} else if spaces < en {
					to = spaces
				}
				g0, _ := slices.BinarySearch(r.first, s)
				g1, _ := slices.BinarySearch(r.first, to)
				if g0 == g1 {
					g0, g1 = 0, 0
				}
				var w fixed.Int26_6
				for j := s; j < to; j++ {
					w += l.adv[j]
				}
				ln.segs = append(ln.segs, seg{run: ri, g0: g0, g1: g1, start: s, end: to, adv: w, level: lv})
				total += w
				s = to
			}
			ln.ascent, ln.descent = max(ln.ascent, r.ascent), max(ln.descent, r.descent)
		}
		var sx fixed.Int26_6
		if l.rtl {
			sx = maxW - total
		}
		order = slices.Grow(order[:0], len(ln.segs))[:len(ln.segs)]
		visualOrder(order, func(i int) uint8 { return ln.segs[i].level })
		for _, i := range order {
			s := &ln.segs[i]
			s.at, s.x, s.w = sx, sx.Round(), s.adv.Round()
			sx += s.adv
		}
		if len(ln.segs) == 0 {
			ln.ascent, ln.descent = b.asc, b.desc
		}
		ln.height = max(b.minH, ln.ascent+ln.descent)
		ln.top = y
		ln.baseline = y + (ln.height-ln.ascent-ln.descent)/2 + ln.ascent
		y += ln.height
	}
	return y + padY
}

// runes calls f with each rune of line li: where its left edge is, from
// the text's left, how wide it is and which way it reads.
func (l *paraLayout) runes(li int, f func(j int, left, w fixed.Int26_6, rtl bool)) {
	for _, s := range l.lines[li].segs {
		rtl := s.level&1 != 0
		x := s.at
		if rtl {
			x += s.adv
		}
		for j := s.start; j < s.end; j++ {
			w := l.adv[j]
			if rtl {
				x -= w
				f(j, x, w, true)
			} else {
				f(j, x, w, false)
				x += w
			}
		}
	}
}

// caretX returns where the caret stands on line li before the rune at off:
// at the side of it that is read first, or after the line's last rune.
func (l *paraLayout) caretX(li, off int) fixed.Int26_6 {
	ln := &l.lines[li]
	var x fixed.Int26_6
	if l.rtl {
		x = fixed.I(l.width)
	}
	l.runes(li, func(j int, left, w fixed.Int26_6, rtl bool) {
		switch {
		case j == off && rtl:
			x = left + w
		case j == off:
			x = left
		case j == ln.end-1 && off >= ln.end && rtl:
			x = left
		case j == ln.end-1 && off >= ln.end:
			x = left + w
		}
	})
	return x
}

// lineEnd returns the last offset of line li. A wrapped line's caret can't
// sit after its last rune; that is the next line's start.
func (l *paraLayout) lineEnd(li int) int {
	ln := &l.lines[li]
	if li < len(l.lines)-1 && ln.end > ln.start {
		return ln.end - 1
	}
	return ln.end
}

// shape shapes runes start to end of p as one line, and stores each
// rune's advance in adv. The runes are all of one level.
func (v *view) shape(p *para, start, end int, level uint8, adv []fixed.Int26_6) run {
	k := &v.key
	m := p.marks[start]
	style := m.inline()
	if p.cell.head {
		style |= Bold
	}
	f, size, _ := spec(k.theme, p.block, style)
	loc := k.locale
	loc.Direction = system.LTR
	if level&1 != 0 {
		loc.Direction = system.RTL
	}
	r := run{start: start, end: end, marks: m, level: level, slant: m.inline()&Italic != 0 && !v.hasItalic(f)}
	k.shaper.LayoutString(text.Parameters{
		Font: f, PxPerEm: fixed.I(k.px.Sp(size)), MaxWidth: 1 << 28, Locale: loc, DisableSpaceTrim: true,
	}, string(p.text[start:end]))
	off := start
	pending := 0
	var clusterAdv fixed.Int26_6
	for {
		g, ok := k.shaper.NextGlyph()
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

// hasItalic reports whether the shaper has an italic face for f, by
// comparing the glyphs it picks with and without italic.
func (v *view) hasItalic(f font.Font) bool {
	if has, ok := v.italics[f]; ok {
		return has
	}
	id := func(f font.Font) text.GlyphID {
		sh := v.key.shaper
		sh.LayoutString(text.Parameters{Font: f, PxPerEm: fixed.I(16), MaxWidth: 1 << 28}, "a")
		g, _ := sh.NextGlyph()
		for {
			if _, ok := sh.NextGlyph(); !ok {
				break
			}
		}
		return g.ID
	}
	up := f
	up.Style = font.Regular
	has := id(f) != id(up)
	v.italics[f] = has
	return has
}

type metricKey struct {
	f    font.Font
	size unit.Sp
	px   float32
}

// fontMetrics returns the ascent and descent of a font, for lines
// without text.
func (v *view) fontMetrics(f font.Font, size unit.Sp) (int, int) {
	k := metricKey{f, size, v.key.px.PxPerSp}
	if m, ok := v.metrics[k]; ok {
		return m[0], m[1]
	}
	sh := v.key.shaper
	sh.LayoutString(text.Parameters{Font: f, PxPerEm: fixed.I(v.key.px.Sp(size)), MaxWidth: 1 << 28}, "M")
	a, d := 0, 0
	for {
		g, ok := sh.NextGlyph()
		if !ok {
			break
		}
		a, d = max(a, g.Ascent.Ceil()), max(d, g.Descent.Ceil())
	}
	v.metrics[k] = [2]int{a, d}
	return a, d
}

// markerOf returns the glyphs of a list item's marker, or none.
func (v *view) markerOf(pv *paraView) []text.Glyph {
	l := pv.lay
	b := pv.src.block
	if !isList(b) || len(l.marker) > 0 && l.markerNum == pv.num {
		return l.marker
	}
	s := "•"
	if b == Numbered {
		s = strconv.Itoa(int(pv.num)) + "."
	}
	l.marker, l.markerNum = l.marker[:0], pv.num
	f, size, _ := spec(v.key.theme, Paragraph, 0)
	sh := v.key.shaper
	sh.LayoutString(text.Parameters{Font: f, PxPerEm: fixed.I(v.key.px.Sp(size)), MaxWidth: 1 << 28}, s)
	for {
		g, ok := sh.NextGlyph()
		if !ok {
			break
		}
		l.marker = append(l.marker, g)
	}
	return l.marker
}

// lineAt returns the paragraph, offset and line of a position. The
// paragraph is laid out.
func (e *Editor) lineAt(pos int) (pi, off, li int) {
	e.sync()
	pi, off = e.locate(pos)
	l := e.laid(pi)
	e.view.steady()
	return pi, off, l.lineOf(off)
}

// caretAt returns where the caret goes for a position, in document
// coordinates: x, the line's top and its height, and its baseline.
func (e *Editor) caretAt(pos int) (x, top, height, baseline int) {
	pi, off, li := e.lineAt(pos)
	pv := &e.view.paras[pi]
	l := pv.lay
	ln := &l.lines[li]
	return l.indent + l.caretX(li, off).Round(), pv.top + ln.top, ln.height, pv.top + ln.baseline
}

// lineOf returns the line holding an offset: the line it starts, or the
// last line for the paragraph's end.
func (l *paraLayout) lineOf(off int) int {
	last := len(l.lines) - 1
	return sort.Search(last, func(i int) bool { return off < l.lines[i].end })
}

// paraAt returns the paragraph under a point, measured from the top left
// of the text in view, laid out, and the point's height within it.
func (e *Editor) paraAt(pt image.Point) (int, int) {
	e.sync()
	v := &e.view
	v.steady()
	for {
		pi := v.rowStart(v.at(pt.Y + v.scrollY))
		// A table's row has its height once all its cells are laid out.
		end, unknown := pi+1, v.paras[pi].lay == nil
		for ; end < len(v.paras) && v.paras[end].src.cell.col > 0; end++ {
			unknown = unknown || v.paras[end].lay == nil
		}
		if unknown {
			// With its real height the point may be in another paragraph.
			for i := pi; i < end; i++ {
				e.laid(i)
			}
			v.steady()
			continue
		}
		if v.paras[pi].src.block == TableCell {
			pi += v.columnAt(pt.X, end-pi)
		}
		return pi, pt.Y + v.scrollY - v.paras[pi].top
	}
}

// hit returns the position nearest a point, measured from the top left
// of the text in view.
func (e *Editor) hit(pt image.Point) int {
	pi, y := e.paraAt(pt)
	l := e.view.paras[pi].lay
	last := len(l.lines) - 1
	li := sort.Search(last, func(i int) bool { return y < l.lines[i].top+l.lines[i].height })
	return e.position(pi, l.offsetAt(li, pt.X-l.indent))
}

// offsetAt returns the offset on a line nearest x.
func (l *paraLayout) offsetAt(li, x int) int {
	fx := fixed.I(x)
	off, best := l.lines[li].start, fixed.Int26_6(-1)
	l.runes(li, func(j int, left, w fixed.Int26_6, rtl bool) {
		var d fixed.Int26_6
		switch {
		case fx < left:
			d = left - fx
		case fx >= left+w:
			d = fx - left - w + 1
		}
		if best >= 0 && d >= best {
			return
		}
		best, off = d, j
		if first := fx < left+w/2; first == rtl {
			off = j + 1
		}
	})
	return min(off, l.lineEnd(li))
}

// draw paints the text in view, the selection and the caret. What it
// draws was laid out by settle and lineAt.
func (e *Editor) draw(gtx layout.Context, th *fish.Theme, size image.Point, showCaret bool) {
	v := &e.view
	sc := &th.Scheme
	start, end := e.Selection()
	selStart, selEnd := -1, -1
	if start != end {
		selStart, selEnd = start, end
	}
	first := v.rowStart(v.at(v.scrollY))
	pos := e.position(first, 0)
	for pi := first; pi < len(v.paras); pi++ {
		pv := &v.paras[pi]
		if pv.top > v.scrollY+size.Y {
			break
		}
		// The offset is taken before it becomes a float32, which can't
		// tell pixels apart far down a very long text.
		off := op.Offset(image.Pt(0, pv.top-v.scrollY)).Push(gtx.Ops)
		e.drawPara(gtx, th, pi, v.scrollY-pv.top, v.scrollY-pv.top+size.Y, pos, selStart, selEnd)
		off.Pop()
		pos += len(e.paras[pi].text) + 1
	}
	if showCaret {
		x, top, h, _ := e.caretAt(e.caret)
		top -= v.scrollY
		w := max(1, gtx.Dp(1.5))
		// At the right edge, where right-to-left lines start.
		x = max(0, min(x, v.key.width-w))
		paint.FillShape(gtx.Ops, sc.Primary.Base, clip.Rect{Min: image.Pt(x, top), Max: image.Pt(x+w, top+h)}.Op())
	}
}

// drawPara draws the lines of paragraph pi between y0 and y1, measured
// from its top. The paragraph starts at position pos.
func (e *Editor) drawPara(gtx layout.Context, th *fish.Theme, pi, y0, y1, pos, selStart, selEnd int) {
	sc := &th.Scheme
	pv := &e.view.paras[pi]
	pl := pv.lay
	if pv.src.block == TableCell {
		e.drawCell(gtx, th, pi, pv.span)
	}
	// A right-to-left paragraph has its bar and marker on the right.
	if pv.src.block == Quote {
		bar := image.Rect(0, 0, gtx.Dp(3), pv.height)
		if pl.rtl {
			bar = bar.Add(image.Pt(e.view.key.width-bar.Dx(), 0))
		}
		paint.FillShape(gtx.Ops, sc.BorderStrong, clip.Rect(bar).Op())
	}
	if m := e.view.markerOf(pv); len(m) > 0 {
		x := gtx.Dp(6)
		if pl.rtl {
			var w fixed.Int26_6
			for _, g := range m {
				w += g.Advance
			}
			x = e.view.key.width - x - w.Ceil()
		}
		drawGlyphs(gtx, th, m, image.Pt(x, pl.lines[0].baseline), sc.TextMuted)
	}
	for li := range pl.lines {
		l := &pl.lines[li]
		// A tall letter may reach into the lines next to its own.
		if l.top+2*l.height < y0 || l.top-l.height > y1 {
			continue
		}
		// The selection behind the line.
		if selStart >= 0 {
			a, b := max(selStart-pos, l.start), min(selEnd-pos, l.end)
			// A selected paragraph end shows as a little space.
			endsPara := li == len(pl.lines)-1 && selEnd-pos > l.end
			if a < b || endsPara && selStart-pos <= l.end {
				e.drawSelection(gtx, th, pl, li, a, b, endsPara)
			}
		}
		for _, s := range l.segs {
			r := &pl.runs[s.run]
			x := pl.indent + s.x
			if r.marks.pic() != 0 {
				drawPicture(gtx, th, r, x, l.baseline)
				if i := pos + s.start; selStart >= 0 && selStart <= i && i < selEnd {
					paint.FillShape(gtx.Ops, fish.WithAlpha(sc.Primary.Base, 0.25), clip.Rect(image.Rect(x, l.baseline-r.box.Y, x+s.w, l.baseline)).Op())
				}
				continue
			}
			col := sc.Text
			if r.marks.link() != 0 {
				col = sc.Primary.Base
			}
			if r.marks.inline()&Code != 0 {
				pad := gtx.Dp(2)
				rr := clip.UniformRRect(image.Rect(x-pad, l.baseline-r.ascent-pad/2, x+s.w+pad, l.baseline+r.descent+pad/2), gtx.Dp(3))
				paint.FillShape(gtx.Ops, sc.SurfaceSunken, rr.Op(gtx.Ops))
			}
			if s.g1 > s.g0 {
				gs := r.glyphs[s.g0:s.g1]
				// Glyphs are drawn from the first one's place, which in
				// right-to-left text is the right end of them.
				at := image.Pt(x, l.baseline)
				if r.level&1 != 0 {
					left := gs[0].X
					for _, g := range gs {
						left = min(left, g.X)
					}
					at.X += (gs[0].X - left).Round()
				}
				if r.slant {
					o := f32.Pt(float32(x), float32(l.baseline))
					t := op.Affine(f32.AffineId().Shear(o, -0.2, 0)).Push(gtx.Ops)
					drawGlyphs(gtx, th, gs, at, col)
					t.Pop()
				} else {
					drawGlyphs(gtx, th, gs, at, col)
				}
			}
			thick := max(1, gtx.Dp(1))
			if r.marks.inline()&Underline != 0 || r.marks.link() != 0 {
				y := l.baseline + max(thick, r.descent/3)
				paint.FillShape(gtx.Ops, col, clip.Rect{Min: image.Pt(x, y), Max: image.Pt(x+s.w, y+thick)}.Op())
			}
			if r.marks.inline()&Strike != 0 {
				y := l.baseline - r.ascent*3/10
				paint.FillShape(gtx.Ops, col, clip.Rect{Min: image.Pt(x, y), Max: image.Pt(x+s.w, y+thick)}.Op())
			}
		}
	}
}

// drawSelection fills what is behind runes a to b of line li. In text of
// both directions they may not be next to each other.
func (e *Editor) drawSelection(gtx layout.Context, th *fish.Theme, pl *paraLayout, li, a, b int, endsPara bool) {
	l := &pl.lines[li]
	type span struct{ x0, x1 fixed.Int26_6 }
	var spans []span
	pl.runes(li, func(j int, left, w fixed.Int26_6, _ bool) {
		if j >= a && j < b {
			spans = append(spans, span{left, left + w})
		}
	})
	slices.SortFunc(spans, func(p, q span) int { return int(p.x0 - q.x0) })
	n := 0
	for _, s := range spans {
		if n > 0 && s.x0 <= spans[n-1].x1 {
			spans[n-1].x1 = max(spans[n-1].x1, s.x1)
			continue
		}
		spans[n] = s
		n++
	}
	spans = spans[:n]
	if len(spans) == 0 {
		x := pl.caretX(li, a)
		spans = append(spans, span{x, x})
	}
	for i, s := range spans {
		r := image.Rect(pl.indent+s.x0.Round(), l.top, pl.indent+s.x1.Round(), l.top+l.height)
		if endsPara && pl.rtl && i == 0 {
			r.Min.X -= gtx.Dp(6)
		}
		if endsPara && !pl.rtl && i == len(spans)-1 {
			r.Max.X += gtx.Dp(6)
		}
		paint.FillShape(gtx.Ops, fish.WithAlpha(th.Scheme.Primary.Base, 0.25), clip.Rect(r).Op())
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
