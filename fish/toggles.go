// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"cmp"
	"image"
	"math"
	"time"

	"image/color"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/widget"
)

// controlLabel lays out a control followed by an optional label and
// description.
func controlLabel(gtx layout.Context, th *Theme, control layout.Widget, label, desc string) layout.Dimensions {
	if th.Density == Touch {
		return th.touchRow(gtx, func(gtx layout.Context) layout.Dimensions {
			return controlLabelRow(gtx, th, control, label, desc)
		})
	}
	return controlLabelRow(gtx, th, control, label, desc)
}

func controlLabelRow(gtx layout.Context, th *Theme, control layout.Widget, label, desc string) layout.Dimensions {
	if label == "" && desc == "" {
		return control(gtx)
	}
	align := layout.Middle
	if desc != "" {
		align = layout.Start
	}
	return Row(gtx, align, 10, control, func(gtx layout.Context) layout.Dimensions {
		return Column(gtx, 2,
			func(gtx layout.Context) layout.Dimensions {
				if label == "" {
					return layout.Dimensions{}
				}
				return Text(th, Body, label).Layout(gtx)
			},
			func(gtx layout.Context) layout.Dimensions {
				if desc == "" {
					return layout.Dimensions{}
				}
				return Text(th, Caption, desc).Layout(gtx)
			},
		)
	})
}

// CheckboxStyle draws a check box with a label.
type CheckboxStyle struct {
	Label       string
	Description string
	Bool        *widget.Bool
	th          *Theme
}

// Checkbox returns a check box bound to b.
func Checkbox(th *Theme, b *widget.Bool, label string) CheckboxStyle {
	return CheckboxStyle{Label: label, Bool: b, th: th}
}

// Layout draws the check box and toggles it on click, Space or Enter.
func (c CheckboxStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := c.th
	return c.Bool.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.CheckBox.Add(gtx.Ops)
		if c.Label != "" {
			semantic.LabelOp(c.Label).Add(gtx.Ops)
		}
		en := gtx.Enabled()
		on := th.AnimateBool(gtx, c.Bool, slotValue, c.Bool.Value, th.Motion.Normal)
		th.noteBool(c.Bool)
		hover := th.AnimateBool(gtx, c.Bool, slotHover, en && c.Bool.Hovered(), th.Motion.Fast)
		press := th.AnimateBool(gtx, c.Bool, slotPress, en && c.Bool.Pressed(), 90*time.Millisecond)
		focus := th.AnimateBool(gtx, c.Bool, slotFocus, en && th.keyFocus(gtx, c.Bool), th.Motion.Fast)
		box := func(gtx layout.Context) layout.Dimensions {
			s := gtx.Dp(18)
			size := image.Pt(s, s)
			rect := image.Rectangle{Max: size}
			rr := gtx.Dp(5)
			sc := &th.Scheme
			fillCircle(gtx, image.Pt(s/2, s/2), gtx.Dp(16), WithAlpha(sc.Text, 0.06*hover+0.06*press))
			t := pressScale(gtx, size, press*2)
			border := Mix(sc.BorderStrong, sc.TextSubtle, hover)
			fill := sc.Primary.Base
			mark := sc.Primary.On
			if !en {
				border, fill, mark = sc.Border, sc.SurfaceSunken, sc.TextDisabled
			}
			fillRRect(gtx, rect, rr, sc.Surface)
			strokeRRect(gtx, rect, rr, float32(gtx.Dp(1.5)), border)
			fillRRect(gtx, rect, rr, WithAlpha(fill, on))
			if on > 0 {
				drawCheck(gtx, float32(s), on, float32(gtx.Dp(2)), mark)
			}
			t.Pop()
			focusRingInside(gtx, th, rect, rr, focus)
			return layout.Dimensions{Size: size}
		}
		return controlLabel(gtx, th, box, c.Label, c.Description)
	})
}

// drawCheck strokes a check mark inside a box of size s, drawn up to the
// fraction t of its length.
func drawCheck(gtx layout.Context, s, t, width float32, col color.NRGBA) {
	pts := []f32.Point{{X: 0.26 * s, Y: 0.52 * s}, {X: 0.43 * s, Y: 0.69 * s}, {X: 0.75 * s, Y: 0.33 * s}}
	l1 := dist(pts[0], pts[1])
	l2 := dist(pts[1], pts[2])
	rem := t * (l1 + l2)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(pts[0])
	if rem <= l1 {
		p.LineTo(lerpPt(pts[0], pts[1], rem/l1))
	} else {
		p.LineTo(pts[1])
		p.LineTo(lerpPt(pts[1], pts[2], (rem-l1)/l2))
	}
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: width}.Op())
}

func dist(a, b f32.Point) float32 {
	d := b.Sub(a)
	return float32(math.Hypot(float64(d.X), float64(d.Y)))
}

func lerpPt(a, b f32.Point, t float32) f32.Point {
	return f32.Pt(lerp(a.X, b.X, t), lerp(a.Y, b.Y, t))
}

// SwitchStyle draws an on/off switch.
type SwitchStyle struct {
	Label       string
	Description string
	// AccessibleName names the switch for screen readers when Label is
	// empty because the label is drawn elsewhere, as in a settings row.
	AccessibleName string
	Bool           *widget.Bool
	th             *Theme
}

// Switch returns a switch bound to b.
func Switch(th *Theme, b *widget.Bool, label string) SwitchStyle {
	return SwitchStyle{Label: label, Bool: b, th: th}
}

// Layout draws the switch.
func (s SwitchStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	return s.Bool.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Switch.Add(gtx.Ops)
		if name := cmp.Or(s.Label, s.AccessibleName); name != "" {
			semantic.LabelOp(name).Add(gtx.Ops)
		}
		if s.Description != "" {
			semantic.DescriptionOp(s.Description).Add(gtx.Ops)
		}
		en := gtx.Enabled()
		on := th.AnimateBool(gtx, s.Bool, slotValue, s.Bool.Value, th.Motion.Normal)
		th.noteBool(s.Bool)
		hover := th.AnimateBool(gtx, s.Bool, slotHover, en && s.Bool.Hovered(), th.Motion.Fast)
		press := th.AnimateBool(gtx, s.Bool, slotPress, en && s.Bool.Pressed(), th.Motion.Fast)
		focus := th.AnimateBool(gtx, s.Bool, slotFocus, en && th.keyFocus(gtx, s.Bool), th.Motion.Fast)
		control := func(gtx layout.Context) layout.Dimensions {
			sc := &th.Scheme
			w, h := gtx.Dp(40), gtx.Dp(22)
			pad := gtx.Dp(2.5)
			size := image.Pt(w, h)
			rect := image.Rectangle{Max: size}
			off := Mix(sc.BorderStrong, Darken(sc.BorderStrong, 0.08), hover)
			if sc.Dark {
				off = Mix(sc.BorderStrong, Lighten(sc.BorderStrong, 0.08), hover)
			}
			onCol := Mix(sc.Primary.Base, Over(sc.Primary.Base, WithAlpha(sc.Primary.On, 1)), 0.08*hover)
			track := Mix(off, onCol, on)
			thumb := RGB(0xffffff)
			if !en {
				track, thumb = sc.SurfaceSunken, sc.TextDisabled
			}
			d := h - 2*pad
			stretch := int(float32(gtx.Dp(5)) * press)
			travel := w - 2*pad - d - stretch
			x := pad + int(float32(travel)*on)
			if isRTL(gtx) {
				// Mirrored: on is to the left.
				x = w - pad - d - stretch - int(float32(travel)*on)
			}
			tr := image.Rect(x, pad, x+d+stretch, pad+d)
			ck := chromeKey{kind: chromeSwitch, rect: rect, inner: tr, fill: track, overlay: thumb}
			if en {
				ck.elev = 1
			}
			th.chrome(gtx, ck, func(gtx layout.Context) {
				fillRRect(gtx, ck.rect, ck.rect.Dy()/2, ck.fill)
				d := ck.inner.Dy()
				Shadow(gtx, th, ck.inner, d/2, ck.elev)
				fillRRect(gtx, ck.inner, d/2, ck.overlay)
			})
			focusRingInside(gtx, th, rect, h/2, focus)
			return layout.Dimensions{Size: size}
		}
		return controlLabel(gtx, th, control, s.Label, s.Description)
	})
}

// RadioStyle draws one option of a radio group.
type RadioStyle struct {
	Key         string
	Label       string
	Description string
	Group       *widget.Enum
	th          *Theme
}

type radioID struct {
	g *widget.Enum
	k string
}

// Radio returns the option key of group.
func Radio(th *Theme, group *widget.Enum, key, label string) RadioStyle {
	return RadioStyle{Key: key, Label: label, Group: group, th: th}
}

// Layout draws the option.
func (r RadioStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := r.th
	id := th.radioKeys.get(gtx.Now, radioID{r.Group, r.Key})
	return r.Group.Layout(gtx, r.Key, func(gtx layout.Context) layout.Dimensions {
		semantic.RadioButton.Add(gtx.Ops)
		if r.Label != "" {
			semantic.LabelOp(r.Label).Add(gtx.Ops)
		}
		en := gtx.Enabled()
		th.noteEnum(r.Group)
		hk, hovering := r.Group.Hovered()
		fk, focused := r.Group.Focused()
		on := th.AnimateBool(gtx, id, slotValue, r.Group.Value == r.Key, th.Motion.Normal)
		hover := th.AnimateBool(gtx, id, slotHover, en && hovering && hk == r.Key, th.Motion.Fast)
		control := func(gtx layout.Context) layout.Dimensions {
			sc := &th.Scheme
			s := gtx.Dp(18)
			size := image.Pt(s, s)
			rect := image.Rectangle{Max: size}
			c := image.Pt(s/2, s/2)
			fillCircle(gtx, c, gtx.Dp(16), WithAlpha(sc.Text, 0.06*hover))
			border := Mix(Mix(sc.BorderStrong, sc.TextSubtle, hover), sc.Primary.Base, on)
			fill := sc.Primary.Base
			dot := sc.Primary.On
			if !en {
				border, fill, dot = sc.Border, sc.SurfaceSunken, sc.TextDisabled
			}
			fillCircle(gtx, c, s/2, border)
			fillCircle(gtx, c, s/2-gtx.Dp(1.5), Mix(sc.Surface, fill, on))
			fillCircle(gtx, c, int(float32(gtx.Dp(3.5))*on), dot)
			focusRingInside(gtx, th, rect, s/2, focusFor(gtx, th, id, en && focused && fk == r.Key))
			return layout.Dimensions{Size: size}
		}
		return controlLabel(gtx, th, control, r.Label, r.Description)
	})
}

func focusFor(gtx layout.Context, th *Theme, id any, on bool) float32 {
	on = th.guardFocus(gtx, nil, on) && on
	on = th.focusVisible(gtx, id, on)
	return th.AnimateBool(gtx, id, slotFocus, on, th.Motion.Fast)
}
