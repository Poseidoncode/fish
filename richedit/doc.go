// SPDX-License-Identifier: Apache-2.0

// Package richedit is a rich text editor for Fish: paragraphs, three
// levels of headings, bulleted and numbered lists and quotes, with bold,
// italic, underlined, struck-through and code text. Text reads and
// writes as Markdown, so it can be stored as plain text.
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
// paragraph, which on an empty list item ends the list. Lines wrap at
// spaces and between Chinese, Japanese and Korean characters.
//
// Long texts are fine: only the paragraphs in and near the view are laid
// out, and the heights of the others are estimates until they come near.
// An undo step keeps only the paragraphs it changed, and the last 500
// steps are kept.
//
// Not in this version: text written right to left, pictures, tables,
// links and colors.
//
// Experimental: the package may change or be removed in any minor
// release of Fish v1; the v1 compatibility promise does not cover it.
// See docs/rfc/widgets.md.
package richedit
