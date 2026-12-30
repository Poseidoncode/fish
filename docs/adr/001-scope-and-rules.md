# ADR-001: Scope, dependency rules and stability policy

- Status: proposed
- Date: 2026-12-27
- Amended: 2026-12-30. Fish is built on Loaves
  (`github.com/Poseidoncode/loaves`), the fork of Gio maintained next to
  it, and no longer on Gio itself. Where this record says Gio, read
  Loaves; the dependency rules below are the same with Loaves' module
  path, and `internal/depcheck` checks them that way.

## Context

Fish is maintained by one person, next to a fork of Gio. Without a written
scope, every good idea (an app framework, a CLI, a designer tool) competes
for the same time, and each direction ends half done. This record fixes
what Fish is, which packages may depend on which, and how the public API
may change before and after v1.0. Later proposals can be answered by
pointing here.

## Decision

### 1. What Fish is

Fish is a widget library for Gio: components and themes that look good,
are easy to use, and are measured to be fast. It is made of three parts,
each usable on its own:

- `fish`: components and themes. Immediate mode, state owned by the
  caller.
- `charts` (planned for v0.6): data visualization built on `fish` and Gio,
  for time series, large data sets and interactive zoom.
- The Gio fork (optional): faster drawing and better Linux input, switched
  on with one `replace` line in the program's `go.mod`.

### 2. What Fish is not

These are out of scope. A proposal for one of them needs a new ADR.

| Item | Decision | Reconsider when |
| --- | --- | --- |
| Application framework (lifecycle, window management, system services) | Deferred | After v1.0, and a real program shows what Gio's `app` package lacks |
| Tray icons, system notifications | Started outside the library, in the Experimental `fishapp` module (M3 of the long-term plan) | — |
| Fish CLI (new, dev, build, package) | Started as the `cmd/fish` module (M1, M2 of the long-term plan) | — |
| Fish Studio (visual designer) | Deferred | After v1.0, grown from the dashboard example |
| Separate controls product line | Started in v1.3 as the Experimental `controls` package (display controls only, docs/rfc/controls.md), following the plan "Fish v1.x 發展計畫" | — |
| One module per package | Deferred | v0.8 decides only whether `charts` gets its own module |
| Third-party extension ecosystem | Deferred | After v1.0 |
| Splitting `fish` into widgets, layout, theme packages | Not doing | — |
| A platform layer or OS adapters | Not doing | — |
| Own state management or a retained widget tree | Not doing | — |
| MQTT, Modbus or database connections in `charts` | Not doing | — |
| Runtime hot reload | Not doing | — |

### 3. Packages and their dependencies

Packages are only ever added, never moved: `fish.Button` stays
`fish.Button`. The root module holds every package except `charts`
(a module of its own from v1.0, ADR-003) and `raster` (a module of its
own, ADR-007).

| Package | May import (besides the standard library) | Must not import |
| --- | --- | --- |
| `fish` | Gio, `github.com/Poseidoncode/loaves/x`, goldmark, `golang.org/x`, `fish/fonts` | `charts`, `gallery`, programs, examples |
| `fish/files` | Gio, `github.com/Poseidoncode/loaves/x` | other Fish packages |
| `fish/fonts` | Gio, `golang.org/x` | other Fish packages |
| `charts` | `fish`, `fish/fonts`, Gio, `golang.org/x` | data sources, `gallery`, examples |
| `controls` (v1.3) | `fish`, `charts`, Gio | data sources, device protocols, `gallery`, examples |
| `canvas` (v1.7), `dock` (v1.9) | `fish`, Gio | `charts`, `controls`, `gallery`, examples |
| `raster` module (v1.14) | `golang.org/x/sys`, `syscall`, `unsafe`, cgo (ADR-007) | Gio, other Fish packages |
| `i18n` (M5) | `fish` | Gio, `charts`, `gallery`, examples |
| `data` (M9) | `fish`, `charts`, Gio | `controls`, `gallery`, data sources, examples |
| `fishtest` (M8) | `fish`, Gio | `charts`, `controls`, `gallery`, examples |
| `printing` (M11) | `fish`, Gio | `charts`, `controls`, `data`, `gallery`, examples |
| `richedit` (M11) | `fish`, `fish/fonts`, Gio, `golang.org/x` | `charts`, `controls`, `data`, `gallery`, examples |
| `studio` module (M10) | `fish`, `charts`, `controls`, `data`, `fishtest` (tests), Gio | `gallery`, examples |
| `gallery` | all library packages above | programs, examples |
| `internal/edgecheck` (tests only) | `fish`, `canvas`, `charts`, `controls`, `data`, `dock`, `printing`, `richedit`, Gio | programs, examples |
| `cmd/…`, `examples/…`, `bench` | anything | — (nothing may import them) |

No library package may import `syscall`, `unsafe`, cgo or
`golang.org/x/sys`; platform differences belong to Gio.

Two existing exceptions, written down rather than hidden:

- `fish` imports `fish/fonts` for its bundled monospace face.
- `fish` runs `xdg-open`, `open` or `rundll32` through `os/exec` to open
  links (`content.go`). This stays until Gio offers a way to open URLs.

`internal/depcheck` enforces this table in CI on every push. A new package
fails that test until it has a rule there and a row here.

### 4. API conventions

- Styles are values built every frame: `fish.Xxx(th, &state, …)` returns a
  style, then `.Layout(gtx)`. The caller owns the state.
- When a component's state type already has the component's name, the
  constructor ends in `Of`: `Carousel` and `CarouselOf`, `SplitButton`
  and `SplitButtonOf`. (Older pairs use another noun, such as `Table` and
  `DataTable`; they stay as they are. See docs/api-review-v0.8.md.)
- Options use `With…`; theme adjustments use tweaks:
  `NewTheme(WithDark(true))`, `Tweaks(Rounded(0))`.
- One `Theme` per window. A `Theme` is not safe for use by several
  goroutines at once; cross goroutines only through `Value[T]` and
  `Binding[T]`.
- Steady frames do not allocate. New components join
  `TestSteadyFrameAllocations`.
- No global state.

### 5. Stability policy

| Phase | Allowed changes |
| --- | --- |
| v0.x (through v0.9) | Breaking changes, after a `// Deprecated:` notice that stays for at least one minor version, with the migration in CHANGELOG |
| v1.x | No breaking changes to the public API of `fish`, `fish/files` and `fish/fonts`; removals wait for v2. `controls`, `canvas`, `dock` and `gallery` are in the same module but not covered; `charts` and `raster` are versioned on their own |
| Experimental API | Marked Experimental in its doc. Not bound by the above: may change or be removed in any minor release. Promoted by removing the mark in a minor release's API review (docs/api-review-v1.1.md lists the current ones) |

The minimum Go version follows `go.mod`, and CI tests it. Each Fish minor
version supports one stock Gio version, named in CHANGELOG with the
matching fork tag.

### 6. Stock Gio is the baseline

Fish must work on stock Gio. The fork may make it faster or more robust,
but Fish never depends on something only the fork has. The fork's one
API difference, `text.Glyph.Runes`, is documented in Fish's README.

Release gates:

- A Fish release needs CI green on both stock Gio and the fork.
- A fork release needs Fish's whole test suite green on the fork.

## Settled questions

- `text.Glyph.Runes` is `uint32` in the fork and `uint16` in stock Gio.
  Decided on 2026-12-28 by the maintainer: the fork keeps `uint32`, and
  Fish's README (English and Chinese) states it as the one exception to
  "add one line and nothing else changes". Fish's own code does not use
  the field, so Fish builds and passes its tests on both. The fork's
  README-FISH.md already lists the difference.

Settled while writing this record: the plan asked whether to add an input
router sort patch to the fork. The v0.4 benchmarks show that the fork
already makes zero allocations in cached gallery frames (stock Gio: 23 to
47), so no further router patch is needed. Fish's README now says so.

## Consequences

- Scope discussions are short: point to section 2.
- Moving or renaming an exported identifier needs a deprecation cycle now,
  and is impossible after v1.0.
- Adding a package means deciding its dependencies first.
