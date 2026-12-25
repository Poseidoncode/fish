# Fish UI for Gio

**A modern widget and theme library for [Gio](https://gioui.org), the
immediate-mode GUI toolkit for Go.**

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
```

On Linux, Gio needs the usual system packages; see
[gioui.org/doc/install](https://gioui.org/doc/install).

## Install

```sh
go get github.com/Poseidoncode/fish/fish@latest
```

Fish needs Go 1.25 or later and works with the stock `gioui.org` module.

### Faster with Fish's Gio (optional)

A version of Gio with the changes made for Fish, such as fewer draw calls
and builds without cgo on Linux, is published at `github.com/Poseidoncode/gio`.
To use it, add one line to your program's `go.mod`:

```
replace gioui.org => github.com/Poseidoncode/gio v0.10.3-fish.1
```

It keeps the module path `gioui.org`, so every package in your program
that uses Gio switches together, and nothing else changes. Go only reads
`replace` lines from the program being built, so this choice is yours;
remove the line to go back to stock Gio. See its README-FISH.md for the
list of changes.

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
| Layout | `Column`, `Row`, `Wrap`, `Grid` (reflows to fewer columns when narrow), `Gap`, `Pad`, `Center`, `Start`, `Breakpoint` |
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
  buttons, tabs, list rows, menu items, tree nodes, days and sliders.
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

### Allocations

Following go-gui, frames are kept free of allocations and tests hold
them there: `TestSteadyFrameAllocations` fails if common components
allocate in a steady frame, and the gallery has a per-page budget.
`Row`, `Column`, `Wrap` and `Grid` no longer move the widgets passed to
them to the heap, and `RowFunc`, `ColumnFunc` and `WrapFunc` lay out many
similar children from one function instead of a slice of closures. Pass
lists you keep in a variable, such as a button group's labels, rather than
writing them out in the call, which makes a new slice each frame.

The gallery now makes 34 to 64 allocations per frame, down from about
100 to 120, and the rest come from a sort in Gio's input router. With
that sort replaced, as in the patch that this work was measured with, a
frame whose sections are cached makes none.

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
| Gio's renderer and input handling | Hover/press/focus visuals, animations, overlays |

Fish depends on Gio as a normal Go module (`gioui.org v0.10.3`), so Gio
updates apply without merging a fork. Fish's own version of Gio is an
optional drop-in replacement (see Install).

## Development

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

## Roadmap

A clock-dial time picker, a theming guide, and more languages for
`Theme.Strings`. Hot reload and a system tray icon need support in Gio
itself, so they are out of Fish's scope.

Known limits: popups decide whether to flip from where the pointer was
when they opened, so a popup opened from the keyboard keeps its default
side (a menu bar learns its place from the first click on a title); on Linux the native file dialogs need the desktop's portal service
(`xdg-desktop-portal`).

## License

Fish is licensed under the [Apache License 2.0](LICENSE); see also
[NOTICE](NOTICE). Gio itself stays under the Unlicense or the MIT license.
The embedded Inter font is licensed under the
[SIL Open Font License 1.1](fish/fonts/OFL.txt). The Go Mono font used for code
is licensed under the BSD license of the Go fonts.
Markdown support uses `gioui.org/x` (Unlicense or MIT) and goldmark (MIT).
Icons in the demo come from Material Design Icons (Apache 2.0) via
`golang.org/x/exp/shiny/materialdesign/icons`.
