// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"slices"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
)

// Gap returns an empty square widget of the given size, for spacing.
func Gap(size unit.Dp) layout.Widget {
	if i := int(size); float32(i) == float32(size) && i >= 0 && i < len(gaps) {
		return gaps[i] // common sizes need no allocation
	}
	return gapOf(size)
}

func gapOf(size unit.Dp) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		s := gtx.Dp(size)
		return layout.Dimensions{Size: image.Pt(s, s)}
	}
}

var gaps = func() (g [65]layout.Widget) {
	for i := range g {
		g[i] = gapOf(unit.Dp(i))
	}
	return
}()

// Column lays out children top to bottom with gap between them. Children
// may fill the available width.
func Column(gtx layout.Context, gap unit.Dp, children ...layout.Widget) layout.Dimensions {
	return stack(gtx, layout.Vertical, layout.Start, gap, children)
}

// Row lays out children left to right with gap between them, vertically
// aligned by align (layout.Start, layout.Middle, layout.End or
// layout.Baseline).
func Row(gtx layout.Context, align layout.Alignment, gap unit.Dp, children ...layout.Widget) layout.Dimensions {
	return stack(gtx, layout.Horizontal, align, gap, children)
}

func stack(gtx layout.Context, axis layout.Axis, align layout.Alignment, gap unit.Dp, children []layout.Widget) layout.Dimensions {
	return stackFunc(gtx, axis, align, gap, isRTL(gtx), len(children), func(gtx layout.Context, i int) (layout.Dimensions, bool) {
		if children[i] == nil {
			return layout.Dimensions{}, false
		}
		return children[i](gtx), true
	})
}

// RowFunc is Row for n children drawn by item, so that a row of many
// similar children needs no slice of closures. item reports false to skip
// child i.
func RowFunc(gtx layout.Context, align layout.Alignment, gap unit.Dp, n int, item func(gtx layout.Context, i int) (layout.Dimensions, bool)) layout.Dimensions {
	return stackFunc(gtx, layout.Horizontal, align, gap, isRTL(gtx), n, item)
}

// ColumnFunc is Column for n children drawn by item.
func ColumnFunc(gtx layout.Context, gap unit.Dp, n int, item func(gtx layout.Context, i int) (layout.Dimensions, bool)) layout.Dimensions {
	return stackFunc(gtx, layout.Vertical, layout.Start, gap, isRTL(gtx), n, item)
}

func stackFunc(gtx layout.Context, axis layout.Axis, align layout.Alignment, gap unit.Dp, rtl bool, count int, item func(gtx layout.Context, i int) (layout.Dimensions, bool)) layout.Dimensions {
	// This is layout.Flex for rigid children, written so that the
	// children never escape: closures passed to Row and Column stay on
	// the stack instead of being allocated every frame.
	if axis == layout.Vertical && align == layout.Start && rtl {
		align = layout.End // right-to-left: children hug the right edge
	}
	reverse := axis == layout.Horizontal && rtl
	type laid struct {
		call op.CallOp
		dims layout.Dimensions
	}
	var buf [32]laid
	items := buf[:0]
	if count > len(buf) {
		items = make([]laid, 0, count)
	}
	cs := gtx.Constraints
	conv := func(p image.Point) image.Point {
		if axis == layout.Vertical {
			return image.Pt(p.Y, p.X)
		}
		return p
	}
	mainMin, mainMax := conv(cs.Min).X, conv(cs.Max).X
	crossMin, crossMax := conv(cs.Min).Y, conv(cs.Max).Y
	g := gtx.Dp(gap)
	remaining := mainMax
	size := 0
	cgtx := gtx
	for i := 0; i < count; i++ {
		if len(items) > 0 {
			// Room for the gap before this child, as layout.Flex
			// reserves gaps up front.
			remaining = max(0, remaining-g)
			size += g
		}
		m := op.Record(gtx.Ops)
		cgtx.Constraints = layout.Constraints{
			Min: conv(image.Pt(0, crossMin)),
			Max: conv(image.Pt(remaining, crossMax)),
		}
		dims, ok := item(cgtx, i)
		call := m.Stop()
		if !ok {
			if len(items) > 0 {
				remaining += g
				size -= g
			}
			continue
		}
		sz := conv(dims.Size).X
		size += sz
		remaining = max(0, remaining-sz)
		items = append(items, laid{call, dims})
	}
	maxCross, maxBaseline := crossMin, 0
	for _, it := range items {
		if c := conv(it.dims.Size).Y; c > maxCross {
			maxCross = c
		}
		if b := it.dims.Size.Y - it.dims.Baseline; b > maxBaseline {
			maxBaseline = b
		}
	}
	space := max(0, mainMin-size)
	pos := 0
	if reverse {
		pos = space // first child on the right
	}
	for k := range items {
		i := k
		if reverse {
			i = len(items) - 1 - k
		}
		it := items[i]
		var cross int
		switch align {
		case layout.End:
			cross = maxCross - conv(it.dims.Size).Y
		case layout.Middle:
			cross = (maxCross - conv(it.dims.Size).Y) / 2
		case layout.Baseline:
			if axis == layout.Horizontal {
				cross = maxBaseline - (it.dims.Size.Y - it.dims.Baseline)
			}
		}
		t := op.Offset(conv(image.Pt(pos, cross))).Push(gtx.Ops)
		it.call.Add(gtx.Ops)
		t.Pop()
		pos += conv(it.dims.Size).X
		if k < len(items)-1 {
			pos += g
		}
	}
	if !reverse {
		pos += space
	}
	sz := cs.Constrain(conv(image.Pt(pos, maxCross)))
	return layout.Dimensions{Size: sz, Baseline: sz.Y - maxBaseline}
}

// Start aligns w to the start of the reading direction: left, or right in
// right-to-left layouts.
func Start(gtx layout.Context, w layout.Widget) layout.Dimensions {
	d := layout.W
	if isRTL(gtx) {
		d = layout.E
	}
	return d.Layout(gtx, w)
}

// flexRow is layout.Flex for a row whose children follow the reading
// direction. It may reorder children.
func flexRow(gtx layout.Context, f layout.Flex, children ...layout.FlexChild) layout.Dimensions {
	if isRTL(gtx) {
		slices.Reverse(children)
		switch f.Spacing {
		case layout.SpaceStart:
			f.Spacing = layout.SpaceEnd
		case layout.SpaceEnd:
			f.Spacing = layout.SpaceStart
		}
	}
	return f.Layout(gtx, children...)
}

// startInset returns in with Left meaning the start of the reading
// direction and Right its end.
func startInset(gtx layout.Context, in layout.Inset) layout.Inset {
	if isRTL(gtx) {
		in.Left, in.Right = in.Right, in.Left
	}
	return in
}

// startX returns the left edge of a part that is w wide and starts x from
// the start edge of an area total wide.
func startX(gtx layout.Context, total, x, w int) int {
	if isRTL(gtx) {
		return total - x - w
	}
	return x
}

// Pad surrounds w with uniform padding.
func Pad(gtx layout.Context, p unit.Dp, w layout.Widget) layout.Dimensions {
	return layout.UniformInset(p).Layout(gtx, w)
}

// FillWidth lays out w with its minimum width set to the maximum.
func FillWidth(gtx layout.Context, w layout.Widget) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return w(gtx)
}

// Center centers w in the available space.
func Center(gtx layout.Context, w layout.Widget) layout.Dimensions {
	return layout.Center.Layout(gtx, w)
}

// Wrap lays out children in reading direction, starting a new line when the
// next child does not fit. Items on a line are vertically centered.
func Wrap(gtx layout.Context, gap unit.Dp, children ...layout.Widget) layout.Dimensions {
	return WrapFunc(gtx, gap, len(children), func(gtx layout.Context, i int) (layout.Dimensions, bool) {
		if children[i] == nil {
			return layout.Dimensions{}, false
		}
		return children[i](gtx), true
	})
}

// WrapFunc is Wrap for n children drawn by item, so that many similar
// children need no slice of closures.
func WrapFunc(gtx layout.Context, gap unit.Dp, n int, item func(gtx layout.Context, i int) (layout.Dimensions, bool)) layout.Dimensions {
	g := gtx.Dp(gap)
	maxW := gtx.Constraints.Max.X
	type entry struct {
		call op.CallOp
		size image.Point
	}
	var buf [32]entry
	line := buf[:0]
	var x, y, lineH, width int
	rtl := isRTL(gtx)
	var all op.MacroOp
	if rtl {
		// Lines start at the right edge, which is known only at the end:
		// place items left of 0 and move them all together.
		all = op.Record(gtx.Ops)
	}
	flush := func(line []entry) {
		cx := 0
		for _, it := range line {
			px := cx
			if rtl {
				px = -cx - it.size.X
			}
			st := op.Offset(image.Pt(px, y+(lineH-it.size.Y)/2)).Push(gtx.Ops)
			it.call.Add(gtx.Ops)
			st.Pop()
			cx += it.size.X + g
		}
		width = max(width, x-g)
		y += lineH + g
		x, lineH = 0, 0
	}
	for i := 0; i < n; i++ {
		cg := gtx
		cg.Constraints.Min = image.Point{}
		m := op.Record(gtx.Ops)
		d, ok := item(cg, i)
		call := m.Stop()
		if !ok {
			continue
		}
		if len(line) > 0 && x+d.Size.X > maxW {
			flush(line)
			line = line[:0]
		}
		line = append(line, entry{call, d.Size})
		x += d.Size.X + g
		lineH = max(lineH, d.Size.Y)
	}
	if len(line) > 0 {
		flush(line)
	}
	if y > 0 {
		y -= g
	}
	width = max(width, gtx.Constraints.Min.X)
	if rtl {
		call := all.Stop()
		st := op.Offset(image.Pt(width, 0)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		st.Pop()
	}
	return layout.Dimensions{Size: image.Pt(width, y)}
}

// GridMinColumn is the narrowest column Grid makes; in narrower space it
// uses fewer columns, so grids reflow on small windows. It is the only
// package-level setting; set it once, before the first frame, not while
// windows are being laid out.
var GridMinColumn unit.Dp = 200

// Grid lays out children in rows of up to cols equal-width columns, in
// reading direction.
func Grid(gtx layout.Context, cols int, gap unit.Dp, children ...layout.Widget) layout.Dimensions {
	if cols < 1 {
		cols = 1
	}
	for cols > 1 && gtx.Constraints.Max.X-(cols-1)*gtx.Dp(gap) < cols*gtx.Dp(GridMinColumn) {
		cols--
	}
	g := gtx.Dp(gap)
	width := gtx.Constraints.Max.X
	avail := max(0, width-(cols-1)*g)
	// Column widths, rounded the way layout.Flex rounds equal weights.
	var wbuf [16]int
	colW := wbuf[:0]
	if cols > len(wbuf) {
		colW = make([]int, 0, cols)
	}
	var fraction float32
	rem := avail
	for j := 0; j < cols; j++ {
		f := float32(avail) / float32(cols)
		w := min(int(f+fraction+.5), rem)
		fraction = f - float32(w)
		colW = append(colW, w)
		rem -= w
	}
	y, maxY := 0, gtx.Constraints.Max.Y
	rtl := isRTL(gtx)
	for i := 0; i < len(children); i += cols {
		if i > 0 {
			y += g
		}
		rowH, x := 0, 0
		for j := 0; j < cols; j++ {
			if j > 0 {
				x += g
			}
			w := colW[j]
			if k := i + j; k < len(children) && children[k] != nil {
				cg := gtx
				cg.Constraints = layout.Constraints{Min: image.Pt(w, 0), Max: image.Pt(w, max(0, maxY-y))}
				px := x
				if rtl {
					px = width - x - w
				}
				t := op.Offset(image.Pt(px, y)).Push(gtx.Ops)
				d := children[k](cg)
				t.Pop()
				rowH = max(rowH, d.Size.Y)
			}
			x += w
		}
		y += rowH
	}
	return layout.Dimensions{Size: gtx.Constraints.Constrain(image.Pt(width, y))}
}
