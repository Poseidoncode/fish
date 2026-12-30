// SPDX-License-Identifier: Apache-2.0

// Package controls draws the display parts of engineering and monitoring
// screens with Fish's theme: a gauge, a status indicator, a large value
// readout and an alarm list.
//
// Experimental: the package may change in any Fish v1.x release; Fish's
// v1 compatibility promise does not cover it. Its design is in
// docs/rfc/controls.md.
//
// controls only draws and takes input. It never talks to devices, decides
// what an alarm is or interlocks anything: values, statuses and alarms
// come from the program, and acknowledging an alarm only reports the
// acknowledgement back to it.
//
// Like Fish's components, a control is a state value owned by the program
// and a style built every frame:
//
//	var g controls.Gauge
//	...
//	gs := controls.GaugeOf(th, &g, temperature)
//	gs.Max, gs.Unit, gs.Label = 120, "°C", "Boiler"
//	gs.Layout(gtx)
//
// The gauge, indicator and readout are displays: they take no keyboard
// focus, and describe themselves to screen readers. The alarm list works
// from the keyboard.
package controls
