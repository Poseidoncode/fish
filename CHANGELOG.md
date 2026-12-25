# Changelog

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
