# Contributing to Fish

Thank you for helping. Issues, pull requests and discussions are welcome
in English or Chinese. [中文版](CONTRIBUTING.zh-TW.md)

## Before you start

- **Bugs and small fixes:** open a pull request directly, or an issue
  first if you're unsure it's a bug.
- **New public API** (a new exported name in a Stable package, or a new
  package): open an RFC first, as [docs/rfc/README.md](docs/rfc/README.md)
  describes. Experimental packages may take smaller additions without one;
  ask in the issue.
- **Large changes to the toolkit's behavior** belong in Loaves
  (`github.com/Poseidoncode/loaves`); see ADR-001.
- Look for issues labeled `good first issue` if you want a place to begin.

We aim to reply to every issue and pull request within 7 days. If a week
passes in silence, a polite ping is welcome.

## Developer Certificate of Origin

Fish uses the [Developer Certificate of Origin](https://developercertificate.org/)
(DCO), as Gio does, instead of a contributor license agreement. Sign off
every commit:

```sh
git commit -s -m "fish: fix the focus ring of disabled buttons"
```

This adds `Signed-off-by: Your Name <you@example.com>`, saying that you
wrote the change or have the right to submit it under Fish's license
(Apache 2.0). Use your real name or the name you're known by. A check on
pull requests from forks fails if a commit has no sign-off; fix it with
`git rebase --signoff main` and push again.

## Working on Fish

You need Go 1.25 or newer, and on Linux Gio's system packages
(`go run ./cmd/fish doctor` lists them).

```sh
go test ./...                                   # every module in the workspace
EGL_PLATFORM=surfaceless go test ./...          # Linux without a display: draws the screenshots too
go test ./gallery -run Golden -update           # after an intended visual change
go run ./cmd/gallery                            # look at every component
```

Fish is built on Loaves. To try it with a local checkout of Loaves:

```sh
go work edit -replace github.com/Poseidoncode/loaves=../loaves
go test ./...
go work edit -dropreplace github.com/Poseidoncode/loaves   # don't commit the replacement
```

Rules the tests enforce:

- Import rules per package (`internal/depcheck`, ADR-001): a library
  package may not import programs, examples or anything platform-specific.
- No allocations in steady frames for the widgets that promise it
  (`fish/allocs_test.go`).
- Every control has an accessible name, and Tab follows reading order
  (`gallery`).
- Screenshots of the gallery, the cookbook and the templates match
  `testdata`.

Style: `gofmt`, `go vet` and `staticcheck` clean. Doc comments are full
sentences that say what a name does for the caller. Commit messages start
with the package (`charts: keep the view when data is replaced`) and say
why in the body.

## Pull requests

- One topic per pull request; keep refactoring apart from behavior changes.
- Add a line under "Unreleased" in CHANGELOG.md if users will notice.
- Screenshots in the description help for visual changes.
- A maintainer reviews; two approvals are needed once there are three or
  more maintainers (docs/governance.md).

## Reporting security problems

Never in a public issue. See [SECURITY.md](SECURITY.md).

## Conduct

Everyone taking part follows the [code of conduct](CODE_OF_CONDUCT.md).
