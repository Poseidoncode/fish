# Testing windows with fishtest

The [`fishtest`](../fishtest) package drives a Fish window from a test:
it finds controls by the names a screen reader reads, clicks, types,
drags, scrolls and presses keys, waits for the window to change, and
compares screenshots with recorded ones. A session that a person
records in a real window can be replayed as a test. [中文版](testing.zh-TW.md)

Everything runs in plain `go test`, without a display, on a simulated
clock, so tests are quick and give the same result on every machine.
The same tests can also drive a real window on the screen.

The package is Experimental in v1 (see the
[support policy](support-policy.md)): its API may still change in a
minor release.

## A first test

[`examples/cookbook/ui-tests`](../examples/cookbook/ui-tests) is a small
to-do list. Its test opens the window without a display and works it
the way a person would:

```go
func TestAddWithEnterAndButton(t *testing.T) {
	w, u := open(t)
	w.Find("New task").Type("Buy milk")
	w.Press("Enter")
	w.WaitFor("Buy milk")
	w.Find("New task").Type("Call Ada")
	w.Find("Add").Click()
	w.WaitFor("Call Ada")
```

`open` builds the window's state and hands its `Layout` to
`fishtest.New`:

```go
th := fish.NewTheme()
u := newUI(th)
w := fishtest.New(t, u.Layout, fishtest.Theme(th), fishtest.Size(480, 560))
```

`fishtest.Theme` lays the widget out inside `th.Root`, as Fish
programs do, so menus, toasts and tooltips work. `Size` is in dp.

## Finding controls

`Find` waits for a visible control with exactly that name and returns
it; it fails the test, printing the window's semantic tree, when none
appears within five seconds of the window's clock. A field's name is
its label; a button's is its text; a check box's is the text beside it.

Controls without a name of their own, such as icon buttons, have a
description instead:

```go
w.FindBy(fishtest.Description("Delete One")).Click()
```

`FindBy` takes any `Matcher`: `Name`, `Contains`, `Description`,
`Role` ("button", "checkbox", "editor", "radio", "switch"),
`Selected`, `Enabled`, and `All` to combine them. `FindAll` returns
every match in reading order, `Query` and `Has` look without waiting,
and `Element.Find` searches inside one control, such as a table row.

When a test can't find something, `w.Dump()` prints what it sees:

    - "To do"
    - "New task"
      - editor ""
    - button "Add"
    - checkbox "Two" selected
    - button "" (Delete Two)

A control that a test can't find is one that a screen reader can't
announce either, so a failing `Find` often points at a missing label.

## Acting

| Method | Does |
|---|---|
| `Click`, `DoubleClick`, `RightClick` | Click the middle of the control |
| `ClickAt(fx, fy)` | Click at a fraction of the control: `(0, .5)` is the middle of its left edge |
| `Type(text)` | Click the control's editor and enter text at the caret, as an input method does |
| `SetText(text)` | Replace all of an editor's text |
| `Press(keys)` | Focus the control and press keys |
| `DragTo(other)`, `DragBy(dx, dy)` | Drag with the primary button, a frame per step |
| `Scroll(dx, dy)`, `Hover()` | Scroll or move the mouse over the control |

The window has the same actions by position (`ClickAt`, `DragFrom`,
`ScrollAt`, `MoveTo`) and for the keyboard: `Press("Short+S")`, where
`Short` is Ctrl, or ⌘ on Apple systems; `Type`; `Paste` (and `PasteHTML`, `PasteFormats`); `Clipboard` (and `ClipboardFormat`)
for what the window copied; `MoveFocus` for Tab and Shift+Tab.

A control below the bottom of a list isn't laid out yet, so it can't be
found. `w.ScrollTo("Volume")` scrolls until it shows; an action on a
control that is only partly in the window scrolls it into view first.

## Waiting and time

Without a display the window's clock moves 16 ms each frame and nothing
waits for real time. After each action the window runs the frames a
real window would: the one that delivers the input, one more, and more
while the window asks to be drawn again at once.

- `WaitFor(name)` and `WaitGone(name)` wait for a control to appear or go.
- `Wait("the alarm", func() bool { … })` waits for any condition.
- `Advance(5 * time.Second)` runs frames until that much time has passed.
- `Settle()` runs frames until animations end.

Between frames other goroutines get a chance to run, so work that the
window waits for can finish.

## Screenshots

`w.Match("list")` draws the window with the GPU and compares it with
`testdata/list.png`. The first run records the picture; after an
intended change, record again with `-fishtest.update` (or a test's own
`-update` flag, or `FISHTEST_UPDATE=1`). Up to 0.4% of the pixels may
differ, enough for antialiasing on another GPU and not for a moved
control. A failure saves the new picture and a picture of the differing
pixels under the system's temporary folder and names them.

Screenshots need a GPU without a display. Mesa's software renderer is
enough: on Linux install `libgl1-mesa-dri` and set
`EGL_PLATFORM=surfaceless`. Where no GPU can be had, `Match` and
`Screenshot` skip the test, so the rest of the suite still runs.

## Recording a session

`fishtest.Replay` runs a recorded session:

```go
w := fishtest.Replay(t, "testdata/session.json", u.Layout, fishtest.Theme(th))
```

To record it, run the test with `-fishtest.record`: a real window opens,
and what you do in it is written to the file when you close the
window. F12 adds a screenshot comparison at that point. The session
names each control you clicked by its name, so it keeps working when
the layout moves:

```json
{"do": "click", "target": "New task", "nth": 1},
{"do": "type", "text": "Feed the cat"},
{"do": "key", "keys": "Enter"},
{"do": "click", "desc": "Delete Wash up"}
```

The file is meant to be read and edited by hand; the steps are listed
in the documentation of `fishtest.Step`.

## A real window

`fishtest.Live` opens the window on the screen and drives it with the
same methods; its clock is the real one. Run any test with
`-fishtest.live` to watch it: `New` then opens live windows. A live
window needs a display: on Linux CI, run under `xvfb-run`
([`tools/fishtest-live.sh`](../tools/fishtest-live.sh)). Apple systems
give windows only to the main thread, which tests don't have, so live
windows are skipped there; tests without a display run everywhere.

## In CI

Fish's own CI runs these tests on Linux and on Windows, without a
display, and the live tests on Linux under Xvfb. Projects made with
`fish new` start with tests written this way in
`internal/ui/behavior_test.go`.
