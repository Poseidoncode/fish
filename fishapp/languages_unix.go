// SPDX-License-Identifier: Apache-2.0

//go:build !windows && !darwin

package fishapp

import "os"

var getenv = os.Getenv

// systemLanguages has nothing beyond the environment on Linux and BSD,
// where desktops set LANG.
func systemLanguages() []string { return nil }
