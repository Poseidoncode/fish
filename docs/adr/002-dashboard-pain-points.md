# ADR-002: Pain points found while building the dashboard example

- Status: proposed; items 2, 5 and 6 resolved in v0.8
- Date: 2026-12-27

## Context

Plan v0.5 builds `examples/dashboard` from Fish's public API only and
records every place where the API got in the way. Each item is either
fixed in v0.5 or written down here with the reason it is not.

The dashboard is a separate package, so it can only use exported API; it
has a sidebar (`Scaffold`), a customer list and detail page
(`NavigatorView`), a searchable, sortable `DataTable` of 100,000 rows, a
validated form, a settings page (dark mode, contrast, accent, language),
a `Dialog`, `Toasts` and CSV export through `fish/files`.

## Fixed in v0.5

1. **Validation messages ignored a change of language.**
   `th.Required()`, `th.MinLength(n)` and `th.EmailRule()` copied their
   message from `th.Strings` when the rule was made, so a form made in
   English kept English errors after switching to Chinese. They now read
   `th.Strings` when they check a value. No API change.
   (`TestLanguageSwitch` in the dashboard.)

## Not fixed, with reasons

2. **A table's selection is a row number.** `Table.Selected` is an index
   into the rows passed to `DataTable`. When a search changes the rows, the
   same number points at another record, so the dashboard clears the
   selection on every search. **v0.8:** `TableStyle.Key` makes the
   selection follow a record; the dashboard uses it.

3. **Large tables don't notice changed data by themselves.** Tables of
   more than 1,000 rows only sort again when the row count changes or
   `Table.Resort` is called. Checking the order of 100,000 rows every
   frame would cost far more than the call. The doc comment of `Resort`
   already says this; the dashboard calls it after each search.

4. **A widget in a full-width column stretches.** Gio passes a container's
   minimum size to its children, so a button directly in a `fish.Column`
   on a page that fills the window becomes as wide as the page. This is
   Gio's layout model; changing `Column` would break existing layouts.
   The theming guide now explains it and shows `fish.Start`.

5. **No "the query changed" signal for live search.** `SearchBar` reports
   a query only when the user submits it. The dashboard uses a
   `TextField` and reads `widget.ChangeEvent` from the editor before
   laying it out. **v0.8:** `Search.Changed` reports every change of the
   text.

6. **Screenshots depend on installed fonts.** `NewTheme`'s shaper also
   loads the system's fonts, so text that the embedded fonts don't cover,
   such as CJK names, renders differently from machine to machine. The
   dashboard's golden tests use Latin-only sample data. **v0.8:**
   `WithSystemFonts(false)` leaves system fonts out; the dashboard's and
   charts' golden tests use it.

7. **Scrolling a large table allocates.** `BenchmarkDataTableScroll`
   shows about 1,100 allocations per frame. A profile shows that almost
   all of it is the text shaper loading glyph outlines for strings it has
   not seen yet (`go-text/typesetting`), not Fish. Frames stay at about
   0.4 ms for 100,000 rows, far under the 16.7 ms target.

## Consequences

- v0.8 added the three APIs these items asked for: `TableStyle.Key`,
  `Search.Changed` and `WithSystemFonts`.
- The dashboard stays a test of the public API: its golden screenshots
  and per-frame allocation budget run in CI.
