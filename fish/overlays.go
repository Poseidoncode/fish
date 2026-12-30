// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"time"

	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
)

// overlays keeps the open popups, menus, dialogs and sheets of a window
// in the order they opened. Only the newest one reacts to the Escape key,
// and the newest modal one keeps keyboard focus inside itself.
type overlays struct {
	stack []overlay
	// now is the frame being laid out. An overlay that was not laid out
	// in the frame before it is gone, even if it was never closed.
	now time.Time
	// inside is the modal overlay whose content is being laid out.
	inside event.Tag
	// focus is the Fish widget last seen with keyboard focus.
	focus event.Tag
}

type overlay struct {
	id     event.Tag
	modal  bool
	opened time.Time
	seen   time.Time
	// prev had focus before a modal overlay took it.
	prev focusMemo
	// trapped is set once a modal overlay has taken focus.
	trapped bool
	// inner is the focused widget inside, first and last are the ends of
	// the focus order inside.
	inner, first, last event.Tag
}

// focusMemo remembers a focused widget, to give focus back later.
type focusMemo struct {
	tag event.Tag
	// known and pointer are the widget's entry in Theme.focus.
	known, pointer bool
}

// saveFocus returns the Fish widget that has focus, if any.
func (th *Theme) saveFocus(gtx layout.Context) focusMemo {
	t := th.overlays.focus
	if t == nil || !gtx.Focused(t) {
		return focusMemo{}
	}
	return th.memo(t)
}

func (th *Theme) memo(t event.Tag) focusMemo {
	p, ok := th.focus[t]
	return focusMemo{tag: t, known: ok, pointer: p}
}

// restoreFocus gives focus back to the widget in f.
func (th *Theme) restoreFocus(gtx layout.Context, f focusMemo) {
	if f.tag == nil {
		return
	}
	if f.known {
		// Show a focus ring only if there was one before.
		th.focus[f.tag] = f.pointer
	}
	gtx.Execute(key.FocusCmd{Tag: f.tag})
}

// overlayTick starts a new frame and forgets overlays that are no longer
// laid out.
func (th *Theme) overlayTick(gtx layout.Context) {
	o := &th.overlays
	if gtx.Now.Equal(o.now) {
		return
	}
	last := o.now
	o.now = gtx.Now
	for i := len(o.stack) - 1; i >= 0; i-- {
		if !o.stack[i].seen.Equal(last) {
			th.overlayRemove(gtx, i)
		}
	}
}

func (o *overlays) find(id event.Tag) int {
	for i := range o.stack {
		if o.stack[i].id == id {
			return i
		}
	}
	return -1
}

// overlayOpen records that the overlay id is open in this frame.
func (th *Theme) overlayOpen(gtx layout.Context, id event.Tag, modal bool) {
	th.overlayTick(gtx)
	o := &th.overlays
	i := o.find(id)
	if i < 0 {
		i = len(o.stack)
		o.stack = append(o.stack, overlay{id: id, modal: modal, opened: gtx.Now})
		if modal {
			o.stack[i].prev = th.saveFocus(gtx)
			// Focus moves inside in the next frame, so that an app can
			// focus a field of the dialog itself.
			th.invalidate(gtx, op.InvalidateCmd{})
		}
	}
	o.stack[i].seen = gtx.Now
	if th.boundary != nil {
		// An open overlay must run in every frame.
		th.boundary.animating = true
	}
}

// overlayClosed records that the overlay id is closed.
func (th *Theme) overlayClosed(gtx layout.Context, id event.Tag) {
	if i := th.overlays.find(id); i >= 0 {
		th.overlayRemove(gtx, i)
		// The app may read the result only in the next frame.
		th.invalidate(gtx, op.InvalidateCmd{})
	}
}

func (th *Theme) overlayRemove(gtx layout.Context, i int) {
	o := &th.overlays
	e := o.stack[i]
	copy(o.stack[i:], o.stack[i+1:])
	o.stack[len(o.stack)-1] = overlay{}
	o.stack = o.stack[:len(o.stack)-1]
	if e.modal && (gtx.Focused(e.id) || e.inner != nil && gtx.Focused(e.inner)) {
		if e.prev.tag == nil {
			// Nothing to go back to. Don't leave focus on a button of the
			// closed overlay, where Enter would press it again.
			gtx.Execute(key.FocusCmd{})
			return
		}
		th.restoreFocus(gtx, e.prev)
	}
}

// blockInput keeps clicks from what was drawn before in r. Overlays put it
// over their content while they fade out, so that a second click on a
// button does not press it again.
func blockInput(gtx layout.Context, r image.Rectangle, tag event.Tag) {
	defer clip.Rect(r).Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, tag)
	pointer.CursorDefault.Add(gtx.Ops)
}

// overlayEscape reports whether Escape, or the Back key of phones, was
// pressed for the overlay id, which must be the newest one. A persistent
// overlay stays open, but still takes the Back key: behind it, Back would
// leave the page or the app.
func (th *Theme) overlayEscape(gtx layout.Context, id event.Tag, persistent bool) bool {
	o := &th.overlays
	if n := len(o.stack); n == 0 || o.stack[n-1].id != id {
		return false
	}
	filters := []event.Filter{key.Filter{Name: key.NameBack}, key.Filter{Name: key.NameEscape}}
	if persistent {
		filters = filters[:1]
	}
	pressed := false
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			pressed = true
		}
	}
	return pressed && !persistent
}

// overlayActive reports whether any overlay is open.
func (th *Theme) overlayActive(gtx layout.Context) bool {
	th.overlayTick(gtx)
	return len(th.overlays.stack) > 0
}

// modalContent lays out the content of the modal overlay id. The caller
// must have added id as an event tag before, so that it comes first in
// the focus order.
func (th *Theme) modalContent(gtx layout.Context, id event.Tag, w layout.Widget) layout.Dimensions {
	o := &th.overlays
	// Reading focus events makes id itself focusable.
	for {
		if _, ok := gtx.Event(key.FocusFilter{Target: id}); !ok {
			break
		}
	}
	if i := o.find(id); i >= 0 {
		o.stack[i].inner, o.stack[i].first, o.stack[i].last = nil, nil, nil
	}
	outer := o.inside
	o.inside = id
	dims := w(gtx)
	o.inside = outer
	return dims
}

// guardFocus notes whether tag has keyboard focus, and reports whether it
// may keep it. While a modal overlay is open, focus that reaches a widget
// outside it goes back inside. tag is nil for widgets that hide their
// event tag, such as radio buttons.
func (th *Theme) guardFocus(gtx layout.Context, tag event.Tag, focused bool) bool {
	th.overlayTick(gtx)
	o := &th.overlays
	var top *overlay
	for i := len(o.stack) - 1; i >= 0; i-- {
		if o.stack[i].modal {
			top = &o.stack[i]
			break
		}
	}
	if top == nil || top.id == o.inside {
		if focused {
			o.focus = tag
		}
		if top != nil && gtx.Enabled() {
			if top.first == nil {
				top.first = tag
			}
			if tag != nil {
				top.last = tag
			}
			if focused {
				top.inner, top.trapped = tag, true
			}
		}
		return true
	}
	if !focused {
		return true
	}
	if top.opened.Equal(gtx.Now) {
		return true // give the app this frame to choose a focus
	}
	to := top.id
	switch {
	case !top.trapped:
		top.trapped = true
		if top.prev.tag == nil && tag != nil {
			top.prev = th.memo(tag)
		}
	case top.inner != nil && top.first != nil:
		to = top.first // Tab left at the end
	case top.last != nil:
		to = top.last // Shift+Tab left at the start
	}
	gtx.Execute(key.FocusCmd{Tag: to})
	return false
}
