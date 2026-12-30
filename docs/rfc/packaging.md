# RFC: packaging, signing and updates

- Status: Accepted as Experimental (long-term plan, M2)
- Date: 2026-12-28
- Stability: the `fish package` command and the `fishapp/update`
  package are v0 and may change in any minor release.

## Problem

A Go developer can build a Fish program for every desktop, but getting it
to users is a separate project per platform: icons in three formats, a
Windows installer, an application bundle and its signature for macOS,
Linux packages, and an update mechanism. Packaging is the second most
common complaint in the pain-point research, and Wails v3 does all of it.

## Goals

- One command, `fish package`, makes what users install on Windows,
  macOS and Linux from `fish.json`, one PNG and the program.
- No second toolchain: Go, plus the platform's own signing tools only when
  signing.
- Signing is optional, and with the same command when it is set up.
- Updates that can't be hijacked by whoever controls the download server.

## Decisions

### Windows installer: a per-user installer written in Go

| Option | For | Against |
| --- | --- | --- |
| MSI (WiX) | Standard; Group Policy deployment | WiX needs Windows and .NET; `wixl` on Linux covers little; admin rights for per-machine installs |
| NSIS | Small, scriptable, runs on Linux (`makensis`) | A second language and tool to install; per-user installs need care |
| MSIX | Modern, clean uninstall, auto-update | Needs a trusted certificate even for testing; sandbox surprises; Windows 10 1809 or later |
| **A Go installer** | Built by `go build` from any OS; no extra tool; same signing as the program | We maintain it; no Group Policy deployment |

`fish package` builds a small Go program (`cmd/fish/setup/setup.go.txt`)
that embeds a zip of the files. It installs for the current user under
`%LOCALAPPDATA%\Programs\<Name>` without administrator rights (as VS Code
and Discord do), adds a Start menu shortcut, an entry in Settings → Apps
(the `Uninstall` key under `HKCU`), file associations, and copies itself
as `uninstall.exe`. `/S` installs silently and `/D=<dir>` chooses the
folder, as in NSIS. Organizations that need MSI for deployment can wrap
the portable zip; an MSI output can come later if users ask.

Tried under Wine: silent install, the registry entries, the files, and
uninstalling. Not tried: the Start menu shortcut (it uses Windows
PowerShell, which Wine lacks) and the program's window (Gio's Direct3D
window didn't open under Wine here).

### Icons and version information without a resource compiler

`fish package` writes the Windows resources (icon, version, manifest with
per-monitor DPI awareness and common controls 6) as a COFF `.syso` file
that `go build` links, for amd64, arm64 and 386. The `.ico`, `.icns` and
hicolor PNGs come from one PNG, scaled by area averaging.

### macOS

An `.app` bundle with `Info.plist` (including document types), the
`.icns` and the program; two architectures become one universal binary
(written in Go, as `lipo` would). A zip of the bundle is always made;
a `.dmg` on a Mac with `hdiutil`.

Signing and notarization: on a Mac with `codesign` and `notarytool`
(`FISH_MACOS_IDENTITY`, `FISH_NOTARY_PROFILE`). From Linux or Windows
with [rcodesign](https://github.com/indygreg/apple-platform-rs)
(`FISH_MACOS_P12`, `FISH_NOTARY_API_KEY`). The Gio program itself must
still be compiled on a Mac, since it needs cgo and Apple's SDK; so in
practice a macOS CI runner builds, signs and notarizes. **Not verified:**
neither path has run, since there was no Mac and no Apple certificate
here.

### Linux

- `.deb`, written in Go (an `ar` archive of two tar files), with the
  launcher, hicolor icons, AppStream metadata and MIME types; it depends
  on the libraries Gio loads. Installed, started and removed with dpkg on
  Ubuntu 24.04 here.
- `.tar.gz` with the same tree.
- AppImage: the AppDir is written in Go; `mksquashfs` makes the image and
  the type 2 runtime (downloaded once, or `$FISH_APPIMAGE_RUNTIME`) runs
  it. Started here with `APPIMAGE_EXTRACT_AND_RUN=1`; FUSE was not tried.
  AppImages can update themselves, so they are what the updater uses on
  Linux; `.deb` installs are left to the package manager.

### Windows signing

Authenticode with the certificate in `FISH_WINDOWS_PFX`: `signtool` on
Windows, `osslsigncode` elsewhere, SHA-256, timestamped. Tried here with a
self-signed certificate: the program, the zip's copy and the installer
verify with `osslsigncode verify`. Not tried: an EV or cloud certificate
(Azure Trusted Signing), which needs `signtool` on Windows; SmartScreen's
reputation can't be tested without a real certificate.

### Updates: a signed manifest

`update.json` holds the manifest as base64 bytes and an Ed25519 signature
of those bytes, so nothing is normalized before checking. The program
carries the public key (`fish keygen`), refuses manifests for another
program ID, versions that aren't newer, files whose size or SHA-256
differ, and zips whose names or links lead outside the bundle.

Installing: Windows renames the running `.exe` to `.old` and puts the new
one in its place (removed at the next start by `update.Cleanup`); Linux
and macOS rename over the file or swap the bundle folder. Tried here:
1.0.0 → 1.1.0 on Linux, and on Windows under Wine, through a local HTTP
server.

Not done: delta updates, staged rollouts, and an "expires" field against
an attacker replaying an old but valid manifest (the version check stops
downgrades, not a freeze at the current version). Worth adding once
there are users.

## Open questions

- Whether to offer MSIX for the Microsoft Store.
- Flatpak: a manifest is easy to write, but Flathub's review needs a
  person.
