// SPDX-License-Identifier: Apache-2.0

package controls

import (
	"cmp"
	"image"
	"slices"
	"time"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

// Priority orders alarms; Critical comes first.
type Priority uint8

// Priorities, from the most urgent.
const (
	Critical Priority = iota
	High
	Medium
	Low
)

// Alarm is one alarm as the program reports it.
type Alarm struct {
	// ID identifies the alarm across updates, so the selection follows
	// it.
	ID       uint64
	Time     time.Time
	Source   string // the tag of the equipment, such as "TT-101"
	Message  string
	Priority Priority
	// Active is whether the condition is still present. A cleared alarm
	// stays in the list until it is acknowledged, if the program keeps
	// it.
	Active bool
	Acked  bool
}

// AlarmFilter selects the alarms a list shows.
type AlarmFilter uint8

// The filters of an alarm list: every alarm, those not yet
// acknowledged, or those still active.
const (
	ShowAll AlarmFilter = iota
	ShowUnacknowledged
	ShowActive
)

// AlarmList is the state of an alarm list: the alarms, the filter, the
// selection and what the user acknowledged.
type AlarmList struct {
	// Filter selects the alarms shown. The filter buttons change it.
	Filter AlarmFilter

	table   fish.Table
	group   fish.ButtonGroup
	ack     widget.Clickable
	ackAll  widget.Clickable
	alarms  []Alarm
	keys    []any
	texts   []rowText
	view    []int32
	sorting []sortKey
	viewFor AlarmFilter
	dirty   bool // view needs filtering and sorting
	// unacked reports whether view holds an alarm not acknowledged.
	unacked bool
	pending []uint64
	ver     version

	words    *Words
	loc      *time.Location
	labels   [3]string
	labelSet []string
	columns  []fish.TableColumn
	cellFn   func(gtx layout.Context, row, col int) layout.Dimensions
	keyFn    func(row int) any
	drawFn   layout.Widget
	boundary fish.Boundary
	th       *fish.Theme
	md       func(time.Time) string
}

// rowText holds the formatted text of one alarm, made the first time its
// row is drawn.
type rowText struct {
	id    uint64
	acked bool
	act   bool
	ok    bool
	time  string
	state string
	desc  string
}

// sortKey orders alarms: priority, then newest first, then ID.
type sortKey struct {
	prio Priority
	t    int64 // minus the time, so newer sorts first
	id   uint64
	i    int32
}

// version is a fish.Versioned counter.
type version struct{ n uint64 }

func (v *version) Version() uint64 { return v.n }

// Set replaces the alarms. It copies them, so the program may reuse its
// slice. Alarms the user acknowledged are marked Acked in the list's copy
// until the program sets them again; record Acknowledged in the program's
// data so they stay acknowledged.
func (a *AlarmList) Set(alarms []Alarm) {
	a.alarms = append(a.alarms[:0], alarms...)
	if cap(a.keys) < len(alarms) {
		a.keys = make([]any, len(alarms))
		a.texts = make([]rowText, len(alarms))
	}
	a.keys = a.keys[:len(alarms)]
	a.texts = a.texts[:len(alarms)]
	for i := range a.alarms {
		id := a.alarms[i].ID
		if k, ok := a.keys[i].(uint64); !ok || k != id {
			a.keys[i] = id
		}
	}
	a.dirty = true
	a.ver.n++
	a.table.Resort()
}

// Alarms returns the list's copy of the alarms, with the user's
// acknowledgements.
func (a *AlarmList) Alarms() []Alarm { return a.alarms }

// Acknowledged returns the IDs of the alarms the user acknowledged since
// the last call. The slice is valid until the next frame.
func (a *AlarmList) Acknowledged() []uint64 {
	p := a.pending
	a.pending = a.pending[:0]
	return p
}

// Selected returns the selected alarm, if one is selected and shown.
func (a *AlarmList) Selected() (Alarm, bool) {
	s := a.table.Selected
	if s < 0 || s >= len(a.view) {
		return Alarm{}, false
	}
	return a.alarms[a.view[s]], true
}

// Shown returns how many alarms pass the filter.
func (a *AlarmList) Shown() int {
	a.refresh()
	return len(a.view)
}

// acknowledge marks alarm i acknowledged and reports it.
func (a *AlarmList) acknowledge(i int32) {
	al := &a.alarms[i]
	if al.Acked {
		return
	}
	al.Acked = true
	a.pending = append(a.pending, al.ID)
	a.dirty = true
	a.ver.n++
	a.table.Resort()
}

// refresh filters and sorts the view if the alarms or the filter changed:
// priority first, then newest first.
func (a *AlarmList) refresh() {
	if !a.dirty && a.viewFor == a.Filter {
		return
	}
	a.dirty, a.viewFor = false, a.Filter
	// Sort small keys rather than the alarms: 100,000 alarms sort in a
	// few milliseconds.
	a.sorting = a.sorting[:0]
	for i := range a.alarms {
		al := &a.alarms[i]
		switch {
		case a.Filter == ShowUnacknowledged && al.Acked:
			continue
		case a.Filter == ShowActive && !al.Active:
			continue
		}
		a.sorting = append(a.sorting, sortKey{prio: al.Priority, t: -al.Time.UnixNano(), id: al.ID, i: int32(i)})
	}
	slices.SortFunc(a.sorting, func(x, y sortKey) int {
		if c := cmp.Compare(x.prio, y.prio); c != 0 {
			return c
		}
		if c := cmp.Compare(x.t, y.t); c != 0 {
			return c
		}
		return cmp.Compare(x.id, y.id)
	})
	a.view = a.view[:0]
	a.unacked = false
	for _, k := range a.sorting {
		a.view = append(a.view, k.i)
		a.unacked = a.unacked || !a.alarms[k.i].Acked
	}
	a.table.Resort()
}

// AlarmListStyle draws an AlarmList: filter buttons and acknowledge
// buttons above a table of alarms.
type AlarmListStyle struct {
	State *AlarmList
	// Words, if set, replaces WordsFor(th).
	Words *Words
	// Location is the time zone of the times shown; nil means Local.
	Location *time.Location
	th       *fish.Theme
}

// AlarmListOf returns the style of a.
func AlarmListOf(th *fish.Theme, a *AlarmList) AlarmListStyle {
	return AlarmListStyle{State: a, th: th}
}

// Layout fills the space offered by gtx with the list.
func (s AlarmListStyle) Layout(gtx layout.Context) layout.Dimensions {
	a := s.State
	th := s.th
	w := pickWords(th, s.Words)
	loc := s.Location
	if loc == nil {
		loc = time.Local
	}
	if a.words != w || a.loc != loc || a.th != th || !sameFunc(a.md, th.Strings.Dates.MonthDay) {
		a.words, a.loc, a.th, a.md = w, loc, th, th.Strings.Dates.MonthDay
		a.labels = [3]string{w.All, w.Unacknowledged, w.Active}
		a.labelSet = a.labels[:]
		a.columns = []fish.TableColumn{
			{Title: w.Priority, Width: 92},
			{Title: w.Time, Width: 124},
			{Title: w.Source, Width: 84},
			{Title: w.Message, Weight: 1.2},
			{Title: w.State, Weight: 1.1},
		}
		clear(a.texts)
		a.ver.n++
	}
	if a.cellFn == nil {
		// A new table starts with no row selected.
		a.table.Selected, a.table.SortColumn = -1, -1
		a.cellFn = a.cell
		a.keyFn = a.key
		a.drawFn = a.draw
	}
	if a.group.Selected == nil {
		a.group.Selected = make([]bool, 3)
	}
	a.update(gtx)
	return a.boundary.Layout(gtx, th, a.drawFn, &a.ver)
}

func sameFunc(a, b func(time.Time) string) bool {
	return (a == nil) == (b == nil) && (a == nil || funcPtr(a) == funcPtr(b))
}

// update handles the filter and acknowledge buttons.
func (a *AlarmList) update(gtx layout.Context) {
	for i := range a.group.Selected {
		a.group.Selected[i] = i == int(a.Filter)
	}
	if a.group.Changed() {
		if i := a.group.Index(); i >= 0 {
			a.Filter = AlarmFilter(i)
			a.ver.n++
		}
	}
	a.refresh()
	if a.ack.Clicked(gtx) {
		if s := a.table.Selected; s >= 0 && s < len(a.view) {
			a.acknowledge(a.view[s])
		}
	}
	if a.ackAll.Clicked(gtx) {
		for _, i := range a.view {
			a.acknowledge(i)
		}
	}
	if a.table.SelectionChanged() {
		a.ver.n++
	}
	a.refresh()
}

func (a *AlarmList) draw(gtx layout.Context) layout.Dimensions {
	th := a.th
	w := a.words
	sel, hasSel := a.Selected()
	// Whether any shown alarm waits: refresh finds out, instead of every
	// frame going through all the alarms when none waits.
	unacked := a.unacked
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(fish.ButtonGroupOf(th, &a.group, a.labelSet...).Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, 0)}
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if !hasSel || sel.Acked {
							gtx = gtx.Disabled()
						}
						return fish.SecondaryButton(th, &a.ack, w.Acknowledge).Layout(gtx)
					}),
					layout.Rigid(fish.Gap(8)),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if !unacked {
							gtx = gtx.Disabled()
						}
						return fish.OutlineButton(th, &a.ackAll, w.AcknowledgeAll).Layout(gtx)
					}),
				)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if len(a.view) == 0 {
				return layout.Center.Layout(gtx, fish.Text(th, fish.Body, w.NoAlarms).Muted().Layout)
			}
			ts := fish.DataTable(th, &a.table, a.columns, len(a.view), a.cellFn)
			ts.Key = a.keyFn
			return ts.Layout(gtx)
		}),
	)
}

func (a *AlarmList) key(row int) any { return a.keys[a.view[row]] }

// text returns the formatted text of alarm i.
func (a *AlarmList) text(i int32) *rowText {
	al := &a.alarms[i]
	t := &a.texts[i]
	if t.ok && t.id == al.ID && t.acked == al.Acked && t.act == al.Active {
		return t
	}
	w := a.words
	tm := al.Time.In(a.loc)
	day := tm.Format("Jan 2")
	if a.md != nil {
		day = a.md(tm)
	}
	act := w.Cleared
	if al.Active {
		act = w.Active
	}
	ack := w.Unacknowledged
	if al.Acked {
		ack = w.Acknowledged
	}
	*t = rowText{
		id: al.ID, acked: al.Acked, act: al.Active, ok: true,
		time:  day + " " + tm.Format("15:04:05"),
		state: act + " · " + ack,
	}
	t.desc = priorityWord(w, al.Priority) + ", " + al.Source + ", " + al.Message + ", " + t.state + ", " + t.time
	return t
}

func priorityWord(w *Words, p Priority) string {
	switch p {
	case Critical:
		return w.Critical
	case High:
		return w.High
	case Medium:
		return w.Medium
	}
	return w.Low
}

func priorityIntent(p Priority) fish.Intent {
	switch p {
	case Critical:
		return fish.Critical
	case High:
		return fish.Caution
	case Medium:
		return fish.Info
	}
	return fish.Neutral
}

// cell draws one cell. Unacknowledged alarms are bold; the priority
// cell has a bar of the priority's color.
func (a *AlarmList) cell(gtx layout.Context, row, col int) layout.Dimensions {
	th := a.th
	i := a.view[row]
	al := &a.alarms[i]
	role := fish.Body
	if !al.Acked {
		role = fish.BodyStrong
	}
	line := func(s string) layout.Dimensions {
		l := fish.Text(th, role, s)
		l.MaxLines = 1
		l.Alignment = text.Start
		return l.Layout(gtx)
	}
	switch col {
	case 0:
		t := a.text(i)
		semantic.LabelOp(t.desc).Add(gtx.Ops)
		tone := th.Tone(priorityIntent(al.Priority))
		h := gtx.Dp(20)
		bw := gtx.Dp(4)
		paint.FillShape(gtx.Ops, tone.Base, clip.UniformRRect(image.Rectangle{Max: image.Pt(bw, h)}, bw/2).Op(gtx.Ops))
		cg := gtx
		cg.Constraints.Min.X = 0
		cg.Constraints.Max.X -= bw + gtx.Dp(8)
		d := layout.Inset{Left: 12}.Layout(cg, func(gtx layout.Context) layout.Dimensions {
			l := fish.Text(th, fish.LabelText, priorityWord(a.words, al.Priority)).WithColor(tone.Base)
			l.MaxLines = 1
			return l.Layout(gtx)
		})
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, max(h, d.Size.Y))}
	case 1:
		return line(a.text(i).time)
	case 2:
		return line(al.Source)
	case 3:
		return line(al.Message)
	}
	return line(a.text(i).state)
}
