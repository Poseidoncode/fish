// SPDX-License-Identifier: Apache-2.0

//go:build !linux && !freebsd && !openbsd && !netbsd && !darwin && !windows

package fishapp

func (l LaunchAtLogin) set(on bool) error      { return ErrUnsupported }
func (l LaunchAtLogin) enabled() (bool, error) { return false, ErrUnsupported }
