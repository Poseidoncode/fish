# API review for v1.1

- Date: 2026-12-28
- Scope: everything exported since the v1.0-rc branch, which the
  milestone branches v1.2 to v1.16 added: `fish`, `charts`, and the new
  `controls`, `canvas` and `dock` packages and `raster` module.
- Plan: "Fish 發版準備計畫（v1.0.0 與 v1.1.0）".

## Compatibility with v1.0

`apidiff` between the v1.0-rc branch and v1.16 reports only additions:
29 in `fish`, 24 in `charts`, none in `fish/files` and `fish/fonts`, and
no incompatible change. v1.1.0 is a minor release; nothing is deprecated
or renamed.

Every exported function, method and type in `fish`, `charts`,
`controls`, `canvas`, `dock` and `raster` has a doc comment (counted with
`go/ast`: `fish` 309 functions and methods and 140 types, `charts` 33 and
15, `controls` 17 and 14, `canvas` 32 and 6, `dock` 21 and 7, `raster` 32
and 6). One was missing, `raster.History.CanRedo`, and was added.

Each item ends in one of: **stable** (covered by v1 from v1.1.0),
**experimental** (documented as Experimental, may change in any minor
release), **changed** (fixed in this review) or **noted** (left as it is,
with the reason).

## Additions to `fish`

| API | Since | Finding | Conclusion |
| --- | --- | --- | --- |
| `NumberFormat`, `NumberFormat.Append`, `Marks`, `Strings.Numbers` | v1.2, v1.3 | Used by charts, controls and the monitoring example. A zero `NumberFormat` means `.` and `,`, so a `Strings` value made for v1.0 still works. | stable |
| `GermanStrings`, `GermanDates` | v1.2 | Data only. | stable |
| `DateLabels.MonthDay`, `DateLabels.ShortMonth` | v1.2 | Charts check for nil and fall back, so `DateLabels` made for v1.0 still work. | stable |
| `Strings.Expand`, `Strings.Collapse` | v1.5 | Screen reader names of tree toggles; empty falls back to English. | stable |
| `SwitchStyle.AccessibleName` | v1.5 | Names a switch whose label is drawn elsewhere. Buttons already use `Description` for the same job; a switch's `Description` is visible supporting text, so a third field is the clearer choice. | stable, noted |
| `Theme.Tone` | v1.2 | The colors of an `Intent`, used by charts marks and controls. | stable |
| `Theme.InvalidateAt` | v1.3 | A frame at a set time that also tells the enclosing `Boundary` to lay out again; used by blinking indicators. | stable |
| `SplitOf`, `Split`, `SplitStyle` | v1.5 | Follows the `Of` rule (state type `Split`); keyboard, right to left, screen reader label and a zero-allocation test; `dock` builds on it. | stable |
| `NumberField`, `NumberInput`, `NumberInputStyle` | v1.6 | Checked only under Xvfb. Gio can't lock the pointer, so a drag stops at the window's edge; the drag model may change once pens and trackpads are tried. | experimental |
| `Shortcuts`, `Shortcut`, `ShortcutEvent`, `ShortcutKind` | v1.6 | Key repeat filtering was checked on X11 only. | experimental |
| `Theme.TakesText` | v1.6 | Exists for `Shortcuts`; documented without a mark until now. | changed: marked Experimental |
| `Theme.KeyFocused`, `FocusRing` | v1.9 | Only `dock` uses them. | experimental |
| `Theme.IsolatePresses` | v1.11 | Only `canvas` uses it. | experimental |

The Experimental notes said "may change before v2" in two places and
nothing about changes in two others. They now all say the same: may
change or be removed in any minor release of Fish v1, not covered by the
v1 promise. The package doc's Stability section, the README and ADR-001
list what is covered.

## `charts` (module of its own, `charts/v0.x`)

Marks (`HLine`, `VLine`, `HBand`, `VBand`, `Note`, `Threshold`), touch
gestures, a second Y axis (`Line.Axis`, `View.R0`, `View.R1`) and
`Chart.Label` and `Chart.Description`. All additions; the module stays
Experimental at v0.x (ADR-003). Its v1.1 code uses `NumberFormat`, so
`charts/v0.2.0` must require a fish v1.1 tag (RELEASING.zh-TW.md).

## `controls`, `canvas`, `dock` (root module, Experimental)

| Item | Finding | Conclusion |
| --- | --- | --- |
| Where they live | In the root module, with package docs that say v1 does not cover them (ADR-003 amendment, ADR-006). Moving one out later works as `tools/split-charts.sh` does. | noted |
| Constructors | `GaugeOf`, `ReadoutOf`, `AlarmListOf`, `ViewOf`, `WorkspaceOf` follow the `Of` rule. `IndicatorOf` has no `Indicator` state type, so by the rule it would be `Indicator`. | noted; rename when `controls` is promoted |
| Examples | None of the three had examples on pkg.go.dev. | changed: `ExampleGaugeOf`, `ExampleIndicatorOf`, `ExampleTrendOf`, `ExampleViewOf`, `ExampleImage_Snapshot`, `ExampleWorkspaceOf`, `ExampleWorkspace_Load` |
| Package docs | `canvas` and `dock` said "may change"; now also that v1 does not cover them, like `controls`. | changed |
| Fork-only features | Pen fields, dynamic tiles and `paint.CustomImage` need `-tags fishgio` and a fork release that has them (`v0.10.3-fish.2`). `canvas.PenPressure` and `canvas.DynamicTiles` report what a build does. | noted |

## `raster` (module of its own, Experimental)

Knows nothing of Gio (ADR-007). Gets its first tag, `raster/v0.1.0`,
with v1.1.0. The scratch file on Windows and the SIMD path are covered by
tests here but the Windows path was only cross-compiled.

## New examples in `fish`

`ExampleSplitOf`, `ExampleNumberFormat_Append`, `ExampleNumberInput` and
`ExampleShortcuts`.

## Not changed, for the record

- No API is promoted from Experimental in v1.1: everything Experimental
  was made in the last milestones and has only been run under Xvfb.
  Candidates for a later minor release, once tried on devices:
  `NumberField`, `Shortcuts`, `KeyFocused` and `FocusRing`.
- Screen readers: Fish's names, roles and summaries are ready, but Gio
  passes them to the system on Android only. The maintainer decided on
  2026-12-28 to document this and not to write a bridge in the fork for
  now (ADR-005).
