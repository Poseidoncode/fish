// SPDX-License-Identifier: Apache-2.0

// Package richedit is a rich text editor for Fish: paragraphs, three
// levels of headings, bulleted and numbered lists, quotes and tables,
// with bold, italic, underlined, struck-through and code text, links and
// pictures.
// Text reads and writes as Markdown, so it can be stored as plain text.
//
//	var ed richedit.Editor
//	ed.SetMarkdown("# Notes\n\nThe **oven** ran *hot* today.")
//	...
//	fish.Column(gtx, 8,
//		richedit.ToolbarOf(th, &bar, &ed).Layout,
//		richedit.RichEditor(th, &ed, "Write something").Layout,
//	)
//
// The editor takes typing, input methods for Chinese, Japanese and
// Korean, the clipboard (as plain text and HTML), the mouse and the
// keyboard: arrows, Home and End, Page Up and Down, Shift to select,
// Ctrl or Cmd with A, B, I, U, Z, Y, C, X and V, and Enter to start a
// paragraph, which on an empty list item ends the list. Ctrl or Cmd
// with a click opens a link; Editor.SetLink makes one. Lines wrap at
// spaces and between Chinese, Japanese and Korean characters.
//
// A table's first row is its header, and its columns are equally wide. A
// cell holds one paragraph. Tab and Shift Tab go to the next cell and
// back, adding a row after the last one; Enter goes down a row and out of
// the table. Backspace and Delete never remove a cell: rows, columns and
// tables go with DeleteRow, DeleteColumn and DeleteTable, or with a
// selection that has the whole table in it.
//
// Long texts are fine: only the paragraphs in and near the view are laid
// out, and the heights of the others are estimates until they come near.
// An undo step keeps only the paragraphs it changed, and the last 500
// steps are kept.
//
// A picture sits in the text as a letter does. The editor never loads
// one: Editor.Pictures names those in the text, and Editor.SetPicture
// gives it what they look like.
//
// A paragraph whose first letter of a direction reads right to left, as
// in Hebrew or Arabic, is set from the right, and words of both
// directions stand as Unicode's bidirectional algorithm puts them.
//
// Not in this version: colors.
//
// Experimental: the package may change or be removed in any minor
// release of Fish v1; the v1 compatibility promise does not cover it.
// See docs/rfc/widgets.md.
package richedit
