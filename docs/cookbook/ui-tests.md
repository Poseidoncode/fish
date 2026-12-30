# UI tests

[`examples/cookbook/ui-tests`](../../examples/cookbook/ui-tests/main.go)
is a to-do list: a field, an Add button, a check box and a delete
button for each task, and a count of what's left. Its
[tests](../../examples/cookbook/ui-tests/main_test.go) use
[`fishtest`](../testing.md) to work the window the way a person would.

## Open the window

The test builds the same state as `main` and gives its `Layout` to
`fishtest.New`; nothing is drawn on the screen.

```go
th := fish.NewTheme()
u := newUI(th)
w := fishtest.New(t, u.Layout, fishtest.Theme(th), fishtest.Size(480, 560))
```

## Find by name, act, check

Controls are found by the names a screen reader reads: a field by its
label, a button by its text, a check box by the text beside it.

```go
w.Find("New task").Type("Buy milk")
w.Press("Enter")
w.WaitFor("Buy milk")
```

The delete buttons are icons. They have no name, only a description,
and `FindBy` with a matcher finds them:

```go
w.FindBy(fishtest.Description("Delete One")).Click()
```

`WaitFor` and `WaitGone` wait on the window's own clock, which moves
16 ms each frame, so a toast that stays for four seconds costs no real
time. Checks can read the program's state, as `len(u.tasks)`, or the
window, as `w.Has("1 left")`.

## Compare a screenshot

`TestLooks` adds three tasks, checks one and calls `w.Match("list")`,
which compares the window with `testdata/list.png`. Record it again
after a change you meant with

```sh
go test ./examples/cookbook/ui-tests -run Looks -fishtest.update
```

Without a GPU the test is skipped; on Linux, Mesa's software renderer
with `EGL_PLATFORM=surfaceless` is enough.

## Replay a session

`testdata/session.json` is a session: add two tasks, check one, delete
the other. `fishtest.Replay` runs it and returns the window for checks.
Record it again by hand, in a real window, with

```sh
go test ./examples/cookbook/ui-tests -run RecordedSession -fishtest.record
```

Close the window to finish; F12 adds a screenshot comparison.
