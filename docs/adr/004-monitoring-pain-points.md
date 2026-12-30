# ADR-004: what the monitoring example found

- Status: accepted (v1.4); the open items go to the v1.5 work and later
  reviews
- Date: 2026-12-28

## Context

v1.4 built `examples/monitoring` from `fish`, `charts` (v1.2) and
`controls` (v1.3): 20 simulated sensors with a live trend, limits drawn as
thresholds, gauges, status tiles and an alarm list, fed through a `Store`
from a simulator that stands in for a plant connection. Like the dashboard
(ADR-002), its job was to find what the API makes hard. v1.4 also added
long-run measurements (bench/results/v1.4-monitoring.txt).

## Fixed in v1.4

| Found | Fix |
| --- | --- |
| A screen with more than about 4,000 distinct labels shaped every label in every frame: the label cache's generations were a fixed 2,048 entries. 10,000 widgets took 426 ms per frame. | The cache grows each generation to twice the labels of the busiest recent frame. The same screen takes 54 ms, and the rest is Gio's input router. |
| Threshold and warning labels collided when two limits were close. | A mark label tries both sides of its line, then the left end, and is left out rather than drawn over another label or cut off by the plot's edge. |
| A status tile wants the light and the tag, not the status word. | `IndicatorStyle.Compact`; screen readers still hear the word. |
| Gauges smaller than 150 dp wrapped their unit under the value. | Smaller type below 150 dp, and the unit stays on one line. |
| Alarms chattered: a noisy value next to a limit raised an alarm with every sample. | The example's `Limits.StatusFrom` has a deadband (2% of the range). This is program logic, not `controls`' (see below). |

## Open

1. **Three copies of the same limits.** A sensor's limits become a status
   (`Limits.Status`), gauge zones (`[]controls.Zone`) and chart marks
   (`[]charts.Mark`), each converted by the program. A shared limits type
   with `Status`, `Zones` and `Marks` would remove the conversions, but it
   would make `controls` import `charts` (ADR-003's amendment). Decide in
   the next API review, with a second program that needs it.
2. **No "follow with a window".** A trend of the last 15 minutes needs
   `SetView` with the newest time and then `Follow = true`, again after
   switching series. Proposal: `Chart.Window` (seconds), kept by Follow.
3. **Words per style.** `controls` has its own `Words`; switching language
   means passing `Words` to every control, because `WordsFor` guesses the
   language from `Theme.Strings`. Proposal: let a theme carry extra word
   sets, or make `WordsFor` the documented default and drop the field.
4. **Alarm text is the program's.** `Alarm.Message` is a string, so the
   example keeps a message code per alarm to translate past alarms after a
   language switch. That is the right split (alarms are the program's), and
   the cookbook should show it.
5. **Acknowledgements are kept twice.** The list marks acknowledged alarms
   in its copy at once and reports them; the program must record them and
   set them again, or they come back unacknowledged. This keeps the
   program the source of truth; document the pattern.
6. **Data from another goroutine.** `fish.Value` holds one value. A feed
   of samples needed a small `Store` (a mutex, two slices and
   `Window.Invalidate`). Proposal: show the pattern in the cookbook
   (v1.5) before adding API.
7. **`fish.Grid`'s minimum column is one global setting** (`GridMinColumn`,
   200 dp), too wide for small tiles, so the example lays out its own grid.
   Proposal: a per-call minimum, as an option of `GridFunc`.
8. **Frames are whole-window.** A blinking fault asks for two frames a
   second, and Gio repaints the whole window each frame. On a GPU that is
   cheap; under Mesa's software renderer a frame of this screen costs about
   150 ms of CPU. Programs on machines without a GPU should turn `Blink`
   off. Real GPU frame times are part of the v1.1 device checks.

## Measurements

From bench/results/v1.4-monitoring.txt (container, no GPU):

| Case | Result | Target |
| --- | --- | --- |
| Monitoring screen, new readings from 20 sensors every frame (CPU: layout and input) | p50 0.9–1.5 ms, p99 about 4 ms | 16.7 ms (60 Hz), 8.3 ms (120 Hz) |
| The same with rendering on Mesa's software renderer | p50 about 150–190 ms | needs a real GPU |
| 10,000 widgets laid out every frame | 54–61 ms per frame, 5.8 MB live heap; first frame 0.5 s | measured |
| Idle window (no data), real X11 window under Xvfb | 0.00% of a core over 30 s | under 1% |
| 4 hours of simulated data | live heap -1.7% from hour 1 to hour 4 | within +5% |
| 48 hours of simulated data, alarm list at its cap | live heap +1.7% from hour 1 | within +5% |

The soak test runs simulated time, so four hours take seconds; frames go
through the input router like a window's but are not rendered on a GPU. A
wall-clock run of the real program for four hours, and frame times on a
real GPU at 60 Hz and 120 Hz, are left for the maintainer's devices with
the v1.1 checks.

## Consequences

- The monitoring example stays in the repository as the second program
  that tests the API, next to the dashboard.
- Open items 1 to 3 are API decisions for the next review; 4 to 6 go into
  the v1.5 cookbook; 7 is a small `fish` addition when a second need
  appears; 8 is documented.
