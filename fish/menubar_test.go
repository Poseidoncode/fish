// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"strconv"
	"testing"

	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
)

// longMenus has a first menu with n entries, of which the last has a
// submenu with n entries.
func longMenus(n int) []MenuGroup {
	entries := func(prefix string) (l []MenuNode) {
		for i := 0; i < n; i++ {
			l = append(l, MenuNode{MenuItem: MenuItem{Label: prefix + strconv.Itoa(i)}})
		}
		return l
	}
	items := entries("a")
	items[n-1].Children = entries("b")
	return []MenuGroup{{Title: "File", Items: items}, {Title: "Edit", Items: entries("c")}}
}

// barAt lays out the menu bar at pos.
func barAt(h *harness, m *MenuBar, pos image.Point, menus []MenuGroup) layout.Widget {
	return h.root(func(gtx layout.Context) layout.Dimensions {
		defer op.Offset(pos).Push(gtx.Ops).Pop()
		gtx.Constraints = layout.Constraints{Max: gtx.Constraints.Max.Sub(pos)}
		return MenuBarOf(h.th, m, menus...).Layout(gtx)
	})
}

// places returns where the open panels are in the window.
func places(h *harness, m *MenuBar, menus []MenuGroup) (r []image.Rectangle) {
	s := MenuBarOf(h.th, m, menus...)
	gtx := layout.Context{Ops: new(op.Ops), Constraints: layout.Exact(h.size)}
	gtx.Metric.PxPerDp, gtx.Metric.PxPerSp = 1, 1
	if h.th.RTL {
		gtx.Locale.Direction = system.RTL
	}
	win := s.window(gtx)
	p, _ := s.place(gtx, win, m.open-1)
	r = append(r, p.rect.Add(m.origin))
	for l := 0; l < len(m.sub) && m.sub[l] >= 0; l++ {
		items := s.items(l)
		list := m.lists[l]
		y := p.rect.Min.Y + 6 + rowsHeight(gtx, items[:m.sub[l]]) - rowsHeight(gtx, items[:list.Position.First]) - list.Position.Offset
		p = s.placeSub(gtx, win, p, y, items[m.sub[l]].Children)
		r = append(r, p.rect.Add(m.origin))
	}
	return r
}

// Panels stay inside the window wherever the bar is, and every entry can
// be reached with the arrow keys and clicked.
func TestMenuBarStaysInWindow(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, pos := range []image.Point{{0, 0}, {600, 0}, {0, 540}, {650, 540}, {300, 280}} {
			h := newHarness(false)
			h.th.RTL = rtl
			menus := longMenus(30)
			var m MenuBar
			w := barAt(h, &m, pos, menus)
			h.frames(3, w)
			h.click(pos.Add(m.at[0]).Add(image.Pt(10, 10)))
			h.frames(20, w)
			if m.open != 1 || !m.located || m.origin != pos {
				t.Fatalf("rtl %v at %v: open=%d located=%v origin=%v", rtl, pos, m.open, m.located, m.origin)
			}
			h.key(key.NameUpArrow) // wraps to the last entry
			h.frames(3, w)
			if rtl {
				h.key(key.NameLeftArrow)
			} else {
				h.key(key.NameRightArrow)
			}
			h.frames(20, w)
			if m.sub[0] != 29 || m.hl[1] != 0 {
				t.Fatalf("rtl %v at %v: sub=%v hl=%v", rtl, pos, m.sub, m.hl)
			}
			rects := places(h, &m, menus)
			for l, r := range rects {
				if !r.In(image.Rectangle{Max: h.size}) {
					t.Errorf("rtl %v at %v: panel %d at %v leaves the window", rtl, pos, l, r)
				}
			}
			// The last entry of the submenu, scrolled into view and clicked.
			h.key(key.NameUpArrow)
			h.frames(3, w)
			r := rects[1]
			h.click(image.Pt((r.Min.X+r.Max.X)/2, r.Max.Y-6-18))
			h.frames(3, w)
			if got, _ := m.Chosen(); got != "b29" {
				t.Errorf("rtl %v at %v: chose %q, want b29", rtl, pos, got)
			}
		}
	}
}

// Without a click on a title the place of the bar is unknown; the menu
// opens below it and still scrolls.
func TestMenuBarOpenWithoutPointer(t *testing.T) {
	h := newHarness(false)
	menus := longMenus(40)
	var m MenuBar
	w := barAt(h, &m, image.Point{}, menus)
	h.frames(3, w)
	m.Open(0)
	h.frames(5, w)
	if r := places(h, &m, menus)[0]; r.Max.Y > h.size.Y {
		t.Errorf("panel %v is taller than the window", r)
	}
	h.key(key.NameUpArrow)
	h.frames(3, w)
	h.key(key.NameReturn)
	h.frames(3, w)
	if m.sub[0] != 39 {
		t.Errorf("sub=%v, want the last entry open", m.sub)
	}
}

// Scrolling with the arrow keys moves entries under a resting pointer,
// which must not take the highlight.
func TestMenuBarKeysScrollUnderPointer(t *testing.T) {
	h := newHarness(false)
	var m MenuBar
	w := barAt(h, &m, image.Point{}, longMenus(40))
	h.frames(3, w)
	h.click(image.Pt(20, 20))
	h.frames(20, w)
	h.pointerAt(pointer.Move, 60, 200)
	h.frames(20, w)
	start := m.hl[0]
	for i := 0; i < 25; i++ {
		h.key(key.NameDownArrow)
		h.frames(12, w)
	}
	if m.hl[0] != start+25 {
		t.Errorf("highlight %d, want %d", m.hl[0], start+25)
	}
	h.pointerAt(pointer.Move, 60, 210)
	h.frames(3, w)
	if m.hl[0] == start+25 {
		t.Error("the highlight does not follow a moving pointer")
	}
}

// In right-to-left layout the titles start at the right and Left moves to
// the next menu.
func TestMenuBarRTL(t *testing.T) {
	h := newHarness(false)
	h.th.RTL = true
	menus := longMenus(3)
	var m MenuBar
	w := barAt(h, &m, image.Point{}, menus)
	h.frames(3, w)
	if m.at[0].X <= m.at[1].X {
		t.Fatalf("titles at %v", m.at)
	}
	h.click(m.at[0].Add(image.Pt(10, 10)))
	h.frames(5, w)
	h.key(key.NameLeftArrow)
	h.frames(5, w)
	if m.open != 2 {
		t.Errorf("Left: open=%d, want 2", m.open)
	}
}
