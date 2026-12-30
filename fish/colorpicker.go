// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// ColorPicker is the state of a color picker, held as hue, saturation and
// value so the hue survives picking gray.
type ColorPicker struct {
	H, S, V float32 // H in [0, 360), S and V in [0, 1]

	hex      widget.Editor
	sv, hue  gesture.Drag
	swatches []widget.Clickable
	hexes    []string // swatch names, kept to avoid formatting each frame
	hexOf    []color.NRGBA
	changed  bool
	init     bool
	svKey    int
	hueKey   int
	set      bool // SetColor was called
}

// Color returns the picked color.
func (c *ColorPicker) Color() color.NRGBA { return hsv(c.H, c.S, c.V) }

// SetColor picks col.
func (c *ColorPicker) SetColor(col color.NRGBA) {
	h, s, v := toHSV(col)
	if s > 0.001 && v > 0.001 {
		c.H = h
	}
	c.S, c.V = s, v
	c.set = true
	c.syncHex()
}

// Changed reports whether the user changed the color since the last call.
func (c *ColorPicker) Changed() bool {
	ch := c.changed
	c.changed = false
	return ch
}

// Hex formats a color as #rrggbb.
func Hex(c color.NRGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// ParseHex parses #rgb or #rrggbb.
func ParseHex(s string) (color.NRGBA, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return color.NRGBA{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.NRGBA{}, false
	}
	return RGB(uint32(v)), true
}

func (c *ColorPicker) syncHex() {
	c.hex.SetText(Hex(c.Color()))
}

func hsv(h, s, v float32) color.NRGBA {
	h = float32(math.Mod(float64(h), 360))
	cc := v * s
	x := cc * (1 - float32(math.Abs(math.Mod(float64(h/60), 2)-1)))
	m := v - cc
	var r, g, b float32
	switch {
	case h < 60:
		r, g, b = cc, x, 0
	case h < 120:
		r, g, b = x, cc, 0
	case h < 180:
		r, g, b = 0, cc, x
	case h < 240:
		r, g, b = 0, x, cc
	case h < 300:
		r, g, b = x, 0, cc
	default:
		r, g, b = cc, 0, x
	}
	f := func(v float32) uint8 { return uint8(clamp01(v+m)*255 + 0.5) }
	return color.NRGBA{R: f(r), G: f(g), B: f(b), A: 255}
}

func toHSV(c color.NRGBA) (h, s, v float32) {
	r, g, b := float32(c.R)/255, float32(c.G)/255, float32(c.B)/255
	mx := max(r, g, b)
	mn := min(r, g, b)
	d := mx - mn
	v = mx
	if mx > 0 {
		s = d / mx
	}
	switch {
	case d == 0:
		h = 0
	case mx == r:
		h = 60 * float32(math.Mod(float64((g-b)/d), 6))
	case mx == g:
		h = 60 * ((b-r)/d + 2)
	default:
		h = 60 * ((r-g)/d + 4)
	}
	if h < 0 {
		h += 360
	}
	return
}

// ColorPickerStyle draws a saturation and brightness square, a hue
// slider, a hex field and optional swatches. The square and slider also
// respond to the arrow keys.
type ColorPickerStyle struct {
	State    *ColorPicker
	Swatches []color.NRGBA
	Width    unit.Dp
	th       *Theme
}

// ColorPickerOf returns a color picker for c.
func ColorPickerOf(th *Theme, c *ColorPicker, swatches ...color.NRGBA) ColorPickerStyle {
	return ColorPickerStyle{State: c, Swatches: swatches, Width: 280, th: th}
}

func (s ColorPickerStyle) update(gtx layout.Context, sq image.Point, hueW int) {
	c := s.State
	if !c.init {
		c.init = true
		c.hex.SingleLine, c.hex.Submit = true, true
		if !c.set && c.S == 0 && c.V == 0 && c.H == 0 {
			c.H, c.S, c.V = 239, 0.7, 0.9
		}
		c.syncHex()
	}
	for {
		ev, ok := c.sv.Update(gtx.Metric, gtx.Source, gesture.Both)
		if !ok {
			break
		}
		if ev.Kind == pointer.Press || ev.Kind == pointer.Drag {
			c.S = clamp01(ev.Position.X / float32(sq.X))
			c.V = 1 - clamp01(ev.Position.Y/float32(sq.Y))
			c.changed = true
			c.syncHex()
			if ev.Kind == pointer.Press {
				gtx.Execute(key.FocusCmd{Tag: &c.svKey})
			}
		}
	}
	for {
		ev, ok := c.hue.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			break
		}
		if ev.Kind == pointer.Press || ev.Kind == pointer.Drag {
			c.H = clamp01(ev.Position.X/float32(hueW)) * 359.9
			c.changed = true
			c.syncHex()
			if ev.Kind == pointer.Press {
				gtx.Execute(key.FocusCmd{Tag: &c.hueKey})
			}
		}
	}
	arrows := func(tag event.Tag) []event.Filter {
		return []event.Filter{
			key.FocusFilter{Target: tag},
			key.Filter{Focus: tag, Name: key.NameLeftArrow, Optional: key.ModShift},
			key.Filter{Focus: tag, Name: key.NameRightArrow, Optional: key.ModShift},
			key.Filter{Focus: tag, Name: key.NameUpArrow, Optional: key.ModShift},
			key.Filter{Focus: tag, Name: key.NameDownArrow, Optional: key.ModShift},
		}
	}
	for {
		ev, ok := gtx.Event(arrows(&c.svKey)...)
		if !ok {
			break
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			step := float32(0.02)
			if e.Modifiers.Contain(key.ModShift) {
				step = 0.1
			}
			switch e.Name {
			case key.NameLeftArrow:
				c.S = clamp01(c.S - step)
			case key.NameRightArrow:
				c.S = clamp01(c.S + step)
			case key.NameUpArrow:
				c.V = clamp01(c.V + step)
			case key.NameDownArrow:
				c.V = clamp01(c.V - step)
			}
			c.changed = true
			c.syncHex()
		}
	}
	for {
		ev, ok := gtx.Event(arrows(&c.hueKey)...)
		if !ok {
			break
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			step := float32(2)
			if e.Modifiers.Contain(key.ModShift) {
				step = 20
			}
			if e.Name == key.NameLeftArrow || e.Name == key.NameDownArrow {
				step = -step
			}
			c.H = float32(math.Mod(float64(c.H+step+360), 360))
			c.changed = true
			c.syncHex()
		}
	}
	for {
		ev, ok := c.hex.Update(gtx)
		if !ok {
			break
		}
		switch ev.(type) {
		case widget.ChangeEvent, widget.SubmitEvent:
			if col, ok := ParseHex(c.hex.Text()); ok {
				h, sat, v := toHSV(col)
				if sat > 0.001 && v > 0.001 {
					c.H = h
				}
				c.S, c.V = sat, v
				c.changed = true
			}
		}
	}
	if len(c.swatches) < len(s.Swatches) {
		c.swatches = make([]widget.Clickable, len(s.Swatches))
	}
	for i, sw := range s.Swatches {
		if c.swatches[i].Clicked(gtx) {
			c.SetColor(sw)
			c.changed = true
		}
	}
}

// Layout draws the picker.
func (s ColorPickerStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	c := s.State
	w := min(gtx.Constraints.Max.X, gtx.Dp(s.Width))
	sq := image.Pt(w, w*2/3)
	hueH := gtx.Dp(14)
	s.update(gtx, sq, w)
	gtx.Constraints.Max.X = w
	gtx.Constraints.Min.X = min(gtx.Constraints.Min.X, w)
	return Column(gtx, 14,
		func(gtx layout.Context) layout.Dimensions {
			rr := gtx.Dp(th.Radius.Md)
			rect := image.Rectangle{Max: sq}
			cl := rrect(rect, rr).Push(gtx.Ops)
			paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Stop2: f32.Pt(float32(sq.X), 0), Color1: RGB(0xffffff), Color2: hsv(c.H, 1, 1)}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Stop2: f32.Pt(0, float32(sq.Y)), Color1: color.NRGBA{}, Color2: RGB(0x000000)}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			area := clip.Rect(rect).Push(gtx.Ops)
			semantic.DescriptionOp(cmp.Or(th.Strings.SaturationBrightness, EnglishStrings.SaturationBrightness)).Add(gtx.Ops)
			c.sv.Add(gtx.Ops)
			{
				pass := pointer.PassOp{}.Push(gtx.Ops)
				event.Op(gtx.Ops, &c.svKey)
				pass.Pop()
			}
			pointer.CursorCrosshair.Add(gtx.Ops)
			area.Pop()
			cl.Pop()
			strokeRRect(gtx, rect, rr, float32(max(1, gtx.Dp(1))), WithAlpha(sc.Text, 0.08))
			p := image.Pt(int(c.S*float32(sq.X)), int((1-c.V)*float32(sq.Y)))
			s.thumb(gtx, p, gtx.Dp(8), c.Color(), &c.svKey)
			return layout.Dimensions{Size: sq}
		},
		func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(w, hueH)
			rect := image.Rectangle{Max: size}
			cl := rrect(rect, hueH/2).Push(gtx.Ops)
			seg := float32(w) / 6
			for i := 0; i < 6; i++ {
				x0 := float32(i) * seg
				st := clip.Rect{Min: image.Pt(int(x0), 0), Max: image.Pt(int(x0+seg)+1, hueH)}.Push(gtx.Ops)
				paint.LinearGradientOp{Stop1: f32.Pt(x0, 0), Stop2: f32.Pt(x0+seg, 0), Color1: hsv(float32(i)*60, 1, 1), Color2: hsv(float32(i+1)*60-0.01, 1, 1)}.Add(gtx.Ops)
				paint.PaintOp{}.Add(gtx.Ops)
				st.Pop()
			}
			cl.Pop()
			// The touch target is taller than the bar.
			area := clip.Rect(rect.Inset(-gtx.Dp(6))).Push(gtx.Ops)
			semantic.DescriptionOp(cmp.Or(th.Strings.Hue, EnglishStrings.Hue)).Add(gtx.Ops)
			c.hue.Add(gtx.Ops)
			{
				pass := pointer.PassOp{}.Push(gtx.Ops)
				event.Op(gtx.Ops, &c.hueKey)
				pass.Pop()
			}
			pointer.CursorPointer.Add(gtx.Ops)
			area.Pop()
			s.thumb(gtx, image.Pt(int(c.H/360*float32(w)), hueH/2), gtx.Dp(9), hsv(c.H, 1, 1), &c.hueKey)
			return layout.Dimensions{Size: size}
		},
		func(gtx layout.Context) layout.Dimensions {
			return flexRow(gtx, layout.Flex{Alignment: layout.Middle},
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					d := gtx.Dp(40)
					rect := image.Rectangle{Max: image.Pt(d, d)}
					rr := gtx.Dp(th.Radius.Md)
					fillRRect(gtx, rect, rr, c.Color())
					strokeRRect(gtx, rect, rr, float32(max(1, gtx.Dp(1))), WithAlpha(sc.Text, 0.12))
					return layout.Dimensions{Size: rect.Max}
				}),
				layout.Rigid(Gap(10)),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					tf := TextField(th, &c.hex, "", "#4f46e5")
					return tf.Layout(gtx)
				}),
			)
		},
		func(gtx layout.Context) layout.Dimensions {
			if len(s.Swatches) == 0 {
				return layout.Dimensions{}
			}
			if !slices.Equal(c.hexOf, s.Swatches) {
				c.hexes, c.hexOf = c.hexes[:0], append(c.hexOf[:0], s.Swatches...)
				for _, sw := range s.Swatches {
					c.hexes = append(c.hexes, Hex(sw))
				}
			}
			cur := c.Color()
			return WrapFunc(gtx, 10, len(s.Swatches), func(gtx layout.Context, i int) (layout.Dimensions, bool) {
				sw := s.Swatches[i]
				{
					cl := &c.swatches[i]
					return cl.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						semantic.Button.Add(gtx.Ops)
						semantic.DescriptionOp(c.hexes[i]).Add(gtx.Ops)
						st := clickState(gtx, th, cl)
						d := gtx.Dp(th.dense(26))
						ctr := image.Pt(d/2, d/2)
						sel := sw.R == cur.R && sw.G == cur.G && sw.B == cur.B
						r := d/2 - int(float32(gtx.Dp(2))*(1-st.hover))
						if sel {
							// A ring around the current color, inside the
							// swatch because Clickable clips its content.
							fillCircle(gtx, ctr, d/2, sw)
							fillCircle(gtx, ctr, d/2-gtx.Dp(2), sc.Surface)
							r = d/2 - gtx.Dp(4)
						}
						fillCircle(gtx, ctr, r, sw)
						focusRingInside(gtx, th, image.Rectangle{Max: image.Pt(d, d)}, d/2, st.focus)
						return layout.Dimensions{Size: image.Pt(d, d)}
					}), true
				}
			})
		},
	)
}

func (s ColorPickerStyle) thumb(gtx layout.Context, p image.Point, r int, col color.NRGBA, tag event.Tag) {
	th := s.th
	focus := th.AnimateBool(gtx, tag, slotFocus, th.keyFocus(gtx, tag), th.Motion.Fast)
	rect := image.Rectangle{Min: p.Sub(image.Pt(r, r)), Max: p.Add(image.Pt(r, r))}
	Shadow(gtx, th, rect, r, Low)
	fillCircle(gtx, p, r, RGB(0xffffff))
	fillCircle(gtx, p, r-gtx.Dp(3), col)
	focusRing(gtx, th, rect, r, focus)
}

// ColorFieldStyle is a swatch button that opens a color picker in a popup.
type ColorFieldStyle struct {
	State    *ColorField
	Label    string
	Swatches []color.NRGBA
	th       *Theme
}

// ColorField is the state of a color field.
type ColorField struct {
	Picker ColorPicker
	Popup  Popup
	click  widget.Clickable
}

// ColorFieldOf returns a color field.
func ColorFieldOf(th *Theme, c *ColorField, label string, swatches ...color.NRGBA) ColorFieldStyle {
	return ColorFieldStyle{State: c, Label: label, Swatches: swatches, th: th}
}

// Layout draws the field.
func (s ColorFieldStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	c := s.State
	if !c.Picker.init && !c.Picker.set && c.Picker.H == 0 && c.Picker.S == 0 && c.Picker.V == 0 {
		c.Picker.H, c.Picker.S, c.Picker.V = 239, 0.7, 0.9
	}
	if c.click.Clicked(gtx) {
		c.Popup.Toggle()
	}
	return Column(gtx, 6,
		func(gtx layout.Context) layout.Dimensions {
			if s.Label == "" {
				return layout.Dimensions{}
			}
			return Text(th, LabelText, s.Label).Muted().Layout(gtx)
		},
		func(gtx layout.Context) layout.Dimensions {
			d := c.click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				semantic.Button.Add(gtx.Ops)
				st := clickState(gtx, th, &c.click)
				h := gtx.Dp(th.dense(40))
				w := gtx.Constraints.Max.X
				rect := image.Rectangle{Max: image.Pt(w, h)}
				rr := gtx.Dp(th.Radius.Md)
				fillRRect(gtx, rect, rr, sc.Surface)
				strokeRRect(gtx, rect, rr, float32(max(1, gtx.Dp(1))), Mix(sc.BorderStrong, sc.Primary.Base, th.AnimateBool(gtx, &c.Popup, slotExtra, c.Popup.IsOpen(), th.Motion.Fast)))
				fillRRect(gtx, rect, rr, stateOverlay(sc.Text, st.hover*0.6, st.press))
				sw := h - gtx.Dp(14)
				sx := startX(gtx, w, gtx.Dp(7), sw)
				fillRRect(gtx, image.Rect(sx, gtx.Dp(7), sx+sw, gtx.Dp(7)+sw), gtx.Dp(th.Radius.Sm), c.Picker.Color())
				l := Text(th, Body, strings.ToUpper(Hex(c.Picker.Color())))
				lg := gtx
				lg.Constraints = layout.Constraints{Max: image.Pt(max(0, w-gtx.Dp(28)-sw), h)}
				m := op.Record(gtx.Ops)
				ld := l.Layout(lg)
				call := m.Stop()
				o := opOffset(gtx, image.Pt(startX(gtx, w, gtx.Dp(14)+sw, ld.Size.X), (h-gtx.Dp(21))/2))
				call.Add(gtx.Ops)
				o.Pop()
				focusRingInside(gtx, th, rect, rr, st.focus)
				return layout.Dimensions{Size: rect.Max}
			})
			th.layoutPopup(gtx, &c.Popup, d.Size, popupPlacement{Gap: 6}, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(14).Layout(gtx, ColorPickerOf(th, &c.Picker, s.Swatches...).Layout)
			})
			return d
		},
	)
}
