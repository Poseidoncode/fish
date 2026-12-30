// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"cmp"
	"fmt"
	"github.com/Poseidoncode/loaves/io/key"
	"image"
	"strconv"
	"time"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/widget"
)

// DatePicker is the state of a month calendar for picking a date or, with
// Range set, a span of dates.
type DatePicker struct {
	// Start is the picked date, or the first day of a range. Zero means
	// none.
	Start time.Time
	// End is the last day of a range. Zero means none.
	End time.Time
	// Range selects a span instead of a single day.
	Range bool

	month      time.Time
	prev, next widget.Clickable
	// The month title, formatted once per month and set of labels.
	title    string
	titleFor time.Time
	titleOf  [7]string
	days     [42]widget.Clickable
	changed  bool
	picks    int // days clicked so far
}

// Changed reports whether the selection changed since the last call.
func (d *DatePicker) Changed() bool {
	c := d.changed
	d.changed = false
	return c
}

// ShowMonth makes the calendar display the month containing t.
func (d *DatePicker) ShowMonth(t time.Time) {
	d.month = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
}

func dayOf(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// DateLabels holds the words a date picker shows.
type DateLabels struct {
	// Weekdays starts with Sunday.
	Weekdays [7]string
	// Month formats the title of a month.
	Month func(time.Time) string
	// Day formats a picked day for a date field. If nil, days look like
	// "Jan 2, 2006".
	Day func(time.Time) string
	// MonthDay formats a day without its year, short, as on a chart's
	// time axis. If nil, days look like "Jan 2".
	MonthDay func(time.Time) string
	// ShortMonth formats a month and its year, short, as on a chart's
	// time axis. If nil, months look like "Jan 2006".
	ShortMonth func(time.Time) string
}

// EnglishDates, ChineseDates and GermanDates are built-in DateLabels.
var (
	EnglishDates = DateLabels{
		Weekdays:   [7]string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"},
		Month:      func(t time.Time) string { return t.Format("January 2006") },
		Day:        func(t time.Time) string { return t.Format("Jan 2, 2006") },
		MonthDay:   func(t time.Time) string { return t.Format("Jan 2") },
		ShortMonth: func(t time.Time) string { return t.Format("Jan 2006") },
	}
	ChineseDates = DateLabels{
		Weekdays:   [7]string{"日", "一", "二", "三", "四", "五", "六"},
		Month:      func(t time.Time) string { return fmt.Sprintf("%d 年 %d 月", t.Year(), t.Month()) },
		Day:        func(t time.Time) string { return fmt.Sprintf("%d 年 %d 月 %d 日", t.Year(), t.Month(), t.Day()) },
		MonthDay:   func(t time.Time) string { return fmt.Sprintf("%d 月 %d 日", t.Month(), t.Day()) },
		ShortMonth: func(t time.Time) string { return fmt.Sprintf("%d 年 %d 月", t.Year(), t.Month()) },
	}
	GermanDates = DateLabels{
		Weekdays:   [7]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"},
		Month:      func(t time.Time) string { return germanMonths[t.Month()-1] + " " + strconv.Itoa(t.Year()) },
		Day:        func(t time.Time) string { return t.Format("02.01.2006") },
		MonthDay:   func(t time.Time) string { return strconv.Itoa(t.Day()) + ". " + germanShortMonths[t.Month()-1] },
		ShortMonth: func(t time.Time) string { return germanShortMonths[t.Month()-1] + " " + strconv.Itoa(t.Year()) },
	}
)

var (
	germanMonths      = [12]string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}
	germanShortMonths = [12]string{"Jan.", "Feb.", "März", "Apr.", "Mai", "Juni", "Juli", "Aug.", "Sept.", "Okt.", "Nov.", "Dez."}
)

// DatePickerStyle draws a DatePicker.
type DatePickerStyle struct {
	State *DatePicker
	// FirstDay is the first column of the calendar.
	FirstDay time.Weekday
	Labels   DateLabels
	// Today marks the current day; zero uses the frame time.
	Today time.Time
	th    *Theme
}

// Calendar returns a date picker style for d.
func Calendar(th *Theme, d *DatePicker) DatePickerStyle {
	return DatePickerStyle{State: d, Labels: th.Strings.Dates, th: th}
}

func (s DatePickerStyle) update(gtx layout.Context, first time.Time) {
	d := s.State
	if d.prev.Clicked(gtx) {
		d.month = d.month.AddDate(0, -1, 0)
	}
	if d.next.Clicked(gtx) {
		d.month = d.month.AddDate(0, 1, 0)
	}
	for i := range d.days {
		// While a day has focus, the arrow keys move between days and
		// PageUp and PageDown change the month.
		for _, m := range arrowKeys(gtx, &d.days[i]) {
			delta := 0
			switch {
			case m.X != 0:
				delta = m.X
				if isRTL(gtx) {
					delta = -delta
				}
			case m.Y != 0:
				delta = 7 * m.Y
			case m.Page != 0:
				d.month = d.month.AddDate(0, m.Page, 0)
				continue
			case m.Home:
				delta = -(i % 7)
			case m.End:
				delta = 6 - i%7
			default:
				continue
			}
			day := first.AddDate(0, 0, i+delta)
			if day.Month() != d.month.Month() {
				d.ShowMonth(day)
			}
			off := (int(d.month.Weekday()) - int(s.FirstDay) + 7) % 7
			j := int(day.Sub(d.month.AddDate(0, 0, -off)).Hours()/24 + 0.5)
			if j >= 0 && j < len(d.days) {
				gtx.Execute(key.FocusCmd{Tag: &d.days[j]})
			}
		}
		if !d.days[i].Clicked(gtx) {
			continue
		}
		day := first.AddDate(0, 0, i)
		d.changed = true
		d.picks++
		s.th.invalidate(gtx, op.InvalidateCmd{}) // a date field closes next
		switch {
		case !d.Range:
			d.Start, d.End = day, time.Time{}
		case d.Start.IsZero() || !d.End.IsZero():
			d.Start, d.End = day, time.Time{}
		case day.Before(dayOf(d.Start)):
			d.Start, d.End = day, dayOf(d.Start)
		default:
			d.End = day
		}
		if day.Month() != d.month.Month() {
			d.ShowMonth(day)
		}
	}
}

// Layout draws the calendar.
func (s DatePickerStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	d := s.State
	today := s.Today
	if today.IsZero() {
		today = gtx.Now
	}
	if today.IsZero() {
		today = time.Now()
	}
	today = dayOf(today)
	if d.month.IsZero() {
		if !d.Start.IsZero() {
			d.ShowMonth(d.Start)
		} else {
			d.ShowMonth(today)
		}
	}
	off := (int(d.month.Weekday()) - int(s.FirstDay) + 7) % 7
	first := d.month.AddDate(0, 0, -off)
	s.update(gtx, first)
	off = (int(d.month.Weekday()) - int(s.FirstDay) + 7) % 7
	first = d.month.AddDate(0, 0, -off)

	cell := gtx.Dp(th.dense(40))
	w := cell * 7
	gtx.Constraints = layout.Exact(image.Pt(w, gtx.Constraints.Max.Y))
	gtx.Constraints.Min.Y = 0
	start, end := dayOf(d.Start), dayOf(d.End)
	back, forward := GlyphChevronLeft, GlyphChevronRight
	if isRTL(gtx) {
		back, forward = forward, back
	}
	return Column(gtx, 4,
		func(gtx layout.Context) layout.Dimensions {
			return flexRow(gtx, layout.Flex{Alignment: layout.Middle},
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return startInset(gtx, layout.Inset{Left: 8}).Layout(gtx, Text(th, Subheading, s.monthTitle()).Layout)
				}),
				layout.Rigid(glyphButton(th, &d.prev, back, cmp.Or(th.Strings.PreviousMonth, EnglishStrings.PreviousMonth))),
				layout.Rigid(glyphButton(th, &d.next, forward, cmp.Or(th.Strings.NextMonth, EnglishStrings.NextMonth))),
			)
		},
		func(gtx layout.Context) layout.Dimensions {
			for i := 0; i < 7; i++ {
				wd := (int(s.FirstDay) + i) % 7
				l := Text(th, Caption, s.Labels.Weekdays[wd])
				m := op.Record(gtx.Ops)
				lg := gtx
				lg.Constraints.Min = image.Point{}
				ld := l.Layout(lg)
				c := m.Stop()
				st := op.Offset(image.Pt(startX(gtx, w, i*cell, cell)+(cell-ld.Size.X)/2, 0)).Push(gtx.Ops)
				c.Add(gtx.Ops)
				st.Pop()
			}
			return layout.Dimensions{Size: image.Pt(w, gtx.Dp(24))}
		},
		func(gtx layout.Context) layout.Dimensions {
			for i := 0; i < 42; i++ {
				day := first.AddDate(0, 0, i)
				r, c := i/7, i%7
				in := day.Month() == d.month.Month()
				isStart := !start.IsZero() && day.Equal(start)
				isEnd := !end.IsZero() && day.Equal(end)
				between := !start.IsZero() && !end.IsZero() && day.After(start) && day.Before(end)
				st := op.Offset(image.Pt(startX(gtx, w, c*cell, cell), r*cell)).Push(gtx.Ops)
				// Range band behind the days.
				if (between || (isStart && !end.IsZero()) || isEnd) && !start.Equal(end) {
					band := image.Rect(0, gtx.Dp(4), cell, cell-gtx.Dp(4))
					// The band runs from the first day toward the last.
					if isStart && !isRTL(gtx) || isEnd && isRTL(gtx) {
						band.Min.X = cell / 2
					} else if isStart || isEnd {
						band.Max.X = cell / 2
					}
					fillRRect(gtx, band, 0, sc.Primary.Soft)
				}
				cg := gtx
				cg.Constraints = layout.Exact(image.Pt(cell, cell))
				s.day(cg, &d.days[i], day, in, isStart || isEnd, day.Equal(today))
				st.Pop()
			}
			return layout.Dimensions{Size: image.Pt(w, 6*cell)}
		},
	)
}

func (s DatePickerStyle) day(gtx layout.Context, c *widget.Clickable, day time.Time, inMonth, selected, today bool) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.DescriptionOp(th.isoDate(day)).Add(gtx.Ops)
		semantic.SelectedOp(selected).Add(gtx.Ops)
		st := clickState(gtx, th, c)
		cell := gtx.Constraints.Min.X
		r := cell/2 - gtx.Dp(3)
		center := image.Pt(cell/2, cell/2)
		sel := th.AnimateBool(gtx, c, slotValue, selected, th.Motion.Fast)
		fillCircle(gtx, center, r, WithAlpha(sc.Text, 0.07*st.hover+0.08*st.press))
		fillCircle(gtx, center, int(float32(r)*(0.6+0.4*sel)), WithAlpha(sc.Primary.Base, sel))
		col := sc.Text
		if !inMonth {
			col = sc.TextDisabled
		}
		if today {
			col = sc.Primary.Base
			if sel < 0.5 {
				ring := image.Rectangle{Min: center.Sub(image.Pt(r, r)), Max: center.Add(image.Pt(r, r))}
				strokeRRect(gtx, ring, r, float32(gtx.Dp(1)), sc.Primary.Base)
			}
		}
		col = Mix(col, sc.Primary.On, sel)
		l := Text(th, Body, dayNumbers[day.Day()])
		if today || selected {
			l.Weight = th.Type[BodyStrong].Weight
		}
		m := op.Record(gtx.Ops)
		lg := gtx
		lg.Constraints.Min = image.Point{}
		ld := l.layoutColor(lg, col)
		call := m.Stop()
		o := op.Offset(image.Pt((cell-ld.Size.X)/2, (cell-ld.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		o.Pop()
		focusRingInside(gtx, th, image.Rectangle{Min: center.Sub(image.Pt(r, r)), Max: center.Add(image.Pt(r, r))}, r, st.focus)
		return layout.Dimensions{Size: image.Pt(cell, cell)}
	})
}

// glyphButton is a small ghost button showing a glyph.
func glyphButton(th *Theme, c *widget.Clickable, g GlyphKind, desc string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			semantic.DescriptionOp(desc).Add(gtx.Ops)
			st := clickState(gtx, th, c)
			s := gtx.Dp(th.dense(34))
			rect := image.Rectangle{Max: image.Pt(s, s)}
			fillRRect(gtx, rect, s/2, stateOverlay(th.Scheme.Text, st.hover, st.press))
			is := gtx.Dp(20)
			o := op.Offset(image.Pt((s-is)/2, (s-is)/2)).Push(gtx.Ops)
			col := th.Scheme.TextMuted
			if !gtx.Enabled() {
				col = th.Scheme.TextDisabled
			}
			drawGlyph(gtx, g, float32(is), col)
			o.Pop()
			focusRingInside(gtx, th, rect, s/2, st.focus)
			return layout.Dimensions{Size: rect.Max}
		})
	}
}

// DateField is the state of a field that opens a calendar.
type DateField struct {
	Picker DatePicker
	Popup  Popup
	field  widget.Clickable
	seen   [2]time.Time
	picks  int
	init   bool
}

// DateFieldStyle draws a field showing the picked date.
type DateFieldStyle struct {
	State       *DateField
	Label       string
	Placeholder string
	// Format formats a date for the field.
	Format   func(time.Time) string
	Calendar DatePickerStyle
	th       *Theme
}

// DateInput returns a date field for d.
func DateInput(th *Theme, d *DateField, label string) DateFieldStyle {
	format := th.Strings.Dates.Day
	if format == nil {
		format = EnglishDates.Day
	}
	return DateFieldStyle{
		State: d, Label: label, Placeholder: th.Strings.PickDate,
		Format:   format,
		Calendar: Calendar(th, &d.Picker),
		th:       th,
	}
}

// Layout draws the field; clicking it opens the calendar.
func (s DateFieldStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	st := s.State
	if st.field.Clicked(gtx) {
		st.Popup.Toggle()
	}
	if !st.init {
		st.init = true
		st.seen = [2]time.Time{st.Picker.Start, st.Picker.End}
	}
	if p := &st.Picker; p.Start != st.seen[0] || p.End != st.seen[1] || p.picks != st.picks {
		st.picks = p.picks
		st.seen = [2]time.Time{p.Start, p.End}
		if !p.Range || !p.End.IsZero() {
			st.Popup.Close()
		}
	}
	txt := ""
	if p := st.Picker; !p.Start.IsZero() {
		txt = s.Format(p.Start)
		if p.Range && !p.End.IsZero() {
			txt += " – " + s.Format(p.End)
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
			dims := triggerField(gtx, th, &st.field, txt, s.Placeholder, GlyphCalendar, st.Popup.IsOpen())
			th.layoutPopup(gtx, &st.Popup, dims.Size, popupPlacement{Gap: 6}, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(12).Layout(gtx, s.Calendar.Layout)
			})
			return dims
		},
	)
}

// triggerField draws a read-only field that opens a popup.
func triggerField(gtx layout.Context, th *Theme, c *widget.Clickable, txt, placeholder string, g GlyphKind, open bool) layout.Dimensions {
	sc := &th.Scheme
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		cs := clickState(gtx, th, c)
		o := th.AnimateBool(gtx, c, slotExtra, open, th.Motion.Fast)
		w := gtx.Constraints.Max.X
		h := gtx.Dp(th.dense(40))
		rect := image.Rectangle{Max: image.Pt(w, h)}
		rr := gtx.Dp(th.Radius.Md)
		border := Mix(Mix(sc.Border, sc.BorderStrong, cs.hover), sc.Primary.Base, o)
		bg := sc.Surface
		if !gtx.Enabled() {
			bg, border = sc.SurfaceSunken, sc.Border
		}
		if o > 0 {
			halo := gtx.Dp(3)
			fillRRect(gtx, rect.Inset(-halo), rr+halo, WithAlpha(sc.Primary.Base, 0.18*o))
		}
		fillRRect(gtx, rect, rr, bg)
		strokeRRect(gtx, rect, rr, float32(gtx.Dp(1)), border)
		padX := gtx.Dp(12)
		col := sc.Text
		if txt == "" {
			txt, col = placeholder, sc.TextSubtle
		}
		if !gtx.Enabled() {
			col = sc.TextDisabled
		}
		cg := gtx
		cg.Constraints = layout.Constraints{Min: image.Pt(w-2*padX, 0), Max: image.Pt(w-2*padX, h)}
		m := op.Record(gtx.Ops)
		d := flexRow(cg, layout.Flex{Alignment: layout.Middle},
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return startInset(gtx, layout.Inset{Right: 8}).Layout(gtx, Glyph(g, 18, sc.TextSubtle))
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				l := Text(th, Body, txt)
				l.MaxLines = 1
				return l.layoutColor(gtx, col)
			}),
		)
		call := m.Stop()
		off := op.Offset(image.Pt(padX, (h-d.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		focusRingInside(gtx, th, rect, rr, cs.focus)
		return layout.Dimensions{Size: rect.Max}
	})
}

// dayNumbers are the day-of-month labels, made once.
var dayNumbers = func() (out [32]string) {
	for i := range out {
		out[i] = strconv.Itoa(i)
	}
	return
}()

// isoDate caches the YYYY-MM-DD names of days, which screen readers
// announce, so a calendar draws without formatting 42 dates each frame.
func (th *Theme) isoDate(t time.Time) string {
	k := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	if s, ok := th.isoDates[k]; ok {
		return s
	}
	if th.isoDates == nil || len(th.isoDates) > 4096 {
		th.isoDates = make(map[time.Time]string)
	}
	s := t.Format("2006-01-02")
	th.isoDates[k] = s
	return s
}

// monthTitle formats the shown month's title, reusing the last one while
// the month and the labels stay the same.
func (s DatePickerStyle) monthTitle() string {
	d := s.State
	if d.title == "" || !d.titleFor.Equal(d.month) || d.titleOf != s.Labels.Weekdays {
		d.title = s.Labels.Month(d.month)
		d.titleFor, d.titleOf = d.month, s.Labels.Weekdays
	}
	return d.title
}
