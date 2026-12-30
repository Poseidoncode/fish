// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"

	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// Sheet is the state of a modal panel that slides in from an edge of the
// window: a bottom sheet, a side sheet or a navigation drawer.
type Sheet struct {
	// Persistent sheets ignore clicks outside, the Escape and Back keys
	// and dragging.
	Persistent bool

	visible  bool
	scrim    gesture.Click
	close    widget.Clickable
	drag     gesture.Drag
	dragging bool
	startY   float32
	dragged  float32
	panel    int
	closing  int // event tag that covers the sheet while it slides out
}

// Show opens the sheet.
func (s *Sheet) Show() { s.visible = true }

// Hide closes the sheet.
func (s *Sheet) Hide() { s.visible = false }

// Visible reports whether the sheet is open.
func (s *Sheet) Visible() bool { return s.visible }

func (s *Sheet) update(gtx layout.Context, th *Theme) {
	if s.visible && s.close.Clicked(gtx) {
		s.visible = false
	}
	th.updateModal(gtx, s, &s.visible, s.Persistent, &s.scrim)
}

type sheetEdge uint8

const (
	edgeBottom sheetEdge = iota
	edgeEnd
	edgeStart
)

// SheetStyle draws a Sheet.
type SheetStyle struct {
	Sheet *Sheet
	Title string
	// Size is the width of side sheets and drawers, and the maximum width
	// of bottom sheets.
	Size unit.Dp
	edge sheetEdge
	th   *Theme
}

// BottomSheet returns a sheet anchored to the bottom of the window, with a
// drag handle; dragging it down closes it.
func BottomSheet(th *Theme, s *Sheet, title string) SheetStyle {
	return SheetStyle{Sheet: s, Title: title, Size: 640, edge: edgeBottom, th: th}
}

// SideSheet returns a sheet anchored to the right side of the window (the
// left in right-to-left layouts), with a title and a close button.
func SideSheet(th *Theme, s *Sheet, title string) SheetStyle {
	return SheetStyle{Sheet: s, Title: title, Size: 380, edge: edgeEnd, th: th}
}

// NavigationDrawer returns a modal drawer that slides in from the left
// (the right in right-to-left layouts), for navigation in narrow windows.
func NavigationDrawer(th *Theme, s *Sheet) SheetStyle {
	return SheetStyle{Sheet: s, Size: 300, edge: edgeStart, th: th}
}

// Layout draws the sheet over the whole area offered by gtx, so call it
// after the rest of the window. content fills the sheet's body.
func (ss SheetStyle) Layout(gtx layout.Context, content layout.Widget) layout.Dimensions {
	th := ss.th
	sc := &th.Scheme
	s := ss.Sheet
	s.update(gtx, th)
	full := gtx.Constraints.Max
	edge := ss.edge
	if isRTL(gtx) {
		switch edge {
		case edgeEnd:
			edge = edgeStart
		case edgeStart:
			edge = edgeEnd
		}
	}
	// Dragging the bottom sheet down follows the pointer.
	if edge == edgeBottom {
		for {
			e, ok := s.drag.Update(gtx.Metric, gtx.Source, gesture.Vertical)
			if !ok {
				break
			}
			switch e.Kind {
			case pointer.Press:
				s.dragging, s.startY, s.dragged = true, e.Position.Y, 0
			case pointer.Drag:
				s.dragged = max(0, e.Position.Y-s.startY)
			case pointer.Release:
				s.dragging = false
				if s.dragged > float32(gtx.Dp(80)) && !s.Persistent {
					s.visible = false
				}
			case pointer.Cancel:
				s.dragging = false
			}
		}
	}
	if s.Persistent || s.visible && !s.dragging {
		s.dragged = 0
	}
	t := th.AnimateBool(gtx, s, slotOpen, s.visible, th.Motion.Slow)
	if t <= 0 && !s.visible {
		return layout.Dimensions{}
	}
	th.scrim(gtx, s, t, s.visible, &s.scrim)

	pad := gtx.Dp(S6)
	var panel image.Rectangle
	var k corners
	r := gtx.Dp(th.Radius.XL)
	// From here on, edgeStart is the left edge and edgeEnd the right one.
	switch edge {
	case edgeBottom:
		w := min(gtx.Dp(ss.Size), full.X)
		panel = image.Rect((full.X-w)/2, 0, (full.X+w)/2, 0)
		k = corners{r, r, 0, 0}
	case edgeEnd:
		w := min(gtx.Dp(ss.Size), full.X)
		panel = image.Rect(full.X-w, 0, full.X, full.Y)
		k = corners{r, 0, 0, r}
	case edgeStart:
		w := min(gtx.Dp(ss.Size), full.X)
		panel = image.Rect(0, 0, w, full.Y)
		k = corners{0, r, r, 0}
	}

	// Lay out the body.
	inner := panel.Dx() - 2*pad
	handle, tallest := 0, full.Y
	if edge == edgeBottom {
		handle, tallest = gtx.Dp(22), full.Y*9/10
	}
	bg := gtx
	bg.Constraints = layout.Constraints{Min: image.Pt(inner, 0), Max: image.Pt(inner, max(0, tallest-2*pad-handle))}
	m := op.Record(gtx.Ops)
	body := th.modalContent(bg, s, func(gtx layout.Context) layout.Dimensions {
		return Column(gtx, S4, ss.header, content)
	})
	call := m.Stop()
	if edge == edgeBottom {
		h := min(body.Size.Y+2*pad+handle, tallest)
		panel.Min.Y, panel.Max.Y = full.Y-h, full.Y
	}

	// Slide in from the edge.
	var off image.Point
	switch edge {
	case edgeBottom:
		off.Y = int((1 - t) * float32(panel.Dy()))
	case edgeEnd:
		off.X = int((1 - t) * float32(panel.Dx()))
	case edgeStart:
		off.X = -int((1 - t) * float32(panel.Dx()))
	}
	if s.dragging {
		ss.th.invalidate(gtx, op.InvalidateCmd{})
	}
	rect := image.Rectangle{Max: panel.Size()}
	base := panel.Min.Add(off)
	if edge == edgeBottom {
		// A sheet that was dragged out slides on from where it was let go.
		off.Y += int(s.dragged * t)
	}
	st := op.Offset(panel.Min.Add(off)).Push(gtx.Ops)
	Shadow(gtx, th, rect, r, High)
	fillCorners(gtx, rect, k, sc.SurfaceRaised)
	area := clip.Rect(rect).Push(gtx.Ops)
	event.Op(gtx.Ops, &s.panel)
	pointer.CursorDefault.Add(gtx.Ops)
	area.Pop()
	if edge == edgeBottom {
		// Drag handle.
		hw, hh := gtx.Dp(36), gtx.Dp(4)
		hr := image.Rect((rect.Dx()-hw)/2, gtx.Dp(10), (rect.Dx()+hw)/2, gtx.Dp(10)+hh)
		fillRRect(gtx, hr, hh/2, sc.BorderStrong)
	}
	cl := k.rrect(rect).Push(gtx.Ops)
	o := op.Offset(image.Pt(pad, pad+handle)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	o.Pop()
	cl.Pop()
	if !s.visible {
		blockInput(gtx, rect, &s.closing)
	}
	st.Pop()
	if edge == edgeBottom && s.visible && !s.Persistent {
		// The drag area stays put while dragging, so pointer positions
		// are not affected by the sheet following them.
		da := op.Offset(base).Push(gtx.Ops)
		ha := clip.Rect{Max: image.Pt(rect.Dx(), handle+pad)}.Push(gtx.Ops)
		s.drag.Add(gtx.Ops)
		pointer.CursorGrab.Add(gtx.Ops)
		ha.Pop()
		da.Pop()
	}
	return layout.Dimensions{Size: full}
}

func (ss SheetStyle) header(gtx layout.Context) layout.Dimensions {
	th := ss.th
	if ss.Title == "" {
		return layout.Dimensions{}
	}
	return flexRow(gtx, layout.Flex{Alignment: layout.Middle},
		layout.Flexed(1, Text(th, Heading, ss.Title).Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if ss.edge != edgeEnd {
				return layout.Dimensions{}
			}
			return closeButton(gtx, th, &ss.Sheet.close, 30)
		}),
	)
}
