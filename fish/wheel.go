// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"fmt"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/semantic"
	"image"
	"math"
	"sync"
	"time"

	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// Wheel is the state of a scroll field: a column of options that spins
// with the mouse wheel, a drag or a fling, and settles on one option.
type Wheel struct {
	// Selected is the index of the option in the middle.
	Selected int

	pos      float32 // scroll position in pixels; Selected*itemHeight at rest
	init     bool
	scroll   gesture.Scroll
	drag     gesture.Drag
	dragging bool
	pressY   float32
	lastY    float32
	moved    bool
	last     time.Time
	changed  bool
}

// Changed reports whether the user changed the selection since the last
// call.
func (w *Wheel) Changed() bool {
	c := w.changed
	w.changed = false
	return c
}

// WheelStyle draws a Wheel.
type WheelStyle struct {
	State *Wheel
	Items []string
	// Rows is the number of visible rows; it should be odd.
	Rows  int
	Width unit.Dp
	th    *Theme
}

// ScrollField returns a wheel over items.
func ScrollField(th *Theme, w *Wheel, items ...string) WheelStyle {
	return WheelStyle{State: w, Items: items, Rows: 5, Width: 64, th: th}
}

// NumberItems returns the numbers from lo to hi in steps of step,
// formatted with format, for example "%02d".
func NumberItems(lo, hi, step int, format string) []string {
	var out []string
	for v := lo; v <= hi; v += step {
		out = append(out, fmt.Sprintf(format, v))
	}
	return out
}

// Layout draws the wheel.
func (s WheelStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	w := s.State
	n := len(s.Items)
	if n == 0 {
		return layout.Dimensions{}
	}
	rows := max(s.Rows, 1)
	ih := gtx.Dp(36)
	h := float32(ih)
	size := image.Pt(gtx.Dp(s.Width), ih*rows)
	center := float32(size.Y) / 2
	w.Selected = min(max(w.Selected, 0), n-1)
	if !w.init {
		w.init = true
		w.pos = float32(w.Selected) * h
	}
	dt := float32(gtx.Now.Sub(w.last).Seconds())
	if w.last.IsZero() || dt > 0.1 {
		dt = 1.0 / 60
	}
	w.last = gtx.Now
	maxPos := float32(n-1) * h
	userMoved := false

	for _, m := range navKeys(gtx, w) {
		if !gtx.Enabled() {
			continue
		}
		t := w.Selected
		switch {
		case m.Home:
			t = 0
		case m.End:
			t = n - 1
		case m.Y != 0:
			t += m.Y
		case m.Page != 0:
			t += m.Page * max(1, rows-1)
		}
		if t = min(max(t, 0), n-1); t != w.Selected {
			w.Selected, w.changed = t, true
		}
	}
	if gtx.Enabled() {
		d := w.scroll.Update(gtx.Metric, gtx.Source, gtx.Now, gesture.Vertical,
			pointer.ScrollRange{}, pointer.ScrollRange{Min: -1 << 30, Max: 1 << 30})
		if d != 0 {
			w.pos += float32(d)
			userMoved = true
		}
		for {
			e, ok := w.drag.Update(gtx.Metric, gtx.Source, gesture.Vertical)
			if !ok {
				break
			}
			switch e.Kind {
			case pointer.Press:
				w.dragging, w.moved = true, false
				gtx.Execute(key.FocusCmd{Tag: w})
				w.pressY, w.lastY = e.Position.Y, e.Position.Y
			case pointer.Drag:
				w.pos -= e.Position.Y - w.lastY
				w.lastY = e.Position.Y
				if math.Abs(float64(e.Position.Y-w.pressY)) > float64(gtx.Dp(4)) {
					w.moved = true
				}
				userMoved = true
			case pointer.Release, pointer.Cancel:
				w.dragging = false
				if !w.moved && e.Kind == pointer.Release {
					// A tap picks the row under the pointer.
					step := int(math.Round(float64((e.Position.Y - center) / h)))
					if t := min(max(w.Selected+step, 0), n-1); t != w.Selected {
						w.Selected = t
						w.changed = true
					}
				}
			}
		}
	}
	w.pos = min(max(w.pos, 0), maxPos)
	if userMoved || w.dragging || w.scroll.State() != gesture.StateIdle {
		if sel := int(math.Round(float64(w.pos / h))); sel != w.Selected {
			w.Selected = sel
			w.changed = true
		}
	}
	if !w.dragging && w.scroll.State() == gesture.StateIdle {
		target := float32(w.Selected) * h
		if diff := target - w.pos; math.Abs(float64(diff)) > 0.5 {
			w.pos += diff * min(1, dt*16)
			s.th.invalidate(gtx, op.InvalidateCmd{})
		} else {
			w.pos = target
		}
	} else {
		s.th.invalidate(gtx, op.InvalidateCmd{})
	}

	rect := image.Rectangle{Max: size}
	rr := gtx.Dp(th.Radius.Md)
	band := image.Rect(0, int(center-h/2), size.X, int(center+h/2))
	fillRRect(gtx, band, rr, sc.Primary.Soft)
	cl := rrect(rect, rr).Push(gtx.Ops)
	first := max(0, int((w.pos-center)/h)-1)
	last := min(n-1, int((w.pos+center)/h)+1)
	for i := first; i <= last; i++ {
		y := center + float32(i)*h - w.pos
		dist := math.Abs(float64(y-center)) / float64(h)
		a := float32(math.Max(0.18, 1-0.32*dist))
		col := Mix(sc.TextMuted, sc.Primary.OnSoft, float32(math.Max(0, 1-dist)))
		if !gtx.Enabled() {
			col = sc.TextDisabled
		}
		l := Text(th, Subheading, s.Items[i])
		l.Weight = th.Type[Body].Weight
		if dist < 0.5 {
			l.Weight = th.Type[Subheading].Weight
		}
		l.MaxLines = 1
		m := op.Record(gtx.Ops)
		lg := gtx
		lg.Constraints.Min = image.Point{}
		ld := l.layoutColor(lg, WithAlpha(col, a))
		call := m.Stop()
		o := op.Offset(image.Pt((size.X-ld.Size.X)/2, int(y)-ld.Size.Y/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		o.Pop()
	}
	cl.Pop()
	area := clip.Rect(rect).Push(gtx.Ops)
	w.scroll.Add(gtx.Ops)
	w.drag.Add(gtx.Ops)
	{
		pass := pointer.PassOp{}.Push(gtx.Ops)
		event.Op(gtx.Ops, w)
		pass.Pop()
	}
	semantic.DescriptionOp(s.Items[w.Selected]).Add(gtx.Ops)
	pointer.CursorGrab.Add(gtx.Ops)
	area.Pop()
	focusRing(gtx, th, rect, rr, th.AnimateBool(gtx, w, slotFocus, th.keyFocus(gtx, w), th.Motion.Fast))
	return layout.Dimensions{Size: size}
}

// TimePicker is the state of a time picker made of scroll fields.
type TimePicker struct {
	// Hour (0-23) and Minute (0-59) of the picked time. Set them at any
	// time to move the picker.
	Hour, Minute int

	hours, minutes, period Wheel
	init                   bool
	h24                    bool
	step                   int
	// The time set by the last Layout. A different Hour or Minute was
	// set by the app.
	outH, outM int
}

// TimePickerStyle draws a TimePicker.
type TimePickerStyle struct {
	State *TimePicker
	// H24 shows a 24-hour clock instead of AM and PM.
	H24 bool
	// MinuteStep is the interval between minutes, 1 by default.
	MinuteStep int
	// AM and PM label the period wheel.
	AM, PM string
	th     *Theme
}

// Clock returns a time picker style for t.
func Clock(th *Theme, t *TimePicker) TimePickerStyle {
	return TimePickerStyle{State: t, MinuteStep: 1, AM: th.Strings.AM, PM: th.Strings.PM, th: th}
}

func (s TimePickerStyle) sync() {
	t := s.State
	step := max(s.MinuteStep, 1)
	if !t.init || t.h24 != s.H24 || t.step != step || t.Hour != t.outH || t.Minute != t.outM {
		t.init, t.h24, t.step = true, s.H24, step
		if s.H24 {
			t.hours.Selected = t.Hour
		} else {
			t.hours.Selected = (t.Hour + 11) % 12
			t.period.Selected = t.Hour / 12
		}
		t.minutes.Selected = t.Minute / step
		t.hours.init, t.minutes.init, t.period.init = false, false, false
	}
}

// Layout draws the wheels.
func (s TimePickerStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	t := s.State
	s.sync()
	step := max(s.MinuteStep, 1)
	hours := numberItems(1, 12, 1, "%d")
	if s.H24 {
		hours = numberItems(0, 23, 1, "%02d")
	}
	gtx.Constraints.Min = image.Point{}
	dims := Row(gtx, layout.Middle, 6,
		func(gtx layout.Context) layout.Dimensions {
			// Hours come before minutes in every language.
			parts := [...]layout.Widget{
				ScrollField(th, &t.hours, hours...).Layout,
				Text(th, Heading, ":").Layout,
				ScrollField(th, &t.minutes, numberItems(0, 59, step, "%02d")...).Layout,
			}
			return stackFunc(gtx, layout.Horizontal, layout.Middle, 6, false, len(parts), func(gtx layout.Context, i int) (layout.Dimensions, bool) {
				return parts[i](gtx), true
			})
		},
		func(gtx layout.Context) layout.Dimensions {
			if s.H24 {
				return layout.Dimensions{}
			}
			return startInset(gtx, layout.Inset{Left: 6}).Layout(gtx, ScrollField(th, &t.period, s.AM, s.PM).Layout)
		},
	)
	if s.H24 {
		t.Hour = t.hours.Selected
	} else {
		t.Hour = (t.hours.Selected+1)%12 + 12*t.period.Selected
	}
	t.Minute = t.minutes.Selected * step
	t.outH, t.outM = t.Hour, t.Minute
	return dims
}

// TimeField is the state of a field that opens a time picker.
type TimeField struct {
	Picker TimePicker
	Popup  Popup
	// Set reports whether a time has been picked.
	Set   bool
	field widget.Clickable
	done  widget.Clickable

	editing      bool
	hour, minute int // the time before the popup opened
}

// settle remembers the time when the popup opens. If the popup closes
// without a click on Done, it puts that time back.
func (t *TimeField) settle() {
	open := t.Popup.IsOpen()
	switch {
	case open && !t.editing:
		t.hour, t.minute = t.Picker.Hour, t.Picker.Minute
	case !open && t.editing:
		t.Picker.Hour, t.Picker.Minute = t.hour, t.minute
	}
	t.editing = open
}

// TimeFieldStyle draws a field showing the picked time.
type TimeFieldStyle struct {
	State       *TimeField
	Label       string
	Placeholder string
	DoneLabel   string
	Clock       TimePickerStyle
	th          *Theme
}

// TimeInput returns a time field for t.
func TimeInput(th *Theme, t *TimeField, label string) TimeFieldStyle {
	return TimeFieldStyle{State: t, Label: label, Placeholder: th.Strings.PickTime, DoneLabel: th.Strings.Done, Clock: Clock(th, &t.Picker), th: th}
}

// Layout draws the field; clicking it opens the picker. Closing the picker
// without Done, for example with Escape, keeps the earlier time.
func (s TimeFieldStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	st := s.State
	if st.field.Clicked(gtx) {
		st.Popup.Toggle()
	}
	if st.done.Clicked(gtx) {
		st.Set = true
		st.editing = false
		st.Popup.Close()
	}
	st.settle()
	defer st.settle()
	txt := ""
	if st.Set {
		h, m := st.Picker.Hour, st.Picker.Minute
		if s.Clock.H24 {
			txt = fmt.Sprintf("%02d:%02d", h, m)
		} else {
			p := s.Clock.AM
			if h >= 12 {
				p = s.Clock.PM
			}
			txt = fmt.Sprintf("%d:%02d %s", (h+11)%12+1, m, p)
		}
	}
	return Column(gtx, 6,
		func(gtx layout.Context) layout.Dimensions {
			if s.Label == "" {
				return layout.Dimensions{}
			}
			return Text(th, LabelText, s.Label).Muted().Layout(gtx)
		},
		func(gtx layout.Context) layout.Dimensions {
			dims := triggerField(gtx, th, &st.field, txt, s.Placeholder, GlyphClock, st.Popup.IsOpen())
			th.layoutPopup(gtx, &st.Popup, dims.Size, popupPlacement{Gap: 6}, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					m := op.Record(gtx.Ops)
					cd := s.Clock.Layout(gtx)
					clock := m.Stop()
					gtx.Constraints.Max.X = cd.Size.X
					return Column(gtx, S3,
						func(gtx layout.Context) layout.Dimensions { clock.Add(gtx.Ops); return cd },
						func(gtx layout.Context) layout.Dimensions {
							b := Button(th, &st.done, s.DoneLabel)
							b.FullWidth = true
							return b.Layout(gtx)
						})
				})
			})
			return dims
		},
	)
}

type numberKey struct {
	lo, hi, step int
	format       string
}

var numberCache struct {
	sync.Mutex
	m map[numberKey][]string
}

// numberItems is NumberItems, made once per range, for widgets that need
// the same numbers in every frame. The result must not be changed.
func numberItems(lo, hi, step int, format string) []string {
	k := numberKey{lo, hi, step, format}
	numberCache.Lock()
	defer numberCache.Unlock()
	if out, ok := numberCache.m[k]; ok {
		return out
	}
	if numberCache.m == nil {
		numberCache.m = make(map[numberKey][]string)
	}
	out := NumberItems(lo, hi, step, format)
	numberCache.m[k] = out
	return out
}
