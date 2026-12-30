# Fish Studio

Fish Studio lays out Fish screens. You pick widgets from a palette, see
the screen as you build it and set each widget's text, name, style and
spacing in an inspector. Studio saves the screen as ordinary Go code
that you keep in your project and can edit by hand. When it opens the
file again, it keeps what you wrote. [中文版](studio.zh-TW.md)

Studio is a first version and Experimental (see the
[support policy](support-policy.md)): the code it writes may change in a
later version.

## Running it

From a clone of Fish:

```sh
go run ./studio path/to/settings.go
```

If the file doesn't exist yet, Studio starts an empty screen and saves
it there. Without a file, it starts from the settings screen and asks
where to save. Installers for Windows, macOS and Linux come from
`fish package studio`; CI builds them on each platform.

## The window

- **Add**: a palette of widgets. A click puts the widget after the
  selected one, or into the selected column, row, card or padding when
  it is empty.
- **Outline**: the screen as a tree. Up, Down, Copy, Card (put the
  widget on a card) and Delete act on the selected widget.
- **Preview**: the screen, drawn with the same Fish calls the code
  makes. In Select mode a click selects the widget under the pointer; in
  Try it mode the widgets work.
- **Inspector**: the selected widget's text, label, placeholder, style,
  choices, columns, spacing, its share of free space, and the name of
  the field that holds its state. With nothing selected, the screen's
  type name, package and theme.
- **Code**: the Go file as Studio would save it.

New starts from an empty screen or from the main screen of the
settings, monitor or table template of `fish new`. Undo and Redo keep
200 steps; Ctrl+Z, Ctrl+Shift+Z or Ctrl+Y, Ctrl+S and Ctrl+O work
(Cmd on macOS), and Delete removes the selected widget.

## The code Studio writes

The file holds a struct with the screen's state, a constructor and a
Layout method made of plain Fish calls. This is the settings screen of
[`examples/cookbook/studio-screen`](../examples/cookbook/studio-screen),
which Studio wrote and a person then edited:

```go
type Settings struct {
	th                *fish.Theme
	displayName       fish.Field
	email             fish.Field
	language          fish.Select
	darkMode          widget.Bool
	tellNewVersions   widget.Bool
	sendWeeklySummary widget.Bool
	textSize          widget.Float
	save              widget.Clickable
	revert            widget.Clickable
	status            string // shown next to the buttons; written by hand
}
```

```go
			func(gtx layout.Context) layout.Dimensions {
				return fish.Row(gtx, layout.Middle, fish.S3,
					fish.Button(th, &s.save, "Save").Layout,
					fish.GhostButton(th, &s.revert, "Revert").Layout,
					fish.Text(th, fish.Caption, s.status).Muted().Layout,
				)
			},
```

The program around the screen lives in other files, which Studio never
opens. There the buttons are handled:

```go
func (s *Settings) update(gtx layout.Context) layout.Dimensions {
	if s.save.Clicked(gtx) {
		s.status = "Saved " + s.displayName.Editor.Text()
	}
```

## Editing by hand

Studio reads the file back, and what it doesn't recognize it keeps as
written:

- fields of your own in the struct, with their comments;
- statements of your own in the constructor, such as
  `s.status = "All changes saved"` above;
- functions, methods and comments of your own anywhere in the file;
- code of your own inside Layout. Studio shows it as a "Go code" box
  in the outline and the preview, and writes it back unchanged. Above,
  the caption showing `s.status` is such a box.

A change you make by hand to something Studio does recognize, such as
a label, a style or the order of widgets, appears in Studio.

Studio checks each part it reads: written again, the part must come out
exactly as it is in the file. A part that doesn't, such as a Layout
method with an `if` before its `return`, is kept as written, and
Studio says so. When it keeps Layout as written, it can't change the
layout, but it still writes the rest.

Two things to know:

- Studio formats the file with gofmt and sorts the imports it needs.
- A widget's field is named after its label (`Send a weekly summary`
  becomes `sendWeeklySummary`). Renaming the field in the inspector
  changes the code; renaming it only in your other files breaks the
  build, as with any Go code.

## Data and charts

A gauge gets a `controls.Gauge` and a `float64` value field. A line
chart gets a `charts.Chart` and a `*data.Stream`, created in the
constructor; push values into it from any goroutine (see
[data](data.md)). A table gets a `data.Grid` and a `*data.View` of a
`data.Frame` with the columns set in the inspector, such as
`Customer, Total:float, Placed:time`; append rows to the frame. The
preview fills charts and tables with sample data.

## Limits of this version

- One screen per file, as a struct with a Layout method. Navigation,
  dialogs and menus are written by hand.
- No drag and drop in the outline yet; use Up and Down.
- Closing the window doesn't ask about unsaved changes.
- The preview can't run code Studio doesn't know; it shows a box.

See [ADR-009](adr/009-studio.md) for why Studio keeps no file format of
its own.
