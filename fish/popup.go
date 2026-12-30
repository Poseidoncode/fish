// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
)

// Popup is the state of a floating surface anchored to a widget, such as a
// menu or a picker. A click outside it, Escape or Back closes it.
type Popup struct {
	open    bool
	outside gesture.Click
	panel   int // event tag that absorbs clicks on the panel
	closing int // event tag that covers the panel while it fades out
	// Where the pointer was when the popup opened, in window
	// coordinates; used to keep the popup inside the window.
	at      f32.Point
	wasOpen bool
}

// Open shows the popup.
func (p *Popup) Open() { p.open = true }

// Close hides the popup.
func (p *Popup) Close() { p.open = false }

// Toggle opens a closed popup and closes an open one.
func (p *Popup) Toggle() { p.open = !p.open }

// IsOpen reports whether the popup is shown.
func (p *Popup) IsOpen() bool { return p.open }

func (p *Popup) update(gtx layout.Context, th *Theme) {
	for {
		ev, ok := p.outside.Update(gtx.Source)
		if !ok {
			break
		}
		if ev.Kind == gesture.KindPress {
			p.open = false
		}
	}
	if p.open {
		th.overlayOpen(gtx, p, false)
		if th.overlayEscape(gtx, p, false) {
			p.open = false
		}
	}
	if !p.open {
		th.overlayClosed(gtx, p)
	}
}

// popupPlacement says where a popup goes relative to its anchor.
type popupPlacement struct {
	// Above places the popup above the anchor instead of below.
	Above bool
	// AlignEnd aligns the popup's right edge with the anchor's, or the
	// left edges in right-to-left layouts.
	AlignEnd bool
	// MatchWidth makes the popup at least as wide as the anchor.
	MatchWidth bool
	// Scroll says that the content scrolls when it is too tall, so the
	// popup can shrink to the space next to the anchor.
	Scroll bool
	// LiveAnchor lets clicks through to the anchor while the popup is
	// open, for text fields with suggestions.
	LiveAnchor bool
	// Fixed places the popup at Pos, relative to the anchor's origin. The
	// caller has already kept it inside the window.
	Fixed bool
	Pos   image.Point
	Gap   unit.Dp
}

// popupHeight returns the height a scrolling popup may take.
func (th *Theme) popupHeight(gtx layout.Context, p *Popup, anchor, gap int) int {
	h := gtx.Dp(720)
	r := &th.root
	if !r.active || r.size.Y <= 0 {
		return h
	}
	free := r.size.Y - 2*gap
	if (p.at != f32.Point{}) {
		y := int(p.at.Y)
		free = max(r.size.Y-y, y) - anchor - 2*gap
	}
	return min(h, max(free, gtx.Dp(160)))
}

// menuList lays out n rows in a column that scrolls when it is taller
// than the space offered by gtx. If reveal is not nil and positive, the
// row *reveal-1 is scrolled into view.
func (th *Theme) menuList(gtx layout.Context, l *layout.List, n int, reveal *int, row layout.ListElement) layout.Dimensions {
	l.Axis = layout.Vertical
	d := l.Layout(gtx, n, row)
	i := *reveal - 1
	*reveal = 0
	p := &l.Position
	if i < 0 || i >= n || p.Count == 0 {
		return d
	}
	last := p.First + p.Count - 1
	switch {
	case i < p.First || i == p.First && p.Offset > 0:
		p.First, p.Offset = i, 0
	case i > last || i == last && p.OffsetLast < 0:
		p.Offset += -p.OffsetLast + (i-last)*(p.Length/n)
	default:
		return d
	}
	p.BeforeEnd = true
	th.invalidate(gtx, op.InvalidateCmd{})
	return d
}

// layoutPopup draws content in a raised panel next to an anchor of size
// anchor, above everything else in the frame. It must be called at the
// anchor's origin.
func (th *Theme) layoutPopup(gtx layout.Context, p *Popup, anchor image.Point, place popupPlacement, content layout.Widget) {
	p.update(gtx, th)
	if p.open && !p.wasOpen {
		p.at = th.root.pointer
	}
	p.wasOpen = p.open
	t := th.AnimateBool(gtx, p, slotOpen, p.open, th.Motion.Fast)
	if t <= 0 && !p.open {
		return
	}
	if isRTL(gtx) && !place.Fixed {
		place.AlignEnd = !place.AlignEnd // from here on, it means right
	}
	sc := &th.Scheme
	m := op.Record(gtx.Ops)
	// A huge transparent area under the panel catches outside clicks.
	if p.open {
		const far = 1e6
		areas := [4]image.Rectangle{image.Rect(-far, -far, far, far)}
		if place.LiveAnchor {
			areas = [4]image.Rectangle{
				image.Rect(-far, -far, far, 0),
				image.Rect(-far, anchor.Y, far, far),
				image.Rect(-far, 0, 0, anchor.Y),
				image.Rect(anchor.X, 0, far, anchor.Y),
			}
		}
		for _, r := range areas {
			if r.Empty() {
				continue
			}
			st := clip.Rect(r).Push(gtx.Ops)
			p.outside.Add(gtx.Ops)
			st.Pop()
		}
	}
	cg := gtx
	cg.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(560), gtx.Dp(720))}
	gap := gtx.Dp(place.Gap)
	if place.Scroll {
		cg.Constraints.Max.Y = th.popupHeight(gtx, p, anchor.Y, gap)
	}
	if place.MatchWidth {
		cg.Constraints.Min.X = anchor.X
	}
	rec := op.Record(gtx.Ops)
	dims := content(cg)
	call := rec.Stop()
	size := dims.Size
	if r := th.root; !place.Fixed && r.active && r.size.X > 0 && (p.at != f32.Point{}) {
		// The pointer was inside the anchor when the popup opened, so the
		// anchor lies within one anchor size of it. Flip to the other
		// side when the preferred side would leave the window.
		px, py := int(p.at.X), int(p.at.Y)
		if !place.Above && py+anchor.Y+gap+size.Y > r.size.Y && py-anchor.Y-gap-size.Y >= 0 {
			place.Above = true
		} else if place.Above && py-anchor.Y-gap-size.Y < 0 && py+anchor.Y+gap+size.Y <= r.size.Y {
			place.Above = false
		}
		if !place.AlignEnd && px+size.X > r.size.X && px-size.X >= 0 {
			place.AlignEnd = true
		} else if place.AlignEnd && px-size.X < 0 && px+size.X <= r.size.X {
			place.AlignEnd = false
		}
	}
	pos := image.Pt(0, anchor.Y+gap)
	if place.Above {
		pos.Y = -size.Y - gap
	}
	if place.AlignEnd {
		pos.X = anchor.X - size.X
	}
	if place.Fixed {
		pos = place.Pos
	}
	op.Offset(pos).Add(gtx.Ops)
	// Grow from the anchor edge while fading in.
	origin := f32.Pt(0, 0)
	if place.Above {
		origin.Y = float32(size.Y)
	}
	if place.AlignEnd {
		origin.X = float32(size.X)
	}
	s := 0.94 + 0.06*t
	tr := op.Affine(f32.Affine2D{}.Scale(origin, f32.Pt(s, s))).Push(gtx.Ops)
	opacity := paint.PushOpacity(gtx.Ops, t)
	rect := image.Rectangle{Max: size}
	rr := gtx.Dp(th.Radius.Lg)
	Shadow(gtx, th, rect, rr, Mid)
	fillRRect(gtx, rect, rr, sc.SurfaceRaised)
	strokeRRect(gtx, rect, rr, float32(gtx.Dp(1)), sc.Border)
	area := clip.Rect(rect).Push(gtx.Ops)
	event.Op(gtx.Ops, &p.panel)
	pointer.CursorDefault.Add(gtx.Ops)
	area.Pop()
	cl := rrect(rect, rr).Push(gtx.Ops)
	call.Add(gtx.Ops)
	cl.Pop()
	if !p.open {
		blockInput(gtx, rect, &p.closing)
	}
	opacity.Pop()
	tr.Pop()
	op.Defer(gtx.Ops, m.Stop())
}
