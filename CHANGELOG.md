# Changelog

## Unreleased

Needs `github.com/Poseidoncode/loaves v0.3.8` and
`github.com/Poseidoncode/typesetting v0.3.9`.

- Text is shaped with next to no allocations, and a font whose lookups
  call each other without end no longer crashes the program (typesetting
  v0.3.9). A line's glyph outlines are allocated once (Loaves v0.3.8).
- `fishapp/update` no longer lets an update zip make a link that leads out
  of the new app on a Mac, where names that differ only in case are one.
  Only a zip signed with your key could have. It also accepts the links
  of a macOS framework, which it refused.
- A sorted `DataTable` that gets rows in every frame, as a live log does,
  no longer allocates a new order each time.
- A finger held on text selects the word there and shows two handles to
  drag and a bar with Cut, Copy, Paste and Select all, in `richedit`,
  text fields, number fields and selectable text. A password offers no
  Cut or Copy. `fish.Strings` has the new words `Cut`, `Copy`, `Paste`
  and `SelectAll`, and the built-in languages translate them. Not yet
  tried on a phone or a touch screen. See `docs/mobile.md`, "Texts".
- With Loaves v0.3.7, Linux desktops have what the Mac has: files drag
  out of and into windows on X11 with cgo and on Wayland, and the
  clipboard carries HTML, pictures and other types on X11 with cgo,
  Wayland and the web. A window whose view is destroyed with events still
  pending no longer hangs or opens a second window.
- `richedit` has tables: Markdown pipe tables and `<table>` on the
  clipboard, a toolbar button, `Editor.InsertTable`, `InsertRow`,
  `InsertColumn`, `DeleteRow`, `DeleteColumn`, `DeleteTable` and
  `InTable`. Tab goes from cell to cell and adds a row after the last one.
  Text that already reads as a table is now one. There is a new paragraph
  kind, `TableCell`, and the toolbar wraps in a narrow window.
- `richedit` sets right-to-left text: a paragraph that begins in Hebrew
  or Arabic stands at the right, with its list marker or quote bar there
  too, words of both directions and of different styles come in the order
  of the Unicode bidirectional algorithm, and Left goes onward in it.
- `richedit` has pictures: Markdown `![text](name)` and `<img>` on the
  clipboard, `Editor.InsertPicture`, `Pictures` and `SetPicture`. The
  editor never loads one; the program gives it the image. A paste names
  only web addresses, or pictures the editor showed before. Markdown that
  already reads as a picture is now one.
- `richedit` has links: Markdown `[text](address)`, `<a href>` in the
  HTML it reads and writes on the clipboard, `Editor.SetLink` and
  `LinkAt`, and Ctrl or Cmd with a click opens one
  (`EditorStyle.OpenLink`, by default `fish.OpenURL`). Only http, https,
  mailto and tel addresses are opened or exchanged with other programs.
  Text that already reads as a link is now one, and `Editor.Markdown`
  writes `[` as `\[`.
- `go.work` says `go 1.26.0`, as the modules it lists need; with 1.25.0
  the workspace would not load. CI also vets `raster` with
  `GOEXPERIMENT=simd` for darwin, linux, windows, 386, wasm and android.
  `raster/doc.go` says what the SIMD build gains: a 256 by 256 tile takes
  253 µs without it and 68 µs with it on an Apple M1.

- `fish.DragSource`: an area files can be dragged out of, into a file
  manager or another program. macOS and X11 without cgo; elsewhere
  `DragFiles` returns an error. See `docs/desktop-integration.md`, "Files
  dragged out".
- `richedit` lays out only the paragraphs in and near the view; the
  others count with an estimated height until they come near, and what is
  on the screen stays where it is. With 100,000 paragraphs on an Apple M1,
  opening takes 10 ms (before: 2.7 s), a new width 2 ms (2.6 s) and a
  frame in which nothing happens 15 µs at the top of the text (828 µs).
  Short texts look as they did, pixel for pixel.
- `richedit` keeps only the paragraphs an undo step changed. Each step
  copied the list of all paragraphs: 5.6 MB a step at 100,000 paragraphs,
  for up to 500 steps.
- `richedit`, faults fixed: two keys in one frame, such as Enter and Down,
  could crash the program; editors in two windows shared a cache without a
  lock; Down could stay in a paragraph instead of going to the next one; a
  change of text scale, language or type was not always seen; Page Up and
  Page Down now move by the height of the view, and the view with the
  caret; Backspace at the very start and Delete at the very end bring the
  caret into view.
- The wheel: after a turn away from the start or the end of a tab bar or a
  `richedit` text, the first turn back did nothing. Lists and text fields
  had the same fault, and a field of right-to-left text could not be
  scrolled to its end; both are fixed in Loaves.
- `raster` builds with `GOEXPERIMENT=simd` on Go 1.26 too, with the plain
  Go code: the `simd` package it uses came with Go 1.27, so the build
  failed with `package simd is not in std`.
- Fingers in texts: a swipe scrolls a `richedit` text, where it selected
  before, and a tap sets the caret. In text fields and over selectable
  text, a swipe that wasn't straight did nothing; it scrolls now (fixed
  in Loaves).
- The mouse in texts: held beyond the edge while it selects, it scrolls
  on, the faster the farther off it is, in `richedit` and in text fields.
  Before, the text moved only as long as the mouse did.
- `data`, faults fixed: `View.Wait` and `View.Busy` could say that a sort,
  filter or group was done before `Sync` had its result; a result that came
  while `Sync` ran could be lost, and the rows stayed in the old order; a
  computation that a newer one had replaced could leave "Sorting" on the
  screen; a view that the program had dropped stayed in memory as long as
  rows came in. `Paged.SetSort` could bring back an old number of rows,
  and `NewPaged` read `OnChange` while the program set it.
- `Theme.PerfOverlay` shows the right layout time on Windows, whose clock
  moves in steps longer than a small layout; it showed 0.
- `fish` translations: `.po` files written by a `fish` command that was
  built from a checkout with `\r\n` line endings had a stray `\r` in
  their `Plural-Forms` header. `.gitattributes` now keeps `\n` in every
  checkout.
- docs/desktop-integration.md: a `FileDropEvent` draws no frame by itself,
  so the samples now call `Invalidate`. Its fragments are parts of a
  program that runs, `go run ./desktop -files` in `examples/docs`. The
  Chinese guide has the sections on files, the clipboard and several
  windows too.
- Drawing, faults fixed in Loaves: on Linux with Mesa's software renderer,
  a window without an sRGB surface ended the program in its first frame;
  a gradient didn't go with what it filled under a scale, rotation or
  shear; some coverage was missing beside rounded corners; Windows draws
  long strokes as the other systems do, so charts look the same there; and
  extreme transformations no longer end the program on the CPU renderer.

## v0.6.0 (2026-12-31)

Needs `github.com/Poseidoncode/loaves v0.3.0` (`clipboard.ReadCmd.Type`,
several formats in `clipboard.WriteCmd`) and
`github.com/Poseidoncode/typesetting v0.3.8`.

- `richedit` copies and cuts as plain text and HTML, and pastes HTML when
  the clipboard has it: bold, italic, underline, strike, code, headings,
  lists and quotes from a browser or word processor are kept, and one
  undo takes a paste back. Plain text works as before. Adds
  `golang.org/x/net` (its HTML parser) as a direct dependency.
- Colour emoji: 😀 and 🎉 now draw in colour. They were missing-glyph
  boxes (typesetting now looks in every font for a rune that no family
  has) and, once found, speckled (Loaves now scales a large bitmap glyph
  down with a filter before drawing it). Not yet right: a symbol with a text and an emoji form (❤️)
  draws the text form, and a ZWJ sequence such as 👨‍👩‍👧 draws as one
  placeholder instead of one picture.
- docs/desktop-integration.md: "Clipboard formats" and "Several windows".
- `fishtest`: `Window.PasteHTML`, `PasteFormats` and `ClipboardFormat`.

## v0.5.0 (2026-12-31)

Needs `github.com/Poseidoncode/loaves v0.2.0` and
`github.com/Poseidoncode/typesetting v0.3.7`.

- Start-up memory: a program no longer parses a whole system font at
  start (typesetting v0.3.7). On an M1 Mac the hello example's footprint
  went from 96 MB to 41 MB and its RSS from 154 MB to 100 MB.
- `richedit` moves the caret and deletes by user-perceived character, as
  `fish.TextField` already did: Backspace, Delete and the arrow keys
  treat a flag, a family emoji, a skin-tone emoji, a letter with its
  accent and a Hangul syllable as one character. The caret used to stop
  inside them, and typing there split the character. Text acceptance
  tests in `richedit` and `fish` keep both editors to the same table,
  with mixed Chinese and Latin, mixed directions and a 100,000-paragraph
  document.

- `fish.DropZone` and `fish.DropArea`: an area that takes files dragged in
  from the file manager (needs Loaves' new `app.FileDropEvent`, macOS,
  Windows and X11 built without cgo; see `docs/desktop-integration.md`).

Tests that failed on macOS now pass there (tests only, no change to the
libraries):

- Screenshots drawn with a font of the system (the gallery's Arabic,
  Japanese and Chinese shots, and the Arabic shot of each `fish new`
  template) are kept per operating system, in `testdata/golden/<GOOS>`,
  and skipped where none is recorded; one system's font used to fail
  another's comparison.
- `fishapp` single-instance tests use short temporary folders (macOS
  limits a socket path to 104 bytes) and resolve `/var` to `/private/var`.
- `richedit` jumps by word with Option on macOS, `controls`' screen reader
  test sets its time zone to UTC.

## v0.4.0 (2026-12-31)

Published dependencies and fixes found by building a fresh clone:

- Fish needs `github.com/Poseidoncode/loaves v0.1.0` and
  `github.com/Poseidoncode/typesetting v0.3.6`. Both are tagged now; before,
  neither had a tag, so `go build`, `go run ...@latest` and `fish new`
  failed with `unknown revision`. `go.sum` holds the hash of the published
  `loaves v0.1.0`.
- `fishapp` links on macOS again: a program that imported it failed with
  `duplicate symbol '_OBJC_CLASS_$_FishAppTarget'`, because the class was
  defined in the cgo preamble of a file with `//export` functions, which
  cgo copies into `_cgo_export.c`. It is implemented in `tray_darwin.m`
  now, and the preamble only declares it.
- Licences: `NOTICE`, both READMEs and the gallery's "Is Fish free to use?"
  answer (with its translations) name Loaves, which is under the Unlicense
  or the MIT licence like Gio, and typesetting, which is under the
  Unlicense or the BSD 3-Clause licence like go-text, in place of Gio
  alone. Fish itself stays under the Apache License 2.0.

Fish is built on Loaves (`github.com/Poseidoncode/loaves`), the fork of
Gio maintained next to it, and no longer on Gio (2026-12-30):

- Imports of `gioui.org/...` are now `github.com/Poseidoncode/loaves/...`,
  and `gioui.org/x/explorer`, `markdown` and `richtext` come from
  `github.com/Poseidoncode/loaves/x`. A program that uses Fish and Gio
  directly replaces `gioui.org` with `github.com/Poseidoncode/loaves` in
  its imports; Gio's API is otherwise unchanged in Loaves.
- The build tag `fishgio` is gone: pen pressure, dynamic canvas tiles and
  custom shaders are always on, and `canvas.PenPressure` and
  `canvas.DynamicTiles` always report true.
- `fish new -gio` is now `-loaves` (`$FISH_LOAVES`), and `fish build`
  always cross-builds Linux without cgo. `fish doctor` lists libXi as
  needed, which Loaves links on Linux.
- Android packages can't be built for now: Gio's `gogio` tool doesn't work
  with Loaves.

- AppImages made by `fish package` carry the licences of the AppImage
  runtime in front of them, which links libfuse (LGPL 2.1) statically:
  `usr/share/doc/<name>/appimage-runtime-licences.txt`, with the LGPL's
  full text and where the sources are.

Fixes from a bug-hunting test pass (2026-12-29):

- Screen readers: on stock Gio, sliders, number fields, pickers' fields
  and text fields left the screen reader tree once their section's
  `Boundary` replayed its drawing (Gio drops the node of an area whose
  handler asked for no clicks that frame); a replaying Boundary now asks
  for them. A label's node covers its text instead of all the height
  offered (about a million pixels inside a list).
- `richedit`: Markdown keeps empty paragraphs (a line holding only `\`),
  and a style closed next to one that stays open reads back the same
  (`****` read as bold twice).
- Fish Studio: files with a bodiless `Layout`, comments at the end of a
  declaration's line or of the package clause, no imports, or an import
  of their own named like Fish's or Gio's packages read and write back
  correctly; one used to crash Studio, others wrote code that didn't
  build.
- `data`: a `View` no longer lives as long as its `Frame`: dropped views
  are freed, and `View.Close` stops one at once. `Paged` waits two
  seconds before asking a failing source for a page again, instead of
  asking on every frame, and `Err` clears once pages load again.
- `fishapp/update`: a zip whose links lead through other links can't
  write outside the application's folder.
- `fishapp.SingleInstance`: when the socket's path is too long, the
  socket goes in a folder of the user's own inside the temporary folder,
  not loose in it, where another user could take its name first.
- `fish new`: titles with quotes or backslashes make projects that build
  and a fish.json that reads; a bad `-id` or a title with a line break is
  refused; a failed `fish new` leaves no half-written folder.
- `fish package`: the .deb depends on libgles2, which Gio loads, and on
  the packages of other libraries the program links, such as libxi6 for
  programs built with the Gio fork; control and desktop fields stay on
  one line.

Speed-ups from a scaling pass (2026-12-29), which measured each
operation at several sizes and looked for time growing faster than the
data:

- Fish Studio: a frame no longer looks up each outline row's depth by
  searching the tree (time growing with the square of the widgets), and
  the toolbar's "(changed)" writes the screen as Go again only after an
  edit, an undo or a save, not in every frame. Reading a screen finds
  each widget's comments by binary search and knows its argument, so a
  column of 6,400 widgets reads in 0.1 s instead of 0.8 s.
- `fishtest`: the elements of one `FindAll` share its search until the
  next frame; reading the names of 6,400 buttons took 4 s, now 5 ms.
- `fish i18n check` compares a catalog with its template through a map:
  16,000 messages took half a second per language, now 17 ms.
- `TreeView` and `TreeTable` ask only the rows in view for clicks: a
  frame of a tree with 400,000 open rows took 850 ms, now 4 ms.
- A sorted `DataTable` that gains rows puts the new ones in place, checked
  to give exactly the order of a full sort, instead of sorting every row
  again: a frame of a growing table of 1,000,000 rows took 670 ms, now
  45 ms.
- `data`: rows appended to a sorted `View` are placed by binary search:
  1,000 rows added to 4,000,000 took 75 ms, now 6 ms.
- `dock`: tabs find their panels through a map; `controls.AlarmList`
  learns whether any alarm waits when the list changes, not by going
  through every alarm in every frame.
- `richedit`: typing lays out only the paragraph typed into, not every
  paragraph (16,000 paragraphs: 470 ms per key, now about 1 ms), and undo
  steps share the paragraphs an edit didn't touch instead of copying the
  whole text (a word typed into 16,000 paragraphs kept 7 MB, now 0.9 MB).
- With the Gio fork, the screen reader bridges list focusable controls
  in time growing with the controls: 10,000 buttons took 16 ms per frame,
  now 0.4 ms (branch a11y-desktop).

From a review against Qt (2026-12-29):

- Shadows (cards, menus, dialogs, toasts) clip each stretched piece to
  its place in the window instead of under the stretching transform,
  and fill the middle piece, a single pixel, with its color instead of
  stretching it; Gio turned each into a path drawn into a stencil in
  every frame. A card whose clock changes ten times a second costs about
  a third less CPU with software rendering (Mesa llvmpipe, 1600×1000:
  38% of a core to 26% on stock Gio, 36% to 23% on the fork); the pixels
  are the same (`TestShadowClipInDestination`).
- Filled rounded rectangles (cards, fields, buttons, chips, menus) are
  drawn as plain rectangles and a small rounded square at each corner,
  instead of one path whose whole area Gio draws into a stencil in every
  frame. On stock Gio a steady gallery page at 1600×1000 takes about 11%
  less CPU with software rendering (129 to 115 ms a frame on average
  over the ten pages); on the fork, which keeps small paths between
  frames, it makes no measurable difference. The pixels are the same
  (`TestRRectSplitPixels`).

Work from the long-term plan (stages 1 to 4). Nothing here changes
an existing API; on Android and iOS, controls get taller (Touch density,
below).

Ecosystem and long-term support (M13; proposals for the maintainers):

- A component catalog: entries in catalog/components.json, pages
  docs/catalog.md (English, Chinese) written by `go run ./site
  catalog`, checked by `go run ./site check`; how to add a module in
  docs/catalog-submit.md. It starts with Fish's own modules.
- docs/lts.md (English, Chinese): a proposed yearly LTS line, with
  12 months of bug fixes and 24 of security fixes, and how a line is
  branched and patched. Not in force until the maintainers accept it.
- docs/rfc/webview-media.md: a proposed direction for optional web view
  and sound modules; no code yet.

Phones, tablets and embedded Linux (M12; docs/adr/010-touch-and-embedded.md):

- `fish.Touch` density, `fish.TouchTarget` (48 dp) and the `fish.ForTouch`
  tweak: buttons, rows, tabs, chips, menus, text fields, calendar days,
  swatches, check boxes, radio buttons and switches are at least 48 dp
  high in it. It is the default on Android and iOS.
- `fishtest`: `Tap`, `TapAt`, `Swipe`, `SwipeFrom` and `KeyboardShown`;
  tests for touch and for every component's size in Touch density.
- `fishapp.SystemDark` and `WatchAppearance` work in the browser
  (`prefers-color-scheme`).
- Embedded Linux: the kiosk recipe (examples/cookbook/kiosk), run full
  screen under cage; `tools/kioskcheck.sh` checks it on a headless output,
  in CI on amd64 and arm64. Gio fork: branch `wayland-fullscreen-size`
  fixes a panic when a window asks for full screen under cage.
- Docs: docs/mobile.md (English, Chinese), a real-device checklist in
  docs/support.md.

Documents (M11; docs/rfc/widgets.md, proposed):

- `fish.TreeTable` (Experimental): a tree view with a header row and
  columns, with the tree view's keys and labels; `TreeStyle` gains
  `Columns` and `Cell`.
- New package `printing` (Experimental): a `Document` of pages drawn
  with Fish widgets, `Paginate` for lists of widgets, `PreviewOf`,
  `Render`, `WritePDF`, and `Printers` and `Print` through CUPS on Linux,
  macOS and the BSDs and PowerShell with .NET on Windows.
- New package `richedit` (Experimental): a rich text editor with
  headings, lists, quotes, bold, italic, underline, strikethrough and
  code, Markdown in and out, a toolbar, input methods, the clipboard,
  undo and redo; `Blocks` gives its paragraphs for printing.
- `data.WritePDF` now uses a PDF writer shared with `printing`
  (internal/pdf); its output is unchanged.
- Docs: docs/documents.md (English, Chinese); cookbook recipe "Notes
  and printing" (examples/cookbook/notes).

Fish Studio (M10): new module `github.com/Poseidoncode/fish/studio`
(Experimental), a layout tool built with Fish:

- A palette, an outline, a live preview that draws each widget with the
  Fish call its code makes (Select mode picks widgets, Try it mode uses
  them), an inspector for text, names, styles, spacing, weights, gauge
  ranges, chart and table columns, and the screen's theme (the theme
  editor's `newTheme`), a Code tab, undo and redo, open and save with
  the system's dialogs and keyboard shortcuts.
- The Go file is the document (docs/adr/009-studio.md): `doc.Generate`
  writes a struct, `New<Type>` and a `Layout` method of plain Fish
  calls, gofmt'd; `doc.Parse` reads it back. Fields, statements,
  declarations, comments and Layout expressions it doesn't recognize
  are kept as written, and each part it reads is checked by writing it
  again, so a file read and written without changes comes back the same.
- Starts from an empty screen or the main screens of the settings,
  monitor and table templates; the generated code builds, passes go vet
  and reads back, checked by tests.
- Packaged with `fish package studio` (Windows installer and zip, macOS
  app and dmg, Linux deb, tarball and AppImage); CI builds the
  installers on all three platforms and installs and removes the
  Windows one.
- Docs: docs/studio.md (English, Chinese); cookbook recipe "A screen
  from Fish Studio" (examples/cookbook/studio-screen).
- `fish package -o` now takes an absolute output folder as it is,
  instead of inside the project.

Data applications (M9): new package `data` (Experimental):

- `Frame` stores rows by column; any goroutine may append while the
  window reads a lock-free `Snapshot`.
- `View` sorts, filters (`Contains`, `Equals`, `Between`, `And`, `Or`,
  `Func`) and groups with aggregates (`Sum`, `Mean`, `Min`, `Max`) on
  every core in the background, keeps showing the last result with its
  progress, and merges appended rows.
- `Grid` draws any `Model` with state that doesn't grow with the rows:
  sorting by header, selection by key, keyboard, group headers, rows
  loading, right to left. Ten million rows scroll in about 1 ms of CPU
  per frame (docs/bench/data-scenarios.md).
- `Paged` loads pages of a slow `Source` around the rows in view;
  `SortedSource` sorts at the source.
- `Stream` feeds `charts` from any goroutine.
- `WriteCSV`, `Picture`, `WritePNG`, `GridPages` and `WritePDF`.
- `bench/datagrid` runs the public benchmark scenarios; results in
  bench/results/v1.2-data.txt. Docs: docs/data.md (English, Chinese),
  docs/bench/data-scenarios.md (English, Chinese).
- The `table` template now uses `View` and `Grid` (its CSV export writes
  prices as shown, such as `$12.50`); the `monitor` template feeds its
  chart from `Stream`s.

UI tests (M8): new package `fishtest` (Experimental):

- Drives a window from a test: finds controls by their accessible names
  and roles (`Find`, `FindBy`, `FindAll`, `ScrollTo`), clicks, types,
  pastes, drags, scrolls and presses keys, waits for the window to
  change (`WaitFor`, `WaitGone`, `Wait`, `Advance`, `Settle`) and prints
  the semantic tree on failure.
- `Match` compares a screenshot with `testdata/<name>.png`, recording it
  the first time and with `-fishtest.update`, and saves the new picture
  and the differing pixels on failure. Transparent pixels compare as a
  PNG file stores them.
- Runs without a display on a simulated clock (`New`), or drives a real
  window (`Live`, or any test with `-fishtest.live`). `Replay` runs a
  recorded session, and records one in a real window with
  `-fishtest.record`.
- The gallery's tests, the templates' tests and the new cookbook recipe
  `ui-tests` use it. Docs: docs/testing.md (English, Chinese),
  docs/cookbook/ui-tests.md; tools/fishtest-live.sh.

New module `cmd/fish` (`cmd/fish/v0.1.0`), the `fish` command:

- `fish new` with three templates (`monitor`, `table`, `settings`), each
  with tests that click, type and compare screenshots without a display,
  a `fish.json` for packaging, an icon and a CI workflow.
- `fish run` (`-watch` rebuilds and restarts on changes), `fish build`
  (several platforms at once, skipping with a reason what this machine
  can't build), `fish doctor` and `fish version`.
- Docs: docs/quickstart.md and docs/quickstart.zh-TW.md.

Packaging (M2):

- `fish package`: Windows installer (per user, no administrator rights,
  Start menu, Settings → Apps, file types, uninstaller), zip and `.exe`
  with icon, version and DPI manifest; macOS `.app` (universal when both
  architectures are built), zip and `.dmg`; Linux `.deb`, `.tar.gz` and
  AppImage with launcher, icons, AppStream data and MIME types;
  `SHA256SUMS`. Signs with `signtool` or `osslsigncode`, `codesign` and
  `notarytool`, or `rcodesign` when their settings are in the
  environment.
- `fish keygen` and `fish manifest`: Ed25519 keys and signed update
  manifests.
- New module `fishapp` (`fishapp/v0.1.0`, Experimental) with package
  `update`: checks a signed manifest, downloads and verifies the file and
  replaces the running program, its AppImage or its macOS bundle.
- Projects from `fish new` get `.github/workflows/release.yml`, which
  packages on Linux, Windows and macOS for each tag.
- Docs: docs/packaging.md (English, Chinese), docs/rfc/packaging.md.

Desktop integration (M3), in `fishapp`:

- `NewTray`: a tray icon with a menu (check items, submenus, separators)
  and notifications from it, on Linux (StatusNotifierItem), Windows and
  macOS; `Notify` without a tray.
- `SingleInstance`: one running copy; later launches pass their
  arguments to it.
- `LaunchAtLogin`, `SystemDark` and `WatchAppearance`, and `SetMenuBar`
  for the macOS menu bar.
- The `monitor` template uses the tray, notifications, one copy and the
  system's dark mode. New projects require `fishapp`.
- Docs: docs/desktop-integration.md (English, Chinese) with the checks
  to do by hand on each platform.

Translations (M5):

- New package `i18n` (Experimental): gettext PO files, CLDR plural rules
  (and `Plural-Forms` headers), contexts, `T`, `Tf`, `N`, `C`, `Mark`,
  `Fill`, and switching language while the program runs. Fish's own
  words come from the same files; Japanese and Arabic join English,
  Chinese and German.
- `fish i18n extract`, `update`, `new` and `check`.
- `fonts.FindArabic` and `fonts.ForLanguage` find installed fonts for
  languages Inter lacks.
- `fishapp.Languages` returns the user's languages on Linux, Windows and
  macOS.
- The gallery and the three templates come in English, Chinese, Japanese,
  German and Arabic, with screenshot tests in Arabic, right to left.
  Projects from `fish new` require Fish v1.2.0.
- Fixed: the gallery's label-and-value rows and the settings template's
  card were placed wrongly right to left.
- Docs: docs/i18n.md (English, Chinese), docs/rfc/i18n.md.

Screen readers on the desktop (M7):

- Fish's Gio fork, branch `a11y-desktop`, serves the semantic tree to
  Orca on Linux (AT-SPI), Narrator and NVDA on Windows (UI Automation)
  and VoiceOver on macOS (NSAccessibility, `-tags gioa11ymac` until it
  has been tried on a Mac). Tried with Orca; Windows only under Wine so
  far. docs/support.md has the results and how to repeat them.
- `SliderStyle.Label` and `RangeSliderStyle.Label`, with `WithLabel`:
  the name screen readers read before the value.
- The gallery's accent swatches are radio buttons with names, and its
  sliders have names.
- ADR-005 is superseded by the plan: the bridges are in the fork.

Documentation site (M6):

- `site`, a program that builds the documentation site from the
  repository's Markdown, in English and Chinese, with an API reference
  made from the source, a performance page made from `bench/results`
  (and, on release tags, a fresh run in CI), and the gallery built for
  the browser. `.github/workflows/pages.yml` publishes it with GitHub
  Pages.
- `go run ./site check` fails when a Go sample on the site is neither a
  program that builds nor part of a compiled file, or a link goes
  nowhere; the samples' programs are in `examples/docs`.
- `internal/doccheck`: every exported name has a doc comment, and the
  most used ones have examples (new: `TextField`, `Switch`,
  `SelectField`, `TabBar`, `Toaster`, `DateInput`, `SearchBar`,
  `AlarmListOf`, `Updater.Check`).
- Docs: docs/tutorial.md (a focus timer from an empty folder to a
  release), docs/migration.md (from Fyne, Wails and Qt Widgets), both in
  English and Chinese; docs/site.md.
- Fixed samples that had drifted from the code in the cookbook, the
  README and the guides.

Project policies (M4): SECURITY.md, CONTRIBUTING.md (English and
Chinese), CODE_OF_CONDUCT.md, docs/support-policy.md,
docs/governance.md, the RFC process (docs/rfc/README.md and a template),
issue and pull request templates, a DCO check for pull requests from
forks, and the security release playbook with tools/patch-release.sh
and the record of a first drill.

Fixed:

- `NumberInput`: a huge paste of `(` or `-` signs overflowed the stack
  and ended the program; text over 4096 bytes and nesting deeper than 64
  are now refused. Fuzz tests for number fields, Markdown and `dock`
  layouts run in CI.

Also from the v0.4 line:

Added:

- CI runs every test on both stock Gio and the Gio fork
  (`github.com/Poseidoncode/gio`), and runs Fish's tests on Windows itself.
- Benchmarks in `bench/` for gallery frames, a 100,000-row `DataTable` and
  typing into a 20,000-line `TextField`, with the v0.4 numbers in
  `bench/results/` and `bench/run.sh` to record the next release.
- `internal/depcheck` fails CI when a package imports something its rule
  in ADR-001 does not allow.
- `docs/adr/001-scope-and-rules.md`: scope, the list of things Fish will not
  do, package dependency rules and the stability policy.

Changed:

- The README names the one API difference of the Gio fork:
  `text.Glyph.Runes` is a `uint32` there and a `uint16` in stock Gio.

## v1.1.0 (not released yet)

The milestone branches v1.2 to v1.16 in one minor release: charts for
monitoring screens and phones, display controls, split panes and
accessibility names, a cookbook, and tools for creative programs. For
`fish` these are additions only (`apidiff` against v1.0 finds no
incompatible change); the API review is in docs/api-review-v1.1.md.

Gio: stock Gio v0.10.3, or Fish's fork `v0.10.3-fish.2`. Pen input,
dynamic canvas tiles and `paint.CustomImage` need the fork and
`-tags fishgio`; without the tag every package builds and works on stock
Gio.

Versions: `charts/v0.2.0` (requires this release) and the first
`raster/v0.1.0`.

Added to `fish`, covered by v1:

- `SplitOf`, `Split`: two resizable panes, side by side or stacked, that
  nest. Drag the divider, or focus it and use the arrow keys (Shift for
  bigger steps, Home and End). Minimum pane sizes, right-to-left
  mirroring, a screen reader label with the position in percent,
  `Changed` and `Dragging` to save the position.
- `Strings.Numbers` (`NumberFormat`, with `Append` and `Marks`): the
  decimal and group marks of numbers. A zero value means 12,345.5.
- `GermanStrings` and `GermanDates`; `DateLabels.MonthDay` and
  `DateLabels.ShortMonth`, the short day and month formats of a chart's
  time axis, in every built-in language.
- `Theme.Tone`: the colors of an `Intent`.
- `Theme.InvalidateAt`: asks for a frame at a set time from inside a
  `Boundary`, for content that changes at set moments.
- Accessibility: `SwitchStyle.AccessibleName`, `Strings.Expand` and
  `Strings.Collapse` (English, Chinese, German), names for text fields
  without a label, icon-only segments, the split button's chevron and
  tree toggles. `gallery` tests that every control on every page has a
  name and that Tab follows reading order.

Added to `fish`, Experimental (may change in any minor release):

- `NumberInput`, `NumberField`: a number field that the user drags
  sideways to change (Shift faster, Alt slower), clicks or types a digit
  into to edit as text, with sums such as `1920/2`, and steps with the
  arrow keys. Min, Max, Step, Decimals and a unit.
- `Shortcuts`, `Shortcut`: a window's command keys and spring-loaded tool
  keys (hold for a temporary tool, tap to keep it), with keyboard repeats
  ignored on every platform, text fields keeping their typing, and labels
  for menus (`Ctrl+Shift+Z`, `⇧⌘Z`); `Theme.TakesText` for your own
  `widget.Editor`.
- `Theme.KeyFocused` and `FocusRing`, for custom widgets that show a
  focus ring only for keyboard focus.
- `Theme.IsolatePresses`: an area whose presses don't refresh the
  window's `Boundary` widgets, so cached panels stay as they are while
  the user paints.

Added to `charts` (Experimental, `charts/v0.2.0`):

- Marks: `HLine`, `VLine`, `HBand`, `VBand`, `Note` and `Threshold`,
  passed with `Marks` on line, scatter and bar charts. Colors come from a
  `fish.Intent`; `Fit` keeps a mark in view; labels avoid each other and
  the plot's edges.
- Touch: one finger pans, two fingers pinch to zoom, a resting finger
  shows the tooltip, a double tap fits.
- Axis labels and the tooltip use the theme's number and date formats.
- A second Y axis: `Line.Axis = Right`, with `View.R0` and `View.R1`.
- `Chart.Label` and `Chart.Description`: screen readers hear a chart's
  name, each line's latest value and range, and the X range, in the
  theme's language.

New packages, Experimental:

- `controls` (docs/rfc/controls.md): `GaugeOf` with zones, `IndicatorOf`
  with normal, warning, fault (blinking) and offline, and a compact form,
  `ReadoutOf` with a trend arrow, and `AlarmListOf` with priorities,
  filters and acknowledging. English, Chinese and German words
  (`WordsFor`). An alarm list of 100,000 alarms scrolls in under 1 ms per
  frame.
- `canvas`: `Image`, a large picture in 256-pixel tiles that sends only
  changed tiles to the GPU, with smaller copies for zoomed-out views and
  snapshots for undo; `View` and `ViewOf`, which zoom about the pointer,
  pan, turn, pinch and twist, show a checkerboard under transparent
  pixels and a pixel grid from 8x, and turn pointer input into image
  pixels. Presses are isolated by default (`ViewStyle.SharePresses`).
  With `-tags fishgio`: pen pressure, tilt, twist and the eraser in
  `Event` (`PenPressure` reports whether this build reads them), and
  tiles kept in `paint.DynamicImage`, uploading only changed pixels
  (`DynamicTiles`).
- `dock`: `Workspace`, `WorkspaceOf`, `Panel` and the layout `Node`
  (`Group`, `Row`, `Column`). Tab groups in splits built on `SplitOf`;
  drag a tab onto a group's middle, sides or tabs to move it; close
  buttons; keyboard focus and arrows on tabs; floating panels in windows
  of their own (`Panel.Floatable`, `Float`, `Dock`, `FloatWindows`);
  `Save` and `Load` as JSON, dropping unknown panels.
- The `raster` module (ADR-007, `raster/v0.1.0`): `Layer` with tiles
  copied on write, `History` for undo and redo with a memory limit,
  `ScratchStore` keeping tile pixels in a mapped scratch file outside the
  Go heap, `BlendOver` with SIMD under `GOEXPERIMENT=simd`, and
  `raster/cblend`, a C blend called once per tile. `go.work` joins it to
  the root module.

Examples, tools and documents:

- `examples/monitoring`: 20 simulated sensors with a live trend, limits as
  marks, a second Y axis, gauges, status tiles and an alarm list, in
  English, Chinese and German.
- `examples/paint`: a painting program with a brush and an eraser, pen
  pressure, spring-loaded tool keys, number fields, undo, and panels in a
  `dock` workspace that can float; the layout is kept between runs.
- `examples/gpushader`: a picture drawn by the program's own OpenGL ES
  shader inside a Fish window, through the fork's `paint.CustomImage`.
- The cookbook (`docs/cookbook`, `examples/cookbook`): eight small
  programs with tests that drive their windows. The gallery's Theme
  editor page, with Copy code.
- `cmd/canvasbench`: measures `canvas` on the machine's GPU in ten
  scenarios and writes frame time percentiles to a file.
- Long-run tests (`TestSoak`, `TestIdleNoFrames`, `BenchmarkLiveFrame`,
  `BenchmarkTenThousandWidgets`, `bench/idle-cpu.sh`) and benchmark
  results in `bench/results/v1.2-…` to `v1.10-…`.
- Examples on pkg.go.dev for `SplitOf`, `NumberFormat.Append`,
  `NumberInput`, `Shortcuts`, `controls`, `canvas` and `dock`.
- ADR-004 (monitoring), ADR-005 (screen readers: documented, Android
  only), ADR-006 (creative packages), ADR-007 (raster), RFCs for
  controls, creative tools and the GPU canvas, and docs/support.md
  tables for pens and screen readers.

Changed:

- The label cache grows with the screen: a screen of 10,000 widgets went
  from 426 ms to 54 ms per frame.
- Gauges under 150 dp use smaller type.
- CI installs libXi, which the fork's X11 backend links for pens, and can
  test the fork with `-tags fishgio` (`FISH_GIO_PEN`).
- `tools/split-charts.sh` adds `charts` to an existing `go.work`, and
  `internal/depcheck` checks the `charts` module's imports after the
  split.

Fixed:

- `canvas`: fitting the image reports a change and asks for a new frame.
- `dock`: drop zones no longer end a drag before the dragged tab hears
  that it ended.

Known limits:

- Screen readers read Fish windows on Android only: Gio hands the
  semantic tree to the system nowhere else (ADR-005).
- Pens, the GPU paths of the fork (Direct3D 11, Metal) and the macOS and
  iOS pen code have not been tried on real devices; docs/support.md says
  what was checked where.

## v1.0.0-rc.1 (not released yet)

The first release candidate of Fish v1.0. From v1.0.0 the exported API of
`fish`, `fish/files` and `fish/fonts` follows semantic versioning: no
incompatible change within v1. `charts` stays Experimental and gets its
own module and versions (ADR-003).

This candidate holds v0.4 to v0.8 below and no new API. Release
candidates take only fixes that keep the API as it is.

Changed:

- CI runs every command over all modules of the repository, so it keeps
  working after `charts` becomes its own module; `tools/split-charts.sh`
  makes that change once `v0.8.0` is tagged.
- Benchmarks of this candidate are in `bench/results/v1.0-rc-stock.txt`;
  an interleaved run against v0.4 on the same machine
  (`bench/results/v1.0-rc-vs-v0.4.txt`) shows no change in gallery frame
  times (+0.8%, within noise).

## Unreleased (v0.8)

Added:

- `TableStyle.Key`: the selection follows the record with the same key
  when the rows change, as after a search.
- `Search.Changed`: reports every change of a search bar's text, for live
  filtering.
- `WithSystemFonts(false)`: a theme that uses only the embedded fonts and
  those you add, so text renders the same on every machine.
- Examples on pkg.go.dev for the package, `Button`, `Form`, `DataTable`,
  `Theme.Override`, `Scaffold`, `Dialog`, `Value`, and for `charts`.
- The package doc describes the goroutine rules and the stability policy.
- `docs/api-review-v0.8.md` (every item of the review and its outcome) and
  ADR-003 (`charts` becomes its own module before v1.0).

Changed:

- The dashboard keeps the selected customer through searches with
  `TableStyle.Key`.

## Unreleased (v0.7)

Added:

- `docs/support.md`: what was checked on each platform and input method,
  how, and when, with the manual steps for each release.
- Input method tests: the events of composing, replacing, Backspace,
  committing and losing focus, played into `TextField`, `SearchBar`,
  `AutocompleteField` and `FormField`, checking the text and where the
  caret and composing text are reported.
- `cmd/imecheck` and `tools/imecheck.sh`, which type Zhuyin and Hangul
  through real IBus and Fcitx5 under Xvfb, for stock Gio and the fork; a
  CI job runs them.

Found:

- Stock Gio v0.10.3 has no input method support on Linux X11; the Gio
  fork passes every check. README now says so.

## Unreleased (v0.6)

Added:

- `charts` (Experimental): line and area charts, bar charts, scatter
  charts and sparklines with Fish's theme, axes with number and time
  ticks, a crosshair and tooltip, panning, zooming, and live data through
  `Ring`. Lines keep the first, lowest, highest and last point of each
  pixel column, so a 1,000,000-point line pans at about 2 to 3 ms per
  frame on the benchmark machine; steady and live frames do not allocate.
  The design is in `docs/rfc/charts.md`.
- The dashboard's stat cards show sparklines, and its overview has a
  90-day revenue chart.

## Unreleased (v0.5)

Added:

- `examples/dashboard`: a customer management tool built only from the
  public API, with a sidebar, a searchable and sortable table of 100,000
  customers, a detail page, a validated form, settings for dark mode,
  contrast, accent and language, a dialog, notifications and CSV export.
  Its golden screenshots and per-frame allocation budget run with the
  tests.
- A theming guide in English and Traditional Chinese (`docs/guide`).
- ADR-002, the pain points found while building the dashboard.

Fixed:

- Validation messages from `Required`, `MinLength` and `EmailRule` follow
  a change of `Theme.Strings`; they used to keep the language they were
  made in.

## v0.3.0

Fixed:

- Dialogs, sheets, menus and FAB menus take no clicks while they fade out;
  a double click on "Delete" used to delete twice.
- Tall content no longer pushes a dialog's buttons out of the panel, and
  content in a sheet no longer ends below its visible part.
- The Back key closes the newest overlay; it used to leave the page behind
  an open dialog.
- Focus is visible on buttons, links, chips, list items, tabs, fields and
  other clickable widgets. Gio clipped the ring away, so it is now drawn
  inside the widget.
- Tables and trees show focus, keep their arrow keys inside a `Boundary`,
  and can't be reached with Tab from an open dialog. Trees handle several
  key presses in one frame. Tables forget the state of rows out of view.
- Menu bar: a resting pointer no longer undoes the arrow keys, changing
  submenus closes the nested one, and the focus returns when it closes.
- The clear button of a search field works while suggestions are open.
- A swipe, reorder or sheet drag that the system cancels changes nothing.
  Persistent sheets can't be dragged away, and a dragged sheet no longer
  jumps back before it closes.
- Menu bar panels scroll when they are taller than the window, and flip or
  move to stay inside it.
- Right-to-left layout mirrors every component: grids, tabs, menus, the menu
  bar, fields, list items, tables, the calendar, steppers, sheets, toasts,
  app bars, toolbars, carousels, chips and FABs. Only some rows and columns
  used to be mirrored.
- Rich text and Markdown are readable in right-to-left layout; the words
  used to be drawn on top of each other.
- The ring around the selected swatch of a color picker is no longer cut off.
- `files.Dialogs.Folder` reports an empty name when it is canceled.
- `fonts.FindCJK` finds PingFang on newer versions of macOS.

Changed:

- A button takes no clicks while `Loading` is set.
- `TimeField` keeps the earlier time when its picker closes without Done.

Added:

- Up, Down and Enter pick a suggestion in `SearchBar`.
- Tab bars that are wider than their space scroll.

## v0.2.0

Fish now needs Go 1.25, because the fixed versions of its dependencies do.

Fixed:

- Menus and selects take keyboard focus when they open; the arrow keys and
  Enter did nothing while animations were on. Up on a fresh menu goes to
  the last item, and disabled items are skipped, in the menu bar too.
- Long menus, selects and suggestion lists scroll instead of leaving the
  window.
- Dialogs and sheets keep keyboard focus inside and give it back when they
  close. Enter used to press the button behind them.
- Escape closes only the newest overlay. FAB menus and `ShowAll` combo
  boxes now close on Escape and on a click outside.
- An open dialog no longer shifts what is drawn after it.
- Autocomplete no longer panics on letters whose lower case has another
  length, such as Ⱥ.
- Widgets in a `Boundary` inside another one get their hover and clicks.
- `NavigatorView` takes the Back key only when there is a page to go back
  to, so Android's back button can leave the app.
  `Navigator.Replace` accepts the same page with a new argument.
- `TimePicker` follows its `Hour` and `Minute` fields, `Table` sorts again
  when its data changes, and `ColorPicker` can start at black.
- A range slider whose thumbs meet can be dragged either way.
- A bound field shows the value a `Watch` callback replaced.
- In right-to-left layout, arrow keys move sliders, tabs and the calendar
  the way they are drawn; slide-over pages, split buttons and button
  groups are mirrored.
- Toasts slide in. Picking the selected day again closes the date field.
  Markdown follows changes of accent, font and text size.
- `OpenURL` refuses links other than http, https, mailto and tel.
- Icons can be drawn by windows on different goroutines, and
  `AddFallbackFonts` no longer writes to the caller's slice.
- 1 px rounded borders are sharp.
- State kept for tooltips, radio buttons, app bars and rich text is
  dropped when it is no longer used.

Added:

- `Table.Resort`, for tables of more than 1000 rows whose data changed.
- `Strings` fields for the words that were fixed English, and
  `DateLabels.Day` for the format of a picked date.

## v0.1.0

The first release, under the Apache License 2.0.

- Components covering Material 3: buttons, icon buttons, FABs, chips,
  text fields, check boxes, radios, switches, sliders, menus, dialogs,
  sheets, navigation bars, rails and drawers, tabs, app bars, lists,
  cards, badges, progress, tooltips, snackbars, date and time pickers,
  and search.
- Components beyond Material 3: data tables with sorting and virtual
  scrolling, trees, accordions, steppers, a menu bar, Markdown, rich
  text, a color picker, wheel pickers and native file dialogs.
- A theme with light, dark and high-contrast schemes, accents, a type
  scale, density, right-to-left layout, and English and Chinese strings.
- Keyboard focus with visible focus rings, and animations with no extra
  state.
- `Boundary`, which replays a section's drawing while its data is
  unchanged, and steady frames of common components that allocate no
  memory.
- `Theme.Override` and tweaks such as `Rounded`, `PrimaryColor`,
  `DarkMode` and `TextScale`, to restyle one component or a section.
- A performance overlay (`Theme.PerfOverlay`, `FISH_PERF`) and
  `Theme.Perf` with frame rate, layout time, allocations and cache hits.
- Shadows keep their nine pieces in one texture and skip an opacity
  layer at whole elevations, so they take fewer textures and draw calls.
- Widgets inside a replayed `Boundary` keep their hover when the page
  scrolls under a still pointer, and lose it when the pointer leaves,
  with stock Gio too.
- Works with stock Gio v0.10.3 on Linux, Windows, macOS, Android, iOS
  and the web.
