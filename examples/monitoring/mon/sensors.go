// SPDX-License-Identifier: Apache-2.0

package mon

import (
	"math"

	"github.com/Poseidoncode/fish/controls"
)

// Limits are the warning and alarm limits of a sensor. NaN means no
// limit.
type Limits struct {
	LoAlarm, LoWarn, HiWarn, HiAlarm float64
}

var none = math.NaN()

// Status reads v against the limits.
func (l Limits) Status(v float64) controls.Status { return l.StatusFrom(controls.Normal, v, 0) }

// StatusFrom reads v against the limits coming from status prev: to fall
// back to a lower status, v must clear the limit by deadband. Without
// this hysteresis a noisy value next to a limit raises an alarm with
// every sample (alarm chattering).
func (l Limits) StatusFrom(prev controls.Status, v, deadband float64) controls.Status {
	exceeds := func(hi, lo float64, held bool) bool {
		d := 0.0
		if held {
			d = deadband
		}
		return v >= hi-d || v <= lo+d
	}
	switch {
	case exceeds(l.HiAlarm, l.LoAlarm, prev == controls.Fault):
		return controls.Fault
	case exceeds(l.HiWarn, l.LoWarn, prev == controls.Warning || prev == controls.Fault):
		return controls.Warning
	}
	return controls.Normal
}

// Sensor is one measurement point of the plant.
type Sensor struct {
	Tag string
	// Name holds the name in English, Chinese and German.
	Name     [numLanguages]string
	Unit     string
	Min, Max float64 // the range of the gauge and of the simulator
	Decimals int
	Limits   Limits
	// Pair is a related sensor drawn on the trend's right axis, or -1.
	Pair int

	// Simulation: the value moves around Base by Swing over Period
	// seconds, with Noise.
	Base, Swing, Period, Noise float64
}

// Sensors returns the 20 sensors of the example plant.
func Sensors() []Sensor {
	t := func(tag, en, zh, de string, base float64, hiWarn, hiAlarm float64) Sensor {
		return Sensor{Tag: tag, Name: [numLanguages]string{en, zh, de}, Unit: "°C", Min: 0, Max: 120, Decimals: 1,
			Limits: Limits{none, none, hiWarn, hiAlarm}, Pair: -1, Base: base, Swing: 4, Period: 900, Noise: 0.3}
	}
	p := func(tag, en, zh, de string, base float64) Sensor {
		return Sensor{Tag: tag, Name: [numLanguages]string{en, zh, de}, Unit: "bar", Min: 0, Max: 10, Decimals: 2,
			Limits: Limits{1, 1.5, 7, 8.5}, Pair: -1, Base: base, Swing: 0.4, Period: 600, Noise: 0.04}
	}
	f := func(tag, en, zh, de string, base float64) Sensor {
		return Sensor{Tag: tag, Name: [numLanguages]string{en, zh, de}, Unit: "m³/h", Min: 0, Max: 200, Decimals: 1,
			Limits: Limits{20, 40, none, none}, Pair: -1, Base: base, Swing: 10, Period: 1200, Noise: 1.5}
	}
	l := func(tag, en, zh, de string, base float64) Sensor {
		return Sensor{Tag: tag, Name: [numLanguages]string{en, zh, de}, Unit: "%", Min: 0, Max: 100, Decimals: 0,
			Limits: Limits{5, 15, 85, 95}, Pair: -1, Base: base, Swing: 12, Period: 3600, Noise: 0.4}
	}
	v := func(tag, en, zh, de string, base float64) Sensor {
		return Sensor{Tag: tag, Name: [numLanguages]string{en, zh, de}, Unit: "mm/s", Min: 0, Max: 20, Decimals: 2,
			Limits: Limits{none, none, 7.1, 11}, Pair: -1, Base: base, Swing: 0.6, Period: 300, Noise: 0.25}
	}
	s := []Sensor{
		t("TT-101", "Boiler outlet", "鍋爐出口溫度", "Kesselaustritt", 78, 85, 95),
		t("TT-102", "Boiler return", "鍋爐回水溫度", "Kesselrücklauf", 61, 75, 90),
		t("TT-103", "Heat exchanger", "熱交換器溫度", "Wärmetauscher", 70, 82, 92),
		t("TT-104", "Reactor jacket", "反應槽夾套溫度", "Reaktormantel", 55, 70, 80),
		t("TT-105", "Cooling water in", "冷卻水進水溫度", "Kühlwasser Vorlauf", 22, 30, 35),
		t("TT-106", "Cooling water out", "冷卻水出水溫度", "Kühlwasser Rücklauf", 29, 38, 45),
		p("PT-201", "Steam header", "蒸汽集管壓力", "Dampfsammler", 5.2),
		p("PT-202", "Feed pump discharge", "給水泵出口壓力", "Speisepumpe Druck", 6.1),
		p("PT-203", "Reactor", "反應槽壓力", "Reaktor", 3.4),
		p("PT-204", "Instrument air", "儀表空氣壓力", "Instrumentenluft", 6.0),
		f("FT-301", "Feed water", "給水流量", "Speisewasser", 120),
		f("FT-302", "Cooling water", "冷卻水流量", "Kühlwasser", 150),
		f("FT-303", "Product", "產品流量", "Produkt", 64),
		l("LT-401", "Feed tank", "給水槽液位", "Speisewasserbehälter", 62),
		l("LT-402", "Product tank", "產品槽液位", "Produktbehälter", 48),
		l("LT-403", "Chemical dosing", "加藥槽液位", "Dosierbehälter", 30),
		v("VT-501", "Feed pump 1", "給水泵 1 振動", "Speisepumpe 1", 2.8),
		v("VT-502", "Feed pump 2", "給水泵 2 振動", "Speisepumpe 2", 3.1),
		v("VT-503", "Cooling fan", "冷卻風扇振動", "Kühlventilator", 4.2),
		v("VT-504", "Agitator", "攪拌機振動", "Rührwerk", 3.6),
	}
	s[0].Pair = 6  // boiler outlet with steam header pressure
	s[3].Pair = 8  // reactor jacket with reactor pressure
	s[10].Pair = 7 // feed water flow with feed pump pressure
	return s
}
