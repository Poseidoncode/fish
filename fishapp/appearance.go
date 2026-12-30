// SPDX-License-Identifier: Apache-2.0

package fishapp

import "context"

// SystemDark reports whether the user chose a dark appearance in the
// system's settings.
func SystemDark() (bool, error) { return systemDark() }

// WatchAppearance calls f with the system's appearance now, and again
// each time the user changes it, until ctx ends. f runs on another
// goroutine: hand the value to the window and call its Invalidate.
//
//	go fishapp.WatchAppearance(ctx, func(dark bool) {
//		darkMode.Store(dark)
//		w.Invalidate()
//	})
//	// in the frame: th.SetDark(darkMode.Load())
//
// On Linux it reads the XDG desktop portal's color-scheme setting
// (GNOME 42, KDE Plasma 5.24 and later), on Windows the "apps" light or
// dark setting, and on macOS the system appearance.
func WatchAppearance(ctx context.Context, f func(dark bool)) error {
	return watchAppearance(ctx, f)
}
