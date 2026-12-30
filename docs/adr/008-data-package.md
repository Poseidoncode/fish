# ADR-008: the data package, with its own grid

- Status: accepted (plan M9)
- Date: 2026-12-28

## Context

Plan M9 asks for a toolkit for data applications: a virtualized model
with sorting, filtering, grouping and paged loading, live charts,
export to CSV, PNG and PDF, and a ten-million-row table that scrolls a
frame in under 8 ms. `fish.Table` was built for up to about a hundred
thousand rows: it keeps a slice of every row's position and sorts it in
the frame that asks, so ten million rows would cost 80 MB of state and
seconds of a stopped window on every sort.

## Decision

1. A new package `data` in the root module, Experimental. It may import
   `fish`, `charts` and Gio (ADR-001's table).
2. Rows live in a `Frame`, by column, and are never changed once
   appended. Readers take a snapshot of the slices without a lock, which
   lets sorting run on other goroutines while rows arrive. Text columns
   keep a dictionary of up to 65,536 distinct values and a 4-byte code
   per row, so ten million rows leave the garbage collector a few
   thousand strings to scan instead of twenty million: its pauses while
   scrolling fell from about 80 ms of marking to about 3 ms, and sorting
   by text compares integers.
3. A `View` computes its order in the background on every core and
   swaps in the result when it is ready; the window shows the last
   result meanwhile. Appended rows are merged into a sorted result
   rather than sorting everything again.
4. The package has its own `Grid` instead of changing `fish.Table`. Its
   state is a scroll position and a selected key, whatever the number of
   rows, and it reads rows through a small `Model` interface, so `View`,
   `Paged` and a program's own models all work. `fish.Table` stays as it
   is, for small tables and for compatibility.
5. PDF export writes pictures of pages with a small writer of its own
   rather than a PDF library: no new dependency, and every script draws
   as the window does. The cost is text that isn't searchable.
6. The benchmark scenarios are public and spelled out
   (docs/bench/data-scenarios.md), so other toolkits can be measured the
   same way.

## Consequences

- Two tables exist. The docs say which to pick: `fish.DataTable` for a
  few thousand rows with custom cells, `data.Grid` for large or growing
  data.
- A frame that only grows suits logs and measurements; a program that
  edits rows makes a new frame or writes its own `Model`.
- The 8 ms target is met for the CPU work (about 1 ms here); a frame
  drawn by a real GPU hasn't been measured yet.
