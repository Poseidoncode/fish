// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"context"
	"syscall/js"
	"testing"
	"time"
)

// fakeMedia installs a matchMedia that answers for a dark mode the test
// switches, as a browser does when the system appearance changes.
func fakeMedia(t *testing.T, dark bool) (set func(bool)) {
	list := js.Global().Get("Object").New()
	list.Set("matches", dark)
	var listeners []js.Value
	add := js.FuncOf(func(this js.Value, args []js.Value) any {
		if args[0].String() == "change" {
			listeners = append(listeners, args[1])
		}
		return nil
	})
	remove := js.FuncOf(func(this js.Value, args []js.Value) any {
		listeners = nil
		return nil
	})
	list.Set("addEventListener", add)
	list.Set("removeEventListener", remove)
	mm := js.FuncOf(func(this js.Value, args []js.Value) any {
		if args[0].String() != darkQuery {
			t.Errorf("matchMedia(%q)", args[0].String())
		}
		return list
	})
	js.Global().Set("matchMedia", mm)
	t.Cleanup(func() {
		js.Global().Delete("matchMedia")
		mm.Release()
		add.Release()
		remove.Release()
	})
	return func(d bool) {
		list.Set("matches", d)
		ev := js.Global().Get("Object").New()
		ev.Set("matches", d)
		for _, l := range listeners {
			l.Invoke(ev)
		}
	}
}

func TestBrowserAppearance(t *testing.T) {
	if _, err := SystemDark(); err != ErrUnsupported {
		t.Fatalf("without matchMedia: %v, want ErrUnsupported", err)
	}
	set := fakeMedia(t, true)
	if d, err := SystemDark(); err != nil || !d {
		t.Fatalf("SystemDark = %v, %v; want true", d, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	got := make(chan bool, 4)
	done := make(chan error, 1)
	go func() { done <- WatchAppearance(ctx, func(d bool) { got <- d }) }()
	want := func(d bool) {
		t.Helper()
		select {
		case g := <-got:
			if g != d {
				t.Fatalf("got %v, want %v", g, d)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("no call for %v", d)
		}
	}
	want(true)
	set(false)
	want(false)
	set(true)
	want(true)
	cancel()
	if err := <-done; err != context.Canceled {
		t.Errorf("WatchAppearance returned %v", err)
	}
}
