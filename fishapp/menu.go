// SPDX-License-Identifier: Apache-2.0

package fishapp

import "sync"

// MenuItem is an entry of a tray menu or of the macOS menu bar.
type MenuItem struct {
	Label string
	// Separator makes the item a line between groups; Label is ignored.
	Separator bool
	Disabled  bool
	// Checkable items show a check mark when Checked.
	Checkable, Checked bool
	// Shortcut is a key for the macOS menu bar, such as "n" for ⌘N or
	// "N" for ⇧⌘N; elsewhere it is ignored.
	Shortcut string
	// OnClick runs when the item is chosen, on a goroutine of fishapp's;
	// hand the work to the window and call its Invalidate.
	OnClick func()
	// Items makes the item a submenu.
	Items []MenuItem
}

// menuIDs numbers the items of a menu, depth first from 1, so a
// platform can name an item by number and find its OnClick.
type menuIDs struct {
	mu    sync.Mutex
	click map[int32]func()
}

func (m *menuIDs) number(items []MenuItem, visit func(id int32, it *MenuItem, parent int32)) {
	m.mu.Lock()
	m.click = map[int32]func(){}
	m.mu.Unlock()
	var next int32 = 1
	var walk func(items []MenuItem, parent int32)
	walk = func(items []MenuItem, parent int32) {
		for i := range items {
			id := next
			next++
			it := &items[i]
			if it.OnClick != nil {
				m.mu.Lock()
				m.click[id] = it.OnClick
				m.mu.Unlock()
			}
			if visit != nil {
				visit(id, it, parent)
			}
			walk(it.Items, id)
		}
	}
	walk(items, 0)
}

// clicked runs the OnClick of item id.
func (m *menuIDs) clicked(id int32) bool {
	m.mu.Lock()
	f := m.click[id]
	m.mu.Unlock()
	if f != nil {
		go f()
	}
	return f != nil
}
