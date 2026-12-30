// SPDX-License-Identifier: Apache-2.0

//go:build linux || freebsd || openbsd || netbsd

package fishapp

import "github.com/godbus/dbus/v5"

func notify(appName, title, body string) error {
	conn, err := sessionBus()
	if err != nil {
		return err
	}
	defer conn.Close()
	return notifyOn(conn, appName, title, body)
}

func notifyOn(conn *dbus.Conn, appName, title, body string) error {
	obj := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")
	call := obj.Call("org.freedesktop.Notifications.Notify", 0,
		appName, uint32(0), "", title, body, []string{}, map[string]dbus.Variant{}, int32(-1))
	return call.Err
}
