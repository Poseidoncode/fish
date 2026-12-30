// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"image"
	"image/color"
	"math"
	"slices"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// View is the visible range of data. R0 and R1 are the range of the
// right Y axis, used when a line or a mark is on the Right axis.
type View struct {
	X0, X1, Y0, Y1 float64
	R0, R1         float64
}

// Axis picks the Y axis that a line or a mark is measured on.
type Axis uint8

const (
	// Left is the Y axis on the left, which every chart has.
	Left Axis = iota
	// Right is a second Y axis on the right, for a line in other units,
	// such as pressure beside temperature. Line charts only.
	Right
)

// Chart is the state of one chart: what part of the data is visible,
// gestures, and the buffers that drawing reuses. A zero Chart fits all
// data on its first frame and fits Y to the visible data every frame.
type Chart struct {
	// View is the visible range. Change it with SetView.
	View View
	// FixedY keeps View.Y0 and View.Y1 instead of fitting Y to the
	// visible data.
	FixedY bool
	// XTime shows X as times, in Unix seconds.
	XTime bool
	// Location is the time zone of a time axis; nil means UTC.
	Location *time.Location
	// Follow keeps the newest point at the right edge, for live data.
	Follow bool
	// Static turns off panning, zooming and the crosshair.
	Static bool
	// Label names the chart for screen readers; empty means the name of
	// its first series.
	Label string
	// Description replaces the summary screen readers hear, which by
	// default gives each line's latest value and range and the X range.
	Description string

	fitted    bool
	dual      bool            // a line or mark uses the right axis
	plot      image.Rectangle // plot area of the last frame
	hover     f32.Point
	hovering  bool
	dragging  bool
	dragX     float32
	lastPress time.Time
	tag       int // pointer event tag
	filter    event.Filter
	boundary  fish.Boundary
	deps      []fish.Versioned
	unversion bool // a series has no Version
	lines     []Line
	scatters  []Scatter
	bars      []Bars
	barLabels []string
	marks     []Mark
	marksSeen []Mark            // the marks of the last drawing
	placed    []image.Rectangle // mark labels drawn so far
	summary   string
	sumBuf    []byte
	sumKey    summaryKey
	sumAt     time.Time
	touch     touchState
	kind      kind
	ds        []downsampler
	cells     []uint64 // scatter occupancy bitmap
	axes      axes
	drawFn    layout.Widget
	th        *fish.Theme
}

type kind uint8

const (
	kindLine kind = iota
	kindScatter
	kindBar
	kindSpark
)

// SetView shows the range v and stops following live data.
func (c *Chart) SetView(v View) {
	c.View = v
	c.fitted = true
	c.Follow = false
	c.boundary.Invalidate()
}

// Fit shows all data in the next frame.
func (c *Chart) Fit() {
	c.fitted = false
	c.boundary.Invalidate()
}

// Hovering reports whether the pointer is over the plot, and where in
// data units.
func (c *Chart) Hovering() (x, y float64, ok bool) {
	if !c.hovering || c.plot.Empty() {
		return 0, 0, false
	}
	return c.xAt(c.hover.X), c.yAt(c.hover.Y), true
}

// Palette returns the colors given to series that set none: the theme's
// primary color first, then colors chosen to stay apart in light and dark
// schemes.
func Palette(th *fish.Theme) [6]color.NRGBA {
	if th.Scheme.Dark {
		return [6]color.NRGBA{th.Scheme.Primary.Base, fish.RGB(0x2dd4bf), fish.RGB(0xfbbf24), fish.RGB(0xfb7185), fish.RGB(0xa78bfa), fish.RGB(0x38bdf8)}
	}
	return [6]color.NRGBA{th.Scheme.Primary.Base, fish.RGB(0x0d9488), fish.RGB(0xd97706), fish.RGB(0xe11d48), fish.RGB(0x7c3aed), fish.RGB(0x0284c7)}
}

func seriesColor(th *fish.Theme, c color.NRGBA, i int) color.NRGBA {
	if c != (color.NRGBA{}) {
		return c
	}
	p := Palette(th)
	return p[i%len(p)]
}

// px and py map data to pixels in the plot area.
func (c *Chart) px(x float64) float32 {
	v := c.View
	r := c.plot
	f := float64(r.Min.X) + (x-v.X0)/(v.X1-v.X0)*float64(r.Dx())
	return float32(math.Max(-1e5, math.Min(1e5, f)))
}

func (c *Chart) py(y float64) float32 { return c.pyOn(y, Left) }

// pyOn maps y, measured on axis a, to pixels.
func (c *Chart) pyOn(y float64, a Axis) float32 {
	lo, hi := c.View.Y0, c.View.Y1
	if a == Right && c.dual {
		lo, hi = c.View.R0, c.View.R1
	}
	r := c.plot
	f := float64(r.Max.Y) - (y-lo)/(hi-lo)*float64(r.Dy())
	return float32(math.Max(-1e5, math.Min(1e5, f)))
}

func (c *Chart) xAt(px float32) float64 {
	v := c.View
	return v.X0 + float64(px-float32(c.plot.Min.X))/float64(max(1, c.plot.Dx()))*(v.X1-v.X0)
}

func (c *Chart) yAt(py float32) float64 {
	v := c.View
	return v.Y0 + float64(float32(c.plot.Max.Y)-py)/float64(max(1, c.plot.Dy()))*(v.Y1-v.Y0)
}

// series calls f for every series of the chart.
func (c *Chart) series(f func(i int, s Series)) {
	switch c.kind {
	case kindLine, kindSpark:
		for i := range c.lines {
			f(i, c.lines[i].Data)
		}
	case kindScatter:
		for i := range c.scatters {
			f(i, c.scatters[i].Data)
		}
	}
}

// prepare collects the dependencies of the boundary and fits the view.
func (c *Chart) prepare() {
	c.deps = c.deps[:0]
	c.unversion = false
	n := 0
	switch c.kind {
	case kindLine, kindSpark:
		n = len(c.lines)
	case kindScatter:
		n = len(c.scatters)
	}
	for i := 0; i < n; i++ {
		var s Series
		if c.kind == kindScatter {
			s = c.scatters[i].Data
		} else {
			s = c.lines[i].Data
		}
		if v, ok := s.(fish.Versioned); ok {
			c.deps = append(c.deps, v)
		} else {
			c.unversion = true
		}
	}
	c.dual = false
	if c.kind == kindLine {
		for i := range c.lines {
			c.dual = c.dual || c.lines[i].Axis == Right
		}
	}
	// Marks are plain values: redraw when they differ from the last
	// drawing.
	if !slices.Equal(c.marks, c.marksSeen) {
		c.marksSeen = append(c.marksSeen[:0], c.marks...)
		c.boundary.Invalidate()
	}
	if !c.fitted {
		c.fit()
	}
	if c.Follow {
		c.follow()
	}
}

func (c *Chart) fit() {
	x0, x1 := math.Inf(1), math.Inf(-1)
	var ys [2]yRange
	ys[0].reset()
	ys[1].reset()
	any := false
	for i := 0; ; i++ {
		var s Series
		axis := Left
		switch {
		case (c.kind == kindLine || c.kind == kindSpark) && i < len(c.lines):
			s, axis = c.lines[i].Data, c.lines[i].Axis
		case c.kind == kindScatter && i < len(c.scatters):
			s = c.scatters[i].Data
		}
		if s == nil {
			break
		}
		a, b, lo, hi, ok := bounds(s)
		if !ok {
			continue
		}
		if !c.dual {
			axis = Left
		}
		x0, x1 = math.Min(x0, a), math.Max(x1, b)
		ys[axis].add(lo, hi)
		any = true
	}
	if !any {
		return
	}
	if x1 == x0 {
		x0, x1 = x0-1, x1+1
	}
	c.fitMarks(&ys)
	c.View.X0, c.View.X1 = x0, x1
	if ys[Left].ok() {
		c.View.Y0, c.View.Y1 = padY(ys[Left].lo, ys[Left].hi)
	}
	if ys[Right].ok() {
		c.View.R0, c.View.R1 = padY(ys[Right].lo, ys[Right].hi)
	}
	c.fitted = true
}

// yRange collects the Y range of one axis.
type yRange struct{ lo, hi float64 }

func (r *yRange) reset()             { r.lo, r.hi = math.Inf(1), math.Inf(-1) }
func (r *yRange) add(lo, hi float64) { r.lo, r.hi = math.Min(r.lo, lo), math.Max(r.hi, hi) }
func (r *yRange) ok() bool           { return r.lo <= r.hi }

// follow moves the view so the newest point is at the right edge.
func (c *Chart) follow() {
	last := math.Inf(-1)
	c.series(func(_ int, s Series) {
		if n := s.Len(); n > 0 {
			if x, _ := s.At(n - 1); x > last {
				last = x
			}
		}
	})
	if math.IsInf(last, 0) {
		return
	}
	w := c.View.X1 - c.View.X0
	if !(w > 0) {
		return
	}
	c.View.X1 = last
	c.View.X0 = last - w
}

// padY widens [lo, hi] by 5% on each side, or to a unit range around a
// single value.
func padY(lo, hi float64) (float64, float64) {
	if hi == lo {
		if lo == 0 {
			return -1, 1
		}
		d := math.Abs(lo) * 0.1
		return lo - d, hi + d
	}
	d := (hi - lo) * 0.05
	if lo >= 0 && lo-d < 0 {
		return 0, hi + d
	}
	return lo - d, hi + d
}

// events handles panning, zooming and hovering, with a mouse or touch.
func (c *Chart) events(gtx layout.Context) {
	if c.Static {
		return
	}
	if c.filter == nil {
		// Made once: a struct converted to an interface allocates.
		c.filter = pointer.Filter{
			Target:  &c.tag,
			Kinds:   pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Move | pointer.Enter | pointer.Leave | pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1e6, Max: 1e6},
			ScrollY: pointer.ScrollRange{Min: -1e6, Max: 1e6},
		}
	}
	for {
		ev, ok := gtx.Event(c.filter)
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		if e.Source == pointer.Touch {
			c.touchEvent(gtx, e)
			continue
		}
		switch e.Kind {
		case pointer.Enter, pointer.Move:
			c.hover, c.hovering = e.Position, true
		case pointer.Leave, pointer.Cancel:
			c.hovering, c.dragging = false, false
		case pointer.Press:
			if c.doubled(gtx) {
				continue
			}
			c.dragging, c.dragX = true, e.Position.X
		case pointer.Drag:
			if c.dragging {
				c.pan(e.Position.X - c.dragX)
				c.dragX = e.Position.X
			}
			c.hover = e.Position
		case pointer.Release:
			c.dragging = false
		case pointer.Scroll:
			d := e.Scroll.Y
			if d == 0 {
				d = e.Scroll.X
			}
			c.zoom(e.Position.X, math.Exp(float64(d)*0.003))
		}
	}
	c.touchTimer(gtx)
}

// doubled reports whether a press is the second of a double click or a
// double tap, and fits all data if it is.
func (c *Chart) doubled(gtx layout.Context) bool {
	if gtx.Now.Sub(c.lastPress) < 400*time.Millisecond {
		c.Fit()
		c.lastPress = time.Time{}
		return true
	}
	c.lastPress = gtx.Now
	return false
}

// pan moves the view by dx pixels.
func (c *Chart) pan(dx float32) {
	if c.plot.Dx() <= 0 || dx == 0 {
		return
	}
	d := float64(dx) / float64(c.plot.Dx()) * (c.View.X1 - c.View.X0)
	c.View.X0 -= d
	c.View.X1 -= d
	c.fitted = true
	c.Follow = false
	c.clampX()
}

// zoom scales the X range by f around the pixel column px.
func (c *Chart) zoom(px float32, f float64) {
	if c.plot.Dx() <= 0 || !(f > 0) {
		return
	}
	at := c.xAt(px)
	c.View.X0 = at - (at-c.View.X0)*f
	c.View.X1 = at + (c.View.X1-at)*f
	c.fitted = true
	c.Follow = false
	c.clampX()
}

// clampX keeps a panned or zoomed line chart over its data: the view
// never shows more than all the data, and never scrolls past either end.
// Scatter charts, whose data has no order, are not clamped.
func (c *Chart) clampX() {
	if c.kind != kindLine {
		return
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for i := range c.lines {
		s := c.lines[i].Data
		if n := s.Len(); n > 0 {
			a, _ := s.At(0)
			b, _ := s.At(n - 1)
			lo, hi = math.Min(lo, a), math.Max(hi, b)
		}
	}
	if !(hi > lo) {
		return
	}
	w := c.View.X1 - c.View.X0
	switch {
	case w >= hi-lo:
		c.View.X0, c.View.X1 = lo, hi
	case c.View.X0 < lo:
		c.View.X0, c.View.X1 = lo, lo+w
	case c.View.X1 > hi:
		c.View.X0, c.View.X1 = hi-w, hi
	}
}

// layout draws the chart over the whole area offered by gtx.
func (c *Chart) layout(gtx layout.Context, th *fish.Theme) layout.Dimensions {
	c.th = th
	if c.drawFn == nil {
		c.drawFn = c.draw
	}
	c.events(gtx)
	c.prepare()
	if c.unversion || c.Follow {
		c.boundary.Invalidate()
	}
	return c.boundary.Layout(gtx, th, c.drawFn, c.deps...)
}

func (c *Chart) draw(gtx layout.Context) layout.Dimensions {
	th := c.th
	size := gtx.Constraints.Max
	if size.X <= 0 || size.Y <= 0 {
		return layout.Dimensions{}
	}
	spark := c.kind == kindSpark
	full := image.Rectangle{Max: size}
	if spark {
		c.plot = full
	} else {
		c.plot = c.axes.plotArea(gtx, th, full, c.dual)
	}
	if c.kind == kindBar {
		c.drawBars(gtx)
	} else {
		// Downsample first: it also finds the Y range of the visible data.
		w := c.plot.Dx()
		n := 0
		if c.kind == kindScatter {
			n = len(c.scatters)
		} else {
			n = len(c.lines)
		}
		if len(c.ds) < n {
			c.ds = append(c.ds, make([]downsampler, n-len(c.ds))...)
		}
		if c.kind != kindScatter {
			var ys [2]yRange
			ys[0].reset()
			ys[1].reset()
			fill := [2]bool{}
			for i := range c.lines {
				l := &c.lines[i]
				d := &c.ds[i]
				d.run(l.Data, c.View.X0, c.View.X1, w)
				a := l.Axis
				if !c.dual {
					a = Left
				}
				if d.ok {
					ys[a].add(d.lo, d.hi)
				}
				fill[a] = fill[a] || l.Fill
			}
			if !c.FixedY {
				c.fitMarks(&ys)
				if ys[Left].ok() {
					c.View.Y0, c.View.Y1 = padY(ys[Left].lo, ys[Left].hi)
					if fill[Left] && c.View.Y0 > 0 {
						c.View.Y0 = 0
					}
				}
				if ys[Right].ok() {
					c.View.R0, c.View.R1 = padY(ys[Right].lo, ys[Right].hi)
					if fill[Right] && c.View.R0 > 0 {
						c.View.R0 = 0
					}
				}
			}
		}
		if !(c.View.Y1 > c.View.Y0) {
			c.View.Y0, c.View.Y1 = padY(c.View.Y0, c.View.Y0)
		}
		if c.dual && !(c.View.R1 > c.View.R0) {
			c.View.R0, c.View.R1 = padY(c.View.R0, c.View.R0)
		}
		if !spark {
			c.axes.update(c)
			c.axes.draw(gtx, th, c)
		}
		cl := clip.Rect(c.plot).Push(gtx.Ops)
		c.drawMarks(gtx, true)
		if c.kind == kindScatter {
			c.drawScatter(gtx)
		} else {
			c.drawLines(gtx)
		}
		c.drawMarks(gtx, false)
		cl.Pop()
		if !spark && !c.Static && c.hovering && image.Pt(int(c.hover.X), int(c.hover.Y)).In(c.plot) {
			c.drawHover(gtx)
		}
	}
	defer clip.Rect(full).Push(gtx.Ops).Pop()
	c.describe(gtx)
	if !c.Static {
		event.Op(gtx.Ops, &c.tag)
		pointer.CursorCrosshair.Add(gtx.Ops)
	}
	return layout.Dimensions{Size: size}
}

// drawLines draws every line from its downsampled points.
func (c *Chart) drawLines(gtx layout.Context) {
	th := c.th
	for i := range c.lines {
		l := &c.lines[i]
		pts := c.ds[i].out
		if len(pts) == 0 {
			continue
		}
		col := seriesColor(th, l.Color, i)
		width := l.Width
		if width == 0 {
			width = 1.5
		}
		if l.Fill {
			c.fillArea(gtx, pts, l.Axis, fish.WithAlpha(col, 0.16))
		}
		var p clip.Path
		p.Begin(gtx.Ops)
		for _, s := range pts {
			pt := f32.Pt(c.px(s.x), c.pyOn(s.y, l.Axis))
			if s.move {
				p.MoveTo(pt)
			} else {
				p.LineTo(pt)
			}
		}
		spec := p.End()
		paint.FillShape(gtx.Ops, col, clip.Stroke{Path: spec, Width: float32(gtx.Dp(width))}.Op())
	}
}

// fillArea fills between each piece of line and the bottom of the plot.
func (c *Chart) fillArea(gtx layout.Context, pts []sample, a Axis, col color.NRGBA) {
	lo, hi := c.View.Y0, c.View.Y1
	if a == Right && c.dual {
		lo, hi = c.View.R0, c.View.R1
	}
	base := c.pyOn(math.Max(lo, math.Min(0, hi)), a)
	if lo > 0 {
		base = float32(c.plot.Max.Y)
	}
	var p clip.Path
	p.Begin(gtx.Ops)
	start := 0
	closeAt := func(end int) {
		if end-start < 2 {
			return
		}
		p.MoveTo(f32.Pt(c.px(pts[start].x), base))
		for _, s := range pts[start:end] {
			p.LineTo(f32.Pt(c.px(s.x), c.pyOn(s.y, a)))
		}
		p.LineTo(f32.Pt(c.px(pts[end-1].x), base))
		p.Close()
	}
	for i := range pts {
		if pts[i].move && i > start {
			closeAt(i)
			start = i
		}
	}
	closeAt(len(pts))
	paint.FillShape(gtx.Ops, col, clip.Outline{Path: p.End()}.Op())
}

// drawHover draws the crosshair, a dot on each line at the nearest point
// and a tooltip with the values.
func (c *Chart) drawHover(gtx layout.Context) {
	th := c.th
	sc := &th.Scheme
	x := c.hover.X
	paint.FillShape(gtx.Ops, sc.BorderStrong, clip.Rect{Min: image.Pt(int(x), c.plot.Min.Y), Max: image.Pt(int(x)+max(1, gtx.Dp(1)), c.plot.Max.Y)}.Op())
	if c.kind == kindScatter || len(c.lines) == 0 {
		return
	}
	at := c.xAt(x)
	tip := &c.axes.tip
	tip.rows = tip.rows[:0]
	tip.title = tip.title[:0]
	first := true
	for i := range c.lines {
		s := c.lines[i].Data
		n := s.Len()
		if n == 0 {
			continue
		}
		j := search(s, at)
		if j >= n || j > 0 && func() bool { a, _ := s.At(j - 1); b, _ := s.At(j); return at-a < b-at }() {
			j--
		}
		px, py := s.At(j)
		if math.IsNaN(py) {
			continue
		}
		col := seriesColor(th, c.lines[i].Color, i)
		r := gtx.Dp(4)
		ctr := image.Pt(int(c.px(px)), int(c.pyOn(py, c.lines[i].Axis)))
		paint.FillShape(gtx.Ops, sc.Surface, clip.Ellipse{Min: ctr.Sub(image.Pt(r+1, r+1)), Max: ctr.Add(image.Pt(r+1, r+1))}.Op(gtx.Ops))
		paint.FillShape(gtx.Ops, col, clip.Ellipse{Min: ctr.Sub(image.Pt(r, r)), Max: ctr.Add(image.Pt(r, r))}.Op(gtx.Ops))
		if first {
			tip.title = c.axes.appendX(tip.title, px, c)
			first = false
		}
		step, ref := c.axes.ystep, c.axes.yref
		if c.dual && c.lines[i].Axis == Right {
			step, ref = c.axes.rstep, c.axes.rref
		}
		tip.buf = appendNum(tip.buf[:0], py, step/100, ref, th.Strings.Numbers)
		tip.rows = append(tip.rows, tipRow{name: c.lines[i].Name, color: col, value: string(tip.buf)})
	}
	tip.layout(gtx, th, c.hover, c.plot)
}

// gapX is the space between the plot and its labels.
const gapX unit.Dp = 8
