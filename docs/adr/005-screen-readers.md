# ADR-005: screen readers beyond Android

- Status: accepted (option 1), 2026-12-28; superseded by plan M7 (option 3), 2026-12-28
- Date: 2026-12-28

## Context

v1.5 set out to check Fish with Narrator, VoiceOver and TalkBack. Fish's
side was audited first and fixed:

- Every control on every gallery page has a name
  (`gallery/a11y_test.go`). Missing names were found and added: text
  fields without a label used nothing (now the placeholder), icon-only
  segments and the split button's menu chevron, switches drawn without a
  label (new `SwitchStyle.AccessibleName`), and the tree's expand
  buttons (new `Strings.Expand` and `Strings.Collapse`).
- Tab follows reading order on every page.
- Charts describe themselves: name, each line's latest value and range,
  and the X range, in the theme's language (`Chart.Label`,
  `Chart.Description` to replace it). The summary is rebuilt at most
  every two seconds, so live charts don't flood the reader.
- `SplitOf`'s divider is announced with its label and its position in
  percent.

Then the platforms: Gio v0.10.3, stock and Fish's fork, hands the
semantic tree to the operating system only on Android
(`app/os_android.go`). Windows has no UI Automation provider, macOS and
iOS no NSAccessibility or UIAccessibility bridge, Linux no AT-SPI, and
the web no ARIA mirror. On those platforms a screen reader sees one empty
window, whatever Fish does.

## Options

1. **Document it and wait for Gio.** Fish keeps its semantic tree right,
   tests it, and says plainly in support.md and the README that screen
   readers work on Android only. Costs nothing; leaves desktop users who
   need a screen reader without one.
2. **Ask upstream first.** Open a Gio issue or mailing list thread with
   the findings and offer help, so a bridge lands where every Gio program
   gets it. Slow and out of Fish's hands.
3. **Write a bridge in the fork, Windows first.** A UI Automation
   provider that serves Gio's semantic tree (names, roles, states,
   focus, bounds) covers Narrator and NVDA. It is a large piece of
   platform code (COM, threading with the window's loop) that the fork
   would carry, against the rule that the stock Gio baseline stays the
   reference (ADR-001); stock users would still get nothing.

## Recommendation

Option 1 now, with option 2 in parallel: it keeps Fish's rules, and the
work of v1.5 (names, order, summaries, tests) is exactly what a bridge
needs. Start option 3 only if a user who needs Windows screen readers
asks for it, and then as a separate, optional part of the fork.

## Decision

The maintainer chose the recommendation on 2026-12-28: document it and
wait for Gio (option 1). The README (English and Chinese),
docs/support.md and the release notes say that screen readers read Fish
windows on Android only. No bridge is written in the fork for now.
Asking upstream (option 2) stays open, as the maintainer's step; option 3
waits for a user who needs it.

## Still to run

TalkBack on an Android device (support.md has the steps). Narrator and
VoiceOver results only make sense once a bridge exists.

## Update, 2026-12-28: the long-term plan

The maintainer's long-term plan (milestone M7) asks for the bridges in the
fork, so option 3 is now under way for every desktop at once, on the fork
branch `a11y-desktop`: AT-SPI for Linux, UI Automation for Windows and
NSAccessibility for macOS (behind the `gioa11ymac` tag until it has been
tried on a Mac). They are platform code that only the fork carries, as
this ADR foresaw; stock Gio still reads nothing on the desktop, and
offering the bridges upstream (option 2) stays the maintainer's step.
docs/support.md has what was tried and how.
