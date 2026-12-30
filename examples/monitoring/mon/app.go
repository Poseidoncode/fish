// SPDX-License-Identifier: Apache-2.0

// Package mon is Fish's monitoring example: 20 simulated sensors with
// live trends, thresholds, gauges, status lights and an alarm list, built
// from fish, charts and controls. The program in the parent directory
// opens it in a window and feeds it from a simulator; the tests here
// drive it without one.
//
// Data reaches the UI through a Store and nothing else, so the UI
// packages never depend on a protocol: replace the simulator with an OPC
// UA, Modbus or MQTT client that pushes samples into the Store.
package mon

import (
	"image"
	"math"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/charts"
	"github.com/Poseidoncode/fish/controls"
	"github.com/Poseidoncode/fish/fish"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

// History is how much data each sensor keeps, in samples. At one sample
// a second it is an hour; memory stays the same however long the program
// runs.
const History = 3600

// MaxAlarms is the longest alarm list kept. Older alarms that are
// cleared and acknowledged go first.
const MaxAlarms = 500

// Deadband is the hysteresis of the limits, as a fraction of a sensor's
// range: a value must clear a limit by this much to leave its status.
const Deadband = 0.02

// Offline is how long a sensor may stay silent before it shows offline.
const Offline = 5 * time.Second

// trendWindow is the time the trend shows, following the newest data.
const trendWindow = 15 * 60

// gaugeSensors are the sensors with a gauge.
var gaugeSensors = [4]int{0, 6, 10, 13}

type msgKind uint8

const (
	msgHighAlarm msgKind = iota
	msgHighWarn
	msgLowAlarm
	msgLowWarn
	msgNoData
)

// App is the whole monitoring screen. Create it with New.
type App struct {
	Theme *fish.Theme
	// Store is where samples come from. Each frame drains it.
	Store *Store
	// Location is the time zone of alarm times; nil means Local.
	Location *time.Location

	lang    int
	tx      *texts
	sensors []Sensor

	rings  []*charts.Ring
	last   []float64
	lastT  []time.Time
	seen   []bool
	status []controls.Status
	trend  []controls.Trend
	values []valueCache
	now    time.Time // time of the newest sample
	start  time.Time // time of the first sample

	selected int
	tiles    []widget.Clickable
	chart    charts.Chart
	chartFor int
	marks    [6]charts.Mark
	readout  controls.Readout

	gauges [4]controls.Gauge
	zones  [4][]controls.Zone

	alarms    []controls.Alarm
	kinds     []msgKind // the message of each alarm, to translate it
	current   []uint64  // the active alarm of each sensor, or 0
	nextID    uint64
	alarmList controls.AlarmList
	dirty     bool

	summary   string
	summaryOf [3]int
	scroll    widget.List

	ingestFn func(Sample)
	tileFn   func(gtx C, i int) (D, bool)
}

// valueCache keeps a sensor's formatted value until it changes.
type valueCache struct {
	v   float64
	nf  fish.NumberFormat
	s   string
	buf []byte
}

// New returns a monitoring screen of the example's 20 sensors, drawn with
// th, that drains store.
func New(th *fish.Theme, store *Store) *App {
	a := &App{Theme: th, Store: store, sensors: Sensors(), chartFor: -1}
	n := len(a.sensors)
	a.rings = make([]*charts.Ring, n)
	for i := range a.rings {
		a.rings[i] = charts.NewRing(History)
	}
	a.last = make([]float64, n)
	a.lastT = make([]time.Time, n)
	a.seen = make([]bool, n)
	a.status = make([]controls.Status, n)
	a.trend = make([]controls.Trend, n)
	a.values = make([]valueCache, n)
	a.current = make([]uint64, n)
	a.tiles = make([]widget.Clickable, n)
	for i := range a.status {
		a.status[i] = controls.Offline
	}
	for g, si := range gaugeSensors {
		a.zones[g] = zonesOf(a.sensors[si])
	}
	a.chart.XTime = true
	a.scroll.Axis = layout.Vertical
	a.ingestFn = a.Ingest
	a.tileFn = a.tile
	a.SetLanguage(English)
	return a
}

// zonesOf turns a sensor's limits into gauge zones.
func zonesOf(s Sensor) []controls.Zone {
	var z []controls.Zone
	l := s.Limits
	if !math.IsNaN(l.HiWarn) {
		z = append(z, controls.Zone{From: l.HiWarn, To: or(l.HiAlarm, s.Max), Intent: fish.Caution})
	}
	if !math.IsNaN(l.HiAlarm) {
		z = append(z, controls.Zone{From: l.HiAlarm, To: s.Max, Intent: fish.Critical})
	}
	if !math.IsNaN(l.LoWarn) {
		z = append(z, controls.Zone{From: or(l.LoAlarm, s.Min), To: l.LoWarn, Intent: fish.Caution})
	}
	if !math.IsNaN(l.LoAlarm) {
		z = append(z, controls.Zone{From: s.Min, To: l.LoAlarm, Intent: fish.Critical})
	}
	return z
}

func or(v, alt float64) float64 {
	if math.IsNaN(v) {
		return alt
	}
	return v
}

// SetLanguage switches the screen and Fish's own words to English,
// Chinese or German.
func (a *App) SetLanguage(l int) {
	a.lang = l
	a.tx = &allTexts[l]
	a.Theme.Strings = fishStrings[l]
	for i := range a.alarms {
		a.alarms[i].Message = a.message(a.kinds[i])
	}
	a.summaryOf = [3]int{-1, -1, -1}
	a.dirty = true
}

// Select shows sensor i in the trend.
func (a *App) Select(i int) { a.selected = i }

// Status returns the status of sensor i.
func (a *App) Status(i int) controls.Status { return a.status[i] }

// Alarms returns the alarm list, with the user's acknowledgements.
func (a *App) Alarms() []controls.Alarm { return a.alarms }

func (a *App) message(k msgKind) string {
	switch k {
	case msgHighAlarm:
		return a.tx.highAlarm
	case msgHighWarn:
		return a.tx.highWarn
	case msgLowAlarm:
		return a.tx.lowAlarm
	case msgLowWarn:
		return a.tx.lowWarn
	}
	return a.tx.noData
}

// Ingest takes one sample. Layout calls it for everything in the Store;
// tests call it directly.
func (a *App) Ingest(s Sample) {
	i := s.Sensor
	if i < 0 || i >= len(a.sensors) {
		return
	}
	a.rings[i].Push(float64(s.Time.Unix()), s.Value)
	sn := &a.sensors[i]
	if a.seen[i] {
		a.trend[i] = controls.TrendOf(a.last[i], s.Value, (sn.Max-sn.Min)*0.002)
	}
	a.last[i], a.lastT[i], a.seen[i] = s.Value, s.Time, true
	if s.Time.After(a.now) {
		a.now = s.Time
	}
	if a.start.IsZero() || s.Time.Before(a.start) {
		a.start = s.Time
	}
	prev := a.status[i]
	if prev == controls.Offline {
		prev = controls.Normal
	}
	a.setStatus(i, sn.Limits.StatusFrom(prev, s.Value, (sn.Max-sn.Min)*Deadband))
}

// checkOffline marks sensors that went silent.
func (a *App) checkOffline() {
	if a.now.IsZero() {
		return
	}
	for i := range a.sensors {
		since := a.start
		if a.seen[i] {
			since = a.lastT[i]
		}
		if a.now.Sub(since) > Offline {
			a.setStatus(i, controls.Offline)
		}
	}
}

// setStatus changes the status of sensor i, clearing its alarm and
// raising a new one when the status is not Normal. The program decides
// what an alarm is; controls only shows the list.
func (a *App) setStatus(i int, st controls.Status) {
	if a.status[i] == st {
		return
	}
	a.status[i] = st
	if id := a.current[i]; id != 0 {
		if j := a.alarmIndex(id); j >= 0 {
			a.alarms[j].Active = false
		}
		a.current[i] = 0
	}
	a.dirty = true
	if st == controls.Normal || !a.seen[i] {
		return
	}
	kind, prio := msgNoData, controls.Low
	l := a.sensors[i].Limits
	v := a.last[i]
	switch st {
	case controls.Fault:
		kind, prio = msgLowAlarm, controls.Critical
		if v >= l.HiAlarm {
			kind = msgHighAlarm
		}
	case controls.Warning:
		kind, prio = msgLowWarn, controls.High
		if v >= l.HiWarn {
			kind = msgHighWarn
		}
	}
	a.nextID++
	t := a.now
	if st != controls.Offline {
		t = a.lastT[i]
	}
	a.alarms = append(a.alarms, controls.Alarm{
		ID: a.nextID, Time: t, Source: a.sensors[i].Tag, Message: a.message(kind),
		Priority: prio, Active: true,
	})
	a.kinds = append(a.kinds, kind)
	a.current[i] = a.nextID
	a.prune()
}

func (a *App) alarmIndex(id uint64) int {
	for j := len(a.alarms) - 1; j >= 0; j-- {
		if a.alarms[j].ID == id {
			return j
		}
	}
	return -1
}

// prune keeps at most MaxAlarms alarms, dropping the oldest that are
// cleared and acknowledged, then the oldest cleared ones.
func (a *App) prune() {
	for pass := 0; pass < 2 && len(a.alarms) > MaxAlarms; pass++ {
		j := 0
		drop := len(a.alarms) - MaxAlarms
		for k := range a.alarms {
			al := a.alarms[k]
			if drop > 0 && !al.Active && (al.Acked || pass == 1) {
				drop--
				continue
			}
			a.alarms[j], a.kinds[j] = al, a.kinds[k]
			j++
		}
		a.alarms, a.kinds = a.alarms[:j], a.kinds[:j]
	}
}

// update drains the store and applies acknowledgements.
func (a *App) update(gtx C) {
	if a.Store != nil {
		a.Store.Drain(a.ingestFn)
	}
	a.checkOffline()
	for _, id := range a.alarmList.Acknowledged() {
		if j := a.alarmIndex(id); j >= 0 && !a.alarms[j].Acked {
			a.alarms[j].Acked = true
			a.dirty = true
		}
	}
	for i := range a.tiles {
		if a.tiles[i].Clicked(gtx) {
			a.selected = i
		}
	}
	if a.dirty {
		a.dirty = false
		a.alarmList.Set(a.alarms)
	}
}

// Layout draws the screen over the space offered by gtx.
func (a *App) Layout(gtx C) D {
	a.update(gtx)
	th := a.Theme
	return th.Root(gtx, func(gtx C) D {
		fill(gtx, th.Scheme.Background)
		return layout.UniformInset(fish.S4).Layout(gtx, func(gtx C) D {
			if fish.Breakpoint(gtx) == fish.ExpandedWindow {
				return a.wide(gtx)
			}
			return a.narrow(gtx)
		})
	})
}

func (a *App) wide(gtx C) D {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(a.header),
		layout.Rigid(fish.Gap(fish.S3)),
		layout.Flexed(0.62, func(gtx C) D {
			return layout.Flex{}.Layout(gtx,
				layout.Flexed(1.3, func(gtx C) D {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Flexed(1, a.trendCard),
						layout.Rigid(fish.Gap(fish.S3)),
						layout.Rigid(a.gaugeCard),
					)
				}),
				layout.Rigid(fish.Gap(fish.S3)),
				layout.Flexed(1, a.sensorCard),
			)
		}),
		layout.Rigid(fish.Gap(fish.S3)),
		layout.Flexed(0.38, a.alarmCard),
	)
}

func (a *App) narrow(gtx C) D {
	parts := [...]layout.Widget{
		a.header,
		func(gtx C) D { gtx.Constraints.Max.Y = gtx.Dp(420); return a.trendCard(gtx) },
		a.gaugeCard,
		a.sensorCard,
		func(gtx C) D {
			gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = gtx.Dp(360), gtx.Dp(360)
			return a.alarmCard(gtx)
		},
	}
	return fish.List(a.Theme, &a.scroll).Layout(gtx, len(parts), func(gtx C, i int) D {
		return layout.Inset{Bottom: fish.S3}.Layout(gtx, parts[i])
	})
}

// header shows the title and how many sensors need attention.
func (a *App) header(gtx C) D {
	th := a.Theme
	var n [3]int // faults, warnings, offline
	for _, s := range a.status {
		switch s {
		case controls.Fault:
			n[0]++
		case controls.Warning:
			n[1]++
		case controls.Offline:
			n[2]++
		}
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(fish.Text(th, fish.Heading, a.tx.title).Layout),
		layout.Flexed(1, func(gtx C) D { return D{Size: image.Pt(gtx.Constraints.Min.X, 0)} }),
		layout.Rigid(func(gtx C) D {
			if n == [3]int{} {
				return fish.Badge(th, fish.Positive, a.tx.allNormal).Layout(gtx)
			}
			if n != a.summaryOf {
				a.summaryOf = n
				a.summary = ""
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(a.countBadge(n[0], fish.Critical, a.tx.faults)),
				layout.Rigid(fish.Gap(6)),
				layout.Rigid(a.countBadge(n[1], fish.Caution, a.tx.warnings)),
				layout.Rigid(fish.Gap(6)),
				layout.Rigid(a.countBadge(n[2], fish.Neutral, a.tx.offline)),
			)
		}),
	)
}

func (a *App) countBadge(n int, intent fish.Intent, word string) layout.Widget {
	return func(gtx C) D {
		if n == 0 {
			return D{}
		}
		b := fish.Badge(a.Theme, intent, word+" "+itoa(n))
		b.Dot = true
		return b.Layout(gtx)
	}
}

func (a *App) card(gtx C, title string, w layout.Widget) D {
	th := a.Theme
	c := fish.Card(th)
	c.Padding = fish.S4
	gtx.Constraints.Min = gtx.Constraints.Max
	return c.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(fish.Text(th, fish.Subheading, title).Layout),
			layout.Rigid(fish.Gap(fish.S2)),
			layout.Flexed(1, w),
		)
	})
}

// trendCard shows the selected sensor as a readout over its trend, with
// its limits as marks and its paired sensor on the right axis.
func (a *App) trendCard(gtx C) D {
	th := a.Theme
	i := a.selected
	sn := &a.sensors[i]
	return a.card(gtx, a.tx.trend, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				r := controls.ReadoutOf(th, &a.readout, a.last[i])
				r.Label = sn.Tag + " · " + sn.Name[a.lang]
				r.Unit, r.Decimals, r.Trend, r.Status = sn.Unit, sn.Decimals, a.trend[i], a.status[i]
				r.Words = controlWords[a.lang]
				if !a.seen[i] {
					r.Value = math.NaN()
				}
				return r.Layout(gtx)
			}),
			layout.Rigid(fish.Gap(fish.S2)),
			layout.Flexed(1, func(gtx C) D {
				if a.rings[i].Len() < 2 {
					return layout.Center.Layout(gtx, fish.Text(th, fish.Body, a.tx.waiting).Muted().Layout)
				}
				a.followTrend(i)
				lines := 1
				var pair charts.Line
				if p := sn.Pair; p >= 0 {
					lines = 2
					pair = charts.Line{Name: a.sensors[p].Tag, Data: a.rings[p], Axis: charts.Right}
				}
				main := charts.Line{Name: sn.Tag, Data: a.rings[i]}
				var cs charts.LineChartStyle
				if lines == 2 {
					cs = charts.LineChart(th, &a.chart, main, pair)
				} else {
					cs = charts.LineChart(th, &a.chart, main)
				}
				return cs.Marks(a.trendMarks(sn)...).Layout(gtx)
			}),
		)
	})
}

// followTrend shows the last trendWindow seconds of a newly selected
// sensor and follows new data.
func (a *App) followTrend(i int) {
	if a.chartFor == i {
		return
	}
	a.chartFor = i
	last := float64(a.lastT[i].Unix())
	a.chart.SetView(charts.View{X0: last - trendWindow, X1: last})
	a.chart.Follow = true
}

// trendMarks returns the limits of sn as marks: the normal band, the
// warning limits as dashed lines and the alarm limits as thresholds.
func (a *App) trendMarks(sn *Sensor) []charts.Mark {
	l := sn.Limits
	m := a.marks[:0]
	lo, hi := or(l.LoWarn, sn.Min), or(l.HiWarn, sn.Max)
	m = append(m, charts.HBand(lo, hi, a.tx.normalBand))
	if !math.IsNaN(l.HiWarn) {
		m = append(m, charts.Mark{Kind: charts.MarkHLine, Y0: l.HiWarn, Intent: fish.Caution, Dashed: true, Label: a.tx.warnLimit})
	}
	if !math.IsNaN(l.HiAlarm) {
		m = append(m, charts.Threshold(l.HiAlarm, a.tx.alarmLimit))
	}
	if !math.IsNaN(l.LoWarn) {
		m = append(m, charts.Mark{Kind: charts.MarkHLine, Y0: l.LoWarn, Intent: fish.Caution, Dashed: true, Label: a.tx.warnLimit})
	}
	if !math.IsNaN(l.LoAlarm) {
		m = append(m, charts.Threshold(l.LoAlarm, a.tx.alarmLimit))
	}
	return m
}

func (a *App) gaugeCard(gtx C) D {
	th := a.Theme
	return a.cardRigid(gtx, a.tx.gauges, func(gtx C) D {
		// Equal shares, so the four gauges are the same size.
		size := unit.Dp(min(150, float32(gtx.Constraints.Max.X)/gtx.Metric.PxPerDp/4.4))
		return layout.Flex{}.Layout(gtx,
			a.gauge(th, 0, size), a.gauge(th, 1, size), a.gauge(th, 2, size), a.gauge(th, 3, size),
		)
	})
}

func (a *App) gauge(th *fish.Theme, g int, size unit.Dp) layout.FlexChild {
	return layout.Flexed(1, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.N.Layout(gtx, func(gtx C) D { return a.gaugeOf(gtx, th, g, size) })
	})
}

func (a *App) gaugeOf(gtx C, th *fish.Theme, g int, size unit.Dp) D {
	{
		si := gaugeSensors[g]
		sn := &a.sensors[si]
		s := controls.GaugeOf(th, &a.gauges[g], a.last[si])
		s.Min, s.Max, s.Unit, s.Label, s.Decimals, s.Zones = sn.Min, sn.Max, sn.Unit, sn.Tag, sn.Decimals, a.zones[g]
		s.Words = controlWords[a.lang]
		s.Size = size
		if !a.seen[si] {
			s.Value = math.NaN()
		}
		return s.Layout(gtx)
	}
}

// cardRigid is a card as tall as its content.
func (a *App) cardRigid(gtx C, title string, w layout.Widget) D {
	th := a.Theme
	c := fish.Card(th)
	c.Padding = fish.S4
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	gtx.Constraints.Min.Y = 0
	return c.Layout(gtx, func(gtx C) D {
		return fish.Column(gtx, fish.S2, fish.Text(th, fish.Subheading, title).Layout, w)
	})
}

// sensorCard shows a tile for every sensor; a click shows it in the
// trend.
func (a *App) sensorCard(gtx C) D {
	return a.card(gtx, a.tx.sensors, func(gtx C) D {
		cols := 4
		if gtx.Constraints.Max.X < gtx.Dp(440) {
			cols = 2
		}
		return gridFunc(gtx, cols, gtx.Dp(fish.S2), len(a.sensors), a.tileFn)
	})
}

func (a *App) tile(gtx C, i int) (D, bool) {
	th := a.Theme
	sn := &a.sensors[i]
	c := fish.Card(th)
	c.Padding, c.Elevation, c.Clickable = fish.S2, fish.Flat, &a.tiles[i]
	if i == a.selected {
		c.Background = th.Scheme.Primary.Soft
	}
	return c.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return fish.Column(gtx, 2,
			func(gtx C) D {
				ind := controls.IndicatorOf(th, a.status[i], sn.Tag)
				ind.Compact, ind.Words, ind.Size = true, controlWords[a.lang], 10
				return ind.Layout(gtx)
			},
			func(gtx C) D {
				return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
					layout.Rigid(fish.Text(th, fish.Subheading, a.valueText(i)).Layout),
					layout.Rigid(fish.Gap(3)),
					layout.Rigid(fish.Text(th, fish.Caption, sn.Unit).Muted().Layout),
				)
			},
		)
	}), true
}

// valueText returns sensor i's value, formatted when it changes.
func (a *App) valueText(i int) string {
	vc := &a.values[i]
	nf := a.Theme.Strings.Numbers
	v := a.last[i]
	if !a.seen[i] {
		return "—"
	}
	if vc.s != "" && vc.v == v && vc.nf == nf {
		return vc.s
	}
	vc.v, vc.nf = v, nf
	vc.buf = nf.Append(vc.buf[:0], v, a.sensors[i].Decimals)
	vc.s = string(vc.buf)
	return vc.s
}

func (a *App) alarmCard(gtx C) D {
	return a.card(gtx, a.tx.alarms, func(gtx C) D {
		s := controls.AlarmListOf(a.Theme, &a.alarmList)
		s.Words, s.Location = controlWords[a.lang], a.Location
		return s.Layout(gtx)
	})
}
