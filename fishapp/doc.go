// SPDX-License-Identifier: Apache-2.0

// Package fishapp joins a Fish program to the desktop it runs on: a
// tray icon, notifications, a single running instance, file
// associations, starting at login, the macOS menu bar and the system's
// light or dark appearance. Its subpackage update keeps the program up
// to date from a signed manifest.
//
// fishapp is its own module and is Experimental: it may change in any
// minor release (docs/support-policy.md). Fish's own packages don't
// import it, so programs that don't need it don't link it.
package fishapp
