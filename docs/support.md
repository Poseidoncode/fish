# Platform and input method support

What has been checked, how, and when. Each minor release runs this list
again before it ships (plan v0.7). "Not run" means nobody has checked it
yet; it does not mean it fails.

Last update: 2026-12-28 (touch, embedded Linux and the real-device list, plan M12; screen readers, plan M7); platforms and input methods 2026-12-27, Fish v0.7 branch, stock Gio v0.10.3 and the Gio
fork v0.10.3-fish.1.

## How each column was checked

- **Automated:** `go test ./...` and the input method event tests
  (`fish/ime_test.go`), which play the events an input method sends
  (composition, replacement, Backspace, commit, focus loss) into
  `TextField`, multi-line `TextField`, `SearchBar`, `AutocompleteField` and
  `FormField`, and check the text and that the caret and composing text
  are reported where the field is on screen. They run on every CI job,
  so on every platform that CI tests.
- **Real input method, virtual display:** `tools/imecheck.sh` types
  through real IBus and Fcitx5 engines under Xvfb into `cmd/imecheck`, for
  stock Gio and the fork. It runs in the `ime` CI job.
- **Manual:** someone at the platform, following the input method steps
  below.

## Platforms

| Platform | Build | Automated tests | Real input method | Manual |
| --- | --- | --- | --- | --- |
| Linux X11 (amd64) | CI | Pass, stock and fork (Mesa, no display) | See the input method table | Not run |
| Linux Wayland | CI | Same code as X11 tests | Not run | Not run; native file dialogs need `xdg-desktop-portal` |
| Windows 11 | CI | Added to CI in v0.4 (`windows` job); first results come with the first push | Not run | Not run: Microsoft Bopomofo, Japanese IME, high DPI, NVDA |
| macOS | CI | Added to CI (`macos` job) | Not run | Not run: Zhuyin, Pinyin, Japanese, VoiceOver |
| Android | CI (arm64) | Build only; touch, Touch density and the soft keyboard request tested with played events (v1.2, plan M12) | Not run | Not run: gallery, Back key, touch (chart pan, pinch, long press), soft keyboard |
| iOS | CI (arm64) | Build only; same touch tests as Android | Not run | Not run: gallery, soft keyboard |
| Web (wasm) | CI | Build; `fishapp` dark mode test runs under Node (plan M12) | Not run | Not run: gallery, keyboard, paste |
| Embedded Linux (Wayland kiosk under cage) | CI (amd64, arm64) | `tools/kioskcheck.sh` passes, stock and fork: full screen, no title bar, headless output with software rendering (2026-12-28) | Not run | Not run: a real board, see below |

## Clipboard formats

Text, HTML and PNG (see `docs/desktop-integration.md`), checked 2026-12-31.

| Platform | Result |
| --- | --- |
| macOS (M1, macOS 27.3) | Pass: written as text, HTML and PNG and read back by `osascript`; read from `osascript`; a missing format reads as empty |
| Linux X11 (Xvfb, `xclip`, container, no cgo) | Pass in both directions, including a clipboard that answers every target with the one thing it holds |
| Linux X11 (Xvfb, `xclip`, container, cgo; Loaves v0.3.7) | Pass in both directions, with 1 MiB transfers in parts, checked 2027-01-01 |
| Linux Wayland (headless sway, `wl-clipboard`, container; Loaves v0.3.7) | Pass in both directions, with 1 MiB transfers, checked 2027-01-01 |
| Windows | Builds (amd64, arm64, 386); `HTML Format` header unit tested; not run |
| Web (headless Chrome 156, container; Loaves v0.3.7) | Pass in both directions: text, HTML, PNG and a custom type, checked 2027-01-01. Firefox and Safari: not run |
| Android, iOS | Text only |

## Colour emoji

macOS, 2026-12-31, with Apple Color Emoji, as a screenshot of `fish.Text`:
😀 and 🎉 draw in colour; ❤️ draws as the black text form and 👨‍👩‍👧 as a
placeholder (see the changelog). Other platforms and fonts: Not run.

## Input methods on Linux X11

Typed with `tools/imecheck.sh` on 2026-12-27 (Ubuntu 24.04 packages,
Xvfb). Each line types the keys shown into the field named and compares
the text that arrived.

| Input method | Keys | Stock Gio | Gio fork |
| --- | --- | --- | --- |
| IBus Chewing (Zhuyin), `TextField` | `s u 3 c l 3 Enter` → 你好 | Fails: raw keys arrive | Pass |
| IBus Chewing, multi-line `TextField` | same | Fails | Pass |
| IBus Chewing, `SearchBar` | same | Fails | Pass |
| IBus Chewing, `AutocompleteField` | same | Fails | Pass |
| IBus Chewing, Backspace inside the composition | `s u 3 c l 3 Backspace Enter` → 你 | — | Pass |
| Fcitx5 Chewing (Zhuyin), the four fields above | `s u 3 c l 3 Enter` → 你好 | Fails: raw keys arrive | Pass |
| Fcitx5 Chewing, Backspace inside the composition | → 你 | — | Pass |
| IBus Hangul | `Shift+Space g k s r m f Space` → 한글 | Fails | Pass |
| IBus Mozc (Japanese) | `n i h o n Space Enter` → 日本 | Not run | Not verified: Mozc stayed in direct input under Xvfb |
| Simplified Chinese Pinyin | — | Not run | Not run |
| Candidate window next to the caret | — | Not checked: Xvfb shows no candidate window | Not checked; the automated tests check that the caret and composing text are reported at the field |

Stock Gio v0.10.3 has no input method support on X11: keys reach the
field as typed. Linux users who type Chinese, Japanese or Korean need the
fork, or Wayland, which was not tested.

## Real devices (plan M12)

Plan M12 is done when this table has results from a real device on each
platform. Each line is one device; "Not run" means nobody has tried it.
Use the gallery (`gogio -target android ./cmd/gallery`, `gogio -target
ios ./cmd/gallery`) or, on embedded Linux, the kiosk recipe under cage
([Phones, tablets and embedded Linux](mobile.md)).

| Check | Android phone | Android tablet | iPhone | iPad | Embedded Linux board |
| --- | --- | --- | --- | --- | --- |
| Starts, draws, rotates without losing state | Not run | Not run | Not run | Not run | Not run |
| Taps hit buttons, rows, check boxes and switches the first time (Touch density) | Not run | Not run | Not run | Not run | Not run |
| Swipe scrolls lists and tables without clicking the row under the finger; fling slows down | Not run | Not run | Not run | Not run | Not run |
| A tap in a text field opens the soft keyboard; the field stays visible above it; Back or Done closes it | Not run | Not run | Not run | — | Not run (on-screen keyboard, if any) |
| Input methods: Zhuyin, Pinyin, Japanese, Korean in the soft keyboard | Not run | Not run | Not run | Not run | — |
| Dark mode: the app follows the system setting (`fishapp` returns ErrUnsupported on Android and iOS for now; check the app's own setting) | Not run | Not run | Not run | Not run | — |
| Safe areas: nothing under the notch, the status bar or the home indicator | Not run | Not run | Not run | Not run | — |
| Chart gestures: pan, pinch, long press, double tap | Not run | Not run | Not run | Not run | Not run |
| Screen reader: TalkBack, VoiceOver | Not run | Not run | Not run (no bridge) | Not run (no bridge) | — |
| Full screen at boot under cage from a systemd service, GPU rendering, touch screen | — | — | — | — | Not run |
| Frame time while scrolling the gallery's Data page (`FISH_PERF=1`) | Not run | Not run | Not run | Not run | Not run |

Write the device, the system version, the Fish and Gio versions and the
date next to each result.

## Manual input method steps

At each platform, in `TextField`, `SearchBar`, `AutocompleteField` and a
multi-line field (`go run ./cmd/gallery`, Forms and Pickers pages):

1. Type a word that needs composition; check the underline under the
   composing text.
2. Check that the candidate window sits next to the caret, also after
   scrolling the page.
3. Pick a candidate; check the text.
4. Press Backspace while composing; only the composing text changes.
5. While composing, click another field, or press Tab or Escape; nothing
   is lost or doubled.

Languages: Traditional Chinese Zhuyin, Simplified Chinese Pinyin,
Japanese and Korean.

## Screen readers (v1.5, plan M7)

Fish gives every control a role and a name, and charts a summary. The
`gallery` tests `TestEveryControlHasAName` and `TestFocusFollowsReadingOrder`
check every page, and `charts` has `TestScreenReaderSummary`. Stock Gio
hands this tree to the operating system only on Android. Fish's Gio fork,
branch `a11y-desktop` (on `release-fish.2`), adds bridges for the desktop
(plan M7, ADR-005): AT-SPI on Linux, UI Automation on Windows and
NSAccessibility on macOS. They need no build tag except on macOS, and
cost nothing until a screen reader listens.

| Platform | Screen reader | With stock Gio | With the fork's `a11y-desktop` |
| --- | --- | --- | --- |
| Linux (X11, Xvfb) | Orca 46 | Nothing inside the window | **Tried, 2026-12-28.** Orca reads the gallery's navigation buttons, the accent swatches as radio buttons with their state, text fields by their labels, check boxes and switches with their state, sliders with their name and value as it changes, table headers and rows, and a chart's name and summary in flat review. Tab moves in reading order and Orca follows it. |
| Windows | Narrator, NVDA | Nothing inside the window | Cross-compiled for amd64, arm64 and 386. Under Wine 9, Wine's UI Automation client walks the gallery's tree with the right names and control types. Not run: Narrator and NVDA on a real PC, the focus and its events, Invoke and Toggle (Wine doesn't implement them). Pointing at an element falls back to the window. |
| macOS | VoiceOver | Nothing inside the window | **Builds, 2026-12-31** (Apple M1, macOS 27.3, Go 1.27.3): `go build`, `go vet` and `go test ./app/` pass with `-tags gioa11ymac`, and the gallery links and starts with it. Not run: reading the window's tree through the Accessibility API or VoiceOver (the terminal needs the Accessibility permission first). Build with `-tags gioa11ymac`. |
| Android | TalkBack | Not run; Gio passes the tree on | Same as stock |
| iOS, Web | VoiceOver, browser readers | No bridge | No bridge |

How the Linux check was made, so anyone can repeat it:
`tools/orcacheck.sh` starts a session D-Bus with `at-spi2-core`, sets
`org.a11y.Status.IsEnabled`, runs the program (here the gallery built
against the fork) and Orca 46 with `--debug-file`, sends keys with
`xdotool`, and prints Orca's `SPEECH OUTPUT` lines, which are what Orca
said.
`LOAVES_ACCESSIBILITY=1` turns the bridge on without a screen reader, for
tools such as Accerciser.

To check on Windows: build the gallery, start Narrator (Ctrl+Win+Enter) or
NVDA, Tab through the Forms and Data pages, and check that each control
is announced with its name, role and state, that Space or Enter on a
button works through the screen reader's own command (Narrator: Caps
Lock+Enter), and that a slider's value is read as it changes. On macOS
the same with VoiceOver (Cmd+F5) and a gallery built with `-tags
gioa11ymac`. Write the results in this table.

To check TalkBack: build the gallery for Android (Gio's `gogio` tool
doesn't work with Loaves yet), turn on TalkBack, swipe through the Forms and Data pages,
and check that each control is announced with its name and role, the
split divider with its percentage, and a chart with its summary.

## Pens (v1.8, v1.15)

`canvas` reads pressure, tilt, twist and the eraser end from Loaves.
Gio delivers pens as mouse or touch input at full pressure.

| Platform | Fork's pen support | Checked |
| --- | --- | --- |
| Windows 10 and 11 (Windows Ink: Wacom, Surface, XP-Pen and others with Windows Ink on) | Pressure, tilt, twist, barrel button, eraser; readings between messages; positions with fractions of a pixel | Cross-compiled only; needs a pen |
| Android | Pressure, tilt from AXIS_TILT and the orientation, eraser tool, barrel button, hover | Not compiled here (no NDK); needs a device |
| Linux Wayland (branch `pen-more`) | Pressure, tilt, rotation, eraser tool, barrel button, through the tablet protocol | Compiled; needs a compositor with tablet support and a pen |
| Linux X11 (branch `pen-more`) | Pressure, tilt, barrel button, eraser devices, positions with fractions of a pixel, through XInput 2.2 (programs link libXi) | Compiled and run with a mouse; needs a pen |
| macOS (branch `pen-more`) | Pressure, tilt, rotation, eraser end, barrel button | Not compiled here (no Mac); needs a tablet |
| iOS (branch `pen-more`) | Apple Pencil force, and tilt from its altitude and azimuth | Not compiled here (no Mac); needs an iPad |
| Web | None yet: pens arrive as the mouse or touch | — |

To check on Windows: `go run ./examples/paint`; the status bar shows the
pen's pressure, and a light stroke should be thin with "Pen pressure
sets the size" on. Turn the pen over to erase.

## Known limits

- Stock Gio has no input method support on Linux X11 (above).
- With stock Gio, screen readers hear Fish only on Android; the desktop
  bridges are in Fish's Gio fork, branch `a11y-desktop` (above, and
  ADR-005).
- Popups decide whether to flip from where the pointer was when they
  opened, so a popup opened from the keyboard keeps its default side.
- Under cage, stock Gio v0.10.3 panics if the app also asks for
  `app.Fullscreen`; leave it out, or use the fork's
  `wayland-fullscreen-size` branch ([mobile.md](mobile.md)).
- Gio can't draw straight to the screen through DRM/KMS; embedded Linux
  needs a Wayland compositor such as cage.
- Charts' touch gestures (pan, pinch zoom, long press for the tooltip,
  double tap) have automated tests since v1.2 but have not been tried on a
  phone or a touch screen yet.
