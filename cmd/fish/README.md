# The fish command

`fish` creates, runs and builds Fish programs. It lives in its own module
(`github.com/Poseidoncode/fish/cmd/fish`), so programs made with Fish
don't depend on it, and it needs nothing but the go command.

```sh
go install github.com/Poseidoncode/fish/cmd/fish@latest
```

| Command | What it does |
| --- | --- |
| `fish new [-template monitor\|table\|settings] <dir>` | Creates a project. `-module`, `-title` and `-id` set the module path, the window title and the application identifier; `-fish <checkout>` uses a local Fish; `-gio <dir or module@version>` replaces Gio, such as with Fish's fork. `-list` lists the templates. |
| `fish run [-watch] [dir] [-- args]` | Builds and starts the program. With `-watch` it rebuilds and restarts on every saved change; a failed build keeps the running program. |
| `fish build [-targets all\|goos/goarch,...] [dir]` | Builds into `dist/`, with `-trimpath`, stripped symbols, `-H windowsgui` on Windows and `main.version` from `fish.json`. Platforms this machine can't build are skipped with the reason; `-n` only prints the plan. |
| `fish package [-targets ...] [-formats ...] [-update-url URL -update-key file] [dir]` | Makes installers into `dist/`: Windows setup, zip and `.exe`; macOS `.app` zip and `.dmg`; Linux `.deb`, `.tar.gz` and AppImage; `SHA256SUMS`; a signed `update.json`. Signs when the settings in [docs/packaging.md](../../docs/packaging.md) are set. |
| `fish keygen [-o file]` | Makes the Ed25519 key pair for update manifests. |
| `fish i18n extract\|update\|new LANG\|check` | Collects the words passed to `T`, `Tf`, `C`, `N`, `CN` and `Mark` into `locales/messages.pot`, merges them into the PO files, starts a language and checks translations ([docs/i18n.md](../../docs/i18n.md)). |
| `fish manifest -key file <folder>` | Signs one `update.json` for the installable files gathered in a folder. |
| `fish doctor` | Checks Go, the C compiler and Gio's system packages, and prints the install command for what is missing. |
| `fish version` | Prints the command's version and the Fish release that new projects use. |

The templates are in [templates](templates); `fish_test.go` makes a
project from each, then vets, builds and tests it against the screenshots
in [testdata/golden](testdata/golden). See [the quick start](../../docs/quickstart.md).
