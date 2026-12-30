# RFC: rich text, printing and tree tables (plan M11)

- Status: Proposed. The code is on the m11-widgets branch as
  Experimental, for review with this RFC; a maintainer accepts or
  declines it.
- Date: 2026-12-28
- Author: Fish contributors
- Issue: to be opened with the pull request
- Stability if accepted: Experimental

## Problem

Plan M11 lists the components people miss when they choose between Fish
and Qt for a desktop tool: rich text editing, date, time and color
pickers, native file dialogs, printing and tree tables. Fish already
has some of them:

| Component | In Fish | State |
| --- | --- | --- |
| Date picker | `fish.Calendar`, `fish.DateInput` | Stable; keyboard, screen reader labels, steady-frame allocation test, gallery screenshots |
| Time picker | `fish.Clock`, `fish.TimeInput` | Stable; wheel columns with keyboard and labels, gallery screenshots |
| Color picker | `fish.ColorPickerOf`, `fish.ColorFieldOf` | Stable; steady-frame allocation test, gallery screenshots |
| Native file dialogs | `fish/files` | Stable; the system's own dialogs, so its own keyboard and screen reader support |
| Tree view | `fish.TreeView` | Stable; one column only |
| Rich text editor | none | |
| Printing | none; `data.WritePDF` writes pictures to PDF | |
| Tree table | none | |

So the gaps are a rich text editor, printing and a tree with columns.
Today a program that keeps notes, prints a report or shows a bill of
materials needs another toolkit or a web view.

## Goals and non-goals

Goals: each new component works from the keyboard, names itself to
screen readers, draws the same in screenshots on every run, makes no
allocations in frames where nothing changes, and follows dark mode and
high contrast through the theme.

Non-goals for this version: text written right to left inside the rich
text editor (tree tables and the print preview do follow right-to-left
layouts), pictures, tables and links in rich text, vector PDF output
with searchable text, the system's own print dialog, sorting a tree
table's columns.

## Proposal

### `fish.TreeTable`

```go
func TreeTable(th *Theme, t *Tree, columns []TableColumn, cell func(gtx layout.Context, n *TreeNode, col int) layout.Dimensions, roots ...*TreeNode) TreeStyle
```

A `TreeView` with a header row and columns: the first column holds the
tree, `cell` draws the others. It reuses `Tree`'s state, keys (Up, Down,
Right opens or moves in, Left closes or moves to the parent, Enter and
Space toggle) and labels (each open button is named "Expand" or
"Collapse" and described by its row). Two fields are added to
`TreeStyle`, `Columns` and `Cell`; both are Experimental, as is the
function. Column widths follow `TableColumn` as in `DataTable`, kept in
the tree's state so frames don't allocate.

### Package `printing`

A `Document` is a `Page` (paper, orientation, margins) and a `PageFunc`
that draws one page with ordinary widgets and says whether more follow.
`Paginate` turns a list of widgets into a `PageFunc`, breaking pages
between widgets. A Document can be:

- shown by `PreviewOf`, drawn live at the window's scale with Previous
  and Next buttons;
- drawn to pictures by `Render`, with Gio's GPU and no window, at 200
  dots per inch unless set;
- written by `WritePDF`, one picture per sheet;
- printed by `Print` to a printer from `Printers`, with a number of
  copies and a job title. On Linux, macOS and the BSDs this writes a
  PDF and runs CUPS's `lp`; on Windows it runs Windows PowerShell, which
  prints the pictures with .NET's `PrintDocument`, so no PDF reader is
  needed. Values reach the script through environment variables, never
  inside it. Elsewhere, or without `lp`, it returns `ErrUnsupported`.

A dp on paper is 1/96 inch, as a CSS pixel, so widgets keep the size
they have on a typical screen. The PDF writer of `data` moves to
`internal/pdf` so both packages share it; `data.WritePDF` keeps its API.

### Package `richedit`

`Editor` holds paragraphs (plain, three headings, bulleted and numbered
list items, quotes) and inline styles (bold, italic, underline,
strikethrough, code). `RichEditor` draws it in a box and `ToolbarOf`
draws its buttons. It reads and writes Markdown (`SetMarkdown`,
`Markdown`), which round-trips exactly for what it writes, and plain
text (`SetText`, `Text`). Typing, input methods, the clipboard as plain
text, mouse selection with double and triple clicks, the arrows, Home,
End, Page Up and Down with Shift, Ctrl or Cmd with A, B, I, U, Z, Y, C,
X and V, undo and redo all work. Enter on an empty list item ends the
list; Backspace at the start of a list item or quote makes it a plain
paragraph. Lines wrap at spaces and around Chinese, Japanese and Korean
characters. Italic text in a font without an italic face is drawn
slanted. `Blocks` returns the paragraphs as widgets for printing.

The editor is a `semantic.Editor` named by its label; the toolbar's
buttons are named ("Bold", …) and report whether their style is on.

## Examples

The cookbook recipe `notes` (docs/cookbook/notes.md) keeps notebooks in
a tree table, edits notes in the rich text editor, previews them on A4,
prints them and saves them as PDF.

## Alternatives

- A web view for rich text: brings a browser engine, its size and its
  security updates, which ADR-001 keeps out of the core.
- `gioui.org/x/richtext`: draws styled text but doesn't edit it.
- The system's print dialog: needs cgo on macOS and COM on Windows; the
  first version keeps to commands every system has, and leaves the
  printer choice to the program, as the recipe shows.
- Vector PDF: searchable text needs font embedding and a PDF text
  writer; pictures at 200 dpi print well and come first.

## Compatibility and cost

No existing API changes. `TreeStyle` gains two fields. New packages
`printing` and `richedit` in the root module may import `fish` and Gio
(`printing` also `internal/pdf`); `internal/depcheck` has their rules.
Both work on stock Gio and on Fish's fork.

## Testing

Unit tests for the Markdown round trip, edits, Enter and undo; window
tests with `fishtest` for typing, toolbar, keys, clipboard, scrolling,
tree table keys and labels, and the preview's buttons; screenshots
compared with recorded ones (light, dark and, for the tree table, right
to left); steady frames with zero allocations for all three; `Print`
against stand-in `lp` and `lpstat` commands; the Windows script's
encoding and values. Not tested here: a real printer, and printing on
Windows and macOS, which need hardware and those systems.

## Open questions

- Should the rich text editor take right-to-left text in a later
  version, and should it keep Markdown as its storage format?
- Should printing offer the system's print dialog once cgo is accepted
  for it on macOS?
