# RFC: optional web view and media modules (plan M13)

- Status: Proposed. No code yet; a maintainer accepts or declines the
  direction before any is written.
- Date: 2026-12-28
- Author: Fish contributors
- Issue: to be opened
- Stability if accepted: Experimental, each as a module of its own

## Problem

Plan M13 asks for optional modules for a web view and for multimedia.
Programs ask for them in two shapes: showing web content inside a Fish
window (a help page, a sign-in page, a rich preview), and playing sound
or video (an alarm tone, a notification sound, a training video in a
kiosk). Fish has neither, and both need platform code that Fish's own
packages keep out of (ADR-001: Fish depends on Gio and `golang.org/x`
only).

## Goals and non-goals

Goals:

- Each lives in a module of its own (`fish/webview`, `fish/media`), so
  programs that don't use them don't pull in their platform code, cgo
  or licences.
- Each follows Fish's component rules: a state value and a style, a
  screen reader name, keyboard focus moving in and out of it, dark mode
  where the content allows.
- Each says clearly, per platform, what works.

Non-goals: a browser engine of our own, video editing, recording.

## Proposal

### Web view

Wrap an existing Gio web view rather than writing one. The candidate is
the `webviewer` package of gio-plugins
(https://pkg.go.dev/github.com/gioui-plugins/gio-plugins), which embeds
the platform's own engine. Before accepting this RFC, check: its licence
(pkg.go.dev shows it as unknown as of 2026-12-28), which platforms it
supports, whether it works with Gio v0.10.3 and the fork, and how it
handles focus and screen readers. If it falls short, the fallback is to
open the page in the system browser (Fish already does this for links)
and offer no embedded view.

Shape of the API, if the wrapper works:

```
type WebView struct{ /* state */ }
func (v *WebView) Navigate(url string)
func (v *WebView) URL() string
func View(th *fish.Theme, v *WebView, name string) ViewStyle
```

### Media

Start with sound, which most programs ask for, and leave video for
later. Play short sounds (WAV, Ogg Vorbis, MP3) through an existing Go
audio library, chosen after checking its licence, its cgo needs per
platform, and that it runs on the six platforms Fish builds for.
`fish/media` would offer `Play(ctx, r io.Reader) error` and a `Player`
with Pause, Seek and a volume, plus a `PlayerBar` component (play,
pause, a seek slider with its value read by screen readers).

Video needs a decoder per platform or a large C library; it waits for a
program that needs it and someone to keep it working.

## Alternatives

- Doing nothing, and pointing programs at the libraries directly. That
  is what happens today; the modules add a Fish look, keyboard and
  screen reader support, and tests.
- Putting either inside the `fish` module: rejected, it would bring
  platform code and cgo to every Fish program.

## Compatibility and cost

None for existing programs: new modules. Each gets its own
`internal/depcheck` rules, its own entry in the component catalog
(docs/catalog.md), and its own line in the support policy.

## Testing

The state and style with fishtest (focus, names, the player bar's
keys); the platform parts by hand on each platform, written in
docs/support.md, since CI machines have no sound device and only some
have a web engine.

## Open questions

- Who maintains each module? Both depend on platform code that changes
  with each OS release; the plan's gate G3 (more maintainers) matters
  most here.
- Licences of the candidate libraries.
