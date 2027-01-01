// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"net/url"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/image/math/fixed"
)

// mark is what one rune carries: its styles in the low byte, above them
// the number of its link in Editor.urls, and in the upper half that of
// its picture in Editor.pics, each counted from one, or zero. So a rune
// takes no more room for a long address than for none.
type mark uint64

const linkMask mark = 0xffffff << 8

func (m mark) inline() Inline { return Inline(m) }
func (m mark) link() int      { return int((m & linkMask) >> 8) }
func (m mark) pic() int       { return int(m >> 32) }

// unlinked is m without its link.
func (m mark) unlinked() mark { return m &^ linkMask }

// typed is m as text typed next to it gets it: without a picture.
func (m mark) typed() mark { return m & 0xffffffff }

// maxURL is the longest address a link can have.
const maxURL = 8192

// linkTo returns the link bits of address u, adding it to the table the
// first time.
func (e *Editor) linkTo(u string) mark {
	i, ok := e.urlIndex[u]
	if !ok {
		if e.urlIndex == nil {
			e.urlIndex = make(map[string]int)
		}
		e.urls = append(e.urls, u)
		i = len(e.urls)
		e.urlIndex[u] = i
	}
	return mark(i) << 8
}

// url returns the address of m's link, or "".
func (e *Editor) url(m mark) string {
	if m.link() == 0 {
		return ""
	}
	return e.urls[m.link()-1]
}

// cleanURL takes out what an address can't hold.
func cleanURL(u string) string {
	u = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, u)
	return strings.ReplaceAll(strings.TrimSpace(u), " ", "%20")
}

// safeURL reports whether u is an address to take from other programs,
// or hand to them: a web page, a mail address or a telephone number.
func safeURL(u string) bool {
	p, err := url.Parse(u)
	if err != nil || len(u) > maxURL {
		return false
	}
	switch p.Scheme {
	case "http", "https", "mailto", "tel":
		return true
	}
	return false
}

// linkRune returns the offset of the rune that makes offset o of a
// paragraph part of a link: the one before o, else the one at o.
func linkRune(p *para, o int) (int, bool) {
	switch {
	case o > 0 && p.marks[o-1].link() != 0:
		return o - 1, true
	case o < len(p.marks) && p.marks[o].link() != 0:
		return o, true
	}
	return 0, false
}

// LinkAt returns the address of the link at the caret, or at the start
// of the selection, or "".
func (e *Editor) LinkAt() string {
	start, end := e.Selection()
	p, o := e.locate(start)
	ps := &e.paras[p]
	if start != end {
		if o < len(ps.marks) {
			return e.url(ps.marks[o])
		}
		return ""
	}
	if i, ok := linkRune(ps, o); ok {
		return e.url(ps.marks[i])
	}
	return ""
}

// SetLink makes the selected text a link to address u; an empty u takes
// links off it. Without a selection it changes the link the caret is in,
// or, outside a link, inserts u as a link of its own. Spaces in u become
// %20; an address longer than 8192 bytes is ignored.
//
// Any address is kept and written as Markdown. The editor opens, and
// puts on the clipboard, only http, https, mailto and tel addresses.
func (e *Editor) SetLink(u string) {
	e.init()
	if u = cleanURL(u); len(u) > maxURL {
		return
	}
	var bits mark
	if u != "" {
		bits = e.linkTo(u)
	}
	start, end := e.Selection()
	if start == end {
		pi, o := e.locate(start)
		p := &e.paras[pi]
		i, ok := linkRune(p, o)
		if !ok {
			if u != "" {
				e.record("")
				e.replace(start, end, u, e.marksAt().unlinked()|bits)
				e.lastEdit = ""
			}
			return
		}
		l := p.marks[i].link()
		a, b := i, i+1
		for a > 0 && p.marks[a-1].link() == l {
			a--
		}
		for b < len(p.marks) && p.marks[b].link() == l {
			b++
		}
		start, end = e.position(pi, a), e.position(pi, b)
	}
	changes := false
	e.each(start, end, func(p *para, i int) { changes = changes || p.marks[i] != p.marks[i].unlinked()|bits })
	if !changes {
		return
	}
	e.restyle(start, end, func(m mark) mark { return m.unlinked() | bits })
}

// restyle gives the runes between two positions new marks, as one undo
// step.
func (e *Editor) restyle(start, end int, f func(mark) mark) {
	e.record("")
	// The paragraphs get marks of their own before they change: undo
	// steps and the layout keep the old ones.
	pa, _ := e.locate(start)
	pb, _ := e.locate(end)
	ps := slices.Clone(e.paras[pa : pb+1])
	for i := range ps {
		ps[i].marks = slices.Clone(ps[i].marks)
	}
	e.splice(pa, pb+1, ps...)
	e.each(start, end, func(p *para, i int) { p.marks[i] = f(p.marks[i]) })
	e.lastEdit = ""
	e.edited()
}

// linkUnder returns the address of the link drawn at pt, a point in the
// text in view, or "".
func (e *Editor) linkUnder(pt image.Point) string {
	pi, y := e.paraAt(pt)
	pv := &e.view.paras[pi]
	x := fixed.I(pt.X - pv.lay.indent)
	u := ""
	for li, l := range pv.lay.lines {
		if y < l.top || y >= l.top+l.height {
			continue
		}
		pv.lay.runes(li, func(j int, left, w fixed.Int26_6, _ bool) {
			if x >= left && x < left+w {
				u = e.url(e.paras[pi].marks[j])
			}
		})
	}
	return u
}

// markdownLink reads "[text](address)" at s[i], which is "[". It returns
// where the text ends, the address, and where the link ends. The text of a
// picture, after "!", may be empty; that of a link may hold pictures.
func markdownLink(s string, i int, picture bool) (textEnd int, u string, next int, ok bool) {
	j := i + 1
	for ; j < len(s) && s[j] != ']'; j++ {
		switch s[j] {
		case '\\':
			j++
		case '!':
			if !picture && j+1 < len(s) && s[j+1] == '[' {
				if _, _, end, ok := markdownLink(s, j+1, true); ok {
					j = end - 1
				}
			}
		case '[':
			return
		}
	}
	if !picture && j == i+1 || j+1 >= len(s) || s[j+1] != '(' {
		return
	}
	var b strings.Builder
	depth := 0
	for k := j + 2; k < len(s) && b.Len() <= maxURL; k++ {
		switch c := s[k]; c {
		case ' ':
			return
		case '\\':
			if k+1 < len(s) {
				k++
			}
		case '(':
			depth++
		case ')':
			if depth == 0 {
				u = cleanURL(b.String())
				return j, u, k + 1, u != "" && len(u) <= maxURL
			}
			depth--
		}
		b.WriteByte(s[k])
	}
	return
}

// escapeURL writes an address for markdownLink to read.
var escapeURL = strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace
