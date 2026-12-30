// SPDX-License-Identifier: Apache-2.0

//go:build (!linux && !freebsd && !openbsd && !netbsd && !darwin && !windows && !js) || ios

package fishapp

import "context"

func systemDark() (bool, error) { return false, ErrUnsupported }

func watchAppearance(ctx context.Context, f func(dark bool)) error { return ErrUnsupported }
