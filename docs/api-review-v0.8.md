# API review for v0.8

- Date: 2026-12-27
- Scope: the exported API of `fish`, `fish/files`, `fish/fonts` and
  `charts`, as of the v0.8 branch.

The plan estimated about 244 exported functions and 131 types in `fish`.
Counted with `go/ast`: 133 functions, 150 methods, 131 types, 75
constants and 12 variables in `fish`; 15 identifiers in `fish/files`, 6 in
`fish/fonts` and 36 in `charts`. Every exported function, method and type
has a doc comment; constants are documented on their type.

Each item below ends in one of: **keep** (no change), **added** (new API
in v0.8), **documented** (behavior unchanged, now written down),
**deferred** (after v1.0, with the reason) or **deprecated**.

## Conventions

| Item | Finding | Conclusion |
| --- | --- | --- |
| Style constructors | `fish.Xxx(th, &state, …)` returns a style with `Layout(gtx)` everywhere. | keep |
| The `Of` suffix | ADR-001 said "generic components end in Of". None of them is generic. `Of` is used when the state type already has the component's name: `ButtonGroupOf` (`ButtonGroup`), `CarouselOf`, `ColorFieldOf`, `ColorPickerOf`, `MenuBarOf`, `RangeSliderOf`, `SplitButtonOf`. | documented; ADR-001 corrected |
| Other state/constructor pairs | Some pairs use another noun instead of `Of`: `Table`/`DataTable`, `Tree`/`TreeView`, `Wheel`/`ScrollField`, `DateField`/`DateInput`, `TimeField`/`TimeInput`, `InputChip`/`EntryChip`, `Markdown`/`MarkdownView`, `Navigator`/`NavigatorView`, `Search`/`SearchBar`, `Select`/`SelectField`, `Autocomplete`/`AutocompleteField`, `Toaster`/`Toasts`, `Modal`/`Dialog`. Renaming any of them breaks every program that uses it, for no new ability. | keep; new components follow the `Of` rule |
| Options and tweaks | `With…` options for `NewTheme`, `Tweak` values for `Override`. | keep |
| Change reporting | `Changed()` on `Tabs`, `Select`, `Search`; `SelectionChanged()` on `Table`; `Chosen()` on `Menu`; `Submitted()` on `Search`; `Action()` on `Toaster`. Each reports and clears once, the same pattern. | keep |
| Initialisms | `FabMenu`, `FabMenuItem`, `FabMenuStyle` next to `FAB`, `FABStyle` and the constructor `FABMenu`. Go style would be `FABMenu…`, but that name is taken by the constructor. | keep; noted as a known inconsistency |
| Argument order | Components take `th` first; `Shadow(gtx, th, …)` and the layout helpers take `gtx` first because they draw immediately rather than return a style. | keep |

## Components

| Item | Finding | Conclusion |
| --- | --- | --- |
| `Label(th, txt)` | Same as `Text(th, Body, txt)`. Small, harmless shorthand that existing programs use. | keep |
| `List(th, state)` | Returns `material.ListStyle`, so a Gio type is part of Fish's API. Wrapping it would break callers that set its fields. | keep; documented in the review, revisit only if Gio changes `material.ListStyle` |
| `Table` selection | A row number, so a filter moved it to another record (ADR-002 item 2). | added `TableStyle.Key` |
| Live search | `SearchBar` reported only submitted queries (ADR-002 item 5). | added `Search.Changed` |
| Validation rules | Messages were fixed when the rule was made (fixed in v0.5). | keep |
| `OpenURL` | Runs a platform command through `os/exec` (ADR-001 exception). | keep until Gio offers a way to open URLs |
| Glyph constants | `Glyph…` constants and `Glyph(th, kind)` are a small built-in icon set. | keep |
| Color helpers | `RGB`, `ARGB`, `Hex`, `ParseHex`, `Mix`, `Lighten`, `Darken`, `Over`, `WithAlpha`, `Luminance`, `Contrast`, `OnColor`. Used by components and programs alike. | keep |
| `GridMinColumn` | A package variable read by `Grid`. Global state, which ADR-001 avoids, but changing it to a field breaks callers. | keep; documented as the only package-level setting |

## Theme and fonts

| Item | Finding | Conclusion |
| --- | --- | --- |
| Screenshots depend on system fonts | `NewTheme`'s shaper loads system fonts (ADR-002 item 6). | added `WithSystemFonts(false)`; the dashboard and chart screenshot tests use it |
| Goroutine rules | Only implied by a sentence about `Value`. | documented in the package doc ("Goroutines") |
| Stability policy | In ADR-001 only. | documented in the package doc ("Stability") |

## charts

| Item | Finding | Conclusion |
| --- | --- | --- |
| Styles copy their series | `LineChart`, `ScatterChart` and `BarChart` copy the series into the `Chart` when called, so the call does not allocate; the styles have no `Lines` field to edit afterwards. | keep; documented on each function |
| Pinch zoom | The RFC promises wheel or pinch; only the wheel is implemented. | deferred: needs a touch device to test |
| Logarithmic axes, second Y axis | Open questions in the RFC. | deferred until someone needs them |
| Module | Whether `charts` gets its own module before `fish` reaches v1.0. | decided in ADR-003 |

## Examples on pkg.go.dev

Added runnable-to-compile examples: the package overview (a whole frame
loop), `Button`, `Form`, `DataTable` (with `Less` and `Key`),
`Theme.Override`, `Scaffold`, `Dialog` with `Toaster`, `Value` across
goroutines, and in `charts`: `LineChart`, `Ring` and `BarChart`.

## Deprecations

None. No exported identifier was found that should be removed before
v1.0; the inconsistencies above cost less to keep than to break. Removals
after v1.0 wait for v2.
