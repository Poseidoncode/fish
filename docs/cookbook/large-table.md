# Large table

[`examples/cookbook/large-table`](../../examples/cookbook/large-table/main.go)
shows 100,000 orders with a search box, sortable columns and a selection
that stays on its order while you search or sort.

## Rows in view only

`fish.DataTable` asks for the cells of the rows on screen, so the size of
the data hardly matters. Make the text of each cell once, when the record
is created, and drawing a row allocates nothing.

## Filtering

Keep the data as it is and keep a `view` of the indices that match. The
table's rows are the view; `Cell`, `Less` and `Key` map a row to its
record:

```go
t := fish.DataTable(u.th, &u.table, columns, len(u.view), u.cell)
t.Less = u.less // sort by any column
t.Key = u.key   // the order's ID: the selection follows it
```

Filter as the user types by checking `Search.Changed` in the widget laid
out after the search bar, so the frame that shows the new text also
shows the new rows. Reuse the view's memory (`u.view = u.view[:0]`) and
call `Table.Resort` after changing it.

## Tests

`main_test.go` types a city into the search box and checks every row
matches and the selection is kept, sorts by total, and checks that
filtering again allocates nothing.
