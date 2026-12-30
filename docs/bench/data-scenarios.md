# Data benchmark scenarios

These scenarios measure what a data application does all day: scroll a
very large table, sort and filter it, group it. Fish runs them with
[`bench/datagrid`](../../bench/datagrid/main.go); anyone can run the same
scenarios with another toolkit (Qt, a web grid, another Go GUI
library) and send the results, so the numbers can be compared on the
same machine. [中文版](data-scenarios.zh-TW.md)

## The rows

Ten million rows of an inventory log, made the same way everywhere
(`data.Scenario`):

| Column | Kind | Values |
|---|---|---|
| ID | integer | 1 to 10,000,000 |
| Name | text | one of 1,024 names, an adjective and a product, such as "Cordless drill" |
| Category | text | Electrical, Hardware, Tools, Garden, Paint, Plumbing, Lighting or Safety |
| Value | number, two decimals | 0.00 to 9,999.99 |
| Time | date and time | 2026-01-01 00:00:00 plus one second per row |

Fish draws them from a PCG generator with seeds 2026 and 12 (Go's
`math/rand/v2`); the exact names and the order of calls are in
[`data/scenario.go`](../../data/scenario.go). Another toolkit may make
equivalent random rows if it can't follow the generator; say so with the
results.

## The measurements

1. **Load:** make the rows and hand them to the toolkit's table model.
2. **Scroll:** a 1280×800 dp window showing the rows in a table with a
   header, all five columns visible. Scroll by three rows (120 px) a
   frame for 300 frames; report the mean, the median and the 99th
   percentile of the frame time. Measure it twice: CPU work only
   (input, layout, recording the drawing), and with the frame drawn and
   finished by the GPU.
3. **Scroll sorted:** the same, with the rows sorted by Value, highest
   first.
4. **Sort:** sort all rows by Value (descending) and, separately, by
   Name (ascending, with ties kept in ID order). Report the time until
   the sorted rows can be shown. Note whether the window keeps drawing
   frames meanwhile.
5. **Filter:** keep the rows whose Name contains "drill", ignoring case.
6. **Group:** group by Category, with the sum and mean of Value for each
   group.

Fish's target, from the long-term plan: a frame of the ten-million-row
table under 8 ms.

## Fish's results

On a 4-vCPU cloud container (Intel Xeon at 2.3 GHz), Go 1.27.5, stock
Gio, Mesa's llvmpipe software renderer, 28 December 2026. The whole
file is [bench/results/v1.2-data.txt](../../bench/results/v1.2-data.txt).

| Measurement | Result |
|---|---|
| Load 10 million rows | 0.68 s |
| Scroll, CPU work, median (99th percentile) | 1.38 ms (1.9 ms) |
| Scroll sorted, CPU work, median (99th percentile) | 0.94 ms (1.5 ms) |
| Scroll, drawn by llvmpipe on the CPU, median | 19.2 ms |
| Sort by Value | 1.6 s, in the background |
| Sort by Name | 1.0 s, in the background |
| Filter "drill" | 0.11 s, in the background |
| Group by Category, two aggregates | 1.3 s, in the background |

The CPU work is far under the 8 ms target. With the drawing done by a
software renderer on the same four cores, a frame takes about 20 ms;
that number says little about a real GPU, which hasn't been measured
yet. Sorting, filtering and grouping never stop the window: it keeps
drawing the last result, with a progress line, until the new one is
ready.

## Running them

```sh
go run ./bench/datagrid                                  # CPU work
EGL_PLATFORM=surfaceless go run ./bench/datagrid -gpu    # with the GPU drawing every frame
go test -run '^$' -bench . -benchmem ./data              # the package's benchmarks
```

`-rows` changes the number of rows, `-frames` the frames scrolled, and
the command fails when the median frame is over `-budget` (8 ms). On a
machine with a real GPU, set `FISH_GPU` to its name when saving results
with `bench/run.sh`, so the performance page counts them as a real GPU's.

## Sending results

Open an issue or a pull request that adds a file under `bench/results/`
named after the toolkit and the machine, such as
`others-qt6-ryzen7.txt`. Put the machine, the operating system, the
toolkit and its version, how you made the rows and how you measured each
step in comment lines starting with `#`, then one line per measurement
in Go's benchmark format:

    BenchmarkDataGridScroll10M/cpu  300  1364485 ns/op  1381259 p50-ns  1924671 p99-ns
    BenchmarkDataSortFloat10M       1    1605479736 ns/op

The site's performance page shows every file there.
