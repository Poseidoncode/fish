// SPDX-License-Identifier: Apache-2.0

package controls

import (
	"testing"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
)

// BenchmarkAlarmScroll scrolls a list of 100,000 alarms by three rows
// every frame, with the pointer over it, so every frame lays the list out
// and new rows format their text. The v1.3 target is 8 ms per frame.
func BenchmarkAlarmScroll(b *testing.B) {
	th := fish.NewTheme()
	var a AlarmList
	a.Set(sampleAlarms(100_000))
	f := newFrames(1280, 800)
	w := AlarmListOf(th, &a).Layout
	f.frame(th, w)
	f.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(600, 400), Source: pointer.Mouse})
	f.frame(th, w)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if a.table.List.Position.First > 99_000 {
			a.table.List.Position.First = 0
		}
		a.table.List.ScrollBy(3)
		f.frame(th, w)
	}
}

// BenchmarkAlarmSet replaces 100,000 alarms, as a program that refreshes
// its whole list would, and draws the next frame.
func BenchmarkAlarmSet(b *testing.B) {
	th := fish.NewTheme()
	var a AlarmList
	alarms := sampleAlarms(100_000)
	f := newFrames(1280, 800)
	w := AlarmListOf(th, &a).Layout
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		alarms[i%len(alarms)].Acked = !alarms[i%len(alarms)].Acked
		a.Set(alarms)
		f.frame(th, w)
	}
}

// BenchmarkControlsSteady draws a screen of every control in which
// nothing changes.
func BenchmarkControlsSteady(b *testing.B) {
	th := fish.NewTheme()
	var (
		g Gauge
		r Readout
	)
	f := newFrames(1000, 300)
	w := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gs := GaugeOf(th, &g, 88.5)
				gs.Max, gs.Unit, gs.Label, gs.Decimals, gs.Zones = 120, "°C", "Boiler", 1, gaugeZones
				return gs.Layout(gtx)
			}),
			layout.Rigid(IndicatorOf(th, Warning, "Fan").Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				rs := ReadoutOf(th, &r, 1234.5)
				rs.Label, rs.Unit, rs.Decimals, rs.Trend = "Flow", "m³/h", 1, Up
				return rs.Layout(gtx)
			}),
		)
	}
	f.frame(th, w)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f.layout(th, w)
	}
}

// BenchmarkAlarmScrollAcked scrolls 100,000 alarms that are all
// acknowledged. Whether any waits is found when the list changes, not by
// going through every alarm in every frame.
func BenchmarkAlarmScrollAcked(b *testing.B) {
	th := fish.NewTheme()
	var a AlarmList
	al := sampleAlarms(100_000)
	for i := range al {
		al[i].Acked = true
	}
	a.Set(al)
	f := newFrames(1280, 800)
	w := AlarmListOf(th, &a).Layout
	f.frame(th, w)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if a.table.List.Position.First > 99_000 {
			a.table.List.Position.First = 0
		}
		a.table.List.ScrollBy(3)
		f.frame(th, w)
	}
}
