// SPDX-License-Identifier: Apache-2.0

package fishapp

// Notify shows a desktop notification with a title and a body. appName
// names the program where the system shows the sender.
//
// On Linux it uses the freedesktop.org notification service over D-Bus;
// on macOS osascript, so notifications appear without signing the
// program (they show as coming from Script Editor; a signed bundle can
// use UserNotifications instead); on Windows a tray icon's balloon,
// which Windows 10 and 11 show as a toast: use Tray.Notify when the
// program has a tray icon, otherwise Notify adds one for the moment.
func Notify(appName, title, body string) error { return notify(appName, title, body) }
