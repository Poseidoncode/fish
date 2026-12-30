# Quick start

From an installed Go to a running Fish window in a few minutes.
[中文版](quickstart.zh-TW.md)

## 1. Install Go and the system packages

Fish needs Go 1.25 or newer: <https://go.dev/dl/>.

- **Windows:** nothing else.
- **macOS:** the Xcode command line tools (`xcode-select --install`).
- **Linux:** a C compiler and Gio's libraries. On Debian and Ubuntu:

  ```sh
  sudo apt install gcc pkg-config libwayland-dev libx11-dev libx11-xcb-dev \
    libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev libffi-dev \
    libxcursor-dev libvulkan-dev
  ```

## 2. Install the fish command

```sh
go install github.com/Poseidoncode/fish/cmd/fish@latest
fish doctor
```

`fish doctor` checks Go, the C compiler and the libraries, and prints the
install command for anything missing (Debian, Ubuntu, Fedora, Arch). If
your shell can't find `fish`, add Go's bin folder to `PATH`: it is
`$(go env GOPATH)/bin`. (The Fish shell is a different program with the
same name; if you use it, run `go run github.com/Poseidoncode/fish/cmd/fish@latest`
instead, or install with `go build -o fishui`.)

## 3. Create a project

```sh
fish new plant-monitor
cd plant-monitor
fish run
```

`fish new` has three templates; pick one with `-template`:

| Template | What you get |
| --- | --- |
| `monitor` (the default) | A monitoring console: three gauges with warning zones, a live chart with an alarm line, an alarm list that the operator acknowledges, a tray icon and a notification for each alarm. |
| `table` | A data tool: 50,000 rows to search, sort and filter by category, a detail pane, CSV export through the system's save dialog. |
| `settings` | A settings window: sections in a sidebar, validated fields, dark mode and accent color, saved as JSON in the user's configuration folder. |

Every project has the same shape:

```
plant-monitor/
  main.go                      opens the window
  internal/ui/ui.go            the window itself
  internal/ui/*_test.go        clicks, typing and screenshots, without a display
  fish.json                    name, identifier, version and icon, for packaging
  icon.png                     replace it with your own
  .github/workflows/ci.yml     tests on Linux, a Windows build
```

## 4. Change it and see the change

```sh
fish run -watch
```

`-watch` rebuilds and restarts the program each time you save a `.go`,
`.json` or image file. A build error keeps the running program and prints
the error.

## 5. Test it

```sh
go test ./...
```

The window's tests run without opening a window. The screenshot test
records `internal/ui/testdata/screen-light.png` and `screen-dark.png` the
first time; commit them, and later runs compare against them. On Linux
without a display (a CI server, a container), set
`EGL_PLATFORM=surfaceless`. After an intended change to the look:

```sh
go test ./internal/ui -run Screens -update
```

## 6. Build for other platforms

```sh
fish build -targets all
```

The binaries go to `dist/`. Windows builds from any machine. Gio needs
cgo for Linux and macOS, so `fish build` skips the platforms this
machine can't build and says why: macOS needs a Mac, and Linux for
another processor needs a C cross compiler (`CC_linux_arm64=...`), unless
the project uses Fish's Gio fork, which builds Linux without cgo.

## Next

- [Translations](i18n.md): the project's words are in `locales/*.po`;
  `fish i18n update` after a change, `fish i18n new fr` for another
  language.
- The [cookbook](cookbook/README.md): eight small programs for common jobs.
- The gallery: `go run github.com/Poseidoncode/fish/cmd/gallery@latest`.
- [Theming](guide/theming.md).
