# Fish cookbook

Each recipe is a small, complete program in
[`examples/cookbook`](../../examples/cookbook) that you can run, read in
one sitting and copy from. Every recipe has tests that drive its window
without a display, and CI builds and runs them on every change, so the
code here always works with the current Fish.

| Recipe | What it shows | Run it |
|---|---|---|
| [Form validation](form-validation.md) | Rules per field, errors after leaving a field, focusing the first wrong field, a confirmation toast | `go run ./examples/cookbook/form-validation` |
| [Navigation](navigation.md) | Top-level destinations that adapt to the window, a page stack with Back | `go run ./examples/cookbook/navigation` |
| [Background loading](background-loading.md) | Work on a goroutine, progress, cancel, errors and Try again | `go run ./examples/cookbook/background-loading` |
| [Large table](large-table.md) | 100,000 rows with search, sorting and a selection that follows the record | `go run ./examples/cookbook/large-table` |
| [Live chart](live-chart.md) | Samples from another goroutine, a following chart with a warning band and an alarm line | `go run ./examples/cookbook/live-chart` |
| [Alarms](alarms.md) | An alarm list the program owns, acknowledgements going back to it | `go run ./examples/cookbook/alarms` |
| [Split layout](split-layout.md) | Resizable panes that remember their size, one pane at a time on phones | `go run ./examples/cookbook/split-layout` |
| [UI tests](ui-tests.md) | Tests that find controls by name, type, click, compare screenshots and replay a recorded session, with `fishtest` | `go test ./examples/cookbook/ui-tests` |
| [Notes and printing](notes.md) | Notebooks in a tree table, a rich text editor, a print preview, printing and PDF | `go run ./examples/cookbook/notes` |
| [A full-screen touch panel](kiosk.md) | A thermostat for an embedded Linux touch screen, run full screen under cage | `go run ./examples/cookbook/kiosk -window` |
| [A screen from Fish Studio](studio-screen.md) | A screen laid out in Studio, edited by hand, with the program around it in its own file | `go run ./examples/cookbook/studio-screen` |
| [Theming](theming.md) | A theme from the gallery's theme editor, switching mode, accent and contrast, restyling one area | `go run ./examples/cookbook/theming` |

## The shape of every recipe

All recipes share one structure, which also suits larger programs:

- `main` opens the window and runs the frame loop in `run`.
- A `ui` struct holds the state: widget state such as `widget.Clickable`
  and `fish.Field`, and the program's data. It lives outside the loop.
- `ui.Layout` first handles what happened (clicks, finished work,
  changed text), then draws. Styles such as `fish.Button(...)` are made
  every frame and thrown away; they are cheap.
- Work on other goroutines never touches the `ui` or the theme. It hands
  results over through a `fish.Value`, a channel or a small locked
  mailbox, and calls `Invalidate` on the window.
- The tests build the same `ui` and lay it out through a real input
  router, so clicks, keys and focus behave as in a window. New tests use
  [`fishtest`](../testing.md), as the [UI tests](ui-tests.md) recipe
  does; the older recipes use the small helper in
  `examples/cookbook/internal/cooktest`.

Run all recipe tests with

```sh
go test ./examples/cookbook/...
```
