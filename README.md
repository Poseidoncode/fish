# Fish UI

**A modern widget and theme library for Go, built on
[Loaves](https://github.com/Poseidoncode/loaves), our fork of
[Gio](https://gioui.org), the immediate-mode GUI toolkit for Go.**

Gio's core is excellent: fast, portable (Linux, macOS, Windows, Android, iOS,
WebAssembly) and free of C dependencies on most platforms. Its bundled
`widget/material` package, however, looks like 2015. Fish keeps Gio's core
and replaces the look with a contemporary design system: neutral surfaces,
one accent color, the Inter typeface, 8 dp radii, soft shadows and eased
transitions on every interaction, in light and dark.

| Light | Dark |
| --- | --- |
| ![Overview, light](docs/screenshots/overview-light.png) | ![Overview, dark](docs/screenshots/overview-dark.png) |
| ![Forms, light](docs/screenshots/forms-light.png) | ![Dialog, dark](docs/screenshots/dialog-dark.png) |
| ![Pickers, light](docs/screenshots/pickers-date-light.png) | ![App structure, dark](docs/screenshots/structure-dark.png) |
| ![Data, light](docs/screenshots/data-light.png) | ![Content with menu bar, dark](docs/screenshots/content-menubar-dark.png) |

More screenshots are in [docs/screenshots](docs/screenshots).

> Fish is an independent project built on Gio. It is not affiliated with or
> endorsed by the Gio authors.

## Start a project

```sh
go install github.com/Poseidoncode/fish/cmd/fish@latest
fish new plant-monitor        # or -template table, -template settings
cd plant-monitor && fish run  # -watch restarts on every saved change
```

Three templates give a working program with tests that click, type and
compare screenshots without a display: a monitoring console, a data
table tool and a settings window. `fish build -targets all` builds for
every platform this machine can, `fish package` makes installers (a
Windows setup, a macOS app, `.deb` and AppImage) and signs them and
their update manifest, and `fish doctor` checks what Gio needs.
See the [quick start](docs/quickstart.md), the [tutorial](docs/tutorial.md)
from an empty folder to a release, [moving from Fyne, Wails or Qt
Widgets](docs/migration.md), [packaging](docs/packaging.md),
[desktop integration](docs/desktop-integration.md) (tray, notifications,
one running copy), [translations](docs/i18n.md) and
[cmd/fish](cmd/fish/README.md).

## Try it

See every component without cloning anything (Go 1.25 or later):

```sh
go run github.com/Poseidoncode/fish/cmd/gallery@latest
```

Or from a clone of this repository:

```sh
go run ./cmd/gallery          # every component, with a light/dark switch and accent picker
go run ./cmd/gallery -dark
go run ./cmd/hello            # the smallest Fish program
go run ./examples/dashboard   # a customer management tool: 100,000-row table, form, settings
go run ./examples/cookbook/form-validation   # one of eight small recipes, see docs/cookbook
go run ./examples/paint       # a painting program: tiled canvas, spring-loaded tool keys
```

The gallery's Theme editor page builds a theme, previews it and copies the
Go code for it. The [cookbook](docs/cookbook/README.md) has eight small,
tested programs for common jobs: form validation, navigation, background
loading, a large table, a live chart, alarms, split layouts and theming.

On Linux, Loaves needs the same system packages as Gio; see
[gioui.org/doc/install](https://gioui.org/doc/install).

## Install

```sh
go get github.com/Poseidoncode/fish/fish@latest
```

Fish needs Go 1.25 or later. It is built on Loaves
(`github.com/Poseidoncode/loaves`), a fork of Gio v0.10.3 with the changes
made for Fish: fewer draw calls, drawing with the CPU where there is no
GPU, builds without cgo on Linux, input methods on X11, pen pressure and
tilt, and screen readers on the desktop. Loaves keeps Gio's packages and
API under its own module path, so a program written for Gio moves to it by
replacing `gioui.org` with `github.com/Poseidoncode/loaves` in its
imports. A program uses Loaves or Gio, not both. See Loaves' README for
the list of changes and the few differences from Gio's API.

## Use it

These are the pieces inside a window. For a complete program that opens one,
start from [cmd/hello/main.go](cmd/hello/main.go).

```go
th := fish.NewTheme()                       // or fish.NewTheme(fish.WithDark(true), fish.WithAccent(fish.Emerald))

// in your frame handler:
th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
    return fish.Column(gtx, fish.S4,
        fish.Text(th, fish.Heading, "Settings").Layout,
        fish.TextField(th, &email, "Email", "you@example.com").Layout,
        fish.Switch(th, &notifications, "Email notifications").Layout,
        fish.Button(th, &save, "Save").WithIcon(saveIcon).Layout,
    )
})
```

Fish follows Gio's conventions. Your program owns the widget state
(`widget.Clickable`, `widget.Bool`, `widget.Editor`, `widget.Float`,
`widget.Enum`, plus `fish.Tabs`, `fish.Modal` and `fish.Toaster`), and styles
are cheap values built for every frame. Animations need no extra state: the
`Theme` remembers each widget's in-flight transitions, keyed by its state
pointer. Disable any subtree with `gtx.Disabled()` as usual.

## Components

Fish covers every component in the [Material 3](https://m3.material.io/components)
catalog, in its own visual style, plus a few extras.

| Group | Components |
| --- | --- |
| Buttons | `Button`, `SecondaryButton`, `OutlineButton`, `GhostButton`, `DangerButton` (3 sizes, icons, loading state), `IconButton`, `FAB` (small, medium, large, tonal), `ExtendedFAB`, `FABMenu`, `SplitButtonOf`, `ButtonGroupOf` (connected toggle buttons, single or multiple choice), `SegmentedControl` |
| Inputs | `TextField` (label, icons, helper and error text, multi-line), `FormField` with `Form` validation (`Required`, `MinLength`, `EmailRule`, `Pattern`), `AutocompleteField` (autocomplete or combo box), `SearchBar` (with a filtered suggestion list), `SelectField` (dropdown), `Slider` (free or stepped), `RangeSliderOf`, `Checkbox`, `Radio`, `Switch`, `ColorPickerOf`, `ColorFieldOf`, `FileField` |
| Chips | `Chip` (filter), `AssistChip`, `SuggestionChip`, `EntryChip` (input chip with remove button) |
| Pickers | `Calendar` (single date or range, English and Chinese labels), `DateInput` (field + calendar popup), `Clock` (time picker, 12 or 24 hours), `TimeInput`, `ScrollField` (wheel of any options) |
| Menus and overlays | `MenuBarOf` (desktop menu bar with nested submenus), `DropdownMenu` (icons, shortcuts, dividers, disabled and destructive items), `Dialog`, `BottomSheet` (drag to dismiss), `SideSheet`, `NavigationDrawer`, `Tooltip`, `RichTooltip` (title, text, action) |
| Navigation | `NavigatorView` (page stack with shared-axis, slide-over and fade transitions), `Scaffold` (bottom bar, rail or sidebar by window width), `TopAppBar` (small, centered, medium, large), `FloatingToolbar`, `DockedToolbar`, `NavigationBar`, `NavigationRail`, `TabBar`, `NavItem`, `ListItem`, `List` |
| Feedback | `ProgressBar` (determinate or indeterminate), `Spinner`, `Badge`, `Toasts` (snackbars, optionally with an action such as Undo) |
| Data | `DataTable` (sortable, virtualized, keyboard selection), `TreeView`, `Accordion`, `Stepper` (across or down), `ReorderList` (drag or keyboard), `SwipeToDismiss` |
| Content | `MarkdownView`, `RichText` (weights, italics, code, links), `Hyperlink`, `Image` (cover or contain, rounded), `AvatarImage` |
| Display | `Text` (9-step type scale), `Card`, `CarouselOf`, `Avatar`, `Divider`, `Glyph` (built-in line icons) |
| Files | Package `fish/files`: the operating system's own open, save and folder dialogs, without blocking the UI |
| Layout | `Column`, `Row`, `Wrap`, `Grid` (reflows to fewer columns when narrow), `SplitOf` (resizable panes, drag or arrow keys, nests), `Gap`, `Pad`, `Center`, `Start`, `Breakpoint` |
| Data binding | `Value[T]` (observable, safe to set from any goroutine), `Binding[T]`, `EditorBinding` |
| Drawing | `Shadow`, `Theme.Animate`, color helpers (`Mix`, `WithAlpha`, `Contrast`, `OnColor`) |

### Material 3 coverage

| Material 3 | Fish |
| --- | --- |
| App bars | `TopAppBar` |
| Badges | `Badge`, badges on `NavItem`, `NavigationBar`, `NavigationRail` |
| Button groups, Buttons, Extended FABs, FAB menu, FABs, Icon buttons, Segmented buttons, Split button | `ButtonGroupOf`, `Button` family, `ExtendedFAB`, `FABMenu`, `FAB`, `IconButton`, `SegmentedControl`, `SplitButtonOf` |
| Cards, Carousel | `Card`, `CarouselOf` |
| Checkbox, Chips, Radio button, Switch | `Checkbox`, all four chip kinds, `Radio`, `Switch` |
| Date pickers, Time pickers, Scroll fields | `Calendar`/`DateInput`, `Clock`/`TimeInput`, `ScrollField` |
| Dialogs, Bottom sheets, Side sheets | `Dialog`, `BottomSheet`, `SideSheet` |
| Divider, Lists | `Divider`, `ListItem`, `List` |
| Loading indicator, Progress indicators | `Spinner`, `ProgressBar` |
| Menus | `DropdownMenu`, `SelectField` |
| Navigation bar, drawer, rail | `NavigationBar`, `NavItem` + `NavigationDrawer`, `NavigationRail` |
| Search | `SearchBar` |
| Sliders | `Slider`, `RangeSliderOf` |
| Snackbar | `Toasts` with `Toaster.PushAction` |
| Tabs, Text fields, Toolbars, Tooltips | `TabBar`, `TextField`, `FloatingToolbar`/`DockedToolbar`, `Tooltip`/`RichTooltip` |

Overlays (menus, pickers, sheets, dialogs) close on Escape or Back, newest first,
and on a click outside. Dialogs and sheets keep keyboard focus inside while
they are open. Popups are drawn above the rest of the frame with `op.Defer`, so
they need no special placement.

## Charts

The `charts` package (Experimental) draws line, area, bar and scatter
charts and sparklines with the same theme:

```go
var c charts.Chart
data := &charts.Points{X: times, Y: values}
c.XTime = true
charts.LineChart(th, &c, charts.Line{Name: "Requests", Data: data, Fill: true}).Layout(gtx)
```

Drag to pan, scroll to zoom, double-click to fit; on a touch screen, pinch
to zoom and rest a finger for the tooltip. Thresholds, reference lines,
bands and notes go on with `Marks`, a second Y axis with
`Line.Axis = charts.Right`, and numbers and dates on the axes follow the
theme's language (`fish.GermanStrings` writes 12.345,5). `charts.Ring` holds
live data and `Chart.Follow` keeps the newest point in view. Drawing does not
grow with the data: a million points pan at a few milliseconds per frame
(`bench/results/v0.6-charts-stock.txt`). Design and targets are in
[docs/rfc/charts.md](docs/rfc/charts.md).

## Controls

`examples/monitoring` puts them together with `charts`:
`go run ./examples/monitoring`.

The `controls` package (Experimental, v1.3) has the display parts of a
monitoring screen: `GaugeOf` (an arc with warning zones), `IndicatorOf` (a
status light: normal, warning, fault, offline), `ReadoutOf` (a large value
with a trend arrow) and `AlarmListOf` (alarms by priority, filtered, with
acknowledge buttons). They only draw and take input; values and alarms come
from your program, and acknowledgements go back to it.

```go
var g controls.Gauge
gs := controls.GaugeOf(th, &g, temperature)
gs.Max, gs.Unit, gs.Label = 120, "°C", "Boiler"
gs.Zones = zones // []controls.Zone, kept in a variable
gs.Layout(gtx)
```

Displays take no keyboard focus and describe themselves to screen readers;
the alarm list works from the keyboard. Design in
[docs/rfc/controls.md](docs/rfc/controls.md).

## Creative programs

For drawing, photo and design programs (Experimental, v1.6 on):
`fish.NumberInput` is a number field you drag sideways to change or click
to type a sum into, and `fish.Shortcuts` holds the window's command keys
and spring-loaded tool keys, such as holding Space for the hand tool.

```go
keys.AddSpring("hand", fish.Shortcut{Name: key.NameSpace})
for _, e := range keys.Update(gtx, th) {
	switch {
	case e.ID == "hand" && e.Kind == fish.ShortcutHold:
		// Hand tool for now; back on ShortcutRelease.
	}
}
```

The `canvas` package (Experimental, v1.7) shows a large image in tiles
that the user zooms about the pointer, pans, turns and pinches; a brush
stroke sends only the tiles it touched to the GPU, and with Fish's Gio
fork only the pixels it changed. `examples/paint` is a
small painting program built on it: `go run ./examples/paint`.

The `dock` package (Experimental, v1.9) arranges panels in tab groups and
splits that the user rearranges by dragging tabs, and saves the layout as
JSON. Since v1.16 panels can also float in windows of their own.

Whether the canvas should draw with the GPU directly is still open:
[docs/rfc/gpu-canvas.md](docs/rfc/gpu-canvas.md) lists the ways, and
`go run ./cmd/canvasbench` measures the canvas on your own GPU so the
choice rests on numbers. With Loaves, a program can also draw
with shaders of its own (`examples/gpushader`).

The `raster` module (Experimental, v1.14) is a pixel engine for painting
programs, kept apart from Fish: layers with tiles copied on write, undo
with a memory limit, pixels in a scratch file outside the Go heap, and
blending with SIMD ([ADR-007](docs/adr/007-raster-engine.md)).

The plan and the design are in
[docs/rfc/creative-tools.md](docs/rfc/creative-tools.md) and
[ADR-006](docs/adr/006-creative-packages.md).

## Framework features

Fish was compared with Flutter and Fyne, and these framework-level pieces
were added so apps don't have to build them:

- **`Theme.Root`.** Wrap your window content in it once. It tracks the
  window size and pointer so popups flip when they would leave the window,
  and applies right-to-left layout.
- **Focus rings for the keyboard only.** Clicking doesn't draw a ring;
  tabbing does.
- **Keyboard operation.** Sliders and range sliders (arrows, Shift, Home,
  End, PageUp, PageDown), menus and the menu bar (arrows, Enter, Escape),
  the calendar (arrows move between days, PageUp and PageDown change the
  month), tabs, scroll fields, tables, trees, reorderable lists and the
  color picker.
- **Accessibility.** Screen-reader labels, roles and selected state on
  buttons, tabs, list rows, menu items, tree nodes, days and sliders. A
  gallery test checks that every control on every page has a name and
  that Tab follows reading order; charts give screen readers a summary of
  each line's latest value and range. Gio passes this to screen
  readers on Android only; Loaves adds bridges for Orca on Linux, Narrator and NVDA on Windows, and VoiceOver
  on macOS; see [docs/support.md](docs/support.md).
- **Languages.** `Theme.Strings` holds the words components show
  (`EnglishStrings`, `ChineseStrings`), including date names and
  validation messages.
- **Right to left.** `Theme.RTL` mirrors every component, including tables,
  the calendar, the menu bar, sheets, rich text and navigation transitions.
  Sliders, progress bars, the color picker's gradients and the hours and
  minutes of a clock stay left to right.
- **Density and contrast.** `Theme.Density = fish.Compact` shrinks
  controls; `WithHighContrast` or `Theme.SetHighContrast` switches to a
  high-contrast scheme for low vision.
- **Responsive layouts.** `Breakpoint` returns Material's window classes;
  `Scaffold` and `Grid` adapt by themselves.
- **Performance.** Shadows are real Gaussian blurs rendered once into a
  nine-patch texture and cached. Labels that look the same as in an
  earlier frame are replayed instead of drawn again, icons are rasterized
  once per size and color, and `fish.Cache` replays any static subtree.
  `fish.Boundary` does the same by itself: it replays a section while
  nothing in it changes, and lays it out live while a `Value` it reads
  changes, the pointer is over it, a widget inside has focus or is
  animating. The gallery wraps every section in one.
  Transparent fills and square corners cost nothing extra, and layouts
  avoid per-frame allocations. Text on 1x screens is drawn one weight
  heavier so it doesn't look faint (`Theme.CrispText`).

### Measured

CPU time to lay out one frame of each gallery page at 1360×900 dp, before
and after the performance work (one core, median of three runs):

| Page | Before | After | Memory per frame |
| --- | --- | --- | --- |
| Buttons | 570 µs | 409 µs | 132 KB → 20 KB |
| Forms | 665 µs | 335 µs | 55 KB → 18 KB |
| App structure | 691 µs | 319 µs | 149 KB → 14 KB |
| Data | 592 µs | 395 µs | 34 KB → 17 KB |

Allocations per frame fell by about half on every page. A 60 Hz screen
allows 16,700 µs per frame, and an idle window uses no CPU because Gio only
draws after input or an animation. Loading a CJK fallback font with
`LoadOne` takes 39 MB instead of 116 MB and 60 ms instead of 180 ms. Long
pages should be built as lists, as the gallery does, so only what is on
screen is laid out.

With every section in a `Boundary`, frames where the sections did not
change cost 1.3x to 1.7x less again (about 1.55x across the gallery's
pages), with about 60% fewer allocations. The idea comes from repaint
boundaries in Flutter and gogpu/ui. Content with focusable widgets stays
live once touch input is used, because a tap reaches it before it could
start listening. Set `Theme.DebugBoundaries`, or the environment variable
`FISH_DEBUG_BOUNDARIES=1`, to outline each boundary: green while it
replays, orange while it lays out live.

### Monitoring screens and long runs (v1.4)

Measured with `examples/monitoring` (20 live sensors, a trend with
thresholds, gauges, status tiles and an alarm list) and
`bench/widgets_test.go`, in a container without a GPU
(`bench/results/v1.4-monitoring.txt`):

| Case | Result |
| --- | --- |
| Monitoring frame with new readings from 20 sensors (layout and input) | median about 1 ms, 99th percentile about 4 ms |
| 10,000 widgets laid out in every frame | about 55 ms per frame, 5.8 MB live heap |
| Idle window with no data | 0% CPU |
| 4 hours of simulated data | live heap within 2% of the first hour |

GPU frame times need real hardware and are not in this table yet. What
the example taught about the API is in
[ADR-004](docs/adr/004-monitoring-pain-points.md).

### Allocations

Following go-gui, frames are kept free of allocations and tests hold
them there: `TestSteadyFrameAllocations` fails if common components
allocate in a steady frame, and the gallery has a per-page budget.
`Row`, `Column`, `Wrap` and `Grid` no longer move the widgets passed to
them to the heap, and `RowFunc`, `ColumnFunc` and `WrapFunc` lay out many
similar children from one function instead of a slice of closures. Pass
lists you keep in a variable, such as a button group's labels, rather than
writing them out in the call, which makes a new slice each frame.

A frame of the gallery whose sections are cached makes no allocations
with Loaves (`bench/results/v0.4-fish.txt`); on Gio it made 23 to 47,
from Gio's input router.

## Design tokens

- **Color.** `Scheme` holds every color a component reads: four surfaces,
  two borders, four text levels and four tones (`Primary`, `Success`,
  `Warning`, `Danger`), each with a soft tint and readable content colors.
  `LightScheme(accent)` and `DarkScheme(accent)` derive a full scheme from one
  brand color. Six accents are built in. Tests check that every built-in
  scheme meets WCAG AA contrast (4.5:1) for text.
- **Type.** Inter (embedded, SIL OFL 1.1) in Display, Title, Heading,
  Subheading, Body, BodyStrong, Label, Caption and Overline styles.
- **Space.** A 4 dp grid: `S1` (4) to `S12` (48).
- **Shape.** Radii `Sm` 6, `Md` 8, `Lg` 12, `XL` 16; elevations `Low`, `Mid`, `High`.
- **Motion.** `Fast` 120 ms, `Normal` 200 ms, `Slow` 320 ms, cubic ease-out.

Change any field of the `Theme` to restyle every component.

## Performance overlay

Set `th.PerfOverlay = true`, run with `FISH_PERF=1`, or start the gallery
with `-perf`, and `Theme.Root` shows a small panel in the bottom right
corner: frames per second, the time spent laying the window out (average
and slowest), heap allocations per frame, and how many sections
(`Boundary`) and labels were drawn from caches in the last frame.
`th.Perf()` returns the same numbers for logs or tests. The panel updates
its text twice a second and allocates nothing in between.

## Custom looks

`Theme.Override` changes theme tokens for part of the window and leaves the
rest as it is. Wrap one component to restyle just it, as a class name does in
CSS, or a whole section to give it its own look, as CSS variables set on a
container do:

```go
var danger = fish.Tweaks(fish.PrimaryColor(fish.RGB(0xdc2626)), fish.Rounded(0))
var panel = fish.Tweaks(fish.DarkMode(true), fish.Dense(), fish.Rounded(6))

th.Override(gtx, fish.Button(th, &del, "Delete").Layout, danger) // one button
th.Override(gtx, sidebar, panel)                                  // a whole section
```

The gallery's Theme editor page makes a whole theme by eye and copies the
code that builds it; its tests compile that code.

Built-in tweaks: `Rounded`, `PrimaryColor`, `DangerColor`, `SuccessColor`,
`WarningColor`, `AccentTweak`, `DarkMode`, `Colors` (edit any scheme color),
`TextScale`, `Typeface` and `Dense`; `Tweaks` combines them. Any
`func(*fish.Theme)` is a tweak too. Tweaks apply in order, so put `DarkMode`
and `AccentTweak`, which rebuild the scheme, first. Make tweaks once, outside
the frame, and frames stay free of allocations; caches inside an override
keep replaying.

## Chinese, Japanese and Korean text

Inter covers Latin, Greek and Cyrillic. For other scripts, add a fallback font:

```go
faces, err := fonts.LoadOne(`C:\Windows\Fonts\msjh.ttc`, "CJK") // or fonts.FindCJK()
th := fish.NewTheme(fish.WithFallbackFonts(faces...))
```

`LoadOne` reads only the first font of a collection: CJK files often hold
three near-identical fonts, and each takes tens of megabytes once parsed.
To open the window without waiting for the font, load it in a goroutine and
add it between frames with `th.AddFallbackFonts(faces...)`, as
`cmd/gallery` does.

`fonts.FindCJK` looks for the usual system fonts (Microsoft JhengHei,
PingFang, Noto Sans CJK, WenQuanYi). The gallery does this automatically.

## How it relates to Gio

| Kept from Gio | Replaced by Fish |
| --- | --- |
| `app`, `layout`, `op`, `io`, `gpu`, `text`, `font` | `widget/material` styles and theme |
| Widget state in `widget` | Colors, typography, shapes, motion |
| Loaves' renderer and input handling | Hover/press/focus visuals, animations, overlays |

Fish depends on Loaves as a normal Go module
(`github.com/Poseidoncode/loaves`).

## Data applications

The [`data`](docs/data.md) package holds rows by column, sorts, filters
and groups them in the background, and shows them in a grid whose cost
doesn't grow with the rows: ten million rows scroll in about a
millisecond of CPU per frame. It also loads pages from slow sources,
feeds live charts from any goroutine, and exports CSV, PNG and PDF.
The scenarios behind the numbers are public, so other toolkits can be
measured the same way ([docs/bench/data-scenarios.md](docs/bench/data-scenarios.md)).

## Rich text, printing and tree tables

[`richedit`](docs/documents.md) edits rich text with headings, lists and
styles, stored as Markdown; [`printing`](docs/documents.md) previews,
prints and saves as PDF what Fish draws; `fish.TreeTable` shows a tree
with columns. All three are Experimental.

## Modules that work with Fish

The [component catalog](docs/catalog.md) lists them, with what their
tests cover; [adding yours](docs/catalog-submit.md) is a pull request.

## Phones, tablets and embedded Linux

On Android and iOS, controls are big enough for a finger by default
(Touch density), and `fishtest` plays taps and swipes. On embedded Linux,
apps run full screen under the cage kiosk compositor
([docs/mobile.md](docs/mobile.md)).

## Fish Studio

[Fish Studio](docs/studio.md) lays out screens: a palette, an outline, a
live preview and an inspector. It saves a screen as plain Go code (a
struct, a constructor and a Layout method of Fish calls) and reads it
back after you edit it by hand, keeping what it doesn't know as written.
Studio is built with Fish and packaged with `fish package`; it is a
first version and Experimental.

```sh
go run ./studio path/to/screen.go
```

## Development

Tests drive windows with [`fishtest`](docs/testing.md): find a control
by its name, click, type, wait and compare a screenshot, without a
display.

```sh
go test ./...                                     # unit, interaction and screenshot tests
EGL_PLATFORM=surfaceless go run ./cmd/snapshot    # headless PNGs of every page, light and dark
EGL_PLATFORM=surfaceless go test ./gallery -run Golden -update   # refresh the reference screenshots
```

`TestGolden` compares rendered pages with the reference screenshots in
`gallery/testdata/golden` and fails when a change moves pixels
unexpectedly; it is skipped where no GPU is available.

`cmd/snapshot` renders with Gio's headless GPU backend, so it runs in CI
without a display.

## Stability

From v1.0.0, Fish follows semantic versioning. What the promise covers:

| Package | Status | Versioned as |
| --- | --- | --- |
| `fish`, `fish/files`, `fish/fonts` | Stable: no incompatible change within v1 | `v1.x.y` |
| `controls`, `canvas`, `dock` | Experimental: may change in any minor release | with `fish`, `v1.x.y` |
| `charts` | Experimental | its own module, `charts/v0.x.y` |
| `raster` | Experimental | its own module, `raster/v0.x.y` |
| `gallery`, `cmd/…`, `examples/…` | Programs and their parts, not an API | — |

Inside `fish`, anything whose documentation says Experimental is not
covered either: `NumberField` and `NumberInput`, `Shortcuts` and its
types, `Theme.TakesText`, `Theme.KeyFocused`, `FocusRing` and
`Theme.IsolatePresses`. The rules are in
[ADR-001](docs/adr/001-scope-and-rules.md), this release's review in
[docs/api-review-v1.1.md](docs/api-review-v1.1.md), and the goroutine
rules in the package documentation.

## Roadmap

v1.0 froze `fish`; v1.1 adds charts marks and touch, the `controls`
package, split panes and accessibility names, and tools for creative
programs (number fields, shortcuts, `canvas`, pens, `dock`, `raster`).
Next, the Experimental parts are tried on real devices (pens, GPUs,
Windows and macOS) and promoted, changed or dropped in later minor
releases. Scope and rules are in [ADR-001](docs/adr/001-scope-and-rules.md);
the [theming guide](docs/guide/theming.md) ([繁體中文](docs/guide/theming.zh-TW.md))
covers themes, accents, tweaks, fonts and languages, and the
[cookbook](docs/cookbook/README.md) has small programs for common tasks.

Still open: a clock-dial time picker and more languages for
`Theme.Strings`. `fish run -watch` rebuilds and restarts on changes, and
the `fishapp` module adds a tray icon, notifications and other desktop
pieces ([desktop integration](docs/desktop-integration.md)).

Known limits: Loaves serves Fish's names, roles
and chart summaries to Orca on Linux, where it has been tried, to
Narrator and NVDA on Windows, tried so far only with Wine's UI Automation,
and to VoiceOver on macOS, behind the `gioa11ymac` build tag until it has
been tried on a Mac ([ADR-005](docs/adr/005-screen-readers.md),
[docs/support.md](docs/support.md)). iOS and the web have no bridge.
Pen pressure, tilt and the eraser have not yet been tried with real pens.
Popups decide whether to flip from where the
pointer was when they opened, so a popup opened from the keyboard keeps its
default side (a menu bar learns its place from the first click on a title);
on Linux the native file dialogs need the desktop's portal service
(`xdg-desktop-portal`). What was checked on which platform is in
[docs/support.md](docs/support.md).

## Contributing and support

Contributions are welcome in English or Chinese; see
[CONTRIBUTING.md](CONTRIBUTING.md) and the [code of conduct](CODE_OF_CONDUCT.md).
New public API starts as an [RFC](docs/rfc/README.md). What Fish promises
(versions, deprecation, Go and Gio versions, platforms, response times)
is in the [support policy](docs/support-policy.md), how decisions are made
in [governance](docs/governance.md), and how to report a vulnerability
privately in [SECURITY.md](SECURITY.md).

## License

Fish is licensed under the [Apache License 2.0](LICENSE); see also
[NOTICE](NOTICE). The libraries it builds on keep their own licenses:
[Loaves](https://github.com/Poseidoncode/loaves), our fork of Gio, is under
the Unlicense or the MIT license, as Gio is, and
[typesetting](https://github.com/Poseidoncode/typesetting), our fork of
go-text/typesetting, is under the Unlicense or the BSD 3-Clause license, as
go-text is.
The embedded Inter font is licensed under the
[SIL Open Font License 1.1](fish/fonts/OFL.txt). The Go Mono font used for code
is licensed under the BSD license of the Go fonts.
Markdown support uses `github.com/Poseidoncode/loaves/x` (Unlicense or MIT) and goldmark (MIT).
Icons in the demo come from Material Design Icons (Apache 2.0) via
`golang.org/x/exp/shiny/materialdesign/icons`.
