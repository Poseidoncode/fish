// SPDX-License-Identifier: Apache-2.0

package controls_test

import (
	"fmt"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/controls"
	"github.com/Poseidoncode/fish/fish"
)

// A gauge with a warning and a fault range. The zones live in a variable
// that lasts across frames, like the Gauge itself.
func ExampleGaugeOf() {
	th := fish.NewTheme()
	var g controls.Gauge
	zones := []controls.Zone{
		{From: 70, To: 85, Intent: fish.Caution},
		{From: 85, To: 100, Intent: fish.Critical},
	}
	temperature := 64.5
	_ = func(gtx layout.Context) layout.Dimensions {
		gs := controls.GaugeOf(th, &g, temperature)
		gs.Min, gs.Max = 0, 100
		gs.Label, gs.Unit = "Coolant", "°C"
		gs.Decimals = 1
		gs.Zones = zones
		return gs.Layout(gtx)
	}
}

// A status light with its word, and a readout whose arrow follows the
// value.
func ExampleIndicatorOf() {
	th := fish.NewTheme()
	var r controls.Readout
	prev, cur := 4.10, 4.32
	_ = func(gtx layout.Context) layout.Dimensions {
		return fish.Column(gtx, fish.S3,
			controls.IndicatorOf(th, controls.Warning, "Pump 2").Layout,
			func(gtx layout.Context) layout.Dimensions {
				rs := controls.ReadoutOf(th, &r, cur)
				rs.Label, rs.Unit, rs.Decimals = "Pressure", "bar", 2
				rs.Trend = controls.TrendOf(prev, cur, 0.05)
				return rs.Layout(gtx)
			},
		)
	}
}

// TrendOf ignores changes within the deadband.
func ExampleTrendOf() {
	fmt.Println(controls.TrendOf(4.10, 4.32, 0.05) == controls.Up)
	fmt.Println(controls.TrendOf(4.10, 4.12, 0.05) == controls.Flat)
	// Output:
	// true
	// true
}
