// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"sync"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// ButtonKind selects the emphasis of a button.
type ButtonKind uint8

const (
	// Primary is a filled accent button for the main action.
	Primary ButtonKind = iota
	// Secondary is a tinted, lower-emphasis button.
	Secondary
	// Outline is a bordered neutral button.
	Outline
	// Ghost has no background until hovered.
	Ghost
	// Destructive is a filled button for dangerous actions.
	Destructive
)

// ControlSize selects the size of buttons and other controls.
type ControlSize uint8

// Control sizes; Medium is the default.
const (
	Medium ControlSize = iota
	Small
	Large
)

type sizeSpec struct {
	height, padX, icon, gap unit.Dp
	text                    unit.Sp
}

func (s ControlSize) spec() sizeSpec {
	switch s {
	case Small:
		return sizeSpec{height: 30, padX: 12, icon: 16, gap: 6, text: 13}
	case Large:
		return sizeSpec{height: 46, padX: 20, icon: 20, gap: 8, text: 15}
	}
	return sizeSpec{height: 38, padX: 16, icon: 18, gap: 8, text: 14}
}

// ButtonStyle draws a text button with an optional icon.
type ButtonStyle struct {
	Text      string
	Kind      ButtonKind
	Size      ControlSize
	Icon      *widget.Icon
	TrailIcon *widget.Icon
	// FullWidth stretches the button to the available width.
	FullWidth bool
	// Loading replaces the leading icon with a spinner. The button keeps
	// its focus but takes no clicks, so nothing is submitted twice.
	Loading   bool
	Clickable *widget.Clickable
	th        *Theme

	// Used by composite buttons.
	selected  float32   // tints the button as selected
	iconOnly  bool      // draws glyph instead of text
	glyph     GlyphKind // glyph of an icon-only segment
	glyphTurn float32   // rotation of glyph, in turns
	name      string    // screen reader name of an icon-only segment
}

// Button returns a primary button.
func Button(th *Theme, c *widget.Clickable, txt string) ButtonStyle {
	return ButtonStyle{Text: txt, Kind: Primary, Clickable: c, th: th}
}

// SecondaryButton returns a tinted button.
func SecondaryButton(th *Theme, c *widget.Clickable, txt string) ButtonStyle {
	b := Button(th, c, txt)
	b.Kind = Secondary
	return b
}

// OutlineButton returns a bordered button.
func OutlineButton(th *Theme, c *widget.Clickable, txt string) ButtonStyle {
	b := Button(th, c, txt)
	b.Kind = Outline
	return b
}

// GhostButton returns a button without background.
func GhostButton(th *Theme, c *widget.Clickable, txt string) ButtonStyle {
	b := Button(th, c, txt)
	b.Kind = Ghost
	return b
}

// DangerButton returns a filled button for destructive actions.
func DangerButton(th *Theme, c *widget.Clickable, txt string) ButtonStyle {
	b := Button(th, c, txt)
	b.Kind = Destructive
	return b
}

// WithIcon returns b with a leading icon.
func (b ButtonStyle) WithIcon(ic *widget.Icon) ButtonStyle { b.Icon = ic; return b }

// WithSize returns b with the given size.
func (b ButtonStyle) WithSize(s ControlSize) ButtonStyle { b.Size = s; return b }

type buttonColors struct {
	bg, fg, border color.NRGBA
}

func kindColors(th *Theme, k ButtonKind, enabled bool) buttonColors {
	s := &th.Scheme
	var c buttonColors
	switch k {
	case Primary:
		c = buttonColors{bg: s.Primary.Base, fg: s.Primary.On}
	case Secondary:
		c = buttonColors{bg: s.Primary.Soft, fg: s.Primary.OnSoft}
	case Outline:
		c = buttonColors{bg: s.Surface, fg: s.Text, border: s.BorderStrong}
	case Ghost:
		c = buttonColors{fg: s.Text}
	case Destructive:
		c = buttonColors{bg: s.Danger.Base, fg: s.Danger.On}
	}
	if !enabled {
		c.fg = s.TextDisabled
		if c.bg.A != 0 {
			c.bg = s.SurfaceSunken
		}
		if c.border.A != 0 {
			c.border = s.Border
		}
	}
	return c
}

// interaction holds the eased hover, press and focus states of a control.
type interaction struct {
	hover, press, focus float32
}

func clickState(gtx layout.Context, th *Theme, c *widget.Clickable) interaction {
	en := gtx.Enabled()
	th.noteClickable(c)
	return interaction{
		hover: th.AnimateBool(gtx, c, slotHover, en && c.Hovered(), th.Motion.Fast),
		press: th.AnimateBool(gtx, c, slotPress, en && c.Pressed(), 90*time.Millisecond),
		focus: th.AnimateBool(gtx, c, slotFocus, en && th.keyFocus(gtx, c), th.Motion.Fast),
	}
}

// pressScale shrinks content slightly while pressed, around its center.
func pressScale(gtx layout.Context, size image.Point, press float32) op.TransformStack {
	s := 1 - 0.035*press
	c := f32.Pt(float32(size.X)/2, float32(size.Y)/2)
	return op.Affine(f32.Affine2D{}.Scale(c, f32.Pt(s, s))).Push(gtx.Ops)
}

// Layout draws the button and handles its input.
func (b ButtonStyle) Layout(gtx layout.Context) layout.Dimensions {
	radius := b.th.Radius.Md
	if b.Size == Small {
		radius = b.th.Radius.Sm
	}
	return b.layoutCorners(gtx, uniform(gtx.Dp(radius)))
}

// loadingKey stands in for a Clickable while its button is loading: it
// holds the focus and absorbs clicks.
type loadingKey struct{ c *widget.Clickable }

func (b ButtonStyle) layoutCorners(gtx layout.Context, k corners) layout.Dimensions {
	tag := loadingKey{b.Clickable}
	if b.Loading {
		return b.layoutLoading(gtx, k, tag)
	}
	if gtx.Focused(tag) {
		gtx.Execute(key.FocusCmd{Tag: b.Clickable})
	}
	return b.Clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return b.draw(gtx, k, clickState(gtx, b.th, b.Clickable))
	})
}

// layoutLoading draws the button without its Clickable, which would report
// clicks to the app even if it was disabled.
func (b ButtonStyle) layoutLoading(gtx layout.Context, k corners, tag loadingKey) layout.Dimensions {
	th := b.th
	for {
		if _, ok := gtx.Event(key.FocusFilter{Target: tag}); !ok {
			break
		}
	}
	if gtx.Focused(b.Clickable) {
		gtx.Execute(key.FocusCmd{Tag: tag})
	}
	m := op.Record(gtx.Ops)
	d := b.draw(gtx, k, interaction{
		focus: th.AnimateBool(gtx, b.Clickable, slotFocus, gtx.Enabled() && th.keyFocus(gtx, tag), th.Motion.Fast),
	})
	call := m.Stop()
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	semantic.EnabledOp(false).Add(gtx.Ops)
	event.Op(gtx.Ops, tag)
	call.Add(gtx.Ops)
	return d
}

func (b ButtonStyle) draw(gtx layout.Context, k corners, st interaction) layout.Dimensions {
	th := b.th
	spec := b.Size.spec()
	spec.height = b.th.dense(spec.height)
	semantic.Button.Add(gtx.Ops)
	if name := cmp.Or(b.Text, b.name); name != "" {
		semantic.LabelOp(name).Add(gtx.Ops)
	}
	col := kindColors(th, b.Kind, gtx.Enabled())
	if b.selected > 0 && gtx.Enabled() {
		sc := &th.Scheme
		col.bg = Mix(col.bg, sc.Primary.Soft, b.selected)
		col.fg = Mix(col.fg, sc.Primary.OnSoft, b.selected)
		col.border = Mix(col.border, WithAlpha(sc.Primary.Base, 0.35), b.selected)
	}

	// Measure the content.
	cgtx := gtx
	cgtx.Constraints.Min = image.Point{}
	m := op.Record(gtx.Ops)
	var cdims layout.Dimensions
	if b.iconOnly {
		is := gtx.Dp(spec.icon)
		c := f32.Pt(float32(is)/2, float32(is)/2)
		tr := op.Affine(f32.Affine2D{}.Rotate(c, b.glyphTurn*2*math.Pi)).Push(gtx.Ops)
		drawGlyph(cgtx, b.glyph, float32(is), col.fg)
		tr.Pop()
		cdims = layout.Dimensions{Size: image.Pt(is, is)}
	} else {
		cdims = b.content(cgtx, spec, col)
	}
	content := m.Stop()

	padX := gtx.Dp(spec.padX)
	if b.iconOnly {
		padX = gtx.Dp(spec.padX) * 2 / 3
	}
	size := image.Pt(cdims.Size.X+2*padX, gtx.Dp(spec.height))
	if b.FullWidth {
		size.X = gtx.Constraints.Max.X
	}
	size.X = max(size.X, gtx.Constraints.Min.X)
	size.Y = max(size.Y, gtx.Constraints.Min.Y)
	rect := image.Rectangle{Max: size}
	rr := k.nw

	t := pressScale(gtx, size, st.press)
	ck := chromeKey{
		kind: chromeButton, rect: rect, corners: k, fill: col.bg,
		overlay: stateOverlay(overlayBase(th, b.Kind, col.fg), st.hover, st.press),
		border:  col.border, width: float32(gtx.Dp(1)),
	}
	if (b.Kind == Primary || b.Kind == Destructive) && gtx.Enabled() {
		ck.elev = unit.Dp(1.5 * (1 - st.press))
	}
	th.chrome(gtx, ck, func(gtx layout.Context) {
		Shadow(gtx, th, ck.rect, rr, ck.elev)
		fillCorners(gtx, ck.rect, ck.corners, ck.fill)
		fillCorners(gtx, ck.rect, ck.corners, ck.overlay)
		strokeCorners(gtx, ck.rect, ck.corners, ck.width, ck.border)
	})
	off := op.Offset(image.Pt((size.X-cdims.Size.X)/2, (size.Y-cdims.Size.Y)/2)).Push(gtx.Ops)
	content.Add(gtx.Ops)
	off.Pop()
	t.Pop()
	focusRingInside(gtx, th, rect, rr, st.focus)
	return layout.Dimensions{Size: size, Baseline: (size.Y-cdims.Size.Y)/2 + cdims.Baseline}
}

// overlayBase picks the tint for hover states: content color on filled
// buttons, the neutral text color elsewhere.
func overlayBase(th *Theme, k ButtonKind, fg color.NRGBA) color.NRGBA {
	switch k {
	case Outline, Ghost:
		return th.Scheme.Text
	}
	return fg
}

func (b ButtonStyle) leading(spec sizeSpec, c color.NRGBA) layout.Widget {
	if b.Loading {
		return func(gtx layout.Context) layout.Dimensions {
			s := Spinner(b.th)
			s.Size = spec.icon
			s.Color = c
			return s.Layout(gtx)
		}
	}
	return iconWidget(b.Icon, spec.icon, c)
}

func (b ButtonStyle) trailing(spec sizeSpec, c color.NRGBA) layout.Widget {
	return iconWidget(b.TrailIcon, spec.icon, c)
}

func iconWidget(ic *widget.Icon, size unit.Dp, c color.NRGBA) layout.Widget {
	if ic == nil {
		return nil
	}
	return func(gtx layout.Context) layout.Dimensions {
		s := gtx.Dp(size)
		gtx.Constraints = layout.Exact(image.Pt(s, s))
		return iconCopy(ic, s, c).Layout(gtx, c)
	}
}

// widget.Icon keeps one rasterized image, for the last size and color it
// was drawn with. An icon drawn at two sizes or in two colors in the same
// frame, such as one icon on several buttons, is rasterized again every
// frame. iconCopy keeps a copy of the icon for each size and color, so
// each image is rasterized once.
type iconKey struct {
	ic   *widget.Icon
	size int
	col  color.NRGBA
}

var iconCache struct {
	sync.Mutex
	m map[iconKey]*widget.Icon
}

func iconCopy(ic *widget.Icon, size int, col color.NRGBA) *widget.Icon {
	k := iconKey{ic, size, col}
	iconCache.Lock()
	defer iconCache.Unlock()
	if c, ok := iconCache.m[k]; ok {
		return c
	}
	if iconCache.m == nil || len(iconCache.m) > 512 {
		// Colors that animate create many entries; start over rather
		// than grow without bound.
		iconCache.m = make(map[iconKey]*widget.Icon)
	}
	c := new(widget.Icon)
	*c = *ic
	// Rasterize now, under the lock. Later calls to Layout only read the
	// image, so windows on different goroutines can share it.
	c.Layout(layout.Context{Ops: new(op.Ops), Constraints: layout.Exact(image.Pt(size, size))}, col)
	iconCache.m[k] = c
	return c
}

// IconButtonStyle is a square button showing only an icon.
type IconButtonStyle struct {
	Icon *widget.Icon
	Kind ButtonKind
	Size ControlSize
	// Round makes the button a circle.
	Round bool
	// Description is announced by screen readers.
	Description string
	Clickable   *widget.Clickable
	th          *Theme
}

// IconButton returns a ghost icon button.
func IconButton(th *Theme, c *widget.Clickable, ic *widget.Icon, description string) IconButtonStyle {
	return IconButtonStyle{Icon: ic, Kind: Ghost, Clickable: c, Description: description, th: th}
}

// Layout draws the icon button.
func (b IconButtonStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := b.th
	spec := b.Size.spec()
	spec.height = b.th.dense(spec.height)
	return b.Clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		if b.Description != "" {
			semantic.DescriptionOp(b.Description).Add(gtx.Ops)
		}
		st := clickState(gtx, th, b.Clickable)
		col := kindColors(th, b.Kind, gtx.Enabled())
		s := gtx.Dp(spec.height)
		size := image.Pt(s, s)
		rect := image.Rectangle{Max: size}
		rr := gtx.Dp(th.Radius.Md)
		if b.Round {
			rr = s / 2
		}
		t := pressScale(gtx, size, st.press)
		fillRRect(gtx, rect, rr, col.bg)
		fillRRect(gtx, rect, rr, stateOverlay(overlayBase(th, b.Kind, col.fg), st.hover, st.press))
		strokeRRect(gtx, rect, rr, float32(gtx.Dp(1)), col.border)
		is := gtx.Dp(spec.icon)
		off := op.Offset(image.Pt((s-is)/2, (s-is)/2)).Push(gtx.Ops)
		if w := iconWidget(b.Icon, spec.icon, col.fg); w != nil {
			w(gtx)
		}
		off.Pop()
		t.Pop()
		focusRingInside(gtx, th, rect, rr, st.focus)
		return layout.Dimensions{Size: size}
	})
}

func (b ButtonStyle) content(gtx layout.Context, spec sizeSpec, col buttonColors) layout.Dimensions {
	th := b.th
	return Row(gtx, layout.Middle, spec.gap,
		b.leading(spec, col.fg),
		func(gtx layout.Context) layout.Dimensions {
			l := Text(th, LabelText, b.Text)
			l.Size = spec.text
			l.Weight = th.Type[LabelText].Weight
			l.MaxLines = 1
			l.Color = col.fg
			return l.layoutColor(gtx, col.fg)
		},
		b.trailing(spec, col.fg),
	)
}
