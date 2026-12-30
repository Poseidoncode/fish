// SPDX-License-Identifier: Apache-2.0

//go:build linux

package fishapp

import (
	"image"
	"image/color"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// fakeWatcher is a StatusNotifierWatcher that records registrations.
type fakeWatcher struct {
	mu    sync.Mutex
	items []string
}

func (w *fakeWatcher) RegisterStatusNotifierItem(service string) *dbus.Error {
	w.mu.Lock()
	w.items = append(w.items, service)
	w.mu.Unlock()
	return nil
}

// fakeNotifications records notifications.
type fakeNotifications struct {
	mu   sync.Mutex
	sent [][3]string
}

func (n *fakeNotifications) Notify(app string, replaces uint32, icon, summary, body string, actions []string, hints map[string]dbus.Variant, timeout int32) (uint32, *dbus.Error) {
	n.mu.Lock()
	n.sent = append(n.sent, [3]string{app, summary, body})
	n.mu.Unlock()
	return 1, nil
}

func serve(t *testing.T, name string, path dbus.ObjectPath, iface string, v any) *dbus.Conn {
	t.Helper()
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.Export(v, path, iface)
	if r, err := conn.RequestName(name, dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("RequestName %s: %v %v", name, r, err)
	}
	return conn
}

func icon() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetNRGBA(x, y, color.NRGBA{0x25, 0x63, 0xeb, 0xff})
		}
	}
	return img
}

func TestTrayAndNotify(t *testing.T) {
	privateBus(t)
	w := &fakeWatcher{}
	serve(t, "org.kde.StatusNotifierWatcher", "/StatusNotifierWatcher", "org.kde.StatusNotifierWatcher", w)
	notes := &fakeNotifications{}
	serve(t, "org.freedesktop.Notifications", "/org/freedesktop/Notifications", "org.freedesktop.Notifications", notes)

	clicked := make(chan string, 4)
	tray, err := NewTray(TrayOptions{
		ID: "com.example.plant", Title: "Plant Monitor", Tooltip: "All normal", Icon: icon(),
		OnActivate: func() { clicked <- "activate" },
		Menu: []MenuItem{
			{Label: "Show window", OnClick: func() { clicked <- "show" }},
			{Label: "Pause", Checkable: true, Checked: true, OnClick: func() { clicked <- "pause" }},
			{Separator: true},
			{Label: "More", Items: []MenuItem{{Label: "About", OnClick: func() { clicked <- "about" }}}},
			{Label: "Quit", OnClick: func() { clicked <- "quit" }},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer tray.Close()
	w.mu.Lock()
	if len(w.items) != 1 {
		t.Fatalf("registered %v", w.items)
	}
	service := w.items[0]
	w.mu.Unlock()

	// What a tray host reads.
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	item := conn.Object(service, sniPath)
	title, err := item.GetProperty(sniIface + ".Title")
	if err != nil || title.Value() != "Plant Monitor" {
		t.Fatalf("Title = %v, %v", title, err)
	}
	var pix []pixmap
	v, err := item.GetProperty(sniIface + ".IconPixmap")
	if err != nil {
		t.Fatal(err)
	}
	if err := dbus.Store([]any{v.Value()}, &pix); err != nil || len(pix) == 0 {
		t.Fatalf("IconPixmap: %v %d", err, len(pix))
	}
	if p := pix[0]; p.W != 16 || len(p.Data) != 16*16*4 || p.Data[0] != 0xff || p.Data[3] != 0xeb {
		t.Errorf("first pixmap %dx%d, first pixel % x", p.W, p.H, p.Data[:4])
	}
	if err := item.Call(sniIface+".Activate", 0, int32(0), int32(0)).Err; err != nil {
		t.Fatal(err)
	}
	expect(t, clicked, "activate")

	// The menu, as a host's dbusmenu client reads it.
	menu := conn.Object(service, menuPath)
	var rev uint32
	var layout menuLayout
	if err := menu.Call(menuIf+".GetLayout", 0, int32(0), int32(-1), []string{}).Store(&rev, &layout); err != nil {
		t.Fatal(err)
	}
	if len(layout.Children) != 5 {
		t.Fatalf("%d top items", len(layout.Children))
	}
	var pause menuLayout
	dbus.Store([]any{layout.Children[1].Value()}, &pause)
	if pause.Props["label"].Value() != "Pause" || pause.Props["toggle-state"].Value() != int32(1) {
		t.Errorf("Pause item: %v", pause.Props)
	}
	var more menuLayout
	dbus.Store([]any{layout.Children[3].Value()}, &more)
	if len(more.Children) != 1 {
		t.Fatalf("submenu has %d items", len(more.Children))
	}
	var about menuLayout
	dbus.Store([]any{more.Children[0].Value()}, &about)
	if err := menu.Call(menuIf+".Event", 0, about.ID, "clicked", dbus.MakeVariant(""), uint32(0)).Err; err != nil {
		t.Fatal(err)
	}
	expect(t, clicked, "about")

	// A new menu bumps the revision.
	tray.SetMenu([]MenuItem{{Label: "Quit", OnClick: func() { clicked <- "quit2" }}})
	var rev2 uint32
	menu.Call(menuIf+".GetLayout", 0, int32(0), int32(-1), []string{}).Store(&rev2, &layout)
	if rev2 <= rev || len(layout.Children) != 1 {
		t.Errorf("after SetMenu: revision %d -> %d, %d items", rev, rev2, len(layout.Children))
	}
	if err := tray.SetTooltip("Alarm"); err != nil {
		t.Error(err)
	}

	if err := tray.Notify("Oven too hot", "TT-101 is above 84 °C."); err != nil {
		t.Fatal(err)
	}
	if err := Notify("Plant Monitor", "Saved", "Layout saved."); err != nil {
		t.Fatal(err)
	}
	notes.mu.Lock()
	defer notes.mu.Unlock()
	if len(notes.sent) != 2 || notes.sent[0] != [3]string{"Plant Monitor", "Oven too hot", "TT-101 is above 84 °C."} {
		t.Errorf("notifications: %q", notes.sent)
	}
}

func expect(t *testing.T, ch chan string, want string) {
	t.Helper()
	select {
	case got := <-ch:
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("no %q", want)
	}
}

func TestTrayWithoutHost(t *testing.T) {
	privateBus(t)
	if _, err := NewTray(TrayOptions{ID: "x", Title: "X"}); err == nil {
		t.Error("NewTray succeeded without a StatusNotifierWatcher")
	}
}
