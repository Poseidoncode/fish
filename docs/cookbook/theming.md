# Theming

[`examples/cookbook/theming`](../../examples/cookbook/theming/main.go)
starts with a theme of its own and lets the user change it while the
program runs.

## Your theme

Open the gallery's Theme editor page (`go run ./cmd/gallery`),
choose the colors, corners and type scale, and press Copy code. You get a
function that needs only the fish package:

```go
func newTheme() *fish.Theme {
	th := fish.NewTheme(
		fish.WithDark(false),
		fish.WithAccent(fish.Emerald),
	)
	th.Radius = fish.Radii{Sm: 9, Md: 12, Lg: 18, XL: 24}
	for i := range th.Type {
		th.Type[i].Size *= 1.05
	}
	return th
}
```

The gallery's tests build that code, so it always compiles.

## Changing it while running

`SetDark`, `SetAccent` and `SetHighContrast` change the whole window from
the next frame. Call them from the window's goroutine, in `Layout`, when
a control changed:

```go
if u.dark.Update(gtx) {
	th.SetDark(u.dark.Value)
}
```

## Restyling one area

`Theme.Override` draws a widget with tweaks, like a CSS class, and puts
the theme back afterwards:

```go
u.danger = fish.Tweaks(fish.PrimaryColor(fish.RGB(0xdc2626)), fish.Rounded(4))
// …
return th.Override(gtx, u.dangerZone, u.danger)
```

For more, see the [theming guide](../guide/theming.md).

## Tests

`main_test.go` switches dark mode and the accent from the keyboard and
checks the danger zone's colors stay in the danger zone.
