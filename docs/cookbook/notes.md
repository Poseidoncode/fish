# Notes and printing

[`examples/cookbook/notes`](../../examples/cookbook/notes/main.go) keeps
notes in notebooks: a tree table on the left, a rich text editor on the
right, and a print preview with a printer choice, Print and Save PDF.
Its [test](../../examples/cookbook/notes/main_test.go) opens a note from
the tree table, types into it, comes back to it and opens the preview.
See [Rich text, printing and tree tables](../documents.md).

## Notes stay Markdown

Each note keeps its text as Markdown. Opening a note loads it into the
editor, and leaving it, or any change, stores it back:

```go
func (u *ui) keep() {
	if u.open == nil {
		return
	}
	nt := u.open.Value.(*note)
	if md := u.editor.Markdown(); md != nt.Markdown {
		nt.Markdown, nt.Changed = md, time.Now()
	}
}
```

## Printing without stopping the window

Drawing pages and talking to the print system take a moment, so they
run on a goroutine. What they report comes back to the window's
goroutine as a function, run in the next frame:

```go
func (u *ui) finish(f func()) {
	u.done <- f
	u.invalidate()
}
```

```go
	for len(u.done) > 0 {
		(<-u.done)()
	}
```

```sh
go run ./examples/cookbook/notes
go test ./examples/cookbook/notes
```
