// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"strings"
	"unicode"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"
	"golang.org/x/image/math/fixed"

	"github.com/Poseidoncode/fish/fish"
)

// Picture is a picture in the text. Src names it, such as a web address
// or a file name; Alt says what it shows.
type Picture struct {
	Src, Alt string
}

// pictureRune stands for a picture in a paragraph's text. The picture's
// number is in its mark; without one the rune is an ordinary character.
const pictureRune = '\ufffc'

// picTo returns the picture bits of p, adding it to the table the first
// time.
func (e *Editor) picTo(p Picture) mark {
	i, ok := e.picIndex[p]
	if !ok {
		if e.picIndex == nil {
			e.picIndex = make(map[Picture]int)
		}
		e.pics = append(e.pics, p)
		i = len(e.pics)
		e.picIndex[p] = i
	}
	return mark(i) << 32
}

// picture returns the picture of m, which has one.
func (e *Editor) picture(m mark) Picture { return e.pics[m.pic()-1] }

// newPicture returns p without what can't be written, and whether it
// names a picture.
func newPicture(src, alt string) (Picture, bool) {
	src = cleanURL(src)
	alt = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, alt)
	return Picture{Src: src, Alt: alt}, src != "" && len(src) <= maxURL
}

// InsertPicture puts the picture named src in place of the selection,
// alt saying what it shows. A picture takes one position in the text, as
// a letter does. An empty src, or one longer than 8192 bytes, is ignored.
//
// The editor never reads a file or the network: give it what src looks
// like with SetPicture. Until then it shows a box with alt in it.
func (e *Editor) InsertPicture(src, alt string) {
	p, ok := newPicture(src, alt)
	if !ok {
		return
	}
	e.record("")
	start, end := e.Selection()
	e.replace(start, end, string(pictureRune), e.marksAt()|e.picTo(p))
	e.lastEdit = ""
}

// SetPicture sets what the pictures named src look like, one pixel of img
// to one dp, made smaller to fit the line; nil takes it away. It stays
// set when the text changes. Call it from the window's goroutine, and
// invalidate the window when no event led to the call.
func (e *Editor) SetPicture(src string, img image.Image) {
	src = cleanURL(src)
	if img == nil || img.Bounds().Empty() {
		delete(e.pixels, src)
	} else {
		if e.pixels == nil {
			e.pixels = make(map[string]paint.ImageOp)
		}
		e.pixels[src] = paint.NewImageOp(img)
	}
	e.view.stale = true
}

// Pictures returns the pictures in the text, in order: after SetMarkdown
// or a paste, those to give SetPicture.
func (e *Editor) Pictures() []Picture {
	var ps []Picture
	for _, p := range e.paras {
		for _, m := range p.marks {
			if m.pic() != 0 {
				ps = append(ps, e.picture(m))
			}
		}
	}
	return ps
}

// knowsPicture reports whether src named a picture of this editor before.
func (e *Editor) knowsPicture(src string) bool {
	if _, ok := e.pixels[src]; ok {
		return true
	}
	for _, p := range e.pics {
		if p.Src == src {
			return true
		}
	}
	return false
}

// pictureSize returns the size a picture of size s is drawn with in a
// line of width pixels.
func pictureSize(s image.Point, px unit.Metric, width int) image.Point {
	w, h := px.Dp(unit.Dp(s.X)), px.Dp(unit.Dp(s.Y))
	if w > width {
		w, h = width, int(int64(h)*int64(width)/int64(w))
	}
	return image.Pt(max(1, w), max(1, h))
}

// shapePicture makes the run of the picture at offset i of p, in a line
// of width pixels.
func (e *Editor) shapePicture(p *para, i, width int, adv []fixed.Int26_6) run {
	v := &e.view
	k := &v.key
	pic := e.picture(p.marks[i])
	r := run{start: i, end: i + 1, marks: p.marks[i]}
	if img, ok := e.pixels[pic.Src]; ok && img.Size() != (image.Point{}) {
		r.img = img
		r.box = pictureSize(img.Size(), k.px, width)
	} else {
		label := pic.Alt
		if label == "" {
			label = pic.Src
		}
		if rs := []rune(label); len(rs) > 80 {
			label = string(rs[:80]) + "…"
		}
		f, size, _ := spec(k.theme, Paragraph, 0)
		k.shaper.LayoutString(text.Parameters{Font: f, PxPerEm: fixed.I(k.px.Sp(size)), MaxWidth: 1 << 28, Locale: k.locale}, label)
		var w fixed.Int26_6
		for {
			g, ok := k.shaper.NextGlyph()
			if !ok {
				break
			}
			r.glyphs = append(r.glyphs, g)
			r.first = append(r.first, i)
			w += g.Advance
		}
		b := &v.blocks[Paragraph]
		pad := k.px.Dp(8)
		r.box = image.Pt(max(1, min(width, w.Ceil()+2*pad)), max(b.minH, b.asc+b.desc)+pad)
		r.drop = b.desc + pad/2
	}
	r.ascent = r.box.Y
	adv[i] = fixed.I(r.box.X)
	return r
}

// drawPicture draws the picture of r, its lower left corner at x on the
// baseline.
func drawPicture(gtx layout.Context, th *fish.Theme, r *run, x, baseline int) {
	rect := image.Rect(x, baseline-r.box.Y, x+r.box.X, baseline)
	defer clip.Rect(rect).Push(gtx.Ops).Pop()
	if s := r.img.Size(); s != (image.Point{}) {
		scale := f32.Pt(float32(r.box.X)/float32(s.X), float32(r.box.Y)/float32(s.Y))
		t := op.Affine(f32.AffineId().Scale(f32.Point{}, scale).Offset(layoutFPt(rect.Min))).Push(gtx.Ops)
		r.img.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		t.Pop()
		return
	}
	sc := &th.Scheme
	paint.FillShape(gtx.Ops, sc.SurfaceSunken, clip.Rect(rect).Op())
	paint.FillShape(gtx.Ops, sc.BorderStrong, clip.Stroke{Path: clip.Rect(rect).Path(), Width: float32(2 * max(1, gtx.Dp(1)))}.Op())
	if len(r.glyphs) > 0 {
		drawGlyphs(gtx, th, r.glyphs, image.Pt(x+gtx.Dp(8), baseline-r.drop), sc.TextMuted)
	}
}

// altReplacer writes alternative text for markdownLink to read, and
// unescapeAlt reads it.
var altReplacer = strings.NewReplacer(`\`, `\\`, "[", `\[`, "]", `\]`)

func unescapeAlt(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
