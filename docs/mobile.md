# Phones, tablets and embedded Linux

Fish apps run on Android, iOS and embedded Linux devices with the same
code as on the desktop. This page covers what changes there: fingers in
place of a mouse, the soft keyboard, the system's dark mode, and full
screen apps on a device without a desktop. [Platform
support](support.md) lists what has been checked on which device.
[中文版](mobile.zh-TW.md)

## Targets for fingers

`fish.Touch` density makes buttons, list rows, tabs, chips, menu rows,
text fields, calendar days, color swatches, check boxes, radio buttons
and switches at least `fish.TouchTarget` (48 dp) high, and icon buttons
as wide, so a finger hits them. It is the default on Android and iOS.
On other systems, set it for a touch screen:

```go
	th.Density = fish.Touch
```

or for one part of a window with the `fish.ForTouch` tweak, as with
`fish.Dense`. A check box, radio button or switch keeps its drawn size;
the row it sits in grows, and the whole row takes the tap.

## Texts

In a text field, a text area or the rich text editor, a swipe scrolls
the text, a tap sets the caret, two taps select a word and three a line
or a paragraph.

A finger held still for half a second selects the word under it and
brings up two handles and a bar with Cut, Copy, Paste and Select all.
Dragging a handle moves that end of the selection. Text made selectable
with a `widget.Selectable` offers Copy and Select all, and a password
field never offers Cut or Copy. A mouse gets none of this.

The handles have automated tests but have not been tried on a phone or
a touch screen yet.

## Testing with a finger

`fishtest` plays touch the way a phone reports it: `Tap` and `TapAt`
tap, `Swipe` and `SwipeFrom` move a finger slowly enough not to fling,
and `KeyboardShown` reports whether the window asked for the soft
keyboard. A tap on a text field, anywhere in its box, asks for it:

```go
	w.Find("Name").Tap()
	if !w.KeyboardShown() {
		t.Error("a tap on a text field didn't ask for the soft keyboard")
	}
```

[`fish/touch_test.go`](../fish/touch_test.go) taps buttons and switches,
drags a slider, scrolls a list with a swipe without clicking the row it
starts on, and types after a tap. [`fish/touchtarget_test.go`](../fish/touchtarget_test.go)
measures every component in Touch density.

## Dark mode

`fishapp.WatchAppearance` follows the system's light or dark setting on
Linux, Windows and macOS, and in a browser it follows
`prefers-color-scheme`, so a web build switches with the system too. On
Android and iOS it returns `fishapp.ErrUnsupported` for now: Gio does
not pass the setting on, and reading it needs platform code that has not
been tried on a device. Until then, offer the choice in the app's
settings, or start dark with `fish.WithDark`.

## Embedded Linux, full screen

Gio draws through Wayland or X11 on Linux; it can't draw straight to the
screen through DRM/KMS or the framebuffer. A device without a desktop
therefore runs the app under a small kiosk compositor, such as
[cage](https://github.com/cage-kiosk/cage), which shows one app full
screen and passes touch and keyboard input to it:

```sh
cage -- ./myapp
```

The app drops its title bar with `app.Decorated(false)`; cage gives it
the whole screen. To start it at boot, run cage from a systemd service
as the user who owns the session, for example with a unit that has
`ExecStart=/usr/bin/cage -- /usr/local/bin/myapp`, `TTYPath=/dev/tty1`
and `PAMName=login`, as cage's own documentation shows.

Asking for full screen with `app.Fullscreen` as well as running under
cage makes stock Gio v0.10.3 panic on its first frame ("zero-sized
Draw"), because cage first configures the window without a size. The
Gio fork's `wayland-fullscreen-size` branch fixes it; under cage, leave
`app.Fullscreen` out.

[`tools/kioskcheck.sh`](../tools/kioskcheck.sh) runs the [kiosk
recipe](cookbook/kiosk.md) under cage on a headless output with software
rendering, takes a screenshot and checks that the app fills the screen
with no title bar. It runs on any Linux machine with cage, grim and
Mesa; a real device with its GPU, touch screen and boot service is
listed in [Platform support](support.md).
