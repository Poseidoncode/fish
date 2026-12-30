# Support policy

What Fish promises, and for how long. [中文版](support-policy.zh-TW.md)
These are commitments we can keep with today's people; they grow as the
project does (docs/governance.md).

## Versions

Fish follows [semantic versioning](https://semver.org/). Each module has
its own version:

| Module | Import path | Status |
| --- | --- | --- |
| Fish | `github.com/Poseidoncode/fish` (packages `fish`, `fish/files`, `fish/fonts`, `controls`, `canvas`, `dock`, `i18n`, `fishtest`, `data`, `printing`, `richedit`) | v1; `i18n`, `fishtest`, `data`, `printing`, `richedit` and `fish.TreeTable` are Experimental |
| Charts | `github.com/Poseidoncode/fish/charts` | v0, Experimental |
| Raster | `github.com/Poseidoncode/fish/raster` | v0, Experimental |
| The fish command | `github.com/Poseidoncode/fish/cmd/fish` | v0 |
| Desktop integration and updates | `github.com/Poseidoncode/fish/fishapp` | v0, Experimental |
| Fish Studio | `github.com/Poseidoncode/fish/studio` | v0, Experimental; the code it writes may change |

### Stable and Experimental

- **Stable** names (in v1 modules, not marked Experimental) don't change
  incompatibly within a major version. A program that builds with
  v1.x builds with every later v1.y.
- **Experimental** names say so in their doc comment, and whole packages
  are Experimental when their package documentation says so. They may
  change in any minor release; the CHANGELOG says how to adapt.
- v0 modules are Experimental throughout.

What we may still change in a minor release: fixing a bug, even if a
program relied on it; looks (colors, spacing, animation), which programs
should not test pixel for pixel against Fish's own rendering; adding
methods to interfaces that only Fish implements; and behavior that was
documented as unspecified.

### Deprecation

A Stable name that we want to remove is first marked
`// Deprecated: use X instead.` and keeps working for **at least two
minor releases**. It is removed only in the next major version. The
CHANGELOG lists every deprecation with its replacement.

## Which releases get fixes

| Release | Bug fixes | Security fixes |
| --- | --- | --- |
| Newest minor (say 1.3.x) | Yes | Yes |
| The one before (1.2.x) | No | Yes, for 6 months after 1.3.0 |
| Older | No | No |

Fixes come as patch releases (1.3.1). There is no long-term support
release yet; a yearly LTS line is planned once the project has stable
funding and more maintainers (gate G3 of the long-term plan). The
proposal is in [docs/lts.md](lts.md).

## Go

Fish supports the two newest major Go releases, as Go itself does. When a
new Go comes out, the oldest of the three may be dropped in Fish's next
minor release, never in a patch release. `go.mod` states the oldest Go
that works, and CI tests the newest and the oldest.

## Loaves

Fish is built on Loaves (`github.com/Poseidoncode/loaves`), a fork of Gio
maintained with Fish: every Fish release works with the Loaves version in
its `go.mod`, and CI tests it. Changes from new Gio releases are brought
into Loaves when they are worth it, and Fish moves to the Loaves release
that has them in its next minor release.

## Platforms

| Tier | Platforms | What it means |
| --- | --- | --- |
| 1 | Windows 10 and 11 (amd64, arm64), macOS 13 or newer (arm64, amd64), Linux with X11 or Wayland (amd64, arm64) | Tested in CI on every change; bugs block a release. |
| 2 | Android 10 or newer, iOS 15 or newer, WebAssembly in current browsers | Built in CI; tried by hand before releases. Bugs are fixed, but don't block a release. |
| 3 | FreeBSD, OpenBSD, other Linux processors | Expected to work where Gio does; not tested. Fixes welcome. |

docs/support.md has the details per platform: input methods, screen
readers, pens and what was tried on real devices.

## Response times

| | Target |
| --- | --- |
| First reply to an issue or pull request | 7 days |
| First reply to a security report | 7 days (see SECURITY.md) |
| Fix for a security problem | 90 days, sooner when severe |

These are targets for a project run by volunteers, not contractual terms.
