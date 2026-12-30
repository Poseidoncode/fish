# Live chart

[`examples/cookbook/live-chart`](../../examples/cookbook/live-chart/main.go)
draws an oven temperature that a sensor goroutine reports ten times a
second, with a warning band from 75 °C, an alarm line at 85 °C and a
readout that turns orange or red.

## From the sensor to the chart

The sensor puts samples in a small mailbox, a slice behind a mutex. Each
frame the window takes everything new and pushes it into a
`charts.Ring`, which keeps the latest 3,600 points:

```go
u.box.take(func(s sample) {
	u.temp.Push(s.t, s.v)
	u.last = s.v
})
```

The lock is held only to swap two slices, so neither side waits for the
other and no samples are lost between frames. The sensor calls the
window's `Invalidate` after each put.

## Following and limits

`Chart.Follow` keeps the newest point at the right edge; the Pause switch
turns it off so you can pan and zoom. Limits are marks:

```go
return charts.LineChart(th, &u.chart, charts.Line{Name: "Temperature", Data: u.temp}).Marks(
	charts.HBand(warnAt, alarmAt, "Warning"),
	charts.Threshold(alarmAt, "Alarm 85 °C"),
)
```

A `controls.Readout` with a `Status` shows the latest value with its
state in words as well as color.

## Tests

One test feeds samples by hand and checks the status; another runs the
real sensor at 200 samples a second. Run them with `-race`.
