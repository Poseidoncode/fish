// SPDX-License-Identifier: Apache-2.0

//go:build !linux && !freebsd && !openbsd && !netbsd && !darwin && !windows

package fishapp

func newTray(o TrayOptions) (trayImpl, error) { return nil, ErrUnsupported }
