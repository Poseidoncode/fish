# RFC: the charts package

- Status: proposed (v0.6)
- Date: 2026-12-27
- Stability: everything in `charts` is Experimental until the v0.8 API
  review decides its module and promotes or removes each part.

## Goal

Time series, many data points and interactive zoom in a Gio program,
drawn with Fish's theme, at a frame rate where panning a million points
feels like scrolling a list. `charts` only takes data; it does not
connect to databases, MQTT, Modbus or anything else (ADR-001).

## Non-goals

- Reading data from anywhere. Programs fill a series.
- Every chart type. v0.6 has line (with an optional filled area), bar,
  scatter and sparkline. Pie, candlestick, heat map and gauges wait for a
  real need.
- Its own retained scene graph. Charts are Fish components: a state value
  owned by the caller and a style built every frame.

## Data model

```go
// A Series is a sequence of points. Line and area charts need X in
// ascending order; scatter charts take any order. A NaN Y is a gap.
type Series interface {
	Len() int
	At(i int) (x, y float64)
}
```

Two implementations come with the package:

- `Points` holds two slices, `X` and `Y`. Charts read its slices directly,
  without an interface call per point, which is what makes a million
  points cheap.
- `Ring` is a fixed-capacity ring buffer for live data: `Push(x, y)`
  drops the oldest point when full. It never allocates after it is made.

A series that changes reports it through `Version() uint64` (Fish's
`Versioned`); both built-in types do. A chart compares versions to decide
whether its cached drawing is still good. A `Series` without `Version` is
treated as changing every frame.

## Viewport

`Chart` is the state of one chart: the visible range, gesture state and
the buffers that downsampling reuses.

- `Chart.View` is the visible data range `[X0, X1] × [Y0, Y1]`.
- `Chart.Fit()` frames all data; a zero `Chart` fits on its first frame.
- `Chart.AutoY` (default on) fits Y to the visible data every frame.
- Dragging pans X; the mouse wheel or a pinch zooms X around the pointer;
  a double click fits again. `Chart.Follow` keeps the newest point at the
  right edge for live data.
- `Chart.SetView` sets the range from code, for linked charts.

## Axes and ticks

Numeric axes use "nice" steps of 1, 2 or 5 times a power of ten, about one
label per 80 dp horizontally and per 40 dp vertically. A time axis
(`Chart.XTime`) treats X as Unix seconds and picks from fixed steps
(1 s, 5 s, 15 s, 30 s, 1 min, 5 min, 15 min, 30 min, 1 h, 3 h, 6 h,
12 h, 1 day, 1 week, 1 month, 1 year), with labels such as `15:04`,
`Jan 2` and `2006`, in the chart's `Location` (UTC by default). Tick
labels are formatted only when the ticks change, so a steady frame
formats nothing.

## Downsampling

Drawing is decoupled from data size. For a line, the chart finds the
visible index range by binary search on X and walks it once, keeping, for
each pixel column, the first, the minimum, the maximum and the last point.
That keeps every peak and every gap while drawing at most four points per
column, so the drawn path is bounded by `4 × width` points whatever the
data size. Columns with no data stay empty; a NaN breaks the line.

Scatter charts keep one point per occupied cell of a grid the size of a
marker, so a million overlapping points cost as many markers as fit on
the screen.

LTTB (largest triangle three buckets) gives smoother lines when there are
only a few points per column. It is in the package as `LTTB` for programs
that want to reduce data before handing it over; charts don't use it while
drawing, because min/max per column is exact about peaks and cheaper.

## Interaction

- A crosshair follows the pointer and a tooltip lists the X value and the
  nearest value of each series.
- Several series share one chart and one Y axis, each with its own color
  from the theme's palette unless set.

## Caching

The plot is drawn inside a Fish `Boundary`, with the series as
dependencies. While data, view, size and theme stay the same and the
pointer is outside, the recorded drawing is replayed and no point is
visited. Live data changes the version every push, so live charts redraw
every frame, which the downsampling bound keeps cheap.

## Performance targets

Measured by `BenchmarkLinePan` and `BenchmarkLineLive` in `charts`, on the
machine that records `bench/results`:

| Case | Target |
| --- | --- |
| 100,000-point line, panning (every frame redraws) | under 2 ms per frame |
| 1,000,000-point line, panning | under 8 ms per frame |
| Points drawn after downsampling | at most 4 × plot width in pixels |
| Steady frame (nothing changes) | zero allocations |
| Live chart, 10,000-point ring, one push per frame | under 1 ms per frame, zero allocations |

## Testing

- Unit tests for ticks, downsampling (every column keeps its true min and
  max), the ring buffer and viewport math.
- Golden screenshots of each chart type, light and dark.
- Chart types join the steady-frame allocation test.

## Open questions for v0.8

- Whether `charts` gets its own module (`charts/go.mod`, tags
  `charts/v0.x.y`) so `fish` can reach v1.0 without it.
- Logarithmic axes and a second Y axis. (The second Y axis came in v1.2,
  below; logarithmic axes still wait for a need.)

## v1.2: marks, touch, number and date formats, a second Y axis

Added in Fish v1.2 (plan "Fish v1.x 發展計畫"). Everything here is
Experimental like the rest of `charts`.

### Marks

A `Mark` annotates a chart in data units: a horizontal or vertical line
(`HLine`, `VLine`), a band of Y or X values (`HBand`, `VBand`), or a note
with a dot (`Note`). `Threshold` is a dashed red horizontal line that the
Y axis always shows, for a limit such as 80 °C.

```go
charts.LineChart(th, &c, charts.Line{Name: "Temperature", Data: temp}).Marks(
	charts.Threshold(80, "Limit 80 °C"),
	charts.HBand(40, 60, "Normal"),
).Layout(gtx)
```

- Color comes from `Intent` (a `fish.Intent`, through the new
  `Theme.Tone`), so marks follow light, dark and high-contrast schemes;
  `Color` overrides it.
- `Fit` widens a fitted Y axis to keep the mark in view. A threshold above
  every current value is the reason: without it the limit would be off
  screen exactly when values are safe.
- Marks are plain values passed every frame, like the lines. The chart
  compares them with the marks of its last drawing and draws again only
  when they differ, so a steady chart with marks still replays and does not
  allocate.
- Bands are drawn below the data; lines, notes and labels above it.
  Dashes are drawn as rectangles, because marks are always horizontal or
  vertical and a general dash stroker allocates.
- On a bar chart X counts categories.

### Touch

- One finger pans; two fingers pinch to zoom around their midpoint, and
  moving the midpoint pans at the same time.
- A finger that rests for 500 ms without moving more than 8 dp shows the
  crosshair and tooltip; moving it then moves the crosshair, and lifting it
  hides them.
- A double tap fits all data, like a double click. A second finger that
  lands quickly is a pinch, not a double tap.
- Hover from the mouse is unchanged; touch never shows the crosshair
  without a long press.

The touch gestures have automated tests that play touch events into the
chart. They have not been tried on a phone yet (`docs/support.md`).

### Number and date formats

Axis labels and the tooltip follow the theme's language:

- `fish.Strings` gains `Numbers`, a `fish.NumberFormat` with the decimal
  and group marks. English and Chinese write 12,345.5; the new
  `fish.GermanStrings` writes 12.345,5.
- `fish.DateLabels` gains `MonthDay` ("Dec 24", "12 月 24 日", "24. Dez.")
  and `ShortMonth` ("Dec 2026", "2026 年 12 月", "Dez. 2026") for time axes;
  the tooltip uses `Day` for whole days.
- These are additions to `fish`, so they keep v1's compatibility promise.
  A zero `NumberFormat` or a nil date function falls back to the English
  format, so `Strings` values that programs built before v1.2 still work.
- Labels are formatted only when ticks or the format change. Changing
  `Theme.Strings` relabels every chart on the next frame.

Units (k, M, G) stay the same in every language.

### A second Y axis

A `Line` with `Axis: charts.Right` is measured on a second Y axis on the
right, as for pressure beside temperature. Each axis fits its own lines;
`View.R0` and `View.R1` hold the right axis's range. The right axis draws
labels and ticks but no grid lines of its own, so the two scales do not
cross-hatch the plot. Line charts only; marks take an `Axis` too.

### Targets

Measured in `bench/results/v1.2-charts-stock.txt`:

| Case | Target |
| --- | --- |
| 1,000,000-point line with a threshold, a band, a line and a note, panning | under 8 ms per frame |
| Steady frame with marks, and with two Y axes | zero allocations |
