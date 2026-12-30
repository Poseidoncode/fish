# Moving to Fish from Fyne, Wails or Qt Widgets

What each toolkit's ideas are called in Fish, and what works
differently. [中文版](migration.zh-TW.md)

## The one big difference: immediate mode

Fish is built on [Gio](https://gioui.org), which draws the whole window
on every frame from your program's state. There are no widget objects
that live on their own, and no callbacks: the state of each widget is a
plain value in your struct, and the code that lays out a frame also asks
what happened since the last one.

```go
if u.start.Clicked(gtx) {
	u.running = !u.running
	u.ends = u.now().Add(time.Duration(lengths[u.length.Selected]) * time.Minute)
}
```

That one change explains most rows below: where Fyne, Wails or Qt call
you back, Fish lets you ask (`Clicked`, `Changed`, `Update`, `Submitted`);
where they keep a tree of widgets, you keep the state and write a
function that lays it out. Work that takes time goes in a goroutine that
hands its result back and calls `w.Invalidate()`; see the
[background loading recipe](cookbook/background-loading.md).

The [tutorial](tutorial.md) shows the whole shape of a program.

## From Fyne

| Fyne | Fish |
| --- | --- |
| `app.New()`, `a.NewWindow`, `w.ShowAndRun()` | `new(app.Window)` in a goroutine, `app.Main()`, and a loop over `w.Event()` |
| `w.SetContent(...)` | The function that lays out each frame, such as `th.Root(gtx, u.Layout)` |
| `widget.NewButton(label, func)` | `fish.Button(th, &click, label)` and `if click.Clicked(gtx)` |
| `widget.NewEntry()`, `NewPasswordEntry` | `fish.TextField(th, &editor, label, placeholder)` on a `widget.Editor` (set its `Mask` for passwords) |
| `widget.NewSelect`, `NewCheck`, `NewRadioGroup` | `fish.SelectField`, `fish.Checkbox`, `fish.Radio` |
| `widget.NewSlider`, `NewProgressBar` | `fish.Slider`, `fish.ProgressBar` |
| `widget.NewForm` with validators | `fish.Form` and `fish.FormField`, with `Required`, `MinLength`, `EmailRule` or your own rules |
| `widget.NewList`, `NewTable`, `NewTree` | `fish.List`, `fish.DataTable` (sorting, 100,000 rows and more), `fish.TreeView` |
| `container.NewVBox`, `NewHBox` | `fish.Column`, `fish.Row`, or Gio's `layout.Flex` |
| `container.NewBorder` | `fish.Scaffold` (navigation that adapts to the window's width) or `layout.Flex` |
| `container.NewAppTabs` | `fish.TabBar` over the content it switches |
| `container.NewHSplit`, `NewVSplit` | `fish.SplitOf` |
| `dialog.ShowConfirm`, `ShowInformation` | `fish.Dialog` with a `fish.Modal` |
| `dialog.ShowFileOpen` | `fish/files` (the system's own dialogs) |
| `binding` data binding | Not needed: the layout function reads your values every frame |
| `theme.Theme` and `fyne.Theme` overrides | `fish.NewTheme` options, `Theme.SetAccent` and friends, `Tweaks` and `Override` for one area ([theming](guide/theming.md)) |
| `desktop.App` system tray, `SendNotification` | `fishapp.NewTray`, `fishapp.Notify` ([desktop integration](desktop-integration.md)) |
| `a.Preferences()` | Your own file; the `settings` template of `fish new` saves JSON in the user's configuration folder |
| `lang` translations | `i18n` with gettext PO files and `fish i18n` ([translations](i18n.md)) |
| `fyne package`, `fyne release` | `fish package` (installers for Windows, macOS and Linux, signing, update manifests) |
| `test.NewWindow`, `test.Tap` | Lay out frames in a test with your own `layout.Context`; `Clickable.Click()`; screenshots without a display |
| `canvas.Image`, `canvas.Raster` | `fish.Image`, or `canvas.ViewOf` for large zoomable images |

## From Wails

Wails puts a web page in a native window and connects it to Go. Fish
draws the window itself in Go, so the whole program is Go: there is no
HTML, CSS, JavaScript build or web view, and the window opens without a
browser engine.

| Wails | Fish |
| --- | --- |
| The frontend (React, Vue, Svelte…) | Fish widgets laid out from Go, every frame |
| Bound Go methods called from JavaScript | Plain Go calls from the layout code or from a goroutine |
| `runtime.EventsEmit` from Go to the page | Change the state the window reads, then `w.Invalidate()` |
| CSS for colors, spacing and dark mode | The theme: accent, density, radii and dark scheme in one place, `Override` for one area |
| Component libraries for tables and forms | `fish.DataTable`, `fish.Form`, `fish.DateInput`, `charts.LineChart` and the rest of the [gallery](https://github.com/Poseidoncode/fish/tree/main/cmd/gallery) |
| `runtime.OpenFileDialog`, `SaveFileDialog` | `fish/files` |
| `runtime.WindowSetTitle`, `WindowSetSize` | `w.Option(app.Title(...), app.Size(...))` |
| `runtime.WindowSetDarkTheme` or `prefers-color-scheme` | `fishapp.WatchAppearance` and `Theme.SetDark` |
| Application menu (`menu.NewMenu`) | `fish.MenuBarOf` in the window; on macOS also `fishapp` for the system menu bar |
| System tray, notifications, single instance (Wails v3 or plugins) | `fishapp.NewTray`, `fishapp.Notify`, `fishapp.SingleInstance` |
| i18n libraries in JavaScript | `i18n` with PO files, Fish's own words included |
| `wails build`, NSIS installer | `fish package`: setup, zip and `.exe` on Windows; `.app` and `.dmg` on macOS; `.deb`, `.tar.gz` and AppImage on Linux |
| `wails dev` with live reload | `fish run -watch` rebuilds and restarts on every save |
| Testing the page in a browser | Go tests that lay out frames, click and type, and compare screenshots, without a display |

What you give up: the web's ecosystem (any npm component, the browser's
text and layout engine) and pages shared with a web version of the
program. What you get: one language, a smaller and faster program, and
no web view to keep up to date.

## From Qt Widgets

| Qt Widgets | Fish |
| --- | --- |
| `QApplication`, `QMainWindow` | `app.Main()`, `app.Window`, `fish.TopAppBar`, and `fish.Scaffold` for navigation that adapts to the window's width |
| Signals and slots | Ask in the frame: `Clicked`, `Changed`, `Update`, `Submitted` |
| `QVBoxLayout`, `QHBoxLayout`, `QGridLayout` | `fish.Column`, `fish.Row`, Gio's `layout.Flex`, and `github.com/Poseidoncode/loaves/x/outlay` for grids |
| `QPushButton`, `QToolButton` | `fish.Button` (and `SecondaryButton`, `OutlineButton`, `GhostButton`, `DangerButton`), `fish.IconButton` |
| `QLineEdit`, `QTextEdit` | `fish.TextField` on a `widget.Editor` (single or multi-line), `fish.RichText` to show styled text |
| `QComboBox`, `QCheckBox`, `QRadioButton` | `fish.SelectField` or `fish.AutocompleteField`, `fish.Checkbox`, `fish.Radio` |
| `QSpinBox`, `QDoubleSpinBox`, `QSlider` | `fish.NumberInput`, `fish.Slider`, `fish.RangeSliderOf` |
| `QDateEdit`, `QTimeEdit`, `QColorDialog` | `fish.DateInput`, `fish.TimeInput`, `fish.ColorPickerOf` |
| `QTabWidget`, `QStackedWidget` | `fish.TabBar`, `fish.Navigator` with routes |
| `QTableView` with a model | `fish.DataTable`: you give it the row count and a function per cell, so the data stays in your own structure |
| `QTreeView`, `QListView` | `fish.TreeView`, `fish.List` |
| `QSplitter`, `QDockWidget` | `fish.SplitOf`, `dock.WorkspaceOf` (panels that dock, float and save their layout) |
| `QMenuBar`, `QToolBar`, `QAction` shortcuts | `fish.MenuBarOf`, `fish.DockedToolbar`, `fish.Shortcuts` |
| `QDialog`, `QMessageBox`, `QFileDialog` | `fish.Dialog`, `fish/files` |
| `QSystemTrayIcon` | `fishapp.NewTray` |
| `QSettings` | Your own file; see the `settings` template of `fish new` |
| `tr()`, Qt Linguist `.ts` files | `tr.T()` and gettext PO files; any PO editor such as Poedit works ([translations](i18n.md)) |
| Qt Style Sheets, `QPalette` | The theme, `Tweaks` and `Override` ([theming](guide/theming.md)) |
| `QGraphicsView` | `canvas.ViewOf` for zoomable, rotatable images; Gio's `op` and `clip` packages for your own drawing |
| Qt Charts | `charts.LineChart`, `BarChart`, `ScatterChart`, `Sparkline`, and the `controls` package for gauges, readouts and alarm lists |
| Qt Test | Go tests that lay out frames, click, type and compare screenshots |
| `windeployqt`, `macdeployqt`, installers | `fish package`; a Fish program is one executable with no libraries to ship |

What Fish doesn't have yet: a visual designer like Qt Designer (layouts
are code), and screen reader support inside the window (Gio's
accessibility bridges are work in progress; see
[platforms and screen readers](support.md)).

Fish is under the Apache License 2.0.
