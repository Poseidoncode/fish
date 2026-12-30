// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"hash/fnv"
	"image"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// Intent selects the semantic color of badges, toasts and alerts.
type Intent uint8

// Intents, from quiet to urgent; Tone says which colors each takes.
const (
	Neutral Intent = iota
	Info
	Positive
	Caution
	Critical
)

// Tone returns the colors of an intent in the theme's scheme: Primary
// for Info, Success for Positive, Warning for Caution, Danger for
// Critical, and quiet grays for Neutral.
func (th *Theme) Tone(i Intent) Tone { return th.tone(i) }

func (th *Theme) tone(i Intent) Tone {
	s := &th.Scheme
	switch i {
	case Info:
		return s.Primary
	case Positive:
		return s.Success
	case Caution:
		return s.Warning
	case Critical:
		return s.Danger
	}
	return Tone{Base: s.TextSubtle, On: s.Surface, Soft: s.SurfaceSunken, OnSoft: s.TextMuted}
}

// BadgeStyle is a small pill that labels status or counts.
type BadgeStyle struct {
	Text   string
	Intent Intent
	// Dot shows a colored dot before the text.
	Dot bool
	// Solid uses the strong color instead of the soft tint.
	Solid bool
	th    *Theme
}

// Badge returns a soft badge.
func Badge(th *Theme, intent Intent, txt string) BadgeStyle {
	return BadgeStyle{Text: txt, Intent: intent, th: th}
}

// Layout draws the badge.
func (b BadgeStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := b.th
	tone := th.tone(b.Intent)
	bg, fg := tone.Soft, tone.OnSoft
	if b.Solid {
		bg, fg = tone.Base, tone.On
	}
	padX, padY := gtx.Dp(8), gtx.Dp(2)
	m := op.Record(gtx.Ops)
	gtx.Constraints.Min = image.Point{}
	dims := Row(gtx, layout.Middle, 6,
		func(gtx layout.Context) layout.Dimensions {
			if !b.Dot {
				return layout.Dimensions{}
			}
			d := gtx.Dp(6)
			fillCircle(gtx, image.Pt(d/2, d/2), d/2, tone.Base)
			return layout.Dimensions{Size: image.Pt(d, d)}
		},
		func(gtx layout.Context) layout.Dimensions {
			l := Text(th, Caption, b.Text)
			l.Weight = th.Type[LabelText].Weight
			l.MaxLines = 1
			return l.layoutColor(gtx, fg)
		},
	)
	call := m.Stop()
	size := dims.Size.Add(image.Pt(2*padX, 2*padY))
	fillRRect(gtx, image.Rectangle{Max: size}, size.Y/2, bg)
	off := op.Offset(image.Pt(padX, padY)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	off.Pop()
	return layout.Dimensions{Size: size, Baseline: dims.Baseline + padY}
}

// ChipStyle is a toggleable pill, for filters and tags.
type ChipStyle struct {
	Text string
	Icon *widget.Icon
	Bool *widget.Bool
	th   *Theme
}

// Chip returns a filter chip bound to b.
func Chip(th *Theme, b *widget.Bool, txt string) ChipStyle {
	return ChipStyle{Text: txt, Bool: b, th: th}
}

// Layout draws the chip.
func (c ChipStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := c.th
	sc := &th.Scheme
	return c.Bool.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.CheckBox.Add(gtx.Ops)
		en := gtx.Enabled()
		on := th.AnimateBool(gtx, c.Bool, slotValue, c.Bool.Value, th.Motion.Normal)
		th.noteBool(c.Bool)
		hover := th.AnimateBool(gtx, c.Bool, slotHover, en && c.Bool.Hovered(), th.Motion.Fast)
		focus := th.AnimateBool(gtx, c.Bool, slotFocus, en && th.keyFocus(gtx, c.Bool), th.Motion.Fast)
		fg := Mix(sc.TextMuted, sc.Primary.OnSoft, on)
		padX := gtx.Dp(12)
		h := gtx.Dp(th.dense(30))
		m := op.Record(gtx.Ops)
		gtx.Constraints.Min = image.Point{}
		dims := Row(gtx, layout.Middle, 6,
			func(gtx layout.Context) layout.Dimensions {
				if on <= 0.01 {
					return layout.Dimensions{}
				}
				s := gtx.Dp(14) * int(on*100) / 100
				d := gtx.Dp(14)
				drawCheck(gtx, float32(d), on, float32(gtx.Dp(1.75)), fg)
				return layout.Dimensions{Size: image.Pt(s, d)}
			},
			iconWidget(c.Icon, 16, fg),
			func(gtx layout.Context) layout.Dimensions {
				l := Text(th, LabelText, c.Text)
				l.MaxLines = 1
				return l.layoutColor(gtx, fg)
			},
		)
		call := m.Stop()
		size := image.Pt(dims.Size.X+2*padX, h)
		rect := image.Rectangle{Max: size}
		fillRRect(gtx, rect, h/2, Mix(sc.Surface, sc.Primary.Soft, on))
		fillRRect(gtx, rect, h/2, WithAlpha(sc.Text, 0.05*hover))
		strokeRRect(gtx, rect, h/2, float32(gtx.Dp(1)), Mix(sc.BorderStrong, WithAlpha(sc.Primary.Base, 0.4), on))
		off := op.Offset(image.Pt(padX, (h-dims.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		focusRingInside(gtx, th, rect, h/2, focus)
		return layout.Dimensions{Size: size}
	})
}

// AvatarStyle is a circle with a person's initials.
type AvatarStyle struct {
	Name string
	Size unit.Dp
	th   *Theme
}

// Avatar returns a 36dp avatar for name. Its color is derived from name.
func Avatar(th *Theme, name string) AvatarStyle {
	return AvatarStyle{Name: name, Size: 36, th: th}
}

// Layout draws the avatar.
func (a AvatarStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := a.th
	d := gtx.Dp(a.Size)
	h := fnv.New32a()
	h.Write([]byte(a.Name))
	acc := Accents[int(h.Sum32()%uint32(len(Accents)))].Accent
	base := acc.Light
	if th.Scheme.Dark {
		base = acc.Dark
	}
	bg := Mix(th.Scheme.Surface, base, 0.22)
	fg := base
	if th.Scheme.Dark {
		fg = Lighten(base, 0.35)
	} else {
		fg = Darken(base, 0.2)
	}
	fillCircle(gtx, image.Pt(d/2, d/2), d/2, bg)
	l := Text(th, LabelText, th.initialsOf(a.Name))
	l.Size = unit.Sp(float32(a.Size) * 0.38)
	l.Weight = th.Type[Heading].Weight
	l.MaxLines = 1
	m := op.Record(gtx.Ops)
	gtx.Constraints.Min = image.Point{}
	ld := l.layoutColor(gtx, fg)
	call := m.Stop()
	off := op.Offset(image.Pt((d-ld.Size.X)/2, (d-ld.Size.Y)/2)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	off.Pop()
	return layout.Dimensions{Size: image.Pt(d, d)}
}

// initialsOf caches initials, so avatars don't build a string each frame.
func (th *Theme) initialsOf(name string) string {
	if s, ok := th.initials[name]; ok {
		return s
	}
	if th.initials == nil || len(th.initials) > 4096 {
		th.initials = make(map[string]string)
	}
	s := initials(name)
	th.initials[name] = s
	return s
}

func initials(name string) string {
	var out []rune
	for _, w := range strings.Fields(name) {
		r, _ := utf8.DecodeRuneInString(w)
		out = append(out, unicode.ToUpper(r))
		if len(out) == 2 {
			break
		}
	}
	if len(out) == 0 {
		return "?"
	}
	return string(out)
}
