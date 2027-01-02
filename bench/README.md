# Benchmarks

`go test -run '^$' -bench . -benchmem ./bench` measures:

| Benchmark | What | Target (plan v0.4) |
| --- | --- | --- |
| `BenchmarkGalleryFrame/<page>` | One steady frame of each gallery page at 2040×1350, boundaries caching what did not change | No worse than the previous release |
| `BenchmarkGalleryFrameLive/<page>` | The same with every section laid out live | No worse than the previous release |
| `BenchmarkDataTableScroll` | A 100,000-row `DataTable`, scrolled 3 rows per frame | Under 16.7 ms per frame (60 Hz) |
| `BenchmarkEditorKeystroke/lines=N` | The six characters typed last in a multi-line `TextField` of 2,000 and 20,000 lines rewritten, then a frame. Results up to v1.0-rc made the line longer every time, so they do not compare | Measured on stock Gio and on the fork |

The `charts` package has its own benchmarks, run with
`go test -run '^$' -bench . -benchmem ./charts`:

| Benchmark | What | Target (RFC) |
| --- | --- | --- |
| `BenchmarkLinePan/points=N` | A line of 100,000 or 1,000,000 points panned 1% per frame | 2 ms and 8 ms per frame |
| `BenchmarkLineFull` | All 1,000,000 points in view, redrawn every frame | — |
| `BenchmarkLineLive` | A 10,000-point ring, one push per frame, following the newest point | 1 ms, no allocations |
| `BenchmarkLineSteady` | A frame where nothing changed | no allocations |

These measure layout and op recording on the CPU, not GPU drawing.

The `data` package's benchmarks (`go test -run '^$' -bench . ./data`) and
`go run ./bench/datagrid` follow the public scenarios in
[docs/bench/data-scenarios.md](../docs/bench/data-scenarios.md):

| Benchmark | What | Target (plan M9) |
| --- | --- | --- |
| `BenchmarkGridScroll10M`, `…Sorted` | A grid of 10,000,000 rows scrolled 3 rows per frame | Under 8 ms per frame |
| `BenchmarkSort10M`, `BenchmarkSortString10M`, `BenchmarkFilter10M`, `BenchmarkGroup10M` | Background work over the 10,000,000 rows | measured; the window keeps drawing |
| `bench/datagrid -gpu` | The scroll with each frame drawn by the GPU | on a real GPU |

Since v1.4 there are long-run measurements too:

| Benchmark or tool | What | Target (plan v1.4) |
| --- | --- | --- |
| `BenchmarkTenThousandWidgets` (here) | 10,000 widgets laid out in every frame, with the live heap | measured |
| `BenchmarkLiveFrame` (`examples/monitoring/mon`) | The monitoring screen with new readings every frame; reports p50, p99 and frames over 16.7 ms and 8.3 ms | 16.7 ms (60 Hz), 8.3 ms (120 Hz) |
| `BenchmarkLiveFrameGPU` (same) | The same rendered with the headless GPU backend | on a real GPU |
| `TestSoak` (same) | Hours of simulated data, live heap each hour | within 5% from hour 1 |
| `idle-cpu.sh` (here) | CPU of the real program in an X11 window under Xvfb, idle and live | idle under 1% |

On a Mac, `macos-resources.sh [seconds [package]]` measures the real
program in a real window on the machine's GPU: CPU, RSS and physical
footprint when idle and live, and the time from launch to the first window.
`PURGE=1` clears the file cache before each launch for a cold start. Name the
GPU with `FISH_GPU` when saving its output to `results/`.

`TestSoak` takes `-soak 48h` for longer runs. A wall-clock four-hour run
of the real program is: start `go run ./examples/monitoring`, note its
memory (`ps -o rss`) after the first hour and again at the fourth.

Since the scaling pass of 2026-12-29, these benchmarks guard against
time that grows faster than the data. Each measures one size; run the
operation at a few sizes (benchmarks with sub-benchmarks per size) to
see the growth when one of them gets slower:

| Benchmark | What |
| --- | --- |
| `BenchmarkTreeView` (here) | A steady frame of a tree with 100,000 open rows |
| `BenchmarkDataTableGrowing` (here) | A row added every frame to a sorted table of 100,000 rows |
| `BenchmarkSortedAppend` (`./data`) | 1,000 rows appended to a sorted view of 1,000,000 |
| `BenchmarkAlarmScrollAcked` (`./controls`) | 100,000 acknowledged alarms, scrolled |
| `BenchmarkManyTabs` (`./dock`) | A group of 500 tabs |
| `BenchmarkFindAll` (`./fishtest`) | The names of 1,600 buttons found by role |
| `BenchmarkParseLarge`, `BenchmarkLargeScreenFrame` (`studio`) | A screen of 3,000 widgets read, and drawn in Studio |
| `BenchmarkTypingLongText` (`./richedit`) | The six characters typed last in a text of 4,000 paragraphs rewritten, and a frame |
| `BenchmarkI18nCheck` (`cmd/fish`) | `fish i18n check` on 2,000 and 16,000 messages |
| `BenchmarkSemanticFocusable` (fork, `io/input`) | The focusable nodes of 1,000 and 10,000 buttons |

Some costs still grow with the data and are known: each undo step of a
`richedit.Editor` copies its list of paragraphs (not their text), about
56 bytes a paragraph; a chart's frame goes through the points in view,
and a live chart through its whole ring; a keystroke in a long stock-Gio
editor of more than 1,000 lines shapes every line (the fork doesn't).

## Results

Each release keeps its numbers in `results/`, one file for stock Gio and
one for the fork, written by `bench/run.sh <version>`. A release note
compares them with the previous release using benchstat; a regression of
more than 10% needs a reason in the release note.

Numbers depend on the machine. Compare files from the same machine only;
each file starts with the Go version, OS and commit it came from.

Since v1.7 the `canvas` package draws with the GPU in its benchmarks,
`go test -run '^$' -bench . -benchtime 60x ./canvas`, at 1600×1000 with a
headless window, reading each frame back:

| Benchmark | What |
| --- | --- |
| `BenchmarkView4KSteady` | A 4096×4096 image at 1:1, nothing changing |
| `BenchmarkView4KDab` | The same with a 24-pixel brush dab every frame |
| `BenchmarkView4KFitDab` | The whole image in view, a dab every frame |
| `BenchmarkView4KPanTurned`, `...TurnedSteady` | Turned 17° at 1.5x, panning or at rest |
| `BenchmarkView8KFit` | An 8192×8192 image, all in view |

The numbers in `bench/results/v1.7-canvas-*.txt` come from a software
renderer (Mesa llvmpipe), where filling pixels dominates; a GPU is much
faster, and v1.10 brings a program to measure one.

Since v1.10, `cmd/canvasbench` measures the `canvas` package in a real
window on the machine's GPU, which the tests above can't:

```
go run ./cmd/canvasbench                  # stock Gio, every scenario, 5 s each
go run -tags fishgio ./cmd/canvasbench    # with the fork (replace gioui.org in go.mod)
go run ./cmd/canvasbench -list            # what each scenario does
```

It writes `canvasbench-results.txt`. Note the GPU and the display's
refresh rate at the top and keep it in `results/`, as
`v1.10-canvasbench-<machine>.txt`. docs/rfc/gpu-canvas.md says how the
numbers decide the canvas's GPU path.

## The performance page

The site's performance page (`go run ./site build`, see
[docs/site.md](../docs/site.md)) shows every file in `results/`, newest
release first. A file counts as a real GPU's when a comment line names
the GPU, as `# gpu: NVIDIA GeForce RTX 3060`; `bench/run.sh` writes that
line when `FISH_GPU` is set, and for `canvasbench` files add it by hand.
Until one such file is in `results/`, the page says that every GPU
number comes from software drawing. On each release tag the site's
workflow also runs the benchmarks on GitHub's machines and adds them to
the page; commit its `bench-results` artifact to keep them.
