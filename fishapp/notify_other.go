// SPDX-License-Identifier: Apache-2.0

//go:build !linux && !freebsd && !openbsd && !netbsd && !darwin && !windows

package fishapp

func notify(appName, title, body string) error { return ErrUnsupported }
