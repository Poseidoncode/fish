// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"errors"
	"os"
	"path/filepath"
)

// ErrUnsupported is returned by features this platform doesn't have.
var ErrUnsupported = errors.New("fishapp: not supported on this platform")

// LaunchAtLogin is a program that starts when the user logs in.
type LaunchAtLogin struct {
	// ID is the program's identifier, as in fish.json.
	ID string
	// Name is shown where the system lists programs that start at login.
	Name string
	// Args are passed to the program when it starts at login, such as
	// "-minimized"; the program can check for them.
	Args []string
	// Executable is the program to start; empty means the running one.
	// Inside a macOS bundle, the bundle's executable.
	Executable string
}

func (l LaunchAtLogin) exe() (string, error) {
	if l.Executable != "" {
		return l.Executable, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	// An AppImage runs from a temporary mount; start the AppImage itself.
	if p := os.Getenv("APPIMAGE"); p != "" {
		return p, nil
	}
	return filepath.EvalSymlinks(exe)
}

// Enable makes the program start at login; Disable stops it; Enabled
// reports whether it does. On Linux they write an XDG autostart entry,
// on Windows a value under HKCU\...\Run, on macOS a launch agent.
func (l LaunchAtLogin) Enable() error { return l.set(true) }

// Disable stops the program from starting at login.
func (l LaunchAtLogin) Disable() error { return l.set(false) }

// Enabled reports whether the program starts at login.
func (l LaunchAtLogin) Enabled() (bool, error) { return l.enabled() }
