// SPDX-License-Identifier: Apache-2.0

package controls

import (
	"image"
	"image/color"
	"time"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// IndicatorStyle draws a status light with a label and the status word.
type IndicatorStyle struct {
	Status Status
	Label  string
	// Blink makes a Fault light blink once a second. IndicatorOf turns
	// it on for faults.
	Blink bool
	// Size is the diameter of the light; zero means 12 dp.
	Size unit.Dp
	// Compact shows the light and the label without the status word, as
	// in a tile. Screen readers still hear the word.
	Compact bool
	// Words, if set, replaces WordsFor(th).
	Words *Words
	th    *fish.Theme
}

// IndicatorOf returns an indicator of status s named label.
func IndicatorOf(th *fish.Theme, s Status, label string) IndicatorStyle {
	return IndicatorStyle{Status: s, Label: label, Blink: s == Fault, th: th}
}

// blinkPeriod is a full on and off cycle of a blinking light.
const blinkPeriod = time.Second

// Layout draws the indicator.
func (s IndicatorStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	w := pickWords(th, s.Words)
	word := w.Status(s.Status)
	call, dims := recorded(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.light(gtx) }),
			layout.Rigid(fish.Gap(8)),
			layout.Rigid(fish.Text(th, fish.Body, s.Label).Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if s.Compact {
					return layout.Dimensions{}
				}
				return layout.Inset{Left: 8}.Layout(gtx, fish.Text(th, fish.LabelText, word).WithColor(s.wordColor()).Layout)
			}),
		)
	})
	defer area(gtx, dims.Size).Pop()
	semantic.LabelOp(s.Label).Add(gtx.Ops)
	semantic.DescriptionOp(word).Add(gtx.Ops)
	call.Add(gtx.Ops)
	return dims
}

func (s IndicatorStyle) wordColor() color.NRGBA {
	if s.Status == Offline {
		return s.th.Scheme.TextMuted
	}
	return s.th.Tone(s.Status.Intent()).Base
}

func (s IndicatorStyle) light(gtx layout.Context) layout.Dimensions {
	th := s.th
	size := s.Size
	if size == 0 {
		size = 12
	}
	d := gtx.Dp(size)
	// The light sits inside room for its halo.
	halo := max(1, d/4)
	full := image.Pt(d+2*halo, d+2*halo)
	r := image.Rectangle{Max: image.Pt(d, d)}.Add(image.Pt(halo, halo))
	col := th.Tone(s.Status.Intent()).Base
	switch {
	case s.Status == Offline:
		// A hollow ring: no light.
		paint.FillShape(gtx.Ops, th.Scheme.TextSubtle, clip.Ellipse(r).Op(gtx.Ops))
		in := max(1, gtx.Dp(2))
		paint.FillShape(gtx.Ops, th.Scheme.Background, clip.Ellipse(r.Inset(in)).Op(gtx.Ops))
		return layout.Dimensions{Size: full}
	case s.Blink && s.Status == Fault:
		// On for the first half of each period, dim for the second, the
		// same on every indicator, so several faults blink together.
		half := blinkPeriod / 2
		since := time.Duration(gtx.Now.UnixNano()) % blinkPeriod
		if since >= half {
			col = fish.WithAlpha(col, 0.25)
		}
		th.InvalidateAt(gtx, gtx.Now.Add(half-since%half))
	}
	// A soft halo makes the light read as lit.
	paint.FillShape(gtx.Ops, fish.WithAlpha(col, 0.22), clip.Ellipse(r.Inset(-halo)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, col, clip.Ellipse(r).Op(gtx.Ops))
	return layout.Dimensions{Size: full}
}
