// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"

	"gioui.org/gesture"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

// TextFieldStyle draws a labeled, bordered text input over widget.Editor.
type TextFieldStyle struct {
	Editor      *widget.Editor
	Label       string
	Placeholder string
	// Helper is shown below the field.
	Helper string
	// Error replaces Helper and colors the field when not empty.
	Error   string
	Leading *widget.Icon
	// Trailing is drawn at the end of the field, for example an
	// IconButton that clears it.
	Trailing layout.Widget
	th       *Theme
}

// TextField returns a text field bound to e.
func TextField(th *Theme, e *widget.Editor, label, placeholder string) TextFieldStyle {
	return TextFieldStyle{Editor: e, Label: label, Placeholder: placeholder, th: th}
}

// Layout draws the field across the available width.
func (t TextFieldStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := t.th
	return Column(gtx, 6,
		func(gtx layout.Context) layout.Dimensions {
			if t.Label == "" {
				return layout.Dimensions{}
			}
			return Text(th, LabelText, t.Label).Muted().Layout(gtx)
		},
		t.box,
		func(gtx layout.Context) layout.Dimensions {
			switch {
			case t.Error != "":
				return Text(th, Caption, t.Error).WithColor(th.Scheme.Danger.Base).Layout(gtx)
			case t.Helper != "":
				return Text(th, Caption, t.Helper).Layout(gtx)
			}
			return layout.Dimensions{}
		},
	)
}

func (t TextFieldStyle) box(gtx layout.Context) layout.Dimensions {
	th := t.th
	sc := &th.Scheme
	e := t.Editor
	en := gtx.Enabled()
	g := th.gestures(gtx, e)
	for {
		ev, ok := g.click.Update(gtx.Source)
		if !ok {
			break
		}
		if ev.Kind == gesture.KindPress && en {
			gtx.Execute(key.FocusCmd{Tag: e})
		}
	}
	focused := th.editorFocus(gtx, e)
	hoverOn := g.hovered
	hover := th.AnimateBool(gtx, e, slotHover, en && hoverOn, th.Motion.Fast)
	focus := th.AnimateBool(gtx, e, slotFocus, en && focused, th.Motion.Fast)

	padX, padY := gtx.Dp(12), gtx.Dp(9)
	minH := gtx.Dp(40)
	if !e.SingleLine {
		minH = gtx.Dp(96)
	}
	width := gtx.Constraints.Max.X

	// Content: leading icon, editor, trailing widget.
	m := op.Record(gtx.Ops)
	cgtx := gtx
	cgtx.Constraints = layout.Constraints{
		Min: image.Pt(width-2*padX, 0),
		Max: image.Pt(width-2*padX, gtx.Constraints.Max.Y),
	}
	cdims := flexRow(cgtx, layout.Flex{Alignment: layout.Middle},
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			w := iconWidget(t.Leading, 18, sc.TextSubtle)
			if w == nil {
				return layout.Dimensions{}
			}
			return startInset(gtx, layout.Inset{Right: 8}).Layout(gtx, w)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return t.editor(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if t.Trailing == nil {
				return layout.Dimensions{}
			}
			return startInset(gtx, layout.Inset{Left: 8}).Layout(gtx, t.Trailing)
		}),
	)
	content := m.Stop()

	h := max(cdims.Size.Y+2*padY, minH)
	size := image.Pt(width, h)
	rect := image.Rectangle{Max: size}
	rr := gtx.Dp(th.Radius.Md)

	border := Mix(sc.Border, sc.BorderStrong, hover)
	accent := sc.Primary.Base
	if t.Error != "" {
		border = sc.Danger.Base
		accent = sc.Danger.Base
	}
	border = Mix(border, accent, focus)
	bg := sc.Surface
	if !en {
		bg, border = sc.SurfaceSunken, sc.Border
	}
	// Soft halo while focused.
	if focus > 0 {
		halo := gtx.Dp(3)
		fillRRect(gtx, rect.Inset(-halo), rr+halo, WithAlpha(accent, 0.18*focus))
	}
	fillRRect(gtx, rect, rr, bg)
	strokeRRect(gtx, rect, rr, float32(gtx.Dp(1))+float32(gtx.Dp(0.5))*focus, border)

	// Clicking anywhere in the box focuses the editor.
	area := clip.Rect(rect).Push(gtx.Ops)
	pointer.CursorText.Add(gtx.Ops)
	g.click.Add(gtx.Ops)
	area.Pop()

	y := padY
	if e.SingleLine {
		y = (h - cdims.Size.Y) / 2
	}
	off := op.Offset(image.Pt(padX, y)).Push(gtx.Ops)
	content.Add(gtx.Ops)
	off.Pop()
	th.trackHover(gtx, e, size)
	return layout.Dimensions{Size: size}
}

func (t TextFieldStyle) editor(gtx layout.Context) layout.Dimensions {
	th := t.th
	sc := &th.Scheme
	e := t.Editor
	spec := th.Type[Body]
	f := th.font(spec.Weight)
	textCol := sc.Text
	if !gtx.Enabled() {
		textCol = sc.TextDisabled
	}
	lh := float32(1.4)
	hint := op.Record(gtx.Ops)
	hdims := widget.Label{MaxLines: maxLines(e), LineHeightScale: lh}.Layout(gtx, th.Shaper, f, spec.Size, t.Placeholder, colorMacro(gtx, sc.TextSubtle))
	hintCall := hint.Stop()
	gtx.Constraints.Min.Y = max(gtx.Constraints.Min.Y, hdims.Size.Y)
	gtx.Constraints.Min.X = max(gtx.Constraints.Min.X, hdims.Size.X)
	e.LineHeightScale = lh
	dims := e.Layout(gtx, th.Shaper, f, spec.Size, colorMacro(gtx, textCol), colorMacro(gtx, WithAlpha(sc.Primary.Base, 0.28)))
	if e.Len() == 0 {
		hintCall.Add(gtx.Ops)
	}
	return dims
}

func maxLines(e *widget.Editor) int {
	if e.SingleLine {
		return 1
	}
	return 0
}
