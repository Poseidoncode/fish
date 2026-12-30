# A full-screen touch panel

[`examples/cookbook/kiosk`](../../examples/cookbook/kiosk/main.go) is a
thermostat panel for an embedded Linux device with a touch screen: it
fills the screen, uses a dark theme, and its buttons, tabs and switches
are big enough for a finger. Its
[test](../../examples/cookbook/kiosk/main_test.go) works it with taps on
an 800×480 panel and checks that every target is at least
`fish.TouchTarget` high. See [Phones, tablets and embedded
Linux](../mobile.md).

## Targets for fingers

The panel sets Touch density, which phones and tablets get by default:

```go
	th := fish.NewTheme(fish.WithDark(true))
	th.Density = fish.Touch
```

## No title bar

Under a kiosk compositor the window gets the whole screen by itself, so
the app only drops its title bar:

```go
			w.Option(app.Decorated(false))
```

```sh
go run ./examples/cookbook/kiosk -window
go test ./examples/cookbook/kiosk
tools/kioskcheck.sh
```
