// SPDX-License-Identifier: Apache-2.0

package controls

import (
	"image"
	"math"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"

	"github.com/Poseidoncode/fish/fish"
)

// Trend is the direction a value moves in.
type Trend uint8

const (
	// NoTrend shows no arrow.
	NoTrend Trend = iota
	// Up, Down and Flat show an arrow up, down or sideways.
	Up
	Down
	Flat
)

// TrendOf compares the current value with the previous one: changes
// within deadband count as Flat.
func TrendOf(prev, cur, deadband float64) Trend {
	switch d := cur - prev; {
	case math.IsNaN(d):
		return NoTrend
	case d > math.Abs(deadband):
		return Up
	case d < -math.Abs(deadband):
		return Down
	}
	return Flat
}

// Readout is the state of a readout: the text it formatted last.
type Readout struct {
	text  valueText
	desc  string
	descK readoutDescKey
}

type readoutDescKey struct {
	value       string
	label, unit string
	trend       Trend
	status      Status
	words       *Words
}

// ReadoutStyle draws a value in large type with its unit, a label and a
// trend arrow.
type ReadoutStyle struct {
	State *Readout
	Value float64
	Label string
	Unit  string
	// Decimals is the number of digits after the decimal mark.
	Decimals int
	Trend    Trend
	// Status colors the value: Warning and Fault in their colors, Offline
	// muted. The status word shows beside the label unless it is Normal.
	Status Status
	// Words, if set, replaces WordsFor(th).
	Words *Words
	th    *fish.Theme
}

// ReadoutOf returns a readout of v.
func ReadoutOf(th *fish.Theme, r *Readout, v float64) ReadoutStyle {
	return ReadoutStyle{State: r, Value: v, th: th}
}

// Layout draws the readout.
func (s ReadoutStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	r := s.State
	sc := &th.Scheme
	val := r.text.get(th.Strings.Numbers, s.Value, s.Decimals)
	w := pickWords(th, s.Words)
	r.describe(s, val, w)
	col := sc.Text
	switch s.Status {
	case Warning, Fault:
		col = th.Tone(s.Status.Intent()).Base
	case Offline:
		col = sc.TextDisabled
	}
	call, dims := recorded(gtx, func(gtx layout.Context) layout.Dimensions {
		return fish.ColumnFunc(gtx, 2, 2, func(gtx layout.Context, i int) (layout.Dimensions, bool) {
			if i == 0 {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(fish.Text(th, fish.Caption, s.Label).Muted().Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if s.Status == Normal {
							return layout.Dimensions{}
						}
						return layout.Inset{Left: 8}.Layout(gtx, fish.Badge(th, s.Status.Intent(), w.Status(s.Status)).Layout)
					}),
				), true
			}
			return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
				layout.Rigid(fish.Text(th, fish.Display, val).WithColor(col).Layout),
				layout.Rigid(fish.Gap(6)),
				layout.Rigid(fish.Text(th, fish.Heading, s.Unit).Muted().Layout),
				layout.Rigid(fish.Gap(10)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.arrow(gtx) }),
			), true
		})
	})
	defer area(gtx, dims.Size).Pop()
	semantic.LabelOp(s.Label).Add(gtx.Ops)
	semantic.DescriptionOp(r.desc).Add(gtx.Ops)
	call.Add(gtx.Ops)
	return dims
}

// arrow draws the trend as a triangle, or a bar for Flat.
func (s ReadoutStyle) arrow(gtx layout.Context) layout.Dimensions {
	if s.Trend == NoTrend {
		return layout.Dimensions{}
	}
	d := float32(gtx.Dp(14))
	col := s.th.Scheme.TextMuted
	var p clip.Path
	p.Begin(gtx.Ops)
	switch s.Trend {
	case Up:
		p.MoveTo(f32.Pt(d/2, 0))
		p.LineTo(f32.Pt(d, d))
		p.LineTo(f32.Pt(0, d))
	case Down:
		p.MoveTo(f32.Pt(0, 0))
		p.LineTo(f32.Pt(d, 0))
		p.LineTo(f32.Pt(d/2, d))
	default:
		t := d / 5
		p.MoveTo(f32.Pt(0, d/2-t))
		p.LineTo(f32.Pt(d, d/2-t))
		p.LineTo(f32.Pt(d, d/2+t))
		p.LineTo(f32.Pt(0, d/2+t))
	}
	p.Close()
	paint.FillShape(gtx.Ops, col, clip.Outline{Path: p.End()}.Op())
	// The arrow sits on the baseline of the large value.
	return layout.Dimensions{Size: image.Pt(int(d), int(d)), Baseline: 0}
}

func (r *Readout) describe(s ReadoutStyle, val string, w *Words) {
	k := readoutDescKey{value: val, label: s.Label, unit: s.Unit, trend: s.Trend, status: s.Status, words: w}
	if k == r.descK && r.desc != "" {
		return
	}
	r.descK = k
	d := val
	if s.Unit != "" {
		d += " " + s.Unit
	}
	switch s.Trend {
	case Up:
		d += ", " + w.Rising
	case Down:
		d += ", " + w.Falling
	case Flat:
		d += ", " + w.Steady
	}
	if s.Status != Normal {
		d += ", " + w.Status(s.Status)
	}
	r.desc = d
}
