// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"image"
	"image/color"
	"math"
	"reflect"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"

	"github.com/Poseidoncode/fish/fish"
)

// axes holds the ticks and labels of a chart. Labels are formatted only
// when the ticks change, so a steady frame formats nothing.
type axes struct {
	xt, yt         []float64
	xtOld, ytOld   []float64
	xstep, ystep   float64
	yref           float64
	xl, yl         []string
	buf            []byte
	keep           []keptLabel
	key            axesKey
	labelW, labelH int // widest Y label and label height, in pixels
	tip            tooltip

	// The right Y axis, when a line uses it.
	rt, rtOld   []float64
	rstep, rref float64
	rl          []string
	rlabelW     int
}

type axesKey struct {
	v          View
	w, h       int
	xtime      bool
	loc        *time.Location
	categories int
	dual       bool
	// The theme's number and date formats.
	nums           fish.NumberFormat
	monthDay, smon uintptr
}

func (a *axes) loc(c *Chart) *time.Location {
	if c.Location != nil {
		return c.Location
	}
	return time.UTC
}

// plotArea returns the part of r left for the plot after the labels.
func (a *axes) plotArea(gtx layout.Context, th *fish.Theme, r image.Rectangle, dual bool) image.Rectangle {
	if a.labelH == 0 {
		a.labelH = gtx.Sp(th.Type[fish.Caption].Size) + gtx.Dp(4)
		a.labelW = gtx.Dp(32)
		a.rlabelW = gtx.Dp(32)
	}
	g := gtx.Dp(gapX)
	right := g
	if dual {
		right += a.rlabelW + g
	}
	p := image.Rectangle{
		Min: image.Pt(r.Min.X+a.labelW+g, r.Min.Y+a.labelH/2),
		Max: image.Pt(r.Max.X-right, r.Max.Y-a.labelH-g),
	}
	if p.Dx() < 10 || p.Dy() < 10 {
		return r
	}
	return p
}

// update makes the ticks and labels for the chart's view, if it changed.
func (a *axes) update(c *Chart) {
	str := &c.th.Strings
	k := axesKey{v: c.View, w: c.plot.Dx(), h: c.plot.Dy(), xtime: c.XTime, loc: c.Location, dual: c.dual, nums: str.Numbers}
	if str.Dates.MonthDay != nil {
		k.monthDay = reflect.ValueOf(str.Dates.MonthDay).Pointer()
	}
	if str.Dates.ShortMonth != nil {
		k.smon = reflect.ValueOf(str.Dates.ShortMonth).Pointer()
	}
	if c.kind == kindBar {
		k.categories = len(c.barLabels)
	}
	// A new format makes every label again.
	reformat := k.nums != a.key.nums || k.monthDay != a.key.monthDay || k.smon != a.key.smon
	if k == a.key {
		return
	}
	a.key = k
	nx := max(2, k.w/int(math.Max(1, float64(a.labelW)*2.2)))
	ny := max(2, k.h/max(1, a.labelH*3))
	if c.kind != kindBar {
		a.xtOld = append(a.xtOld[:0], a.xt...)
		oldStep := a.xstep
		if c.XTime {
			a.xt, a.xstep = timeTicks(a.xt, c.View.X0, c.View.X1, nx, a.loc(c))
		} else {
			a.xt, a.xstep = numTicks(a.xt, c.View.X0, c.View.X1, nx)
		}
		if a.xstep != oldStep || reformat {
			a.xtOld = a.xtOld[:0]
		}
		a.xl = a.labels(a.xl, a.xt, a.xtOld, func(b []byte, v float64) []byte {
			if c.XTime {
				return appendTime(b, v, a.xstep, a.loc(c), &str.Dates)
			}
			return appendNum(b, v, a.xstep, math.Max(math.Abs(c.View.X0), math.Abs(c.View.X1)), str.Numbers)
		})
	}
	a.yt, a.ytOld, a.ystep, a.yref, a.yl = a.yAxis(a.yt, a.ytOld, a.ystep, a.yref, a.yl, c.View.Y0, c.View.Y1, ny, reformat, str.Numbers)
	if c.dual {
		a.rt, a.rtOld, a.rstep, a.rref, a.rl = a.yAxis(a.rt, a.rtOld, a.rstep, a.rref, a.rl, c.View.R0, c.View.R1, ny, reformat, str.Numbers)
	}
}

// yAxis makes the ticks and labels of a Y axis that shows lo to hi,
// keeping the labels of ticks that stay.
func (a *axes) yAxis(ticks, old []float64, step, ref float64, labels []string, lo, hi float64, n int, reformat bool, nf fish.NumberFormat) ([]float64, []float64, float64, float64, []string) {
	old = append(old[:0], ticks...)
	oldStep, oldRef := step, ref
	ticks, step = numTicks(ticks, lo, hi, n)
	ref = math.Max(math.Abs(lo), math.Abs(hi))
	if step != oldStep || unitOf(ref) != unitOf(oldRef) || reformat {
		old = old[:0] // the format changed; reformat every label
	}
	labels = a.labels(labels, ticks, old, func(b []byte, v float64) []byte { return appendNum(b, v, step, ref, nf) })
	return ticks, old, step, ref, labels
}

// appendX formats an X value for the tooltip, more precisely than the
// axis labels.
func (a *axes) appendX(b []byte, v float64, c *Chart) []byte {
	d := &c.th.Strings.Dates
	if c.XTime {
		t := time.Unix(int64(math.Round(v)), 0).In(a.loc(c))
		if a.xstep >= 86400 {
			if d.Day != nil {
				return append(b, d.Day(t)...)
			}
			return t.AppendFormat(b, "Jan 2, 2006")
		}
		if d.MonthDay != nil {
			return t.AppendFormat(append(append(b, d.MonthDay(t)...), ' '), "15:04:05")
		}
		return t.AppendFormat(b, "Jan 2 15:04:05")
	}
	xref := math.Max(math.Abs(c.View.X0), math.Abs(c.View.X1))
	return appendNum(b, v, a.xstep/100, xref, c.th.Strings.Numbers)
}

// labels returns the labels of ticks, formatted by f. Labels of ticks
// that were also in old, whose labels are in dst, are kept rather than
// formatted again, so a panned axis formats only the ticks that came into
// view.
func (a *axes) labels(dst []string, ticks, old []float64, f func([]byte, float64) []byte) []string {
	a.keep = a.keep[:0]
	for i, v := range old {
		if i < len(dst) {
			a.keep = append(a.keep, keptLabel{v, dst[i]})
		}
	}
	dst = dst[:0]
	for _, v := range ticks {
		s, ok := "", false
		for _, k := range a.keep {
			if k.v == v {
				s, ok = k.s, true
				break
			}
		}
		if !ok {
			a.buf = f(a.buf[:0], v)
			s = string(a.buf)
		}
		dst = append(dst, s)
	}
	return dst
}

type keptLabel struct {
	v float64
	s string
}

// unitOf returns the suffix appendNum uses for an axis whose largest
// absolute value is ref.
func unitOf(ref float64) int {
	switch {
	case ref >= 1e9:
		return 3
	case ref >= 1e6:
		return 2
	case ref >= 1e5:
		return 1
	}
	return 0
}

// draw draws the grid lines and labels around c.plot.
func (a *axes) draw(gtx layout.Context, th *fish.Theme, c *Chart) {
	sc := &th.Scheme
	p := c.plot
	line := max(1, gtx.Dp(1))
	g := gtx.Dp(gapX)
	widest := 0
	for i, v := range a.yt {
		y := int(c.py(v))
		col := sc.Border
		if v == 0 {
			col = sc.BorderStrong
		}
		paint.FillShape(gtx.Ops, col, clip.Rect{Min: image.Pt(p.Min.X, y), Max: image.Pt(p.Max.X, y+line)}.Op())
		d := a.label(gtx, th, a.yl[i], image.Pt(p.Min.X-g, y), layout.E)
		widest = max(widest, d.X)
	}
	paint.FillShape(gtx.Ops, sc.BorderStrong, clip.Rect{Min: image.Pt(p.Min.X, p.Max.Y), Max: image.Pt(p.Max.X, p.Max.Y+line)}.Op())
	// Grow the label column for the next frame if a label did not fit.
	if widest > a.labelW || widest < a.labelW-gtx.Dp(12) {
		a.labelW = max(gtx.Dp(20), widest)
	}
	if c.dual {
		// The right axis has labels and ticks, and no grid lines of its
		// own, so the two axes do not cross-hatch the plot.
		widest = 0
		for i, v := range a.rt {
			y := int(c.pyOn(v, Right))
			paint.FillShape(gtx.Ops, sc.Border, clip.Rect{Min: image.Pt(p.Max.X, y), Max: image.Pt(p.Max.X+g/2, y+line)}.Op())
			d := a.label(gtx, th, a.rl[i], image.Pt(p.Max.X+g, y), layout.W)
			widest = max(widest, d.X)
		}
		paint.FillShape(gtx.Ops, sc.BorderStrong, clip.Rect{Min: image.Pt(p.Max.X, p.Min.Y), Max: image.Pt(p.Max.X+line, p.Max.Y)}.Op())
		if widest > a.rlabelW || widest < a.rlabelW-gtx.Dp(12) {
			a.rlabelW = max(gtx.Dp(20), widest)
		}
	}
	if c.kind == kindBar {
		return
	}
	right := math.MinInt
	for i, v := range a.xt {
		x := int(c.px(v))
		if x < p.Min.X || x > p.Max.X {
			continue
		}
		paint.FillShape(gtx.Ops, sc.Border, clip.Rect{Min: image.Pt(x, p.Max.Y), Max: image.Pt(x+line, p.Max.Y+g/2)}.Op())
		// Skip labels that would overlap the previous one.
		w := a.measure(gtx, th, a.xl[i])
		if x-w/2 < right+g {
			continue
		}
		a.label(gtx, th, a.xl[i], image.Pt(x, p.Max.Y+g), layout.N)
		right = x + w/2
	}
}

// label draws s anchored at pt: layout.E puts its right edge, vertically
// centered, at pt; layout.W its left edge; layout.N puts its top center
// at pt.
func (a *axes) label(gtx layout.Context, th *fish.Theme, s string, pt image.Point, anchor layout.Direction) image.Point {
	m := op.Record(gtx.Ops)
	cg := gtx
	cg.Constraints = layout.Constraints{Max: image.Pt(1e4, 1e4)}
	d := fish.Text(th, fish.Caption, s).Muted().Layout(cg)
	call := m.Stop()
	var off image.Point
	switch anchor {
	case layout.E:
		off = image.Pt(pt.X-d.Size.X, pt.Y-d.Size.Y/2)
	case layout.W:
		off = image.Pt(pt.X, pt.Y-d.Size.Y/2)
	default:
		off = image.Pt(pt.X-d.Size.X/2, pt.Y)
	}
	t := op.Offset(off).Push(gtx.Ops)
	call.Add(gtx.Ops)
	t.Pop()
	return d.Size
}

func (a *axes) measure(gtx layout.Context, th *fish.Theme, s string) int {
	m := op.Record(gtx.Ops)
	cg := gtx
	cg.Constraints = layout.Constraints{Max: image.Pt(1e4, 1e4)}
	d := fish.Text(th, fish.Caption, s).Layout(cg)
	m.Stop()
	return d.Size.X
}

// tooltip is the box that follows the crosshair.
type tooltip struct {
	title []byte
	rows  []tipRow
	buf   []byte
}

type tipRow struct {
	name  string
	value string
	color color.NRGBA
}

func (t *tooltip) layout(gtx layout.Context, th *fish.Theme, at f32.Point, plot image.Rectangle) {
	if len(t.rows) == 0 {
		return
	}
	sc := &th.Scheme
	m := op.Record(gtx.Ops)
	cg := gtx
	cg.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(260), plot.Dy())}
	pad := gtx.Dp(8)
	dims := layout.UniformInset(8).Layout(cg, func(gtx layout.Context) layout.Dimensions {
		return fish.ColumnFunc(gtx, 4, len(t.rows)+1, func(gtx layout.Context, i int) (layout.Dimensions, bool) {
			if i == 0 {
				return fish.Text(th, fish.LabelText, string(t.title)).Layout(gtx), true
			}
			r := &t.rows[i-1]
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					s := gtx.Dp(8)
					paint.FillShape(gtx.Ops, r.color, clip.UniformRRect(image.Rectangle{Max: image.Pt(s, s)}, s/2).Op(gtx.Ops))
					return layout.Dimensions{Size: image.Pt(s, s)}
				}),
				layout.Rigid(fish.Gap(6)),
				layout.Rigid(fish.Text(th, fish.Caption, r.name).Muted().Layout),
				layout.Rigid(fish.Gap(10)),
				layout.Rigid(fish.Text(th, fish.LabelText, r.value).Layout),
			), true
		})
	})
	call := m.Stop()
	size := dims.Size
	x := int(at.X) + pad*2
	if x+size.X > plot.Max.X {
		x = int(at.X) - pad*2 - size.X
	}
	y := min(max(plot.Min.Y, int(at.Y)-size.Y/2), plot.Max.Y-size.Y)
	t2 := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
	r := image.Rectangle{Max: size}
	rr := gtx.Dp(8)
	paint.FillShape(gtx.Ops, sc.Border, clip.UniformRRect(r.Inset(-1), rr+1).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, sc.SurfaceRaised, clip.UniformRRect(r, rr).Op(gtx.Ops))
	call.Add(gtx.Ops)
	t2.Pop()
}
