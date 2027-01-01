# Rich text, printing and tree tables

Three components for programs that work with documents: a rich text
editor, printing, and a tree with columns. All three are Experimental
(see the [support policy](support-policy.md)) and described in
[the RFC](rfc/widgets.md). [中文版](documents.zh-TW.md)

The [`notes`](cookbook/notes.md) recipe uses all three; the snippets
below come from it.

## Tree tables

`fish.TreeTable` is a `TreeView` with a header row and columns. The
first column holds the tree; a function draws the other cells of each
node:

```go
	return fish.TreeTable(th, &u.tree, columns, func(gtx layout.Context, n *fish.TreeNode, col int) layout.Dimensions {
		nt, ok := n.Value.(*note)
		if !ok {
			return layout.Dimensions{}
		}
```

The keys are those of a tree view: Up and Down move, Right opens a node
or moves into it, Left closes it or moves to its parent, Enter and Space
open and close. Each open button is named "Expand" or "Collapse" for
screen readers. Columns aren't sortable.

## The rich text editor

Package `richedit` edits paragraphs, headings, lists, quotes and tables, with
bold, italic, underlined, struck-through and code text, links and
pictures. The text reads
and writes as Markdown, so it can be stored in a file or a database as
plain text:

```go
	u.editor.SetMarkdown(n.Value.(*note).Markdown)
```

```go
	if md := u.editor.Markdown(); md != nt.Markdown {
```

The toolbar and the editor are separate widgets:

```go
					layout.Flexed(1, richedit.ToolbarOf(th, &u.toolbar, &u.editor).Layout),
```

```go
				return richedit.RichEditor(th, &u.editor, "Note").Layout(gtx)
```

Ctrl or Cmd with B, I and U style the selection, or the next typed text
without one; Enter on an empty list item ends the list. Input methods
for Chinese, Japanese and Korean work, and lines wrap between their
characters. Ctrl or Cmd with a click opens a link. The editor loads no
pictures itself: `Editor.Pictures` names those in the text and
`Editor.SetPicture` gives it the image. A paragraph whose first letter of
a direction reads right to left, as in Hebrew or Arabic, is set from the
right, and the Left arrow goes onward in it.

A table's first row is its header, its columns are equally wide and a
cell holds one paragraph. Tab and Shift Tab move between cells, and Tab
in the last one adds a row. `Editor.InsertTable`, `InsertRow`,
`InsertColumn`, `DeleteRow`, `DeleteColumn` and `DeleteTable` change its
shape; the toolbar has buttons for all but the last.

The editor lays out only what is in and near the view, so a long text
opens and scrolls like a short one: with 100,000 paragraphs on an Apple
M1, opening takes about 10 ms and a typed character about 1 ms.

## Printing

Package `printing` prints what Fish draws. A `Document` is a page setup
and a function that draws one page; `Paginate` breaks a list of widgets
into pages, and `richedit.Blocks` gives a text's paragraphs as such a
list:

```go
	return printing.Document{
		Page:  printing.Page{Paper: printing.A4, Margins: printing.UniformMargins(54)},
		Pages: printing.Paginate(0, richedit.Blocks(u.th, &pr)...),
	}
```

`PreviewOf` shows the pages in the window. `Printers` lists the system's
printers and `Print` sends a document to one:

```go
			err := printing.Print(context.Background(), doc, job)
```

`WritePDF` saves the pages as a PDF. Pages are drawn by the GPU without
a window, as pictures at 200 dots per inch, so text in the PDF isn't
searchable yet. Printing uses CUPS (`lp`) on Linux, macOS and the BSDs,
and Windows PowerShell with .NET's printing on Windows; elsewhere
`Print` returns `ErrUnsupported`.
