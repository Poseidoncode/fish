// SPDX-License-Identifier: Apache-2.0

//go:build !ios

package fishapp

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// systemDark asks the defaults system, which needs no cgo: the global
// AppleInterfaceStyle is "Dark" in dark mode and missing in light mode.
// With "Auto" appearance it follows the time of day.
func systemDark() (bool, error) {
	out, err := exec.Command("defaults", "read", "-g", "AppleInterfaceStyle").Output()
	if err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			return false, nil // the key is missing: light
		}
		return false, err
	}
	return strings.TrimSpace(string(out)) == "Dark", nil
}

// watchAppearance looks every two seconds; a change shows within that.
func watchAppearance(ctx context.Context, f func(dark bool)) error {
	dark, err := systemDark()
	if err != nil {
		return err
	}
	f(dark)
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			if d, err := systemDark(); err == nil && d != dark {
				dark = d
				f(dark)
			}
		}
	}
}
