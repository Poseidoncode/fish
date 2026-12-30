# Data applications with the data package

The [`data`](../data) package is for windows built around a lot of
data: inventories, logs, measurements, query results. It holds rows by
column, sorts, filters and groups them on other goroutines, shows them
in a grid that draws only what is in view, feeds live charts from any
goroutine, and exports CSV, PNG and PDF. [中文版](data.zh-TW.md)

Ten million rows scroll in one to one and a half milliseconds of CPU
time per frame on a 4-core cloud machine, sorted or not, and sorting
them takes one to two seconds without stopping the window (the numbers and how they were
measured are in [the benchmark scenarios](bench/data-scenarios.md)).

The package is Experimental in v1 (see the
[support policy](support-policy.md)).

## Rows in a Frame

A `Frame` stores rows column by column. Columns have a name, a kind
(`Int`, `Float`, `String` or `Time`) and, if the default text isn't
right, a format:

```go
f := data.NewFrame(
	data.Col("SKU", data.String).Sized(120),
	data.Col("Name", data.String).Weighted(2),
	data.Col("Category", data.String).Format(func(dst []byte, v data.Value) []byte {
		return append(dst, Tr.T(v.Str)...)
	}),
	data.Col("Stock", data.Int).Sized(90),
	data.Col("Price", data.Int).Sized(100).Format(func(dst []byte, v data.Value) []byte {
		return fmt.Appendf(dst, "$%d.%02d", v.Int/100, v.Int%100)
	}),
)
```

`AppendColumns` adds many rows at once, a slice per column; `Append`
adds one. Text columns with up to 65,536 distinct values, such as
categories or names, are stored as small codes into a dictionary, which
keeps the garbage collector quick with millions of rows. Any goroutine may append while the window reads: readers take
a `Snapshot` of the rows complete at that moment, without a lock. Rows
are never changed or removed, which is what keeps reading cheap; to
change data, make a new frame.

## Sorting, filtering and grouping in a View

A `View` shows a frame in an order, with a filter and groups:

```go
u.view = data.NewView(Frame(items))
```

```go
fs = append(fs, data.Contains(q, colSKU, colName, colCategory))
```

`SetSort`, `SetFilter` and `SetGroup` return at once. The work runs on
every core in the background and the grid keeps showing the last result,
with a progress line under its header, until the new one is ready. Set
`View.OnChange` to the window's `Invalidate` so the result shows as
soon as it is done. Filters: `Contains` (ignoring case), `Equals`,
`Between`, `And`, `Or` and `Func` for anything else. Groups are headed by
the shared value, the number of rows and aggregates (`Sum`, `Mean`,
`Min`, `Max`), and open and close with a click, Enter or Space.

Rows appended to the frame join the view by themselves: at once in frame
order, and a moment later when the view sorts or filters, by merging
only the new rows.

Several views may show one frame, such as one per open window. A view
the program drops is freed with its rows; `Close` stops one at once,
work under way included.

## The Grid

```go
g := data.GridView(u.th, &u.grid, u.view)
g.Titles = u.trTitles
g.Striped = true
return g.Layout(gtx)
```

The grid's state doesn't grow with the rows: a selection is a row's key,
not a list of all rows, so ten million rows cost what a hundred do.
Click a header to sort, a row to select it; the arrow keys, Page Up,
Page Down, Home and End move the selection, Enter activates a row.
`Selection`, `SelectionChanged` and `Activated` tell the program.
Columns of numbers align to the end, and the grid mirrors right to left.
Screen readers and fishtest find header cells and cells by their text,
and group headers by their text with "expanded" or "collapsed".

A grid shows any `Model`; `View` and `Paged` are two. Optional
interfaces add sorting by header (`Sorter`), groups (`Expander`),
prefetching (`Prefetcher`) and a progress line (`Busy`).

## Pages from a slow source

`Paged` is a model of a `Source`, such as a database table or a web API,
that loads the pages of rows in view, and one on each side, in the
background, and keeps the recent ones. Rows not loaded yet show as grey
bars. A `SortedSource` sorts on its side (`ORDER BY`), and the grid's
headers then sort through it.

## Live series

A `Stream` takes samples from any goroutine and hands them to a chart:

```go
temp, pres, flow *data.Stream
```

```go
for _, s := range []*data.Stream{u.temp, u.pres, u.flow} {
	s.Sync()
}
```

`Push` and `PushAt` store samples under a short lock; `Sync`, on the
window's goroutine at the start of a frame, moves them into the series
that `Series` returns for `charts.Line`, so drawing never waits. The
series keeps the newest points up to its capacity. `Stats` gives the
minimum, maximum and mean since a time.

## Export

- `WriteCSV` writes a view's rows in its order (closed groups included),
  a paged model's rows from its source, or any model's rows as shown.
- `Picture` and `WritePNG` draw a widget, such as a chart, without a
  window.
- `GridPages` draws a model as pages, and `WritePDF` writes pictures as a
  PDF, one per page. The PDF holds pictures, so its text isn't
  searchable.

Pictures need a GPU without a display; on Linux, Mesa with
`EGL_PLATFORM=surfaceless` is enough.

## Templates

`fish new -template table` builds its window on a `View` and a `Grid`,
and `-template monitor` feeds its chart from `Stream`s.
