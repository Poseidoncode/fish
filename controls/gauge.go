// SPDX-License-Identifier: Apache-2.0

package controls

import (
	"image"
	"image/color"
	"math"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// Zone colors a range of a gauge, such as a warning range.
type Zone struct {
	From, To float64
	Intent   fish.Intent
}

// Gauge is the state of a gauge: the text it formatted last.
type Gauge struct {
	text  valueText
	ends  [2]valueText
	desc  string
	descK gaugeDescKey
}

type gaugeDescKey struct {
	value       string
	label, unit string
	zone        Status
	in          bool
	words       *Words
}

// GaugeStyle draws a value on a 270° arc from Min to Max.
type GaugeStyle struct {
	State    *Gauge
	Value    float64
	Min, Max float64
	Label    string
	Unit     string
	// Decimals is the number of digits after the decimal mark.
	Decimals int
	// Zones color ranges of the arc. The value takes the color of the
	// zone it is in. Keep the slice in a variable that lives across
	// frames: a slice written out in the call is a new one every frame.
	Zones []Zone
	// Size is the gauge's width; zero means 160 dp, or less if less is
	// offered.
	Size unit.Dp
	// Words, if set, replaces WordsFor(th).
	Words *Words
	th    *fish.Theme
}

// GaugeOf returns a gauge of v from 0 to 100.
func GaugeOf(th *fish.Theme, g *Gauge, v float64) GaugeStyle {
	return GaugeStyle{State: g, Value: v, Max: 100, th: th}
}

// The arc starts at the bottom left and sweeps clockwise to the bottom
// right, in radians from the positive X axis with Y down.
const (
	arcStart = 0.75 * math.Pi
	arcSweep = 1.5 * math.Pi
)

// zone returns the zone that holds v.
func (s GaugeStyle) zone(v float64) (Zone, bool) {
	for _, z := range s.Zones {
		if v >= math.Min(z.From, z.To) && v <= math.Max(z.From, z.To) {
			return z, true
		}
	}
	return Zone{}, false
}

// frac returns where v lies between Min and Max, from 0 to 1.
func (s GaugeStyle) frac(v float64) float64 {
	if !(s.Max > s.Min) || math.IsNaN(v) {
		return 0
	}
	return math.Max(0, math.Min(1, (v-s.Min)/(s.Max-s.Min)))
}

// Layout draws the gauge.
func (s GaugeStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	g := s.State
	size := s.Size
	if size == 0 {
		size = 160
	}
	w := min(gtx.Dp(size), gtx.Constraints.Max.X)
	if w <= 0 {
		return layout.Dimensions{}
	}
	nf := th.Strings.Numbers
	val := g.text.get(nf, s.Value, s.Decimals)
	z, inZone := s.zone(s.Value)
	words := pickWords(th, s.Words)
	g.describe(s, val, z, inZone, words)

	stroke := float32(w) * 0.085
	ctr := f32.Pt(float32(w)/2, float32(w)/2)
	r := float32(w)/2 - stroke/2 - float32(gtx.Dp(2))
	sc := &th.Scheme
	// The arc leaves the bottom quarter open. The ends' labels go below
	// the ends, and the label between them.
	lineH := gtx.Sp(th.Type[fish.Caption].Size) * 14 / 10
	endY := int(ctr.Y + float32(math.Sqrt2/2)*r + stroke/2)
	h := endY + gtx.Dp(2) + lineH

	defer area(gtx, image.Pt(w, h)).Pop()
	semantic.LabelOp(s.Label).Add(gtx.Ops)
	semantic.DescriptionOp(g.desc).Add(gtx.Ops)
	arc(gtx, ctr, r, stroke, 0, 1, sc.SurfaceSunken)
	for _, zn := range s.Zones {
		a, b := s.frac(math.Min(zn.From, zn.To)), s.frac(math.Max(zn.From, zn.To))
		if b > a {
			// Opaque, so the round ends of neighbouring zones do not
			// show as darker dots where they overlap.
			arc(gtx, ctr, r, stroke, a, b, mix(sc.SurfaceSunken, th.Tone(zn.Intent).Base, 0.35))
		}
	}
	col := sc.Primary.Base
	textCol := sc.Text
	if inZone {
		col = th.Tone(z.Intent).Base
		if z.Intent != fish.Neutral {
			textCol = col
		}
	}
	f := s.frac(s.Value)
	if f > 0 {
		arc(gtx, ctr, r, stroke, 0, f, col)
	}
	// A notch at the value, across the track.
	a := arcStart + arcSweep*f
	cos, sin := float32(math.Cos(a)), float32(math.Sin(a))
	in, out := r-stroke*0.75, r+stroke*0.75
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(ctr.Add(f32.Pt(cos*in, sin*in)))
	p.LineTo(ctr.Add(f32.Pt(cos*out, sin*out)))
	paint.FillShape(gtx.Ops, sc.Text, clip.Stroke{Path: p.End(), Width: float32(max(2, gtx.Dp(2.5)))}.Op())

	// The value and unit in the middle, the label below.
	cg := gtx
	cg.Constraints = layout.Constraints{Max: image.Pt(w, h)}
	// Small gauges use smaller type, so the value and unit fit inside the
	// arc.
	role, unitRole := fish.Title, fish.Body
	if w < gtx.Dp(150) {
		role, unitRole = fish.Heading, fish.Caption
	}
	vc, vd := recorded(cg, func(gtx layout.Context) layout.Dimensions {
		u := fish.Text(th, unitRole, s.Unit).Muted()
		u.MaxLines = 1
		return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
			layout.Rigid(fish.Text(th, role, val).WithColor(textCol).Layout),
			layout.Rigid(fish.Gap(3)),
			layout.Rigid(u.Layout),
		)
	})
	place(gtx, vc, image.Pt((w-vd.Size.X)/2, int(ctr.Y)-vd.Size.Y/2))
	if s.Label != "" {
		lc, ld := recorded(cg, fish.Text(th, fish.Caption, s.Label).Muted().Layout)
		place(gtx, lc, image.Pt((w-ld.Size.X)/2, h-ld.Size.Y))
	}
	// Min and max below the ends of the arc, with decimals only when the
	// ends need them.
	dec := 0
	if s.Min != math.Trunc(s.Min) || s.Max != math.Trunc(s.Max) {
		dec = s.Decimals
	}
	for i, v := range [2]float64{s.Min, s.Max} {
		t := g.ends[i].get(nf, v, dec)
		ec, ed := recorded(cg, fish.Text(th, fish.Caption, t).Subtle().Layout)
		ea := arcStart + arcSweep*float64(i)
		x := ctr.X + float32(math.Cos(ea))*r
		pt := image.Pt(int(x)-ed.Size.X/2, h-ed.Size.Y)
		place(gtx, ec, pt)
	}
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// describe makes the screen reader text, such as "72.5 °C, warning",
// when its parts change.
func (g *Gauge) describe(s GaugeStyle, val string, z Zone, in bool, w *Words) {
	k := gaugeDescKey{value: val, label: s.Label, unit: s.Unit, in: in, words: w}
	if in {
		k.zone = zoneStatus(z.Intent)
	}
	out := s.Value < math.Min(s.Min, s.Max) || s.Value > math.Max(s.Min, s.Max)
	if k == g.descK && g.desc != "" && !out {
		return
	}
	g.descK = k
	d := val
	if s.Unit != "" {
		d += " " + s.Unit
	}
	switch {
	case out:
		d += ", " + w.OutOfRange
	case in && k.zone != Normal:
		d += ", " + w.Status(k.zone)
	}
	g.desc = d
}

// zoneStatus reads a zone's intent as a status for screen readers.
func zoneStatus(i fish.Intent) Status {
	switch i {
	case fish.Caution:
		return Warning
	case fish.Critical:
		return Fault
	}
	return Normal
}

// arc strokes the part of the gauge's arc from a to b, as fractions of
// the sweep.
func arc(gtx layout.Context, ctr f32.Point, r, width float32, a, b float64, col color.NRGBA) {
	start := arcStart + arcSweep*a
	sweep := arcSweep * (b - a)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(ctr.Add(f32.Pt(float32(math.Cos(start))*r, float32(math.Sin(start))*r)))
	p.ArcTo(ctr, ctr, float32(sweep))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: width}.Op())
}

// mix returns a blended toward b by t.
func mix(a, b color.NRGBA, t float32) color.NRGBA {
	l := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t + 0.5) }
	return color.NRGBA{R: l(a.R, b.R), G: l(a.G, b.G), B: l(a.B, b.B), A: l(a.A, b.A)}
}

// place adds a recorded widget at pt.
func place(gtx layout.Context, c op.CallOp, pt image.Point) {
	t := op.Offset(pt).Push(gtx.Ops)
	c.Add(gtx.Ops)
	t.Pop()
}

// valueText keeps a formatted number until the number or its format
// changes.
type valueText struct {
	s   string
	v   float64
	dec int
	nf  fish.NumberFormat
	ok  bool
	buf []byte
}

func (t *valueText) get(nf fish.NumberFormat, v float64, dec int) string {
	if t.ok && t.v == v && t.dec == dec && t.nf == nf {
		return t.s
	}
	t.v, t.dec, t.nf, t.ok = v, dec, nf, true
	if math.IsNaN(v) {
		t.s = "—"
		return t.s
	}
	t.buf = nf.Append(t.buf[:0], v, dec)
	t.s = string(t.buf)
	return t.s
}
