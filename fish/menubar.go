// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"strconv"
	"time"

	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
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
	hl []int
	// shown[l] is the highlight that level l last scrolled into view.
	shown    []int
	lists    []*layout.List
	hoverAt  map[int]time.Time
	hoverIdx map[int]int
	chosen   string
	keys     []mbTitle // stable hover keys for the titles
	sizes    []image.Point
	at       []image.Point // where each title is in the bar
	// origin is where the bar is in the window, once a click on a title
	// has told.
	origin  image.Point
	located bool
	// After a key press the pointer is ignored until it moves: scrolling
	// moves entries under it. byKey is also the tag for its movement.
	byKey   bool
	has     bool
	focus   int
	over    int       // index+1 of the title under the pointer
	focused bool      // the open menu has taken focus
	prev    focusMemo // had focus before the menu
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
	m.sub, m.hl, m.shown = m.sub[:0], m.hl[:0], m.shown[:0]
	m.byKey = false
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
	m.sub, m.hl, m.shown = m.sub[:l+1], m.hl[:l+1], m.shown[:l+1]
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
	for len(m.shown) <= l {
		k := len(m.shown)
		m.shown = append(m.shown, -1)
		if k == len(m.lists) {
			m.lists = append(m.lists, new(layout.List))
		}
		*m.lists[k] = layout.List{Axis: layout.Vertical} // start at the top
	}
}

// locate learns where the bar is in the window from a click on title i.
func (m *MenuBar) locate(th *Theme, i int) {
	h := m.titles[i].History()
	if !th.root.active || len(h) == 0 || i >= len(m.at) {
		return
	}
	p := h[len(h)-1].Position
	if p == (image.Point{}) {
		return // clicked with the keyboard
	}
	m.origin = th.root.pointer.Round().Sub(p).Sub(m.at[i])
	m.located = true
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
		m.byKey = true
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
		first := func(l int) {
			items = s.items(l)
			m.hl[l] = next(-1, 1)
		}
		name := e.Name
		if isRTL(gtx) {
			// Titles and submenus run the other way.
			switch name {
			case key.NameLeftArrow:
				name = key.NameRightArrow
			case key.NameRightArrow:
				name = key.NameLeftArrow
			}
		}
		switch name {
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
			m.locate(th, i)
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
		s.updateRows(gtx)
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
			return d, true
		}
	}
	d := layout.Inset{Top: 3, Bottom: 3, Left: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return stackFunc(gtx, layout.Horizontal, layout.Middle, 0, isRTL(gtx), len(s.Menus), titles)
	})
	m.at = m.at[:0]
	x := gtx.Dp(4)
	for _, sz := range sizes {
		m.at = append(m.at, image.Pt(startX(gtx, d.Size.X, x, sz.X), gtx.Dp(3)+(d.Size.Y-gtx.Dp(6)-sz.Y)/2))
		x += sz.X
	}
	if i := m.open - 1; i >= 0 && i < len(s.Menus) {
		win := s.window(gtx)
		p, above := s.place(gtx, win, i)
		place := popupPlacement{Fixed: true, Pos: p.rect.Min, Above: above, AlignEnd: p.left}
		th.layoutPopup(gtx, &m.popup, d.Size, place, func(gtx layout.Context) layout.Dimensions {
			return s.panel(gtx, 0, strconv.Itoa(i), p, win)
		})
	}
	if m.open != 0 {
		s.th.invalidate(gtx, op.InvalidateCmd{At: gtx.Now.Add(130 * time.Millisecond)})
	}
	// Hover areas over the titles go above the open menu's outside-click
	// catcher, so moving across titles switches menus.
	rec := op.Record(gtx.Ops)
	for i, sz := range sizes {
		st := opOffset(gtx, m.at[i])
		th.trackHover(gtx, m.titleKey(i), sz)
		st.Pop()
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

// updateRows handles clicks on and hovering over the entries of the open
// panels.
func (s MenuBarStyle) updateRows(gtx layout.Context) {
	m := s.State
	if m.hoverAt == nil {
		m.hoverAt, m.hoverIdx = map[int]time.Time{}, map[int]int{}
	}
	for {
		_, ok := gtx.Event(pointer.Filter{Target: &m.byKey, Kinds: pointer.Move})
		if !ok {
			break
		}
		if m.byKey {
			m.byKey = false
			clear(m.hoverIdx) // the entry under the pointer counts again
		}
	}
	prefix := strconv.Itoa(m.open - 1)
	for l := 0; ; l++ {
		items := s.items(l)
		if len(items) == 0 {
			return
		}
		m.level(l)
		hovered := false
		for i, it := range items {
			if it.Divider {
				continue
			}
			c := m.row(prefix + "/" + strconv.Itoa(i))
			if c.Clicked(gtx) {
				if len(it.Children) == 0 {
					s.choose(it)
					return
				}
				m.openSub(l, i)
			}
			if !c.Hovered() {
				continue
			}
			// Hovering an entry for a moment opens its submenu or closes
			// a sibling's, so moving diagonally toward a submenu doesn't
			// close it. Each happens once, so a resting pointer leaves the
			// arrow keys alone.
			hovered = true
			if m.byKey {
				m.hoverIdx[l], m.hoverAt[l] = i+1, time.Time{}
			} else if m.hoverIdx[l] != i+1 {
				m.hl[l], m.shown[l] = i, i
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
		if !hovered {
			m.hoverIdx[l] = 0
		}
		prefix += "/" + strconv.Itoa(m.sub[l])
	}
}

// Sizes of the panels.
const (
	mbWidth   unit.Dp = 220
	mbRow     unit.Dp = 36
	mbDivider unit.Dp = 9
	mbPad     unit.Dp = 6
	mbMargin  unit.Dp = 4 // to the edges of the window
)

// mbPanelAt is the place of a panel, relative to the bar.
type mbPanelAt struct {
	rect image.Rectangle
	left bool // submenus open to the left
}

// rowsHeight returns the height of entries.
func rowsHeight(gtx layout.Context, items []MenuNode) int {
	y := 0
	for _, it := range items {
		if it.Divider {
			y += gtx.Dp(mbDivider)
		} else {
			y += gtx.Dp(mbRow)
		}
	}
	return y
}

// window returns the part of the window that panels may use, relative to
// the bar, or an empty rectangle if it is unknown.
func (s MenuBarStyle) window(gtx layout.Context) image.Rectangle {
	r := &s.th.root
	if !r.active || !s.State.located {
		return image.Rectangle{}
	}
	return image.Rectangle{Max: r.size}.Inset(gtx.Dp(mbMargin)).Sub(s.State.origin)
}

// fit moves a span of the given size starting at pos into lo to hi.
func fit(pos, size, lo, hi int) int {
	return max(lo, min(pos, hi-size))
}

// place returns where the panel of menu i goes, and whether that is above
// the bar.
func (s MenuBarStyle) place(gtx layout.Context, win image.Rectangle, i int) (p mbPanelAt, above bool) {
	m := s.State
	title := image.Rectangle{Min: m.at[i], Max: m.at[i].Add(m.sizes[i])}
	gap := gtx.Dp(4)
	w, h := gtx.Dp(mbWidth), rowsHeight(gtx, s.Menus[i].Items)+2*gtx.Dp(mbPad)
	p.left = isRTL(gtx)
	x, y := title.Min.X, title.Max.Y+gap
	if p.left {
		x = title.Max.X - w
	}
	if !win.Empty() {
		x = fit(x, w, win.Min.X, win.Max.X)
		below, over := win.Max.Y-y, title.Min.Y-gap-win.Min.Y
		above = h > below && over > below
		free := below
		if above {
			free = over
		}
		h = min(h, max(free, gtx.Dp(160)))
		if above {
			y = title.Min.Y - gap - h
		}
	} else if r := &s.th.root; r.active && r.size.Y > 0 {
		h = min(h, max(r.size.Y-y, gtx.Dp(160)))
	}
	p.rect = image.Rect(x, y, x+w, y+h)
	return p, above
}

// placeSub returns where the submenu with items goes. y is the top of its
// entry's row, relative to the bar.
func (s MenuBarStyle) placeSub(gtx layout.Context, win image.Rectangle, parent mbPanelAt, y int, items []MenuNode) mbPanelAt {
	overlap := gtx.Dp(4)
	w, h := gtx.Dp(mbWidth), rowsHeight(gtx, items)+2*gtx.Dp(mbPad)
	right, left := parent.rect.Max.X-overlap, parent.rect.Min.X+overlap-w
	p := mbPanelAt{left: parent.left}
	y = min(max(y, parent.rect.Min.Y), parent.rect.Max.Y) - gtx.Dp(mbPad)
	if !win.Empty() {
		fitsLeft, fitsRight := left >= win.Min.X, right+w <= win.Max.X
		if p.left && !fitsLeft && fitsRight {
			p.left = false
		} else if !p.left && !fitsRight && fitsLeft {
			p.left = true
		}
		h = min(h, max(win.Dy(), gtx.Dp(160)))
		y = fit(y, h, win.Min.Y, win.Max.Y)
	} else if r := &s.th.root; r.active && r.size.Y > 0 {
		h = min(h, max(r.size.Y-2*gtx.Dp(mbMargin), gtx.Dp(160)))
	}
	x := right
	if p.left {
		x = left
	}
	if !win.Empty() {
		x = fit(x, w, win.Min.X, win.Max.X)
	}
	p.rect = image.Rect(x, y, x+w, y+h)
	return p
}

// panel draws the entries at level l, and the submenu that is open there.
func (s MenuBarStyle) panel(gtx layout.Context, l int, prefix string, p mbPanelAt, win image.Rectangle) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	m := s.State
	m.level(l)
	items := s.items(l)
	size := p.rect.Size()
	pad := gtx.Dp(mbPad)
	view := size.Sub(image.Pt(2*pad, 2*pad))
	list := m.lists[l]
	if h := m.hl[l]; h != m.shown[l] {
		m.shown[l] = h
		if h >= 0 && h < len(items) {
			s.reveal(gtx, list, items, h, view.Y)
		}
	}
	cg := gtx
	cg.Constraints = layout.Exact(view)
	off := opOffset(gtx, image.Pt(pad, pad))
	list.Layout(cg, len(items), func(gtx layout.Context, i int) layout.Dimensions {
		it := items[i]
		w := view.X
		if it.Divider {
			o := opOffset(gtx, image.Pt(0, gtx.Dp(4)))
			cg := gtx
			cg.Constraints = layout.Exact(image.Pt(w, 1))
			Divider(th)(cg)
			o.Pop()
			return layout.Dimensions{Size: image.Pt(w, gtx.Dp(mbDivider))}
		}
		if it.Disabled {
			gtx = gtx.Disabled()
		}
		gtx.Constraints = layout.Constraints{Min: image.Pt(w, 0), Max: image.Pt(w, gtx.Constraints.Max.Y)}
		if m.hl[l] == i || m.sub[l] == i {
			rect := image.Rectangle{Max: image.Pt(w, gtx.Dp(mbRow))}
			fillRRect(gtx, rect, gtx.Dp(th.Radius.Sm), WithAlpha(sc.Text, 0.06))
		}
		d := menuRow(gtx, th, m.row(prefix+"/"+strconv.Itoa(i)), it.MenuItem)
		if len(it.Children) > 0 {
			gs := gtx.Dp(16)
			kind := GlyphChevronRight
			if isRTL(gtx) {
				kind = GlyphChevronLeft
			}
			x := startX(gtx, d.Size.X, d.Size.X-gs-gtx.Dp(8), gs)
			o := opOffset(gtx, image.Pt(x, (d.Size.Y-gs)/2))
			Glyph(kind, 16, sc.TextMuted)(gtx)
			o.Pop()
		}
		return d
	})
	off.Pop()
	// Notice when the pointer moves over the panel.
	pass := pointer.PassOp{}.Push(gtx.Ops)
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &m.byKey)
	area.Pop()
	pass.Pop()
	if i := m.sub[l]; i >= 0 && i < len(items) && len(items[i].Children) > 0 {
		scroll := rowsHeight(gtx, items[:min(list.Position.First, len(items))]) + list.Position.Offset
		y := p.rect.Min.Y + pad + rowsHeight(gtx, items[:i]) - scroll
		sub := s.placeSub(gtx, win, p, y, items[i].Children)
		rec := op.Record(gtx.Ops)
		op.Offset(sub.rect.Min.Sub(p.rect.Min)).Add(gtx.Ops)
		s.subPanel(gtx, l+1, prefix+"/"+strconv.Itoa(i), sub, win)
		op.Defer(gtx.Ops, rec.Stop())
	}
	return layout.Dimensions{Size: size}
}

// reveal scrolls list, which is view pixels tall, so that entry i shows.
func (s MenuBarStyle) reveal(gtx layout.Context, list *layout.List, items []MenuNode, i, view int) {
	pos := &list.Position
	top := rowsHeight(gtx, items[:i])
	bottom := top + rowsHeight(gtx, items[i:i+1])
	scroll := rowsHeight(gtx, items[:min(pos.First, len(items))]) + pos.Offset
	switch {
	case top < scroll:
		scroll = top
	case bottom > scroll+view:
		scroll = bottom - view
	default:
		return
	}
	first := 0
	for first < i {
		h := rowsHeight(gtx, items[first:first+1])
		if scroll < h {
			break
		}
		scroll -= h
		first++
	}
	pos.First, pos.Offset, pos.BeforeEnd = first, scroll, true
}

// subPanel draws a raised submenu panel at the origin.
func (s MenuBarStyle) subPanel(gtx layout.Context, l int, prefix string, p mbPanelAt, win image.Rectangle) {
	th := s.th
	sc := &th.Scheme
	rec := op.Record(gtx.Ops)
	d := s.panel(gtx, l, prefix, p, win)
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
