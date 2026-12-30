// SPDX-License-Identifier: Apache-2.0

// Package data is Fish's toolkit for data applications: a column store
// that grows while the window shows it (Frame), sorting, filtering and
// grouping that run in the background over tens of millions of rows
// (View), rows loaded a page at a time from a slow source (Paged), a grid
// that draws only the rows in view whatever their number (Grid), live
// series for charts that any goroutine can feed (Stream), and export to
// CSV, PNG and PDF.
//
// A View never blocks a frame: SetSort, SetFilter and SetGroup start the
// work on other goroutines and the grid keeps showing the last result,
// with Busy reporting progress, until the new one is ready. Set
// View.OnChange to the window's Invalidate so the result shows at once.
//
//	f := data.NewFrame(
//		data.Col("SKU", data.String),
//		data.Col("Stock", data.Int),
//		data.Col("Price", data.Float).Format(data.Fixed(2)),
//	)
//	f.Append("TOO-10003", int64(193), 76.25)
//	v := data.NewView(f)
//	v.OnChange = w.Invalidate
//	...
//	data.GridView(th, &grid, v).Layout(gtx)
//
// The package is Experimental: its API may change in any minor release
// (docs/support-policy.md). docs/data.md describes it, with the
// benchmark scenarios in docs/bench/data-scenarios.md.
package data
