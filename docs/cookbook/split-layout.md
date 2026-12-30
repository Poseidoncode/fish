# Split layout

[`examples/cookbook/split-layout`](../../examples/cookbook/split-layout/main.go)
is a message reader: a list beside the message, and under the message a
notes field, with dividers you can drag.

## Splits

`fish.SplitOf` draws two panes and a divider. Splits nest:

```go
s := fish.SplitOf(u.th, &u.outer, u.listPane, u.detailPane)
s.MinFirst, s.MinSecond = 220, 320
s.Label = "Message list width"
```

Set `Axis: layout.Vertical` for one pane above the other. The divider
can be dragged, and once focused it moves with the arrow keys (Shift for
bigger steps, Home and End for the limits). `Label` is what screen
readers say for it. In right-to-left languages the panes swap sides.

## Remembering the size

`Split.Ratio` is the first pane's share. Save it when the user lets go,
not on every pixel of a drag:

```go
if (u.outer.Changed() && !u.outer.Dragging()) || (u.inner.Changed() && !u.inner.Dragging()) {
	u.save(prefs{List: u.outer.Ratio, Notes: u.inner.Ratio})
}
```

The recipe writes a small JSON file in the user's configuration
directory.

## Phones

Two panes don't fit a phone. Below 640 dp the recipe shows the list, and
a tapped message with a back button instead.

## Tests

`main_test.go` moves the divider from the keyboard and checks it was
saved, opens a message in a narrow window, and reads and writes the
preferences file.
