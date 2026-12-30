// SPDX-License-Identifier: Apache-2.0

package data

// Model is what a Grid shows: rows in the order to show them, and their
// cells as text. View and Paged are Models; a program may write its own.
type Model interface {
	// Columns returns the columns, in order.
	Columns() []Column
	// Len returns the number of rows to show.
	Len() int
	// Row describes row i, 0 <= i < Len().
	Row(i int) Row
	// AppendText appends the text of a cell of row i. It is called only
	// for data rows.
	AppendText(dst []byte, i, col int) []byte
}

// RowKind tells data rows from group headers and rows still loading.
type RowKind uint8

const (
	// DataRow is a row of values.
	DataRow RowKind = iota
	// GroupRow is the header of a group of rows (View.SetGroup).
	GroupRow
	// LoadingRow is a row whose values haven't arrived yet (Paged).
	LoadingRow
)

// Row describes one row of a Model.
type Row struct {
	Kind RowKind
	// Key identifies the row across sorting, filtering and loading, so
	// the selection follows it: the frame row for a View, the offset in
	// the source for Paged, and a negative number for group headers.
	Key int64
	// Group is the group of a GroupRow.
	Group *Group
}

// Group is a group of rows with the same value in the grouping column.
type Group struct {
	// Value is the shared value, and Text its text.
	Value Value
	Text  string
	// Count is the number of rows in the group, after filtering.
	Count int
	// Aggregates holds one result per Agg given to SetGroup.
	Aggregates []float64
	// Expanded reports whether the group's rows are shown.
	Expanded bool
	start    int
}

// The optional interfaces below let a Grid do more with a Model.

// Syncer is a Model that takes new data at the start of each frame, so
// rows don't change while a frame is drawn.
type Syncer interface{ Sync() }

// Sorter is a Model that sorts by a column when its header is clicked.
type Sorter interface {
	// Sort returns the column rows are sorted by, or -1, and whether the
	// order is descending.
	Sort() (col int, desc bool)
	SetSort(col int, desc bool)
}

// Expander is a Model whose group headers open and close.
type Expander interface{ Toggle(i int) }

// Prefetcher is a Model that wants to know which rows are in view, to
// load them ahead of time.
type Prefetcher interface{ Want(first, last int) }

// Busy is a Model that works in the background, such as a View sorting
// ten million rows. Progress is between 0 and 1, or below 0 when
// unknown.
type Busy interface {
	Busy() (what string, progress float64, busy bool)
}
