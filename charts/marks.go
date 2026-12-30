// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"image"
	"image/color"
	"math"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"

	"github.com/Poseidoncode/fish/fish"
)

// MarkKind says what a Mark draws.
type MarkKind uint8

const (
	// MarkHLine is a horizontal line at Y0, such as a limit.
	MarkHLine MarkKind = iota
	// MarkVLine is a vertical line at X0, such as an event in time.
	MarkVLine
	// MarkHBand shades the values from Y0 to Y1, such as a normal range.
	MarkHBand
	// MarkVBand shades the values from X0 to X1, such as a night shift.
	MarkVBand
	// MarkNote is a dot at (X0, Y0) with a label beside it.
	MarkNote
)

// Mark annotates a chart: a reference line, a threshold, a band or a
// note. Marks are drawn in data units, so they move with panning and
// zooming. On a bar chart X counts categories: 0 is the left edge of the
// first category and 1 its right edge.
//
// Marks are plain values. Pass them to Marks every frame; the chart
// draws again when they change.
type Mark struct {
	Kind   MarkKind
	X0, X1 float64
	Y0, Y1 float64
	// Label is drawn beside a line, inside the top of a band, or next to
	// a note's dot. It may be empty.
	Label string
	// Intent colors the mark from the theme, as fish.Critical for a red
	// limit. Neutral marks are gray.
	Intent fish.Intent
	// Color, if set, replaces the color from Intent.
	Color color.NRGBA
	// Dashed draws a line mark as dashes.
	Dashed bool
	// Fit widens a fitted Y axis so the mark stays in view, as for a
	// limit above all current values.
	Fit bool
	// Axis is the Y axis that Y0 and Y1 are measured on.
	Axis Axis
}

// HLine returns a horizontal line at y.
func HLine(y float64, label string) Mark { return Mark{Kind: MarkHLine, Y0: y, Label: label} }

// VLine returns a vertical line at x.
func VLine(x float64, label string) Mark { return Mark{Kind: MarkVLine, X0: x, Label: label} }

// HBand returns a band over the Y values from y0 to y1.
func HBand(y0, y1 float64, label string) Mark {
	return Mark{Kind: MarkHBand, Y0: y0, Y1: y1, Label: label}
}

// VBand returns a band over the X values from x0 to x1.
func VBand(x0, x1 float64, label string) Mark {
	return Mark{Kind: MarkVBand, X0: x0, X1: x1, Label: label}
}

// Note returns a dot at (x, y) with a label.
func Note(x, y float64, label string) Mark {
	return Mark{Kind: MarkNote, X0: x, Y0: y, Label: label}
}

// Threshold returns a dashed red line at y that the Y axis always shows,
// for a limit such as a maximum temperature.
func Threshold(y float64, label string) Mark {
	return Mark{Kind: MarkHLine, Y0: y, Label: label, Intent: fish.Critical, Dashed: true, Fit: true}
}

// Marks draws m over the chart. The marks are copied into the chart, so
// the call does not allocate.
func (s LineChartStyle) Marks(m ...Mark) LineChartStyle {
	s.State.marks = append(s.State.marks[:0], m...)
	return s
}

// Marks draws m over the chart. The marks are copied into the chart, so
// the call does not allocate.
func (s ScatterChartStyle) Marks(m ...Mark) ScatterChartStyle {
	s.State.marks = append(s.State.marks[:0], m...)
	return s
}

// Marks draws m over the chart; X counts categories. The marks are
// copied into the chart, so the call does not allocate.
func (s BarChartStyle) Marks(m ...Mark) BarChartStyle {
	s.State.marks = append(s.State.marks[:0], m...)
	return s
}

// fitMarks widens ys by the marks that ask to stay in view.
func (c *Chart) fitMarks(ys *[2]yRange) {
	for i := range c.marks {
		m := &c.marks[i]
		if !m.Fit {
			continue
		}
		a := m.Axis
		if !c.dual {
			a = Left
		}
		switch m.Kind {
		case MarkHLine, MarkNote:
			ys[a].add(m.Y0, m.Y0)
		case MarkHBand:
			ys[a].add(math.Min(m.Y0, m.Y1), math.Max(m.Y0, m.Y1))
		}
	}
}

// markColor returns the color of m's lines and labels.
func (c *Chart) markColor(m *Mark) color.NRGBA {
	if m.Color != (color.NRGBA{}) {
		return m.Color
	}
	if m.Intent == fish.Neutral {
		return c.th.Scheme.TextSubtle
	}
	return c.th.Tone(m.Intent).Base
}

// drawMarks draws the bands of the marks if under is set, which go below
// the data, and otherwise the lines, notes and labels, which go above it.
// The plot clip is in effect.
func (c *Chart) drawMarks(gtx layout.Context, under bool) {
	p := c.plot
	c.placed = c.placed[:0]
	for i := range c.marks {
		m := &c.marks[i]
		col := c.markColor(m)
		switch m.Kind {
		case MarkHBand:
			y0, y1 := c.pyOn(m.Y0, m.Axis), c.pyOn(m.Y1, m.Axis)
			r := image.Rect(p.Min.X, int(math.Min(float64(y0), float64(y1))), p.Max.X, int(math.Max(float64(y0), float64(y1))))
			if under {
				paint.FillShape(gtx.Ops, fish.WithAlpha(col, 0.12), clip.Rect(r).Op())
			} else if m.Label != "" {
				c.markLabel(gtx, m.Label, col, image.Pt(p.Min.X+gtx.Dp(6), r.Min.Y+gtx.Dp(2)), layout.NW)
			}
		case MarkVBand:
			x0, x1 := c.px(m.X0), c.px(m.X1)
			r := image.Rect(int(min(x0, x1)), p.Min.Y, int(max(x0, x1)), p.Max.Y)
			if under {
				paint.FillShape(gtx.Ops, fish.WithAlpha(col, 0.12), clip.Rect(r).Op())
			} else if m.Label != "" {
				c.markLabel(gtx, m.Label, col, image.Pt(r.Min.X+gtx.Dp(6), p.Min.Y+gtx.Dp(2)), layout.NW)
			}
		case MarkHLine:
			if under {
				continue
			}
			y := int(c.pyOn(m.Y0, m.Axis))
			w := max(1, gtx.Dp(1.5))
			c.markLine(gtx, image.Rect(p.Min.X, y-w/2, p.Max.X, y-w/2+w), m.Dashed, col)
			if m.Label != "" {
				// Above the line, at the right; below it when the line is
				// near the top. If that covers another mark's label, try
				// the other side of the line, then the left end.
				above, below := layout.SE, layout.NE
				first, second := above, below
				if y-p.Min.Y < c.axes.labelH+gtx.Dp(4) {
					first, second = below, above
				}
				right, left := p.Max.X-gtx.Dp(6), p.Min.X+gtx.Dp(6)
				for _, try := range [4]struct {
					x      int
					anchor layout.Direction
				}{{right, first}, {right, second}, {left, first}, {left, second}} {
					at := image.Pt(try.x, y-gtx.Dp(3))
					anchor := try.anchor
					if anchor == below {
						at.Y = y + gtx.Dp(3)
					}
					if try.x == left {
						anchor = layout.SW
						if try.anchor == below {
							anchor = layout.NW
						}
					}
					if c.markLabel(gtx, m.Label, col, at, anchor, true) {
						break
					}
				}
			}
		case MarkVLine:
			if under {
				continue
			}
			x := int(c.px(m.X0))
			w := max(1, gtx.Dp(1.5))
			c.markLine(gtx, image.Rect(x-w/2, p.Min.Y, x-w/2+w, p.Max.Y), m.Dashed, col)
			if m.Label != "" {
				c.markLabel(gtx, m.Label, col, image.Pt(x+gtx.Dp(4), p.Min.Y+gtx.Dp(2)), layout.NW)
			}
		case MarkNote:
			if under {
				continue
			}
			ctr := image.Pt(int(c.px(m.X0)), int(c.pyOn(m.Y0, m.Axis)))
			r := gtx.Dp(4)
			paint.FillShape(gtx.Ops, c.th.Scheme.Surface, clip.Ellipse{Min: ctr.Sub(image.Pt(r+1, r+1)), Max: ctr.Add(image.Pt(r+1, r+1))}.Op(gtx.Ops))
			paint.FillShape(gtx.Ops, col, clip.Ellipse{Min: ctr.Sub(image.Pt(r, r)), Max: ctr.Add(image.Pt(r, r))}.Op(gtx.Ops))
			if m.Label != "" {
				anchor, at := layout.W, ctr.Add(image.Pt(r+gtx.Dp(6), 0))
				if w := c.axes.measure(gtx, c.th, m.Label); at.X+w > p.Max.X {
					anchor, at = layout.E, ctr.Sub(image.Pt(r+gtx.Dp(6), 0))
				}
				c.markLabel(gtx, m.Label, col, at, anchor)
			}
		}
	}
}

// markLine fills r, or every other piece of it if dashed.
func (c *Chart) markLine(gtx layout.Context, r image.Rectangle, dashed bool, col color.NRGBA) {
	if !dashed {
		paint.FillShape(gtx.Ops, col, clip.Rect(r).Op())
		return
	}
	dash, gap := max(2, gtx.Dp(6)), max(2, gtx.Dp(4))
	var p clip.Path
	p.Begin(gtx.Ops)
	if r.Dx() >= r.Dy() {
		for x := r.Min.X; x < r.Max.X; x += dash + gap {
			addRect(&p, image.Rect(x, r.Min.Y, min(x+dash, r.Max.X), r.Max.Y))
		}
	} else {
		for y := r.Min.Y; y < r.Max.Y; y += dash + gap {
			addRect(&p, image.Rect(r.Min.X, y, r.Max.X, min(y+dash, r.Max.Y)))
		}
	}
	paint.FillShape(gtx.Ops, col, clip.Outline{Path: p.End()}.Op())
}

func addRect(p *clip.Path, r image.Rectangle) {
	p.MoveTo(f32Pt(float32(r.Min.X), float32(r.Min.Y)))
	p.LineTo(f32Pt(float32(r.Max.X), float32(r.Min.Y)))
	p.LineTo(f32Pt(float32(r.Max.X), float32(r.Max.Y)))
	p.LineTo(f32Pt(float32(r.Min.X), float32(r.Max.Y)))
	p.Close()
}

// markLabel draws s in col on a quiet background, with the point of the
// label that anchor names at pt. With avoid, it draws nothing and
// reports false if the label would cover one drawn before or stick out
// of the plot.
func (c *Chart) markLabel(gtx layout.Context, s string, col color.NRGBA, pt image.Point, anchor layout.Direction, avoid ...bool) bool {
	th := c.th
	m := op.Record(gtx.Ops)
	cg := gtx
	cg.Constraints = layout.Constraints{Max: image.Pt(1e4, 1e4)}
	d := fish.Text(th, fish.Caption, s).WithColor(col).Layout(cg)
	call := m.Stop()
	sz := d.Size
	var off image.Point
	switch anchor {
	case layout.NW:
		off = pt
	case layout.NE:
		off = image.Pt(pt.X-sz.X, pt.Y)
	case layout.SE:
		off = image.Pt(pt.X-sz.X, pt.Y-sz.Y)
	case layout.SW:
		off = image.Pt(pt.X, pt.Y-sz.Y)
	case layout.W:
		off = image.Pt(pt.X, pt.Y-sz.Y/2)
	case layout.E:
		off = image.Pt(pt.X-sz.X, pt.Y-sz.Y/2)
	}
	pad := gtx.Dp(3)
	bg := image.Rectangle{Min: off.Sub(image.Pt(pad, 0)), Max: off.Add(sz).Add(image.Pt(pad, 0))}
	if len(avoid) > 0 && avoid[0] {
		if !bg.In(c.plot) {
			return false // cut off by the plot's edge
		}
		for _, r := range c.placed {
			if r.Overlaps(bg) {
				return false
			}
		}
	}
	c.placed = append(c.placed, bg)
	paint.FillShape(gtx.Ops, fish.WithAlpha(th.Scheme.Surface, 0.85), clip.UniformRRect(bg, gtx.Dp(4)).Op(gtx.Ops))
	t := op.Offset(off).Push(gtx.Ops)
	call.Add(gtx.Ops)
	t.Pop()
	return true
}
