// SPDX-License-Identifier: Apache-2.0

//go:build linux || freebsd || openbsd || netbsd

package fishapp

import (
	"context"
	"os/exec"
	"runtime"
	"strings"

	"github.com/godbus/dbus/v5"
)

const (
	portalName = "org.freedesktop.portal.Desktop"
	portalPath = "/org/freedesktop/portal/desktop"
	settingsIf = "org.freedesktop.portal.Settings"
)

// sessionBus connects to the session bus; tests point it elsewhere
// through DBUS_SESSION_BUS_ADDRESS.
func sessionBus() (*dbus.Conn, error) { return dbus.ConnectSessionBus() }

// colorScheme turns the portal's value into dark: 1 means dark, 2 light
// and 0 no preference, which counts as light.
func colorScheme(v dbus.Variant) bool {
	for {
		inner, ok := v.Value().(dbus.Variant)
		if !ok {
			break
		}
		v = inner // older portals wrap the value twice
	}
	n, _ := v.Value().(uint32)
	return n == 1
}

func readPortal(conn *dbus.Conn) (bool, error) {
	obj := conn.Object(portalName, portalPath)
	var v dbus.Variant
	err := obj.Call(settingsIf+".ReadOne", 0, "org.freedesktop.appearance", "color-scheme").Store(&v)
	if err != nil {
		// Portals before version 2 have only Read.
		err = obj.Call(settingsIf+".Read", 0, "org.freedesktop.appearance", "color-scheme").Store(&v)
	}
	if err != nil {
		return false, err
	}
	return colorScheme(v), nil
}

func systemDark() (bool, error) {
	if runtime.GOOS == "android" {
		return false, ErrUnsupported // no desktop portal; Gio doesn't pass the setting on
	}
	conn, err := sessionBus()
	if err == nil {
		defer conn.Close()
		if dark, err := readPortal(conn); err == nil {
			return dark, nil
		}
	}
	// Without a portal, GNOME's own setting.
	out, gerr := exec.Command("gsettings", "get", "org.gnome.desktop.interface", "color-scheme").Output()
	if gerr == nil {
		return strings.Contains(string(out), "dark"), nil
	}
	if err == nil {
		err = gerr
	}
	return false, err
}

func watchAppearance(ctx context.Context, f func(dark bool)) error {
	if runtime.GOOS == "android" {
		return ErrUnsupported
	}
	conn, err := sessionBus()
	if err != nil {
		return err
	}
	defer conn.Close()
	dark, err := readPortal(conn)
	if err != nil {
		return err
	}
	f(dark)
	if err := conn.AddMatchSignal(
		dbus.WithMatchObjectPath(portalPath),
		dbus.WithMatchInterface(settingsIf),
		dbus.WithMatchMember("SettingChanged"),
	); err != nil {
		return err
	}
	ch := make(chan *dbus.Signal, 8)
	conn.Signal(ch)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case s, ok := <-ch:
			if !ok {
				return nil
			}
			if len(s.Body) != 3 {
				continue
			}
			ns, _ := s.Body[0].(string)
			key, _ := s.Body[1].(string)
			v, _ := s.Body[2].(dbus.Variant)
			if ns == "org.freedesktop.appearance" && key == "color-scheme" {
				if d := colorScheme(v); d != dark {
					dark = d
					f(dark)
				}
			}
		}
	}
}
