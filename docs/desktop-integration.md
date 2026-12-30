# Desktop integration

[繁體中文](desktop-integration.zh-TW.md)

The `fishapp` module (`github.com/Poseidoncode/fish/fishapp`, Experimental)
joins a Fish program to the desktop: a tray icon with a menu,
notifications, one running copy, starting at login, the system's light or
dark setting and, on macOS, the menu bar. File types are registered by
`fish package` from `fish.json` (see [packaging](packaging.md)).

The `monitor` template from `fish new` uses all of it, so it is the
quickest way to see each piece working.

```go
inst, first, err := fishapp.SingleInstance("com.example.monitor")
if err == nil && !first {
	os.Exit(0) // the running copy was told to come forward
}
tray, err := fishapp.NewTray(fishapp.TrayOptions{
	ID: "com.example.monitor", Title: "Monitor", Icon: icon,
	OnActivate: func() { w.Perform(system.ActionRaise) },
	Menu: []fishapp.MenuItem{
		{Label: "Show", OnClick: func() { w.Perform(system.ActionRaise) }},
		{Label: "Quit", OnClick: func() { w.Perform(system.ActionClose) }},
	},
})
go fishapp.WatchAppearance(ctx, func(dark bool) {
	appearance <- dark // the frame loop calls th.SetDark
	w.Invalidate()
})
```

Callbacks (menu clicks, `OnActivate`, `Messages`, `WatchAppearance`) run
on their own goroutines. Change the window from the window's goroutine:
the template's `UI.Do` queues a function for the next frame, then calls
`w.Invalidate`.

## What each piece uses

| | Linux | Windows | macOS |
| --- | --- | --- | --- |
| Tray icon and menu | StatusNotifierItem and com.canonical.dbusmenu over D-Bus (KDE, Xfce, Cinnamon, MATE, Budgie, GNOME with the AppIndicator extension) | `Shell_NotifyIcon` in the notification area | `NSStatusItem` in the menu bar (cgo) |
| Notifications | org.freedesktop.Notifications | a tray balloon, which Windows 10 and 11 show as a toast | `osascript`, so no signing is needed; the notification is shown under Script Editor |
| One running copy | a Unix socket in `$XDG_RUNTIME_DIR` | a loopback TCP port and a token file in the user's temporary folder | a Unix socket |
| Start at login | `~/.config/autostart/<id>.desktop` | `HKCU\…\CurrentVersion\Run` | `~/Library/LaunchAgents/<id>.plist` |
| Light or dark | the desktop portal's `color-scheme`, then `gsettings` | `AppsUseLightTheme` in the registry | `AppleInterfaceStyle`, checked every 2 seconds |
| Menu bar | none (`SetMenuBar` returns `ErrUnsupported`) | none | the application menu (cgo) |
| Opened files | in `os.Args`; a second launch passes them to the first through `Messages` | the same | `app.URLEvent` with a `file://` address, from Gio's `app.Events` |

`NewTray` returns an error when the desktop has no tray (GNOME without
the extension, a server without a session bus). Programs should go on
without the icon, as the template does, and `fishapp.Notify` still
works there.

## Tested here and still to test by hand

Automated tests run on Linux against a private D-Bus with a fake tray
host, notification daemon and portal, and the single-instance tests run
on every platform in CI. The Windows code was also run under Wine
(tray, balloon, menu, start at login, appearance, one copy). The macOS
code could not be compiled where this release was prepared, so it needs
a Mac before it can be called finished.

Check these by hand before a release, on each platform:

### Windows 10 and 11

1. Start the `monitor` template. The icon appears in the notification
   area (or under the ^ overflow) with the program's tooltip.
2. Left-click the icon: the window comes forward. Right-click: the menu
   shows Show, Pause (with a check after clicking), a line and Quit.
3. Wait for an alarm: a toast appears with the program's name.
4. Start the program a second time: no second window, the first comes
   forward.
5. Switch Settings → Personalization → Colors between Light and Dark:
   the window follows within a moment.
6. Turn on start at login in a program that offers it, sign out and in:
   it starts. Turn it off: Task Manager → Startup no longer lists it.
7. Quit from the menu: the icon disappears (no ghost icon on hover).

### macOS 12 or later

1. `go build` with cgo on a Mac, then start the template: the icon
   appears in the menu bar with the menu.
2. A notification appears for an alarm (allow Script Editor in System
   Settings → Notifications the first time).
3. A second launch from Terminal brings the first window forward.
4. Switch Appearance between Light and Dark.
5. `SetMenuBar`: the application menu shows the items, and keyboard
   shortcuts work.
6. Double-click a file of a registered type in Finder with the packaged
   `.app`: the program gets a `file://` `app.URLEvent`.
7. Start at login: the LaunchAgent starts the program after signing in
   again.

### Linux

1. KDE Plasma: icon, menu (check marks, separators), left-click raises.
2. GNOME with and without the AppIndicator extension: with it as above;
   without it the program runs with no icon and says why in its log.
3. Notifications under GNOME and KDE.
4. Dark style: GNOME Settings → Appearance and KDE's colour scheme.
5. A second launch raises the first window; after a crash (kill -9), a
   new launch starts normally.
