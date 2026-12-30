// SPDX-License-Identifier: Apache-2.0

//go:build linux

package fishapp

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// fakePortal is the part of the desktop portal that WatchAppearance uses.
// D-Bus calls ReadOne on its own goroutine, so scheme is atomic.
type fakePortal struct{ scheme atomic.Uint32 }

func (p *fakePortal) ReadOne(ns, key string) (dbus.Variant, *dbus.Error) {
	if ns != "org.freedesktop.appearance" || key != "color-scheme" {
		return dbus.Variant{}, dbus.MakeFailedError(nil)
	}
	return dbus.MakeVariant(p.scheme.Load()), nil
}

func TestWatchAppearance(t *testing.T) {
	privateBus(t)
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	p := &fakePortal{}
	p.scheme.Store(2) // light
	conn.Export(p, portalPath, settingsIf)
	if r, err := conn.RequestName(portalName, dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("RequestName: %v %v", r, err)
	}
	if dark, err := SystemDark(); err != nil || dark {
		t.Fatalf("SystemDark = %v, %v; want false", dark, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	got := make(chan bool, 4)
	go WatchAppearance(ctx, func(dark bool) { got <- dark })
	if d := <-got; d {
		t.Fatal("first value: dark, want light")
	}
	time.Sleep(100 * time.Millisecond) // let the watcher subscribe
	p.scheme.Store(1)
	conn.Emit(portalPath, settingsIf+".SettingChanged", "org.freedesktop.appearance", "color-scheme", dbus.MakeVariant(uint32(1)))
	select {
	case d := <-got:
		if !d {
			t.Error("after the change: light, want dark")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no change seen")
	}
	if dark, _ := SystemDark(); !dark {
		t.Error("SystemDark after the change = false")
	}
}

func TestLaunchAtLogin(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	l := LaunchAtLogin{ID: "com.example.plant", Name: "Plant Monitor", Args: []string{"-minimized", "a b"}, Executable: "/opt/Plant Monitor/plant"}
	if on, err := l.Enabled(); err != nil || on {
		t.Fatalf("before: %v %v", on, err)
	}
	if err := l.Enable(); err != nil {
		t.Fatal(err)
	}
	if on, _ := l.Enabled(); !on {
		t.Error("not enabled after Enable")
	}
	b, _ := readAutostart(t, l)
	if want := `Exec="/opt/Plant Monitor/plant" -minimized "a b"`; !containsLine(b, want) {
		t.Errorf("entry:\n%s\nwant line %s", b, want)
	}
	if err := l.Disable(); err != nil {
		t.Fatal(err)
	}
	if on, _ := l.Enabled(); on {
		t.Error("still enabled after Disable")
	}
	if err := l.Disable(); err != nil {
		t.Errorf("Disable twice: %v", err)
	}
}
