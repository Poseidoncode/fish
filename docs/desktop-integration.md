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
| Files dragged in | X11: XDND version 5; Wayland: `wl_data_device`; both `text/uri-list` (checked under Xvfb and headless sway) | `WM_DROPFILES`; the drop only, no enter or move (cross-compiled, not run) | `NSDraggingDestination`, with enter, move, leave and drop (checked on an M1) |
| Opened files | in `os.Args`; a second launch passes them to the first through `Messages` | the same | `app.URLEvent` with a `file://` address, from Gio's `app.Events` |

`NewTray` returns an error when the desktop has no tray (GNOME without
the extension, a server without a session bus). Programs should go on
without the icon, as the template does, and `fishapp.Notify` still
works there.

## Files dragged in

Loaves reports files dragged from the file manager as `app.FileDropEvent`
(macOS, Windows, X11 and Wayland). `fish.DropZone` keeps the state and
`fish.DropArea` draws it, outlined in the primary color while files are
over it, in the danger color when none is accepted:

```go
case app.FileDropEvent:
	switch e.Kind {
	case app.FileDragEnter:
		zone.Enter(e.Position, e.Paths)
	case app.FileDragMove:
		zone.Move(e.Position)
	case app.FileDragLeave:
		zone.Leave()
	case app.FileDrop:
		zone.Drop(e.Position, e.Paths)
	}
	win.Invalidate() // the event alone draws no frame
```

```go
zone.Accept = func(p string) bool { return strings.HasSuffix(p, ".png") }
fish.DropArea(th, &zone, "Drop images here").Layout(gtx, content)
for _, path := range zone.Files() {
	open(path)
}
```

On X11 the file list comes with the drop, so `FileDragEnter` has no
paths and the zone cannot refuse a drag by its file names until then.

A widget cannot learn where it is in the window, so set `zone.Origin` to
its top left corner when the zone does not fill the area below the title
bar. `FileDropEvent` needs a Loaves newer than v0.1.0.

## Files dragged out

`fish.DragSource` is an area the user can pull files out of, into a file
manager or another program. It does not import the window package: it
says when the pull has gone far enough, and the frame loop starts the
system drag with `app.Window.DragFiles`:

```go
src.Paths = []string{report} // absolute, existing
src.Layout(gtx, content)
if src.Started() {
	if err := win.DragFiles(src.Paths); err != nil {
		// not supported here, or no mouse button is down
	}
}
```

`Started` is true once per pull, after the pointer moved `Threshold`
(6 dp by default) with the button down, so a click does not drag. Once the
system takes the drag, widgets get a `pointer.Cancel` and no release, and
the program is not told where the files were dropped.

| Platform | Drag out |
| --- | --- |
| macOS | Yes (`NSDraggingSource`; the file's icon follows the pointer) |
| X11 | Yes, by XDND version 5; Escape abandons the drag |
| Wayland | Yes, as a copy; the compositor handles Escape |
| Windows, Android, iOS, web | `DragFiles` returns `app.ErrFileDragUnsupported` |

Checked on a Mac by pressing and dragging with synthetic mouse events:
`DragFiles` started a drag and the drag pasteboard held both files as
`file://` URLs; without a button down it returned an error. Checked on X11
under Xvfb, with and without cgo, and on Wayland under headless sway, each
with two windows (one a source, one a `FileDropEvent` target): the target
got the enter, the moves and a drop with both paths, one with a space in
its name; a release over nothing dropped nothing; a drop on the source
itself arrived there; and the source took pointer events again afterwards.
Escape abandoned the drag on X11. Not checked: a drop into or from a file
manager, and Escape on Wayland. Needs Loaves v0.3.2 or newer.

## Clipboard formats

The clipboard carries text by default. Loaves' `clipboard.WriteCmd` and
`clipboard.ReadCmd` also take a MIME type, so a program can offer one
selection in several formats and ask for the richest one it understands:

```go
// Copy: several commands in one frame make one clipboard entry.
gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: text})
gtx.Execute(clipboard.WriteCmd{Type: "text/html", Data: html})

// Paste: ask for HTML first; the DataEvent has the Type asked for, and
// empty data when the clipboard holds none.
gtx.Execute(clipboard.ReadCmd{Tag: e, Type: "text/html"})
```

`richedit` does this: Copy and Cut put plain text and HTML (`<p>`, `<h1>`
to `<h3>`, `<ul>`, `<ol>`, `<blockquote>`, `<b>`, `<i>`, `<u>`, `<s>`,
`<code>`), and Paste takes HTML when there is some, so styled text from a
browser or a word processor keeps its bold, italic, headings and lists.
Without HTML (or with HTML that holds no text) it pastes plain text, as
before. `fishtest` has `PasteHTML`, `PasteFormats` and `ClipboardFormat`
to test both directions.

| Platform | Formats |
| --- | --- |
| macOS | text, `text/html`, `image/png`, `image/tiff`, `text/rtf`, `text/uri-list`; any other type under its own name |
| Windows | text, `text/html` (`HTML Format`, with its offsets), `image/png` (`PNG`); any other type registered under its name |
| X11 | text and any type, by target; large data in parts (INCR) |
| Wayland | text and any type, by MIME type |
| web | text, `text/html`, `image/png`; any other type as a `web ` custom format, which only web pages and programs that know them see. The browser may refuse |
| Android, iOS | text only: another format reads as empty |

Checked on a Mac with the real pasteboard (`osascript` read what the
program wrote: text, HTML and PNG; the program read what `osascript`
wrote), on X11 under Xvfb with `xclip`, on Wayland under headless sway with
`wl-clipboard`, and on the web in headless Chrome 156, in both directions. The Windows
code builds for amd64, arm64 and 386 and the `HTML Format` header is
unit tested, but it has not run on Windows. Needs Loaves v0.3.0 or newer.

## Several windows

A window is a goroutine, a `Theme` and the state of what it shows. Open
another with `new(app.Window)` in a new goroutine, from any goroutine:

```go
func openWindow(title string, doc *Doc) {
	go func() {
		w := new(app.Window)
		w.Option(app.Title(title))
		th := fish.NewTheme() // one Theme per window: it owns a text shaper
		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				return
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				th.Root(gtx, func(gtx layout.Context) layout.Dimensions { return doc.Layout(th, gtx) })
				e.Frame(gtx.Ops)
			}
		}
	}()
}
```

- A `Theme` and its `text.Shaper` are not safe to share between
  windows. Make one for each, from the same options, so they look alike.
  `fish.TestTwoWindowsAtOnce` runs two under the race detector.
- Share data between windows through your own type, guarded by a mutex or
  a channel, and call `w.Invalidate()` on the other window when it
  changes. Fish keeps no state outside the widgets you hold.
- Count the windows and call `os.Exit(0)` when the count reaches zero, as
  the tutorial does for its one window; `app.Main` is not documented to
  return by itself.
- On macOS the menu bar belongs to the program, not to a window: set it
  once with `fishapp.SetMenuBar`, and have its items act on the window
  your program tracks as the frontmost.

Checked: two windows on one `Theme` each, under the race detector, with
no display. Not run: two windows on a real desktop on each platform, and
what `app.Main` does when the last one closes.

## Tested here and still to test by hand

Automated tests run on Linux against a private D-Bus with a fake tray
host, notification daemon and portal, and the single-instance tests run
on every platform in CI. The Windows code was also run under Wine
(tray, balloon, menu, start at login, appearance, one copy). The macOS
code builds and its tests pass on a Mac (an Apple M1 with macOS 27.3, 2026-12-31),
and the menu bar was checked there by reading the running program's
`NSApp.mainMenu`: the application menu, the menus, shortcuts, disabled and
checked items, and `OnClick` all came out as set. The tray icon,
notifications, start at login and appearance are still to check by hand
on a Mac.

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
