// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/widget"
)

// rtlHarness lays out w in right-to-left layout, w wide at the top left.
func rtlHarness(width int, w func(h *harness) layout.Widget) (*harness, layout.Widget, *layout.Dimensions) {
	h := newHarness(false)
	h.th.RTL = true
	d := new(layout.Dimensions)
	inner := w(h)
	return h, h.root(func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, gtx.Constraints.Max.Y)}
		*d = inner(gtx)
		return *d
	}), d
}

// linkAt reports whether a click at p follows a link in spans.
func linkAt(t *testing.T, width int, p func(d layout.Dimensions) image.Point, spans ...Span) bool {
	t.Helper()
	var st RichTextState
	h, w, d := rtlHarness(width, func(h *harness) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = 0
			return RichText(h.th, &st, spans...).Layout(gtx)
		}
	})
	h.frames(2, w)
	h.click(p(*d))
	h.frames(2, w)
	u, ok := st.LinkClicked()
	return ok && u == "https://gioui.org"
}

func TestRichTextRTL(t *testing.T) {
	left := func(layout.Dimensions) image.Point { return image.Pt(3, 10) }
	right := func(d layout.Dimensions) image.Point { return image.Pt(d.Size.X-3, 10) }
	link := Span{Text: "link", URL: "https://gioui.org"}
	// Latin words keep their order.
	latin := []Span{{Text: "before "}, link}
	if linkAt(t, 400, left, latin...) || !linkAt(t, 400, right, latin...) {
		t.Error("Latin text: the link is not at the right")
	}
	// After right-to-left text, the link is at its left.
	hebrew := []Span{{Text: "שלום "}, link}
	if !linkAt(t, 400, left, hebrew...) || linkAt(t, 400, right, hebrew...) {
		t.Error("Hebrew text: the link is not at the left")
	}
}

func TestRichTextWrapsRTL(t *testing.T) {
	size := func(txt string) image.Point {
		var st RichTextState
		h, w, d := rtlHarness(120, func(h *harness) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = 0
				return RichText(h.th, &st, Span{Text: txt}).Layout(gtx)
			}
		})
		h.frame(w)
		return d.Size
	}
	one := size("a")
	for _, txt := range []string{
		strings.Repeat("word ", 20),
		strings.Repeat("שלום ", 20),
		strings.Repeat("x", 100), // one word wider than the line
	} {
		if s := size(txt); s.X > 120 || s.Y < 3*one.Y {
			t.Errorf("%.12q...: size %v, one line is %v", txt, s, one)
		}
	}
	if s := size("a\n\nb"); s.Y != 3*one.Y {
		t.Errorf("an empty line: height %d, want %d", s.Y, 3*one.Y)
	}
	if s := size(""); s.Y != 0 {
		t.Errorf("no text: size %v", s)
	}
}

func TestColorPickerRTL(t *testing.T) {
	var c ColorPicker
	red, blue := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	h, w, d := rtlHarness(700, func(h *harness) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return ColorPickerOf(h.th, &c, red, blue).Layout(gtx)
		}
	})
	h.frames(2, w)
	if d.Size.X > 700 || d.Size.X < 200 {
		t.Fatalf("size %v", d.Size)
	}
	// The first swatch is at the right, inside the picker.
	h.click(image.Pt(d.Size.X-13, d.Size.Y-13))
	h.frames(2, w)
	if got := c.Color(); got != red {
		t.Errorf("picked %v, want red", got)
	}
}

func TestListItemRTL(t *testing.T) {
	var item, lead widget.Clickable
	n := 0
	h, w, _ := rtlHarness(400, func(h *harness) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			for lead.Clicked(gtx) {
				n++
			}
			li := ListItem(h.th, &item, "Title", "Text")
			li.Leading = func(gtx layout.Context) layout.Dimensions { return lead.Layout(gtx, fixed(30, 30)) }
			return li.Layout(gtx)
		}
	})
	h.frames(2, w)
	h.click(image.Pt(400-25, 28))
	h.frames(2, w)
	if n != 1 {
		t.Errorf("the leading widget is not at the right")
	}
}

func TestTableRTL(t *testing.T) {
	var tb Table
	var cells [2]widget.Clickable
	var n [2]int
	h, w, _ := rtlHarness(400, func(h *harness) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			for i := range cells {
				for cells[i].Clicked(gtx) {
					n[i]++
				}
			}
			gtx.Constraints.Max.Y = 200
			s := DataTable(h.th, &tb, []TableColumn{{Title: "A"}, {Title: "B", Align: text.End}}, 1,
				func(gtx layout.Context, row, col int) layout.Dimensions {
					return cells[col].Layout(gtx, fixed(30, 20))
				})
			return s.Layout(gtx)
		}
	})
	h.frames(2, w)
	// Narrow cells hug the side their column is aligned to.
	h.click(image.Pt(400-25, 62))
	h.frames(2, w)
	h.click(image.Pt(25, 62))
	h.frames(2, w)
	if n != [2]int{1, 1} {
		t.Errorf("clicks on the cells: %v, want [1 1]", n)
	}
}
