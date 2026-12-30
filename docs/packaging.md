# Packaging, signing and updates

`fish package` turns a Fish program into what people install.
[中文版](packaging.zh-TW.md) · Design and what was tested: [RFC](rfc/packaging.md)

```sh
fish package                                   # for this machine
fish package -targets windows/amd64,linux/amd64
fish package -targets all                      # everything this machine can build
```

It reads `fish.json`:

```json
{
  "name": "Plant Monitor",
  "id": "com.example.plantmonitor",
  "version": "1.2.0",
  "description": "Watches the plant's temperatures and alarms.",
  "icon": "icon.png",
  "publisher": "Example Ltd",
  "homepage": "https://example.com/plant-monitor",
  "categories": ["Utility"],
  "fileTypes": [{"extensions": [".plant"], "name": "Plant layout"}],
  "updateURL": "https://example.com/plant-monitor/update.json"
}
```

`icon.png` should be square, ideally 1024 × 1024. `fileTypes` registers
the program for those documents on every platform. On Windows and Linux
a double-clicked file arrives in `os.Args`; macOS sends it as an
`app.URLEvent` with a `file://` address, which Gio delivers through
`app.Events` (see [desktop integration](desktop-integration.md)).

## What you get

| Platform | Files in `dist/` | Notes |
| --- | --- | --- |
| Windows | `name-1.2.0-windows-amd64-setup.exe`, `.zip`, `.exe` | The installer needs no administrator rights: it installs under `%LOCALAPPDATA%\Programs`, adds a Start menu shortcut and an entry in Settings → Apps. `/S` installs silently, `/D=<folder>` elsewhere. The `.exe` is what the updater downloads. Icon, version and DPI awareness are in every `.exe`. |
| macOS | `name-1.2.0-macos-universal.zip`, `.dmg` | Needs a Mac: Gio uses cgo and Apple's SDK there. Both architectures become one universal app. `.dmg` needs `hdiutil`. |
| Linux | `name_1.2.0_amd64.deb`, `name-1.2.0-linux-amd64.tar.gz`, `name-1.2.0-x86_64.AppImage` | AppImage needs `mksquashfs` (package squashfs-tools) and downloads the AppImage runtime once. The runtime links libfuse (LGPL 2.1) statically; each AppImage carries its licences and where its source is in `usr/share/doc/<name>/appimage-runtime-licences.txt`. |
| All | `SHA256SUMS`, `update.json` | `update.json` only with `-update-url` (or `updateURL`) and a key. |

Platforms the machine can't build are skipped with the reason. Use a CI
runner per platform: `fish new` puts `.github/workflows/release.yml` in
every project, which builds on Linux, Windows and macOS when you push a
tag such as `v1.2.0`, and makes a draft GitHub release.

## Unsigned

Unsigned files work, with warnings: Windows SmartScreen says "Windows
protected your PC" (More info → Run anyway), and macOS refuses to open the
app until the user allows it in System Settings → Privacy & Security.
Linux doesn't ask. Fine for testing and internal tools.

## Signed

Signing needs certificates that only the publisher can get; `fish
package` uses them when these settings are in the environment.

**Windows** (Authenticode):

| Setting | Value |
| --- | --- |
| `FISH_WINDOWS_PFX` | the certificate and key, as `.pfx` |
| `FISH_WINDOWS_PFX_PASSWORD` | its password |
| `FISH_TIMESTAMP_URL` | default `http://timestamp.digicert.com`; `none` to skip |

On Windows it calls `signtool` (Windows SDK), elsewhere `osslsigncode`.
Certificates kept in a hardware token or a cloud service (EV certificates,
Azure Trusted Signing) need `signtool` on Windows with the vendor's
options; sign the files in `dist/` by hand then.

**macOS** (Developer ID and notarization), on a Mac:

| Setting | Value |
| --- | --- |
| `FISH_MACOS_IDENTITY` | `Developer ID Application: Your Name (TEAMID)`, in the keychain |
| `FISH_NOTARY_PROFILE` | a profile made with `xcrun notarytool store-credentials` |

From Linux, with [rcodesign](https://github.com/indygreg/apple-platform-rs):
`FISH_MACOS_P12`, `FISH_MACOS_P12_PASSWORD` and `FISH_NOTARY_API_KEY`
(made with `rcodesign encode-app-store-connect-api-key`). The program
still has to be compiled on a Mac.

**In CI**, the project's `release.yml` reads these secrets:
`WINDOWS_PFX_BASE64`, `WINDOWS_PFX_PASSWORD`, `MACOS_P12_BASE64`,
`MACOS_P12_PASSWORD`, `MACOS_IDENTITY`, `APPLE_ID`, `APPLE_TEAM_ID`,
`APPLE_APP_PASSWORD` (an app-specific password) and `UPDATE_KEY`.

## Updates

1. Make a key pair once, and keep the private key out of version control:

   ```sh
   fish keygen -o ~/secrets/plant-monitor-update.key
   ```

   It prints the public key for the program.

2. Check for updates in the program, for example at start, with package
   `github.com/Poseidoncode/fish/fishapp/update`:

   ```go
   const updateKey = "2mSonS/lw..."             // from fish keygen

   update.Cleanup()                              // removes what the last update left
   key, _ := update.ParsePublicKey(updateKey)
   u := update.Updater{
       URL:       "https://example.com/plant-monitor/update.json",
       PublicKey: key,
       ID:        "com.example.plantmonitor",
       Current:   version,                      // set by fish package
   }
   if r, err := u.Check(ctx); err == nil && r != nil {
       // Ask the user; r.Manifest.Notes has the release notes.
       p, err := u.Download(ctx, r, func(done, total int64) { /* progress */ })
       if err == nil && p.Apply() == nil {
           p.Relaunch()
           os.Exit(0)
       }
   }
   ```

3. Package with the key and upload everything in `dist/` to the folder of
   the manifest's URL:

   ```sh
   FISH_UPDATE_KEY=~/secrets/plant-monitor-update.key fish package -targets all
   ```

   With files from several machines, gather them in one folder and sign
   one manifest for all: `fish manifest -key <key> <folder>`.

The program refuses a manifest without a valid signature from your key, a
manifest of another program, a version that isn't newer, and a file whose
size or SHA-256 differs from the manifest. On Linux, AppImages update
themselves; `.deb` installs are left to the package manager, and copies
unpacked from the `.tar.gz` to whoever unpacked them
(`update.ErrNotAppImage`). A program in a folder it can't write, such as
an AppImage in /opt, gets `update.ErrNotWritable`.

Losing the private key means installed copies can't be updated anymore;
keep a backup. If it leaks, publish a release signed with the old key
whose program carries a new public key, then stop using the old one.
