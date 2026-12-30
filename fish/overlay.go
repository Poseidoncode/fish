// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// Modal is the state of a dialog.
type Modal struct {
	// Persistent dialogs ignore clicks outside and the Escape and Back
	// keys.
	Persistent bool

	visible bool
	scrim   gesture.Click
	panel   int // event tag for the panel
	closing int // event tag that covers the panel while it fades out
	actions int // height of the actions in the last frame
}

// Show opens the dialog.
func (m *Modal) Show() { m.visible = true }

// Hide closes the dialog.
func (m *Modal) Hide() { m.visible = false }

// Visible reports whether the dialog is open.
func (m *Modal) Visible() bool { return m.visible }

func (m *Modal) update(gtx layout.Context, th *Theme) {
	th.updateModal(gtx, m, &m.visible, m.Persistent, &m.scrim)
}

// updateModal closes the modal overlay id on Escape and on clicks on its
// backdrop.
func (th *Theme) updateModal(gtx layout.Context, id event.Tag, visible *bool, persistent bool, scrim *gesture.Click) {
	dismiss := false
	for {
		ev, ok := scrim.Update(gtx.Source)
		if !ok {
			break
		}
		if ev.Kind == gesture.KindClick {
			dismiss = true
		}
	}
	if *visible {
		th.overlayOpen(gtx, id, true)
		if th.overlayEscape(gtx, id, persistent) || dismiss && !persistent {
			*visible = false
		}
	}
	if !*visible {
		th.overlayClosed(gtx, id)
	}
}

// scrim dims the window behind the modal overlay id, blocks the pointer
// and, while the overlay is open, puts id in the focus order.
func (th *Theme) scrim(gtx layout.Context, id event.Tag, t float32, visible bool, click *gesture.Click) {
	defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, WithAlpha(th.Scheme.Scrim, t))
	if visible {
		click.Add(gtx.Ops)
		event.Op(gtx.Ops, id)
	}
}

// DialogStyle draws a centered dialog over a dimmed backdrop.
type DialogStyle struct {
	Modal   *Modal
	Title   string
	Message string
	// Width is the preferred width; narrow windows shrink it.
	Width unit.Dp
	th    *Theme
}

// Dialog returns a dialog for m.
func Dialog(th *Theme, m *Modal, title, message string) DialogStyle {
	return DialogStyle{Modal: m, Title: title, Message: message, Width: 420, th: th}
}

// Layout draws the dialog over the whole area offered by gtx, so call it
// last, above the rest of the window. content may be nil; actions are laid
// out in a row at the bottom right.
func (d DialogStyle) Layout(gtx layout.Context, content layout.Widget, actions ...layout.Widget) layout.Dimensions {
	th := d.th
	m := d.Modal
	m.update(gtx, th)
	t := th.AnimateBool(gtx, m, slotOpen, m.visible, th.Motion.Normal)
	full := gtx.Constraints.Max
	if t <= 0 && !m.visible {
		return layout.Dimensions{}
	}
	sc := &th.Scheme
	// Backdrop catches clicks outside the panel and blocks the content.
	th.scrim(gtx, m, t, m.visible, &m.scrim)

	pad := gtx.Dp(S6)
	w := min(gtx.Dp(d.Width), full.X-gtx.Dp(S8))
	pg := gtx
	pg.Constraints = layout.Constraints{Min: image.Pt(w-2*pad, 0), Max: image.Pt(w-2*pad, full.Y-2*pad)}
	rec := op.Record(gtx.Ops)
	parts := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			if d.Title == "" {
				return layout.Dimensions{}
			}
			return Text(th, Heading, d.Title).Layout(gtx)
		},
		func(gtx layout.Context) layout.Dimensions {
			if d.Message == "" {
				return layout.Dimensions{}
			}
			return Text(th, Body, d.Message).Muted().Layout(gtx)
		},
		content,
	}
	dims := th.modalContent(pg, m, func(gtx layout.Context) layout.Dimensions {
		if len(actions) == 0 {
			return Column(gtx, S4, parts...)
		}
		// Keep room for the actions, so that tall content scrolls or is
		// cut off instead of pushing them out. They come last in the focus
		// order, so their height is known only from the last frame; start
		// with the height of a button.
		if m.actions == 0 {
			m.actions = gtx.Dp(th.dense(Medium.spec().height))
		}
		gap := gtx.Dp(S4)
		bg := gtx
		bg.Constraints.Max.Y = max(0, gtx.Constraints.Max.Y-m.actions-gap)
		body := Column(bg, S4, parts...)
		y := body.Size.Y
		if y > 0 {
			y += gap
		}
		st := opOffset(gtx, image.Pt(0, y))
		end := layout.E
		if isRTL(gtx) {
			end = layout.W
		}
		ad := end.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return Row(gtx, layout.Middle, S2, actions...)
		})
		st.Pop()
		if ad.Size.Y != m.actions {
			m.actions = ad.Size.Y
			th.invalidate(gtx, op.InvalidateCmd{})
		}
		return layout.Dimensions{Size: image.Pt(max(body.Size.X, ad.Size.X), y+ad.Size.Y)}
	})
	call := rec.Stop()
	size := image.Pt(w, dims.Size.Y+2*pad)
	pos := image.Pt((full.X-size.X)/2, (full.Y-size.Y)*2/5)
	rect := image.Rectangle{Max: size}
	rr := gtx.Dp(th.Radius.XL)

	defer op.Offset(pos).Push(gtx.Ops).Pop()
	s := 0.96 + 0.04*t
	c := f32.Pt(float32(size.X)/2, float32(size.Y)/2)
	tr := f32.Affine2D{}.Scale(c, f32.Pt(s, s)).Offset(f32.Pt(0, (1-t)*float32(gtx.Dp(10))))
	defer op.Affine(tr).Push(gtx.Ops).Pop()
	defer paint.PushOpacity(gtx.Ops, t).Pop()
	Shadow(gtx, th, rect, rr, High)
	fillRRect(gtx, rect, rr, sc.SurfaceRaised)
	strokeRRect(gtx, rect, rr, float32(gtx.Dp(1)), WithAlpha(sc.Border, 0.8))
	// The panel absorbs clicks so they do not reach the backdrop.
	area := clip.Rect(rect).Push(gtx.Ops)
	event.Op(gtx.Ops, &m.panel)
	pointer.CursorDefault.Add(gtx.Ops)
	area.Pop()
	off := opOffset(gtx, image.Pt(pad, pad))
	call.Add(gtx.Ops)
	off.Pop()
	if !m.visible {
		blockInput(gtx, rect, &m.closing)
	}
	return layout.Dimensions{Size: full}
}

// TooltipStyle shows a short label when the pointer rests on a widget.
type TooltipStyle struct {
	Text  string
	Delay time.Duration
	th    *Theme
	id    any
}

// Tooltip returns a tooltip. id identifies the anchor across frames,
// typically its widget state pointer.
func Tooltip(th *Theme, id any, txt string) TooltipStyle {
	return TooltipStyle{Text: txt, Delay: 450 * time.Millisecond, th: th, id: id}
}

type tooltipID struct{ id any }

// Layout draws w and, after the pointer has rested on it for Delay, the
// tooltip centered above it, on top of everything drawn later.
func (t TooltipStyle) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	th := t.th
	dims := w(gtx)
	key := th.tooltips.get(gtx.Now, tooltipID{t.id})
	hovered, since := th.trackHover(gtx, key, dims.Size)
	show := false
	if hovered {
		if gtx.Now.Sub(since) >= t.Delay {
			show = true
		} else {
			t.th.invalidate(gtx, op.InvalidateCmd{At: since.Add(t.Delay)})
		}
	}
	a := th.AnimateBool(gtx, key, slotOpen, show, th.Motion.Fast)
	if a <= 0 {
		return dims
	}
	sc := &th.Scheme
	m := op.Record(gtx.Ops)
	padX, padY := gtx.Dp(10), gtx.Dp(6)
	lg := gtx
	lg.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(260), gtx.Dp(200))}
	ld := Text(th, Caption, t.Text).layoutColor(lg, sc.OnInverse)
	lcall := m.Stop()
	size := ld.Size.Add(image.Pt(2*padX, 2*padY))
	gap := gtx.Dp(8)
	pos := image.Pt((dims.Size.X-size.X)/2, -size.Y-gap+int((1-a)*float32(gtx.Dp(4))))

	m = op.Record(gtx.Ops)
	op.Offset(pos).Add(gtx.Ops)
	opacity := paint.PushOpacity(gtx.Ops, a)
	rect := image.Rectangle{Max: size}
	rr := gtx.Dp(th.Radius.Sm)
	Shadow(gtx, th, rect, rr, Low)
	fillRRect(gtx, rect, rr, sc.Inverse)
	off := opOffset(gtx, image.Pt(padX, padY))
	lcall.Add(gtx.Ops)
	off.Pop()
	opacity.Pop()
	deferOps(gtx, m.Stop())
	return dims
}

// RichTooltipStyle is a tooltip with a title, a longer message and an
// optional action. It stays open while the pointer is over it.
type RichTooltipStyle struct {
	Title  string
	Body   string
	Action string
	// ActionClick receives clicks on the action button.
	ActionClick *widget.Clickable
	Width       unit.Dp
	Delay       time.Duration
	th          *Theme
	id          any
}

type richPanelID struct{ id any }

// RichTooltip returns a rich tooltip anchored to the widget identified by
// id.
func RichTooltip(th *Theme, id any, title, body string) RichTooltipStyle {
	return RichTooltipStyle{Title: title, Body: body, Width: 300, Delay: 450 * time.Millisecond, th: th, id: id}
}

// Layout draws w and, after the pointer has rested on it, the tooltip
// below it.
func (t RichTooltipStyle) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	th := t.th
	sc := &th.Scheme
	dims := w(gtx)
	key := th.tooltips.get(gtx.Now, tooltipID{t.id})
	pkey := th.richKeys.get(gtx.Now, richPanelID{t.id})
	hovered, since := th.trackHover(gtx, key, dims.Size)
	pg := th.gestures(gtx, pkey)
	const linger = 300 * time.Millisecond
	open := false
	switch {
	case pg.hovered:
		open = true
	case hovered && gtx.Now.Sub(since) >= t.Delay:
		open = true
	case hovered:
		t.th.invalidate(gtx, op.InvalidateCmd{At: since.Add(t.Delay)})
	case gtx.Now.Sub(since) < linger && th.anims.m[animKey{key, slotOpen}] != nil && th.anims.m[animKey{key, slotOpen}].to == 1:
		// Linger briefly so the pointer can travel onto the tooltip.
		open = true
		t.th.invalidate(gtx, op.InvalidateCmd{At: since.Add(linger)})
	}
	a := th.AnimateBool(gtx, key, slotOpen, open, th.Motion.Fast)
	if a <= 0 {
		return dims
	}
	pad := gtx.Dp(14)
	width := gtx.Dp(t.Width)
	cg := gtx
	cg.Constraints = layout.Constraints{Min: image.Pt(width-2*pad, 0), Max: image.Pt(width-2*pad, gtx.Dp(400))}
	rec := op.Record(gtx.Ops)
	cd := Column(cg, S2,
		func(gtx layout.Context) layout.Dimensions {
			if t.Title == "" {
				return layout.Dimensions{}
			}
			return Text(th, BodyStrong, t.Title).Layout(gtx)
		},
		Text(th, Body, t.Body).Muted().Layout,
		func(gtx layout.Context) layout.Dimensions {
			if t.Action == "" || t.ActionClick == nil {
				return layout.Dimensions{}
			}
			gtx.Constraints.Min = image.Point{}
			return layout.Inset{Top: 2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				b := GhostButton(th, t.ActionClick, t.Action)
				b.Size = Small
				b.selected = 1
				return b.Layout(gtx)
			})
		},
	)
	content := rec.Stop()
	size := cd.Size.Add(image.Pt(2*pad, 2*pad))
	m := op.Record(gtx.Ops)
	op.Offset(image.Pt(startX(gtx, dims.Size.X, 0, size.X), dims.Size.Y+gtx.Dp(8)-int((1-a)*float32(gtx.Dp(4))))).Add(gtx.Ops)
	opacity := paint.PushOpacity(gtx.Ops, a)
	rect := image.Rectangle{Max: size}
	rr := gtx.Dp(th.Radius.Lg)
	Shadow(gtx, th, rect, rr, Mid)
	fillRRect(gtx, rect, rr, sc.SurfaceRaised)
	strokeRRect(gtx, rect, rr, float32(gtx.Dp(1)), sc.Border)
	area := clip.Rect(rect).Push(gtx.Ops)
	event.Op(gtx.Ops, pkey)
	area.Pop()
	o := op.Offset(image.Pt(pad, pad)).Push(gtx.Ops)
	content.Add(gtx.Ops)
	o.Pop()
	th.trackHover(gtx, pkey, size)
	opacity.Pop()
	deferOps(gtx, m.Stop())
	return dims
}
