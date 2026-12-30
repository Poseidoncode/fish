// SPDX-License-Identifier: Apache-2.0

package fishapp

// SetMenuBar puts menus in the macOS menu bar, after the application
// menu (About, Hide, Hide Others, Show All and Quit). Each top-level
// item is a menu; its Items are the menu's items, with Shortcut keys
// shown and handled by the system (⌘ and the key, ⇧⌘ for capital
// letters).
//
// On other platforms it returns ErrUnsupported: a window there has its
// own menu bar, such as Fish's MenuBarOf, which macOS programs may also
// keep in the window.
func SetMenuBar(appName string, menus []MenuItem) error { return setMenuBar(appName, menus) }
