# ADR-003: charts gets its own module before fish v1.0

- Status: proposed
- Date: 2026-12-27

## Context

`charts` is Experimental (RFC, v0.6) while `fish` is heading for a frozen
API at v1.0. In one Go module they share one version: tagging v1.0.0 would
promise `charts`' API too, or force every `charts` change to wait for v2.

## Decision

Before `v1.0.0-rc.1`, `charts` becomes a separate module in the same
repository:

- `charts/go.mod` with module path `github.com/Poseidoncode/fish/charts`;
  the import path does not change.
- It requires `github.com/Poseidoncode/fish` at the release it was tested
  with, and is tagged `charts/v0.x.y`, separately from `fish`'s `v1.x.y`.
- A `go.work` file at the repository root (`use . ./charts`) keeps local
  development and CI building both modules from the working tree; Go
  ignores `go.work` for people who depend on the modules.
- The root module stops containing `charts`, and the examples that use
  charts (`examples/dashboard`) require it like any other dependency.

The split is done in the v1.0 milestone branch, because the
`charts/go.mod` requirement has to name a tagged `fish` version, and
tagging is the maintainer's step.

## Consequences

- `fish` can freeze at v1.0 while `charts` keeps changing at v0.x.
- Two tags per release that touches both, and `charts` must be tested
  against the `fish` version it names.
- `charts` stays Experimental until its own v1.0.

## Amendment (v1.3, 2026-12-28): where controls goes

The v1.3 `controls` package (docs/rfc/controls.md) stays in the root
module, marked Experimental, instead of getting a module of its own from
the start.

- It imports only `fish`, so it does not make the root module depend on
  the `charts` module after the split.
- One module is one tag and one `go get`; a second Experimental module is
  worth its cost only once it has users who need it to move at its own
  pace. Until then the root module's v1 promise lists the packages it
  covers (`fish`, `fish/files`, `fish/fonts`), and `controls` says in its
  package doc that it is not covered.
- If `controls` later needs `charts`, or its API needs to change faster
  than v1.x minor releases, `tools/split-charts.sh` is the pattern for
  moving it out.

The maintainer may still choose a separate module; the package has no
dependants yet, so moving it is cheap.

## Amendment (v1.1 release preparation, 2026-12-28): when the split happens

The milestone branches after v1.0-rc (v1.2 to v1.16) kept `charts` in the
root module, because nothing had been tagged. The order in
RELEASING.zh-TW.md is now:

1. Merge v0.4 to v0.8 and v1.0-rc into main, tag `v0.8.0`, then run
   `tools/split-charts.sh v0.8.0` on main, tag `charts/v0.1.0`, and make
   the root module require it. Then `v1.0.0-rc.1` and `v1.0.0`.
2. Merging the v1.1 branch brings a second `go.work` (v1.14 added one for
   `raster`). Git reports a conflict; the answer keeps all three lines,
   `.`, `./charts` and `./raster`, and `go 1.25.0`.
   `tools/split-charts.sh` now adds `./charts` to an existing `go.work`
   instead of failing, and writes the root module's Go version into it.
3. `charts` in v1.1 uses `fish` API added in v1.1 (`NumberFormat`,
   `Strings.Numbers`), so `charts/v0.2.0` requires a v1.1 tag: tag
   `v1.1.0-rc.1`, then `charts/v0.2.0` requiring it, then make the root
   module require `charts/v0.2.0` before `v1.1.0`.

`internal/depcheck` checks the `charts` module's imports too, so the rules
in ADR-001 still hold for it after the split.
