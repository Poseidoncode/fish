# RFC: the controls package

- Status: accepted for v1.3 (plan "Fish v1.x 發展計畫")
- Date: 2026-12-28
- Stability: Experimental. `controls` may change in any v1.x release;
  Fish's v1 compatibility promise covers `fish`, `fish/files` and
  `fish/fonts` only.

## Goal

The display parts of an engineering or monitoring screen, drawn with
Fish's theme: a gauge, a status light, a large value readout and an alarm
list. Each looks right in light, dark and high-contrast schemes, reads out
to screen readers, and costs nothing in a frame where nothing changes.

## Non-goals

`controls` draws and takes input. It never talks to devices, never decides
what an alarm is, and never interlocks anything. Values, statuses and
alarms come from the program; acknowledging an alarm only reports the
acknowledgement back to the program, which decides what it means. Nothing
here is a safety function (ADR-001's scope rule).

## Placement

In the root module, as `github.com/Poseidoncode/fish/controls`, marked
Experimental (ADR-003, amended in v1.3). `controls` imports `fish` and
nothing else from Fish, so it can stay in the root module after `charts`
gets its own: a gauge needs no chart. `internal/depcheck` allows `fish`
and `charts`; using `charts` later would make the root module require the
`charts` module, and is a decision for then.

## Components

All follow Fish's pattern: a state value owned by the program and a style
built every frame, `XOf(th, &state, ...)`.

| Component | State | What it shows |
| --- | --- | --- |
| `GaugeOf(th, &g, v)` | `Gauge` | A 270° arc from `Min` to `Max` with colored `Zones`, the value and unit in the middle, a label below |
| `IndicatorOf(th, s, label)` | none | A status light: `Normal`, `Warning`, `Fault` or `Offline`, with the label and the status word; a fault blinks |
| `ReadoutOf(th, &r, v)` | `Readout` | A large value with its unit, label and a trend arrow (`Up`, `Down`, `Flat`) |
| `AlarmListOf(th, &a)` | `AlarmList` | Alarms sorted by priority and time, filtered (all, unacknowledged, active), with acknowledge buttons |

```go
var g controls.Gauge
zones := []controls.Zone{{From: 80, To: 95, Intent: fish.Caution}, {From: 95, To: 120, Intent: fish.Critical}}
...
gs := controls.GaugeOf(th, &g, temp)
gs.Min, gs.Max, gs.Unit, gs.Label, gs.Zones = 0, 120, "°C", "Boiler", zones
gs.Layout(gtx)
```

### Status and words

`Status` is one of `Normal`, `Warning`, `Fault`, `Offline`, colored from
the theme as `fish.Positive`, `Caution`, `Critical` and `Neutral`. Words
shown by controls (status names, "Acknowledge", filter names) come from a
`Words` value; `WordsFor(th)` picks English, Chinese or German by the
theme's `Strings`, and a style's `Words` field overrides it.

Color is never the only signal: an indicator also shows the status word,
a gauge's value text takes the zone's color and the screen reader hears
the zone, and an alarm's priority is a word as well as a color.

### Numbers

Values are written with the theme's `NumberFormat` (v1.2), with a fixed
number of decimals per control (`Decimals`). Formatting happens only when
the value or the format changes, so a steady frame formats nothing.

### Alarm list

- `AlarmList.Set(alarms)` copies the program's alarms. Each has a stable
  `ID`, a `Time`, a `Source` tag, a `Message`, a `Priority` (`Critical`,
  `High`, `Medium`, `Low`), and whether it is `Active` and `Acked`.
- Rows sort by priority, then newest first. The list is a Fish
  `DataTable` with its key set to the alarm ID, so the selection follows
  an alarm through updates and filters.
- The user acknowledges the selected alarm, or every unacknowledged alarm
  in view. `AlarmList.Acknowledged()` returns the IDs acknowledged since
  the last call; the list marks them in its copy at once, and the program
  records them in its own data.
- Row text is formatted the first time a row is drawn and kept, so
  scrolling 100,000 alarms formats only the rows that come into view.

### Keyboard and screen readers

- The alarm list is fully keyboard operable: Tab reaches the filter, the
  table and the buttons; arrow keys, Home and End move the selection;
  Enter or Space presses a focused button.
- The gauge, indicator and readout are displays, not controls: they take
  no keyboard focus, like ARIA's meter and status roles, so Tab passes
  them. Their tests check that they never trap focus.
- Every component describes itself to screen readers: the gauge as "Boiler,
  72.5 °C, warning range", the indicator as "Pump 2, fault", the readout
  with its trend, and each alarm row with its priority, source, message
  and state.

### Motion

A fault indicator blinks once a second by default (`Blink`). Blink frames
are requested for the moment of the next change only, through the new
`fish.Theme.InvalidateAt`, which also tells an enclosing `Boundary` that
its content animates.

## Additions to fish

- `NumberFormat.Append(b, v, decimals)`: appends a number with the
  format's marks, for `controls` and for programs.
- `Theme.InvalidateAt(gtx, t)`: asks for a frame at `t` from inside any
  `Boundary`.

Both are additions within v1's compatibility promise.

## Targets

| Case | Target |
| --- | --- |
| Alarm list with 100,000 alarms, scrolling | under 8 ms per frame (measured 0.8 ms) |
| `Set` with 100,000 alarms (copy, filter, sort) | measured 18 ms; call it when alarms change, not every frame |
| Steady frame of every component | zero allocations |
| Golden screenshots of every component | light and dark |
