# ADR-010: Touch density on phones; embedded Linux through a kiosk compositor

- Status: accepted (plan M12)
- Date: 2026-12-28

## Context

Plan M12 asks for phones and tablets to feel finished (touch, the soft
keyboard, dark mode) and for full-screen apps on embedded Linux, and to
check first whether Gio can draw straight to the screen there.

Fish's controls were sized for a mouse: buttons 34 to 38 dp high, check
boxes 18 dp with rows about 20 dp, calendar days 40 dp, chips 30 dp.
Apple asks for 44 pt targets and Android for 48 dp.

Gio v0.10.3 has window back ends for Android, iOS, macOS, Windows, the
web, and Wayland and X11 on Linux. It has no DRM/KMS or framebuffer back
end, so on Linux it needs a display server.

## Decision

1. A third density, `fish.Touch`, makes every target at least
   `fish.TouchTarget` (48 dp) high and icon buttons as wide. Controls
   keep their drawn size where a bigger one would look wrong (a check
   box, a switch, a close cross); their row or hit area grows instead.
   It is the default on Android and iOS, and `fish.ForTouch` or
   `Theme.Density` choose it elsewhere.
2. `fishtest` plays touch as phones report it (`Tap`, `Swipe`) and
   reports the soft keyboard request (`KeyboardShown`), so touch is
   tested on every CI job without a device.
3. Embedded Linux apps run under a kiosk Wayland compositor; cage is the
   one documented and tested (`tools/kioskcheck.sh` in CI on amd64 and
   arm64). Fish does not add its own DRM/KMS back end: it would mean
   input, output and GPU set-up for each board, which cage and wlroots
   already do and maintain.
4. Dark mode follows the system where Fish can read it without platform
   code that hasn't been tried: Linux, Windows, macOS, and now the
   browser. Android and iOS wait for a device to try it on.

## Consequences

- Apps on Android and iOS get taller controls with no code change; a
  screen laid out tightly for the desktop may need to scroll there.
- An embedded device needs cage (or another wlroots kiosk compositor)
  and Mesa or its GPU's driver; the app itself stays a normal Gio app.
- Stock Gio v0.10.3 panics under cage when the app also asks for full
  screen; the fork's `wayland-fullscreen-size` branch fixes it, and
  upstream should get the same fix.
- The real-device table in docs/support.md stays "Not run" until
  someone with the devices fills it; M12 is done only then.
