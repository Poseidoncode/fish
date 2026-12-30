# ADR-009: Fish Studio keeps screens as Go code

- Status: accepted (plan M10)
- Date: 2026-12-28

## Context

Plan M10 asks for a visual layout tool, grown from the gallery's theme
editor, that writes readable Go code and reads it back after hand edits
without losing them; Studio itself built with Fish and packaged with
`fish package`. Layout tools that keep their own file format (a JSON or
XML description that a generator turns into code) give two copies of
each screen. People then either never edit the generated code, or edit
it and lose the edits at the next generation.

## Decision

1. The Go file is the document. Studio keeps no other format and no
   hidden state: `doc.Parse` reads a file into a tree of nodes, and
   `doc.Generate` writes the tree as a file.
2. Studio writes one shape of code: a struct holding the screen's
   state, `New<Type>`, a `Layout` method of plain Fish calls and, when
   the screen has its own theme, the `newTheme` function the theme
   editor already wrote. Each kind of node maps to one Fish call, so
   the code reads like code written by hand.
3. What Parse doesn't recognize is kept: fields, constructor
   statements, declarations and comments around the screen are kept as
   text in their place; an expression inside `Layout` becomes a Code
   node, drawn as a box and written back unchanged.
4. Parse checks itself. Each declaration it read is written again and
   compared with the file token by token, comments included. A
   declaration that differs is kept as written. A `Layout` kept this way
   makes the layout read-only in Studio, which says so. So reading and
   writing a file without changes gives back the same file, as gofmt
   formats it, and tests check this for hand-edited files.
5. The preview doesn't compile the code. `render` lays each node out
   with the same Fish call the code makes, with state kept per node, so
   the preview is live while typing; Code nodes can't run there.
6. Studio is a module of its own, `github.com/Poseidoncode/fish/studio`
   (packages `doc`, `render`, `app` and the command), so the root module
   gains no dependency. It is packaged with `fish package` like any
   Fish program.

## Consequences

- People can switch between Studio and an editor at any time, and a
  screen can be reviewed in a pull request like other code.
- Studio recognizes only the shapes it writes. A screen written
  differently opens with parts kept as written; a whole `Layout` in
  another style is kept read-only rather than rewritten.
- Adding a kind of node means adding its Fish call to Generate, its
  pattern to Parse and its drawing to render, with a round-trip test.
- The first version has no drag and drop in the outline, one screen per
  file, and no navigation or dialogs; those are written by hand around
  the screen.
