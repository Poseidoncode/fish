// SPDX-License-Identifier: Apache-2.0

package fishapp_test

import (
	"context"
	"image"
	"log"
	"os"

	"github.com/Poseidoncode/fish/fishapp"
)

// A program that runs once, sits in the tray, tells the user about new
// alarms and follows the system's dark mode. raise, quit and setDark
// stand for the program's own window code.
func Example() {
	var (
		icon    image.Image
		raise   = func() {}
		quit    = func() {}
		setDark = func(bool) {}
	)

	inst, first, err := fishapp.SingleInstance("com.example.monitor")
	if err == nil && !first {
		return // the running copy has been told to come forward
	}
	if inst != nil {
		defer inst.Close()
		go func() {
			for args := range inst.Messages() {
				log.Printf("started again with %q", args)
				raise()
			}
		}()
	}

	tray, err := fishapp.NewTray(fishapp.TrayOptions{
		ID: "com.example.monitor", Title: "Monitor", Tooltip: "Monitor", Icon: icon,
		OnActivate: raise,
		Menu: []fishapp.MenuItem{
			{Label: "Show", OnClick: raise},
			{Separator: true},
			{Label: "Quit", OnClick: quit},
		},
	})
	if err != nil {
		log.Printf("no tray icon: %v", err) // the program works without one
	} else {
		defer tray.Close()
		tray.Notify("Monitor", "Tank 2 is above its limit")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go fishapp.WatchAppearance(ctx, setDark)
}

// Starting at login, for a settings switch.
func ExampleLaunchAtLogin() {
	exe, _ := os.Executable()
	l := fishapp.LaunchAtLogin{ID: "com.example.monitor", Name: "Monitor", Executable: exe, Args: []string{"--hidden"}}
	if on, _ := l.Enabled(); !on {
		if err := l.Enable(); err != nil {
			log.Print(err)
		}
	}
}
