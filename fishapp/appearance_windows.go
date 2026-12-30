// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"context"
	"errors"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const personalizeKey = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`

func systemDark() (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, personalizeKey, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("AppsUseLightTheme")
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil // Windows before 1809: light only
	}
	if err != nil {
		return false, err
	}
	return v == 0, nil
}

func watchAppearance(ctx context.Context, f func(dark bool)) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, personalizeKey, registry.QUERY_VALUE|registry.NOTIFY)
	if err != nil {
		return err
	}
	defer k.Close()
	ev, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(ev)
	dark, err := systemDark()
	if err != nil {
		return err
	}
	f(dark)
	for {
		err := windows.RegNotifyChangeKeyValue(windows.Handle(k), false, windows.REG_NOTIFY_CHANGE_LAST_SET, ev, true)
		if err != nil {
			return err
		}
		for {
			r, err := windows.WaitForSingleObject(ev, 500)
			if err != nil {
				return err
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if r == windows.WAIT_OBJECT_0 {
				break
			}
		}
		if d, err := systemDark(); err == nil && d != dark {
			dark = d
			f(dark)
		}
	}
}
