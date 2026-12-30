// SPDX-License-Identifier: Apache-2.0

//go:build !darwin

package fishapp

func setMenuBar(appName string, menus []MenuItem) error { return ErrUnsupported }
