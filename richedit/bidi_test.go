// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"slices"
	"testing"
	"unicode"

	"github.com/Poseidoncode/loaves/io/key"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/unicode/bidi"
)

// levelString writes levels as digits.
func levelString(l []uint8) string {
	b := make([]byte, len(l))
	for i, v := range l {
		b[i] = '0' + v
	}
	return string(b)
}

func TestBidiLevels(t *testing.T) {
	for _, c := range []struct {
		text, levels string
		base         uint8
	}{
		{"plain text, 中文", "", 0},
		{"ab אב cd", "00011000", 0},
		{"אב cd", "11122", 1},
		{"אב 12", "11122", 1},
		{"a אב 12 ג", "001112211", 0},
		{"cost אב $12.50 now", "000001112222220000", 0},
		{"123 אב", "222111", 1},
		{"א(ב)", "1111", 1},
		{"אב\u2029ג", "1111", 1},
	} {
		got, base := bidiLevels([]rune(c.text))
		if base != c.base {
			t.Errorf("%q: base %d, want %d", c.text, base, c.base)
		}
		if s := levelString(got); s != c.levels {
			t.Errorf("%q: levels %s, want %s", c.text, s, c.levels)
		}
	}
}

// The quick look for right-to-left text misses none of it, and costs
// Chinese text nothing.
func TestCanBeRTL(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		p, _ := bidi.LookupRune(r)
		switch p.Class() {
		case bidi.R, bidi.AL, bidi.AN, bidi.RLE, bidi.RLO, bidi.RLI:
			if !canBeRTL(r) {
				t.Fatalf("%U can read right to left", r)
			}
		}
	}
	text := []rune("中文、かな、한글 and Latin 123。")
	if n := testing.AllocsPerRun(10, func() { bidiLevels(text) }); n != 0 {
		t.Errorf("%v allocations for text without right-to-left letters", n)
	}
}

func TestVisualOrder(t *testing.T) {
	for _, c := range []struct {
		levels []uint8
		want   []int
	}{
		{[]uint8{0, 0, 0}, []int{0, 1, 2}},
		{[]uint8{0, 1, 1, 0}, []int{0, 2, 1, 3}},
		{[]uint8{1, 1, 1}, []int{2, 1, 0}},
		{[]uint8{1, 2, 2, 1}, []int{3, 1, 2, 0}},
		{[]uint8{0, 1, 2, 1, 0}, []int{0, 3, 2, 1, 4}},
	} {
		order := make([]int, len(c.levels))
		visualOrder(order, func(i int) uint8 { return c.levels[i] })
		if !slices.Equal(order, c.want) {
			t.Errorf("%v: %v, want %v", c.levels, order, c.want)
		}
	}
}

// Words of right-to-left text stand from right to left, also when their
// styles differ, and a point finds the place the caret is drawn at.
func TestRightToLeft(t *testing.T) {
	for _, text := range []string{
		"שלום **עולם** טוב",
		"abc שלום **עולם** def",
		"שלום abc **def** 123 עולם",
		"مرحبا *بالعالم*",
	} {
		e := new(Editor)
		e.SetMarkdown(text)
		newWindow(e, image.Pt(600, 300))
		n := e.Len()
		l := e.laid(0)
		e.view.steady()
		for off := 0; off <= n; off++ {
			x, top, height, _ := e.caretAt(off)
			got := e.hit(image.Pt(x, top+height/2))
			if gx, _, _, _ := e.caretAt(got); got != off && max(gx-x, x-gx) > 1 {
				t.Errorf("%q: caret %d at x %d, hit there gives %d at x %d", text, off, x, got, gx)
			}
		}
		// Every rune has a place of its own within the line.
		type span struct{ x0, x1 int }
		var spans []span
		l.runes(0, func(j int, left, w fixed.Int26_6, _ bool) {
			spans = append(spans, span{left.Round(), (left + w).Round()})
		})
		slices.SortFunc(spans, func(a, b span) int { return a.x0 - b.x0 })
		for i := 1; i < len(spans); i++ {
			if d := spans[i].x0 - spans[i-1].x1; d < -1 || d > 1 {
				t.Errorf("%q: runes overlap or leave a gap: %v %v", text, spans[i-1], spans[i])
			}
		}
		if l.rtl {
			if end := spans[len(spans)-1].x1; max(end-l.width, l.width-end) > 1 {
				t.Errorf("%q: the line ends at %d, not at the right edge %d", text, end, l.width)
			}
		}
	}
}

func TestRightToLeftArrows(t *testing.T) {
	e := new(Editor)
	e.SetMarkdown("שלום\n\nabc")
	w := newWindow(e, image.Pt(600, 300))
	e.SetCaret(0, 0)
	w.press(key.NameLeftArrow)
	if c, _ := e.Selection(); c != 1 {
		t.Errorf("left at the start of right-to-left text went to %d, want 1", c)
	}
	w.press(key.NameRightArrow)
	if c, _ := e.Selection(); c != 0 {
		t.Errorf("right went to %d, want 0", c)
	}
	e.SetCaret(5, 5)
	w.press(key.NameRightArrow)
	if c, _ := e.Selection(); c != 6 {
		t.Errorf("right in left-to-right text went to %d, want 6", c)
	}
}

func FuzzBidiLevels(f *testing.F) {
	for _, s := range []string{"ab אב 12", "אב (cd) [", "\u2067א\u2069a", "\u202bx\u202c\u202c", "ا١٢٫٥%", "א\n\u2029b"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		text := []rune(s)
		levels, base := bidiLevels(text)
		if levels != nil && len(levels) != len(text) || base > 1 {
			t.Fatalf("%q: %d levels for %d runes, base %d", s, len(levels), len(text), base)
		}
		for _, l := range levels {
			if l > 2 || l < base {
				t.Fatalf("%q: level %d with base %d", s, l, base)
			}
		}
	})
}
