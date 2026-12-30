# Long-term support releases

- Status: **proposed** (plan M13). Nothing here is promised until the
  maintainers accept it and name the first LTS release; until then the
  [support policy](support-policy.md) applies as it stands.
  [中文版](lts.zh-TW.md)

Teams that ship a Fish program for years, on machines in factories or
hospitals, can't move to a new minor release every few months. A
long-term support (LTS) release gives them one line of patch releases to
stay on.

## The proposal

| | |
| --- | --- |
| How often | One LTS a year: the maintainers pick a minor release, for example the first one each spring, and mark it LTS when it ships. |
| How long | Bug fixes for 12 months, security fixes for 24 months from its release. |
| What gets in | Fixes for crashes, wrong results, security problems, and breakage from a new Go, Gio patch release or operating system update. No new features, no look changes, no new API. |
| Which modules | The `fish` module (Stable packages), the fish command and its templates. Experimental packages and v0 modules get security fixes only. |
| Gio | An LTS line stays on its Gio minor version; it takes Gio patch releases for security and crashes. The fork's matching branch gets the same fixes. |
| Go | It keeps building with the Go releases it supported at release and with each newer Go release during its support; a Go that breaks it is a reason for a patch release, not a dropped Go. |
| Platforms | Tier 1 platforms as at its release. |

Two LTS lines overlap for a year, so there is always time to move.

## How a line is made

1. When the chosen minor release is tagged (`v1.N.0`), branch
   `release-1.N` from the tag and push it. CI runs on every branch, so
   the line is tested from the first push.
2. A fix lands on main first, through a normal pull request. If it
   belongs on the LTS line, the pull request gets the label
   `backport-1.N`.
3. For a patch release, `tools/patch-release.sh v1.N.M v1.N.(M+1)
   <commits>` cherry-picks the fixes onto a branch from the last tag,
   adds the CHANGELOG entry, runs the tests and govulncheck, and tags.
   It pushes nothing and prints the commands to push.
4. The release notes start with the line "LTS: supported until
   <date>", and the support policy's table lists the line.

The plan counts M13 done when the first LTS is out and has had a patch
release while in support; both are releases only the maintainers can
make.

## Paid support

Not offered. Paid support needs a legal body to sign contracts (a
company or a fiscal host, see [governance](governance.md)), prices, and
people with time promised to it. When there is one, this page will say
what is offered and by whom; community support stays as it is.

## Open questions

- Which release is the first LTS?
- Are 12 and 24 months right for the people who asked, given today's
  number of maintainers?
