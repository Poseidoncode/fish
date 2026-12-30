# A screen from Fish Studio

[`examples/cookbook/studio-screen`](../../examples/cookbook/studio-screen)
is a settings screen laid out in [Fish Studio](../studio.md).
[`settings.go`](../../examples/cookbook/studio-screen/settings.go) is
the file Studio wrote, with three lines added by hand;
[`main.go`](../../examples/cookbook/studio-screen/main.go) is the rest of
the program.

## The lines written by hand

A field, set in the constructor and shown in the layout:

```go
	status            string // shown next to the buttons; written by hand
```

```go
	s.status = "All changes saved"
```

```go
					fish.Text(th, fish.Caption, s.status).Muted().Layout,
```

Open `settings.go` in Studio and the caption shows as a "Go code" box;
save it and the three lines are still there. Studio's tests read this
file and check it comes out unchanged.

## The rest of the program

Studio never opens `main.go`. It handles the buttons before drawing the
screen:

```go
func (s *Settings) update(gtx layout.Context) layout.Dimensions {
	if s.save.Clicked(gtx) {
		s.status = "Saved " + s.displayName.Editor.Text()
	}
	if s.revert.Clicked(gtx) {
		s.displayName.Editor.SetText("")
		s.email.Editor.SetText("")
		s.status = "Reverted"
	}
	return s.Layout(gtx)
}
```

[`main_test.go`](../../examples/cookbook/studio-screen/main_test.go)
types a name, presses Save and Revert, and checks the caption, with
[`fishtest`](../testing.md).

```sh
go run ./examples/cookbook/studio-screen
go run ./studio examples/cookbook/studio-screen/settings.go
```
