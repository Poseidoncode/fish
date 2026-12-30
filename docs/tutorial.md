# Tutorial: from an empty folder to a release

This tutorial builds a small desktop program with Fish, a focus timer,
and takes it all the way to installers that you can hand to people. It
takes about an hour. You need to know some Go; you don't need to know
Gio. [中文版](tutorial.zh-TW.md)

![The focus timer in English and in Chinese](screenshots/tutorial-timer.png)

The finished program is in
[`examples/docs/tutorial`](../examples/docs/tutorial), with its test and
translation. Every piece of code on this page is copied from it, and the
site's checks make sure it still compiles.

## 1. Install Go and the fish command

Follow steps 1 and 2 of the [quick start](quickstart.md): Go 1.25 or
newer, the system packages Gio needs, and the `fish` command.
`fish doctor` tells you what is missing.

## 2. Start a module

```sh
mkdir focus-timer && cd focus-timer
go mod init example.com/focus-timer
go get github.com/Poseidoncode/fish@latest github.com/Poseidoncode/fish/fishapp@latest
```

`fish` is the toolkit: widgets, the theme, translations. `fishapp` is a
small module for the desktop around the window, such as notifications
and the user's languages. (For a project with everything set up, tests
and a release workflow included, `fish new` makes one from a template;
this tutorial starts from nothing to show each part.)

## 3. The window's content

Make `ui.go`. A Gio program redraws the whole window on every frame, so
the state of the widgets lives outside the frame loop, in a struct:

```go
// lengths are the timer's lengths, in minutes.
var lengths = []int{15, 25, 50}

// UI is the timer's window. Its state lives here, outside the frame
// loop.
type UI struct {
	th *fish.Theme
	tr *i18n.Bundle

	length fish.Select
	dark   widget.Bool
	start  widget.Clickable

	running bool
	ends    time.Time

	now  func() time.Time // the clock; tests set their own
	done func()           // called when the time is up
}

func newUI(th *fish.Theme, tr *i18n.Bundle) *UI {
	u := &UI{th: th, tr: tr, now: time.Now}
	u.length.Selected = 1 // 25 minutes
	return u
}
```

`fish.Select` is the state of a drop-down list, `widget.Bool` of a
switch and `widget.Clickable` of a button. `tr` translates the words;
it comes in step 5.

`Layout` draws the window. It first handles what the user did since the
last frame, then lays out the widgets in a column:

```go
func (u *UI) Layout(gtx layout.Context) layout.Dimensions {
	u.update(gtx)
	th, tr := u.th, u.tr

	var options []string
	for _, m := range lengths {
		options = append(options, tr.N("%d minute", "%d minutes", m))
	}
	label := tr.T("Start")
	if u.running {
		label = tr.T("Stop")
	}
	return layout.UniformInset(fish.S6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return fish.Column(gtx, fish.S4,
			fish.Text(th, fish.Display, u.clock()).Layout,
			fish.SelectField(th, &u.length, tr.T("Length"), options...).Layout,
			fish.Switch(th, &u.dark, tr.T("Dark mode")).Layout,
			fish.Button(th, &u.start, label).Layout,
		)
	})
}
```

`fish.S6` and `fish.S4` are spacing steps of the theme (24 and 16 dp);
`fish.Display` is the largest step of its type scale. Every widget takes
the theme first, so colors, sizes, focus rings and the dark scheme come
from one place.

`update` reacts to clicks and keeps the clock moving. Gio draws only when
something changes, so while the timer runs it asks for another frame a
second later:

```go
func (u *UI) update(gtx layout.Context) {
	if u.dark.Update(gtx) {
		u.th.SetDark(u.dark.Value)
	}
	if u.start.Clicked(gtx) {
		u.running = !u.running
		u.ends = u.now().Add(time.Duration(lengths[u.length.Selected]) * time.Minute)
	}
	if u.running {
		if !u.now().Before(u.ends) {
			u.running = false
			if u.done != nil {
				u.done()
			}
		} else {
			// Draw again in a second, to show the new time.
			gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(time.Second)})
		}
	}
}

// clock is the time left, as minutes and seconds.
func (u *UI) clock() string {
	left := time.Duration(lengths[u.length.Selected]) * time.Minute
	if u.running {
		left = u.ends.Sub(u.now()).Round(time.Second)
	}
	return fmt.Sprintf("%02d:%02d", int(left.Minutes()), int(left.Seconds())%60)
}
```

## 4. The window

Make `main.go`. Gio wants the main goroutine for itself (`app.Main`), so
the window runs in its own goroutine:

```go
//go:embed locales/*.po
var locales embed.FS

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Focus timer"), app.Size(unit.Dp(420), unit.Dp(520)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}
```

`run` sets up the words and the theme, then answers the window's events
until it closes. `th.Root` paints the background and gives Fish's
widgets what they share, such as dialogs and focus:

```go
func run(w *app.Window) error {
	tr := i18n.NewBundle("en")
	tr.LoadFS(locales, "locales")
	lang := tr.SetLanguage(fishapp.Languages()...)
	th := fish.NewTheme()
	th.Strings = tr.FishStrings()
	// Chinese, Japanese and Korean need one of the system's fonts.
	if path := fonts.ForLanguage(lang); path != "" {
		if faces, err := fonts.LoadOne(path, "Fallback"); err == nil {
			th.AddFallbackFonts(faces...)
		}
	}

	u := newUI(th, tr)
	u.done = func() {
		fishapp.Notify("Focus timer", tr.T("Focus timer"), tr.T("Time for a break."))
	}

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, u.Layout)
			e.Frame(gtx.Ops)
		}
	}
}
```

`fishapp.Languages` is the user's list of languages from the system
(Windows, macOS, or `LANGUAGE` and `LANG` on Linux); `SetLanguage` picks
the first one the program has and returns it. `fishapp.Notify` shows a
desktop notification when the time is up.

The `go:embed` line needs at least one PO file, so the program builds
after the next step.

## 5. Translate it

`fish i18n` finds the words passed to `T`, `N` and the other calls of a
bundle and writes them to `locales/messages.pot`; `new` starts a
language from it:

```sh
fish i18n extract
fish i18n new zh-TW
```

Open `locales/zh-TW.po` in any text editor or in a translation tool such
as Poedit, and fill in each `msgstr`:

```po
msgid "Start"
msgstr "開始"

msgid "%d minute"
msgid_plural "%d minutes"
msgstr[0] "%d 分鐘"
```

Chinese has one plural form, English two; the PO file's `Plural-Forms`
line tells Fish which form goes with which number. `fish i18n check`
counts what is translated and finds mistakes such as a dropped `%d`.
Now run the program, in English and in Chinese:

```sh
fish run
LANGUAGE=zh_TW fish run      # on Linux; on Windows and macOS, the system's language
```

When you change the words later, `fish i18n update` adds the new ones to
every PO file. More in the [translation guide](i18n.md).

## 6. Test it without a window

`ui_test.go` drives the window's content directly: it sets its own
clock, clicks Start and lays out frames, with no window and no display:

```go
func TestTimer(t *testing.T) {
	u := newUI(fish.NewTheme(), i18n.NewBundle("en"))
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	u.now = func() time.Time { return now }
	finished := 0
	u.done = func() { finished++ }

	// frame lays out the window once, as the frame loop does, without
	// opening a window.
	frame := func() {
		gtx := layout.Context{
			Ops:         new(op.Ops),
			Constraints: layout.Exact(image.Pt(420, 520)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Now:         now,
		}
		u.Layout(gtx)
	}

	frame()
	if got := u.clock(); got != "25:00" {
		t.Fatalf("before the start the clock shows %s, want 25:00", got)
	}
	u.start.Click()
	frame()
	now = now.Add(10 * time.Minute)
	frame()
	if got := u.clock(); got != "15:00" {
		t.Errorf("after 10 minutes the clock shows %s, want 15:00", got)
	}
	now = now.Add(15 * time.Minute)
	frame()
	if finished != 1 || u.running {
		t.Errorf("after 25 minutes: finished %d times, running %v", finished, u.running)
	}
}
```

```sh
go test ./...
```

Projects from `fish new` also compare screenshots of the window, drawn
without a display, against ones you commit; see the
[cookbook](cookbook/README.md) for typing, focus and screenshots in
tests.

## 7. Name it and package it

`fish package` reads the program's name, identifier and version from
`fish.json` next to `go.mod`:

```json
{
  "name": "Focus timer",
  "id": "com.example.focustimer",
  "version": "0.1.0",
  "description": "A timer for focused work.",
  "icon": "icon.png",
  "categories": ["Utility"]
}
```

Put a square `icon.png` of at least 256×256 pixels beside it, then:

```sh
fish package -targets linux/amd64,windows/amd64
```

`dist/` now holds a `.deb`, a `.tar.gz` and an AppImage for Linux, a
setup program, a zip and a single `.exe` for Windows, and `SHA256SUMS`.
A Mac makes the macOS `.app` and `.dmg` (`-targets darwin/arm64`). The
files are unsigned until you set up certificates; the
[packaging guide](packaging.md) explains signing, notarizing and the
warnings unsigned files get.

## 8. Release it

A release is the installers of every platform, attached to a tag. The
simplest way is GitHub Actions, building each platform on its own runner.
Projects from `fish new` come with `.github/workflows/release.yml` for
this; copy it from a scratch project into yours:

```sh
fish new /tmp/scratch && cp -r /tmp/scratch/.github .
git tag v0.1.0 && git push origin v0.1.0
```

The workflow packages Windows, macOS and Linux, gathers the files into
one `SHA256SUMS`, and opens a draft release with all of them for you to
check and publish. It signs when the certificates are in the
repository's secrets, and with an update key it also signs the manifest
that lets installed copies update themselves (see
[packaging](packaging.md#updates)).

## Next

- [Theming](guide/theming.md): your own colors, density and fonts.
- The [cookbook](cookbook/README.md): navigation, forms, large tables, live charts.
- [Desktop integration](desktop-integration.md): tray icon, one running copy, starting at login.
- The [gallery](https://github.com/Poseidoncode/fish/tree/main/cmd/gallery): every widget, to try.
