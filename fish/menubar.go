// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"strconv"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

// MenuNode is an entry of a menu bar menu. Entries with Children open a
// submenu.
type MenuNode struct {
	MenuItem
	// ID identifies the entry in MenuBar.Chosen; Label is used if empty.
	ID       string
	Children []MenuNode
}

// MenuGroup is one top-level menu, such as File or Edit.
type MenuGroup struct {
	Title string
	Items []MenuNode
}

// MenuBar is the state of a desktop-style menu bar.
type MenuBar struct {
	popup  Popup
	open   int // index+1 of the open menu, 0 if none
	titles []widget.Clickable
	rows   map[string]*widget.Clickable
	// sub[l] is the open submenu at level l, or -1.
	sub []int
	// hl[l] is the keyboard highlight at level l, or -1.
	hl       []int
	hoverAt  map[int]time.Time
	hoverIdx map[int]int
	chosen   string
	keys     []mbTitle // stable hover keys for the titles
	sizes    []image.Point
	has      bool
	focus    int
	over     int       // index+1 of the title under the pointer
	focused  bool      // the open menu has taken focus
	prev     focusMemo // had focus before the menu
}

// titleKey returns the hover key of title i; pointers into m.keys, sized
// at the start of Layout, make keys that cost no allocation.
func (m *MenuBar) titleKey(i int) *mbTitle {
	return &m.keys[i]
}

type mbTitle struct {
	m *MenuBar
	i int
}

// Chosen reports the ID of the entry picked since the last call.
func (m *MenuBar) Chosen() (string, bool) {
	c, ok := m.chosen, m.has
	m.has = false
	return c, ok
}

// Open opens the menu at index menu and, following path, its submenus,
// for example to show a menu programmatically.
func (m *MenuBar) Open(menu int, path ...int) {
	m.open = menu + 1
	m.popup.Open()
	m.reset()
	for l, i := range path {
		m.level(l + 1)
		m.sub[l] = i
		m.hl[l] = i
	}
	m.level(len(path))
}

// Close closes any open menu.
func (m *MenuBar) Close() { m.open = 0; m.popup.Close(); m.reset() }

// reset closes the submenus and forgets the highlights.
func (m *MenuBar) reset() {
	m.sub, m.hl = m.sub[:0], m.hl[:0]
	clear(m.hoverIdx)
	clear(m.hoverAt)
}

// openSub opens the submenu of entry i at level l, or none if i is -1,
// and closes the deeper levels of the one that was open.
func (m *MenuBar) openSub(l, i int) {
	m.level(l)
	if m.sub[l] == i {
		return
	}
	m.sub[l] = i
	m.sub, m.hl = m.sub[:l+1], m.hl[:l+1]
	for k := range m.hoverIdx {
		if k > l {
			delete(m.hoverIdx, k)
			delete(m.hoverAt, k)
		}
	}
}

// syncFocus takes keyboard focus when a menu opens, so that the arrow keys
// work, and gives it back when the menu closes.
func (m *MenuBar) syncFocus(gtx layout.Context, th *Theme) {
	open := m.open != 0
	if open == m.focused {
		return
	}
	m.focused = open
	if open {
		m.prev = th.saveFocus(gtx)
		gtx.Execute(key.FocusCmd{Tag: &m.focus})
		return
	}
	if gtx.Focused(&m.focus) {
		th.restoreFocus(gtx, m.prev)
	}
	m.prev = focusMemo{}
	// The app may read the result only in the next frame.
	th.invalidate(gtx, op.InvalidateCmd{})
}

// MenuBarStyle draws a row of menu titles with dropdown menus and nested
// submenus. Hovering a title while a menu is open switches menus, hovering
// an entry with children opens its submenu, and the arrow keys, Enter and
// Escape work as in desktop applications.
type MenuBarStyle struct {
	State *MenuBar
	Menus []MenuGroup
	th    *Theme
}

// MenuBarOf returns a menu bar with the given menus.
func MenuBarOf(th *Theme, m *MenuBar, menus ...MenuGroup) MenuBarStyle {
	return MenuBarStyle{State: m, Menus: menus, th: th}
}

func (m *MenuBar) row(path string) *widget.Clickable {
	if m.rows == nil {
		m.rows = make(map[string]*widget.Clickable)
	}
	c := m.rows[path]
	if c == nil {
		c = new(widget.Clickable)
		m.rows[path] = c
	}
	return c
}

func (m *MenuBar) level(l int) {
	for len(m.sub) <= l {
		m.sub = append(m.sub, -1)
	}
	for len(m.hl) <= l {
		m.hl = append(m.hl, -1)
	}
}

func (m *MenuBar) openMenu(i int) {
	m.open = i + 1
	m.popup.Open()
	m.reset()
	m.level(0)
}

// items returns the entries shown at level l of the open menu.
func (s MenuBarStyle) items(l int) []MenuNode {
	m := s.State
	if m.open == 0 || m.open > len(s.Menus) {
		return nil
	}
	items := s.Menus[m.open-1].Items
	for i := 0; i < l; i++ {
		if i >= len(m.sub) || m.sub[i] < 0 || m.sub[i] >= len(items) {
			return nil
		}
		items = items[m.sub[i]].Children
	}
	return items
}

func (s MenuBarStyle) choose(n MenuNode) {
	m := s.State
	id := n.ID
	if id == "" {
		id = n.Label
	}
	m.chosen, m.has = id, true
	m.Close()
}

func (s MenuBarStyle) keys(gtx layout.Context) {
	m := s.State
	for {
		ev, ok := gtx.Event(
			key.FocusFilter{Target: &m.focus},
			key.Filter{Focus: &m.focus, Name: key.NameUpArrow},
			key.Filter{Focus: &m.focus, Name: key.NameDownArrow},
			key.Filter{Focus: &m.focus, Name: key.NameLeftArrow},
			key.Filter{Focus: &m.focus, Name: key.NameRightArrow},
			key.Filter{Focus: &m.focus, Name: key.NameReturn},
			key.Filter{Focus: &m.focus, Name: key.NameEnter},
			key.Filter{Focus: &m.focus, Name: key.NameSpace},
			key.Filter{Focus: &m.focus, Name: key.NameEscape},
		)
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press || m.open == 0 {
			continue
		}
		// The deepest level with a highlight, or the deepest open level.
		l := 0
		for l+1 < len(m.sub) && m.sub[l] >= 0 {
			l++
		}
		m.level(l)
		items := s.items(l)
		next := func(from, dir int) int {
			for k := 1; k <= len(items); k++ {
				i := ((from+dir*k)%len(items) + len(items)) % len(items)
				if !items[i].Divider && !items[i].Disabled {
					return i
				}
			}
			return from
		}
		// Titles and submenus run left to right in every language.
		first := func(l int) {
			items = s.items(l)
			m.hl[l] = next(-1, 1)
		}
		switch e.Name {
		case key.NameDownArrow:
			if len(items) > 0 {
				m.hl[l] = next(m.hl[l], 1)
			}
		case key.NameUpArrow:
			if len(items) > 0 {
				start := m.hl[l]
				if start < 0 {
					start = 0
				}
				m.hl[l] = next(start, -1)
			}
		case key.NameRightArrow:
			if h := m.hl[l]; h >= 0 && h < len(items) && !items[h].Disabled && len(items[h].Children) > 0 {
				m.openSub(l, h)
				m.level(l + 1)
				first(l + 1)
			} else {
				m.openMenu(m.open % len(s.Menus))
				first(0)
			}
		case key.NameLeftArrow:
			if l > 0 {
				m.openSub(l-1, -1)
			} else {
				m.openMenu((m.open - 2 + len(s.Menus)) % len(s.Menus))
				first(0)
			}
		case key.NameReturn, key.NameEnter, key.NameSpace:
			if h := m.hl[l]; h >= 0 && h < len(items) && items[h].selectable() {
				if len(items[h].Children) > 0 {
					m.openSub(l, h)
					m.level(l + 1)
					first(l + 1)
				} else {
					s.choose(items[h])
				}
			}
		case key.NameEscape:
			if l > 0 {
				m.openSub(l-1, -1)
			} else {
				m.Close()
			}
		}
	}
}

// Layout draws the bar and any open menus.
func (s MenuBarStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	m := s.State
	if len(m.keys) < len(s.Menus) {
		m.keys = make([]mbTitle, len(s.Menus))
		for i := range m.keys {
			m.keys[i] = mbTitle{m, i}
		}
	}
	if len(m.titles) < len(s.Menus) {
		m.titles = make([]widget.Clickable, len(s.Menus))
	}
	if m.open != 0 && !m.popup.IsOpen() {
		m.open = 0 // closed by an outside click
	}
	over := 0
	for i := range s.Menus {
		if m.titles[i].Clicked(gtx) {
			if m.open == i+1 {
				m.Close()
			} else {
				m.openMenu(i)
			}
		}
		if th.gestures(gtx, m.titleKey(i)).hovered {
			over = i + 1
		}
	}
	// Only a pointer that moves onto a title switches menus: one that
	// rests there must not undo what the arrow keys do.
	if over != m.over {
		m.over = over
		if over != 0 && m.open != 0 && m.open != over {
			m.openMenu(over - 1)
		}
	}
	m.syncFocus(gtx, th)
	if m.open != 0 {
		s.keys(gtx)
	}
	h := gtx.Dp(th.dense(36))
	m.sizes = append(m.sizes[:0], make([]image.Point, len(s.Menus))...)
	sizes := m.sizes
	titles := func(gtx layout.Context, i int) (layout.Dimensions, bool) {
		g := s.Menus[i]
		{
			c := &m.titles[i]
			d := c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				semantic.Button.Add(gtx.Ops)
				st := clickState(gtx, th, c)
				l := Text(th, Body, g.Title)
				mm := op.Record(gtx.Ops)
				ld := l.Layout(gtx)
				call := mm.Stop()
				pad := gtx.Dp(10)
				size := image.Pt(ld.Size.X+2*pad, h-gtx.Dp(6))
				rr := gtx.Dp(th.Radius.Sm)
				if m.open == i+1 {
					fillRRect(gtx, image.Rectangle{Max: size}, rr, sc.Primary.Soft)
				}
				fillRRect(gtx, image.Rectangle{Max: size}, rr, stateOverlay(sc.Text, st.hover, st.press))
				off := opOffset(gtx, image.Pt(pad, (size.Y-ld.Size.Y)/2))
				call.Add(gtx.Ops)
				off.Pop()
				focusRingInside(gtx, th, image.Rectangle{Max: size}, rr, st.focus)
				return layout.Dimensions{Size: size}
			})
			sizes[i] = d.Size
			if m.open == i+1 {
				th.layoutPopup(gtx, &m.popup, d.Size, popupPlacement{Gap: 4}, func(gtx layout.Context) layout.Dimensions {
					return s.panel(gtx, 0, strconv.Itoa(i))
				})
			}
			return d, true
		}
	}
	d := layout.Inset{Top: 3, Bottom: 3, Left: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		// Titles stay left to right, matching the hover areas below.
		return stackFunc(gtx, layout.Horizontal, layout.Middle, 0, false, len(s.Menus), titles)
	})
	if m.open != 0 {
		s.th.invalidate(gtx, op.InvalidateCmd{At: gtx.Now.Add(130 * time.Millisecond)})
	}
	// Hover areas over the titles go above the open menu's outside-click
	// catcher, so moving across titles switches menus.
	rec := op.Record(gtx.Ops)
	x := gtx.Dp(4)
	for i, sz := range sizes {
		st := opOffset(gtx, image.Pt(x, gtx.Dp(3)+(d.Size.Y-gtx.Dp(6)-sz.Y)/2))
		th.trackHover(gtx, m.titleKey(i), sz)
		st.Pop()
		x += sz.X
	}
	op.Defer(gtx.Ops, rec.Stop())
	area := clip.Rect{Max: d.Size}.Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &m.focus)
	pass.Pop()
	area.Pop()
	m.syncFocus(gtx, th)
	return d
}

// panel draws the entries at level l.
func (s MenuBarStyle) panel(gtx layout.Context, l int, prefix string) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	m := s.State
	m.level(l)
	items := s.items(l)
	w := gtx.Dp(220)
	gtx.Constraints.Min.X = max(gtx.Constraints.Min.X, w)
	w = gtx.Constraints.Min.X
	if m.hoverAt == nil {
		m.hoverAt, m.hoverIdx = map[int]time.Time{}, map[int]int{}
	}
	y := gtx.Dp(6)
	var subY int
	hovered := false
	for i, it := range items {
		if it.Divider {
			off := opOffset(gtx, image.Pt(gtx.Dp(6), y+gtx.Dp(4)))
			cg := gtx
			cg.Constraints = layout.Exact(image.Pt(w-2*gtx.Dp(6), 1))
			Divider(th)(cg)
			off.Pop()
			y += gtx.Dp(9)
			continue
		}
		path := prefix + "/" + strconv.Itoa(i)
		c := m.row(path)
		if c.Clicked(gtx) {
			if len(it.Children) > 0 {
				m.openSub(l, i)
			} else {
				s.choose(it)
				return layout.Dimensions{Size: image.Pt(w, y)}
			}
		}
		// Hovering an entry for a moment opens its submenu or closes a
		// sibling's, so moving diagonally toward a submenu doesn't close it.
		// Each happens once, so a resting pointer leaves the arrow keys
		// alone.
		if c.Hovered() {
			hovered = true
			if m.hoverIdx[l] != i+1 {
				m.hl[l] = i
				m.hoverIdx[l], m.hoverAt[l] = i+1, gtx.Now
			} else if at := m.hoverAt[l]; !at.IsZero() && gtx.Now.Sub(at) > 120*time.Millisecond {
				m.hoverAt[l] = time.Time{}
				if len(it.Children) > 0 {
					m.openSub(l, i)
				} else {
					m.openSub(l, -1)
				}
			}
		}
		off := opOffset(gtx, image.Pt(gtx.Dp(6), y))
		cg := gtx
		cg.Constraints.Min.X = w - 2*gtx.Dp(6)
		cg.Constraints.Max.X = cg.Constraints.Min.X
		if it.Disabled {
			cg = cg.Disabled()
		}
		active := m.hl[l] == i || m.sub[l] == i
		if active {
			rect := image.Rectangle{Max: image.Pt(cg.Constraints.Min.X, gtx.Dp(36))}
			fillRRect(gtx, rect, gtx.Dp(th.Radius.Sm), WithAlpha(sc.Text, 0.06))
		}
		item := it.MenuItem
		d := menuRow(cg, th, c, item)
		if len(it.Children) > 0 {
			gs := gtx.Dp(16)
			o := opOffset(gtx, image.Pt(d.Size.X-gs-gtx.Dp(8), (d.Size.Y-gs)/2))
			Glyph(GlyphChevronRight, 16, sc.TextMuted)(gtx)
			o.Pop()
		}
		off.Pop()
		if m.sub[l] == i {
			subY = y - gtx.Dp(6)
		}
		y += d.Size.Y
	}
	if !hovered {
		m.hoverIdx[l] = 0
	}
	y += gtx.Dp(6)
	size := image.Pt(w, y)
	if l < len(m.sub) && m.sub[l] >= 0 && m.sub[l] < len(items) && len(items[m.sub[l]].Children) > 0 {
		subPrefix := prefix + "/" + strconv.Itoa(m.sub[l])
		rec := op.Record(gtx.Ops)
		op.Offset(image.Pt(w-gtx.Dp(4), subY)).Add(gtx.Ops)
		s.subPanel(gtx, l+1, subPrefix)
		op.Defer(gtx.Ops, rec.Stop())
	}
	return layout.Dimensions{Size: size}
}

// subPanel draws a raised submenu panel at the origin.
func (s MenuBarStyle) subPanel(gtx layout.Context, l int, prefix string) {
	th := s.th
	sc := &th.Scheme
	rec := op.Record(gtx.Ops)
	cg := gtx
	cg.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(400), gtx.Dp(600))}
	d := s.panel(cg, l, prefix)
	call := rec.Stop()
	rect := image.Rectangle{Max: d.Size}
	rr := gtx.Dp(th.Radius.Lg)
	Shadow(gtx, th, rect, rr, Mid)
	fillRRect(gtx, rect, rr, sc.SurfaceRaised)
	strokeRRect(gtx, rect, rr, float32(gtx.Dp(1)), sc.Border)
	area := clip.Rect(rect).Push(gtx.Ops)
	event.Op(gtx.Ops, &s.State.rows)
	pointer.CursorDefault.Add(gtx.Ops)
	area.Pop()
	cl := rrect(rect, rr).Push(gtx.Ops)
	call.Add(gtx.Ops)
	cl.Pop()
}
