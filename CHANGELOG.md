# Changelog

## Unreleased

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
