// SPDX-License-Identifier: Apache-2.0

//go:build linux || freebsd || openbsd || netbsd

package fishapp

import (
	"errors"
	"fmt"
	"image"
	"os"
	"sync"
	"sync/atomic"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	sniPath  = dbus.ObjectPath("/StatusNotifierItem")
	sniIface = "org.kde.StatusNotifierItem"
	menuPath = dbus.ObjectPath("/MenuBar")
	menuIf   = "com.canonical.dbusmenu"
)

var trayCount atomic.Int32

// pixmap is one size of an icon, as StatusNotifierItem sends it:
// ARGB32 in network byte order.
type pixmap struct {
	W, H int32
	Data []byte
}

type sniTray struct {
	conn  *dbus.Conn
	name  string
	opts  TrayOptions
	props *prop.Properties

	mu       sync.Mutex
	items    []MenuItem
	ids      menuIDs
	layout   map[int32]*menuNode
	revision uint32
}

type menuNode struct {
	props    map[string]dbus.Variant
	children []int32
}

func pixmaps(img image.Image) []pixmap {
	if img == nil {
		return []pixmap{}
	}
	var out []pixmap
	for _, s := range []int{16, 22, 24, 32, 48, 64} {
		n := scaled(img, s)
		data := make([]byte, 4*s*s)
		for i := 0; i < s*s; i++ {
			p := n.Pix[4*i : 4*i+4]
			data[4*i], data[4*i+1], data[4*i+2], data[4*i+3] = p[3], p[0], p[1], p[2]
		}
		out = append(out, pixmap{int32(s), int32(s), data})
	}
	return out
}

func newTray(o TrayOptions) (trayImpl, error) {
	conn, err := sessionBus()
	if err != nil {
		return nil, fmt.Errorf("fishapp: no session bus for the tray: %w", err)
	}
	t := &sniTray{conn: conn, opts: o, layout: map[int32]*menuNode{}}
	t.name = fmt.Sprintf("org.kde.StatusNotifierItem-%d-%d", os.Getpid(), trayCount.Add(1))
	tooltip := func(s string) any {
		return struct {
			Icon   string
			Pixmap []pixmap
			Title  string
			Text   string
		}{"", []pixmap{}, s, ""}
	}
	props := prop.Map{
		sniIface: {
			"Category":   {Value: "ApplicationStatus"},
			"Id":         {Value: o.ID},
			"Title":      {Value: o.Title},
			"Status":     {Value: "Active"},
			"WindowId":   {Value: int32(0)},
			"IconName":   {Value: ""},
			"IconPixmap": {Value: pixmaps(o.Icon)},
			"ToolTip":    {Value: tooltip(o.Tooltip)},
			"ItemIsMenu": {Value: o.OnActivate == nil},
			"Menu":       {Value: menuPath},
		},
		menuIf: {
			"Version":       {Value: uint32(3)},
			"TextDirection": {Value: "ltr"},
			"Status":        {Value: "normal"},
			"IconThemePath": {Value: []string{}},
		},
	}
	if err := conn.Export((*sniMethods)(t), sniPath, sniIface); err != nil {
		conn.Close()
		return nil, err
	}
	if err := conn.Export((*menuMethods)(t), menuPath, menuIf); err != nil {
		conn.Close()
		return nil, err
	}
	pr, err := prop.Export(conn, sniPath, prop.Map{sniIface: props[sniIface]})
	if err != nil {
		conn.Close()
		return nil, err
	}
	t.props = pr
	if _, err := prop.Export(conn, menuPath, prop.Map{menuIf: props[menuIf]}); err != nil {
		conn.Close()
		return nil, err
	}
	conn.Export(introspect.NewIntrospectable(&introspect.Node{
		Name: string(sniPath),
		Interfaces: []introspect.Interface{introspect.IntrospectData, prop.IntrospectData,
			{Name: sniIface, Methods: introspect.Methods((*sniMethods)(t)), Properties: pr.Introspection(sniIface)}},
	}), sniPath, "org.freedesktop.DBus.Introspectable")
	t.setItems(o.Menu)
	if r, err := conn.RequestName(t.name, dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		conn.Close()
		return nil, fmt.Errorf("fishapp: can't own %s: %v", t.name, err)
	}
	watcher := conn.Object("org.kde.StatusNotifierWatcher", "/StatusNotifierWatcher")
	if err := watcher.Call("org.kde.StatusNotifierWatcher.RegisterStatusNotifierItem", 0, t.name).Err; err != nil {
		conn.Close()
		return nil, fmt.Errorf("fishapp: no tray host (StatusNotifierWatcher); on GNOME install the AppIndicator extension: %w", err)
	}
	return t, nil
}

// setItems rebuilds the menu's layout.
func (t *sniTray) setItems(items []MenuItem) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.items = items
	t.layout = map[int32]*menuNode{0: {props: map[string]dbus.Variant{"children-display": dbus.MakeVariant("submenu")}}}
	t.ids.number(items, func(id int32, it *MenuItem, parent int32) {
		p := map[string]dbus.Variant{}
		if it.Separator {
			p["type"] = dbus.MakeVariant("separator")
		} else {
			p["label"] = dbus.MakeVariant(it.Label)
			p["enabled"] = dbus.MakeVariant(!it.Disabled)
			if it.Checkable {
				p["toggle-type"] = dbus.MakeVariant("checkmark")
				state := int32(0)
				if it.Checked {
					state = 1
				}
				p["toggle-state"] = dbus.MakeVariant(state)
			}
			if len(it.Items) > 0 {
				p["children-display"] = dbus.MakeVariant("submenu")
			}
		}
		t.layout[id] = &menuNode{props: p}
		t.layout[parent].children = append(t.layout[parent].children, id)
	})
	t.revision++
}

func (t *sniTray) setMenu(items []MenuItem) error {
	t.setItems(items)
	t.mu.Lock()
	rev := t.revision
	t.mu.Unlock()
	return t.conn.Emit(menuPath, menuIf+".LayoutUpdated", rev, int32(0))
}

func (t *sniTray) setIcon(img image.Image) error {
	t.props.SetMust(sniIface, "IconPixmap", pixmaps(img))
	return t.conn.Emit(sniPath, sniIface+".NewIcon")
}

func (t *sniTray) setTooltip(s string) error {
	t.props.SetMust(sniIface, "ToolTip", struct {
		Icon   string
		Pixmap []pixmap
		Title  string
		Text   string
	}{"", []pixmap{}, s, ""})
	return t.conn.Emit(sniPath, sniIface+".NewToolTip")
}

func (t *sniTray) notify(title, body string) error {
	return notifyOn(t.conn, t.opts.Title, title, body)
}

func (t *sniTray) close() error { return t.conn.Close() }

// sniMethods are the StatusNotifierItem methods.
type sniMethods sniTray

func (s *sniMethods) Activate(x, y int32) *dbus.Error {
	if f := s.opts.OnActivate; f != nil {
		go f()
	}
	return nil
}

func (s *sniMethods) SecondaryActivate(x, y int32) *dbus.Error { return nil }
func (s *sniMethods) ContextMenu(x, y int32) *dbus.Error       { return nil }
func (s *sniMethods) Scroll(delta int32, orientation string) *dbus.Error {
	return nil
}

// menuMethods are the com.canonical.dbusmenu methods.
type menuMethods sniTray

// menuLayout is dbusmenu's (ia{sv}av).
type menuLayout struct {
	ID       int32
	Props    map[string]dbus.Variant
	Children []dbus.Variant
}

func (m *menuMethods) build(id int32, depth int32) menuLayout {
	n := m.layout[id]
	l := menuLayout{ID: id, Props: n.props, Children: []dbus.Variant{}}
	if depth == 0 {
		return l
	}
	for _, c := range n.children {
		l.Children = append(l.Children, dbus.MakeVariant(m.build(c, depth-1)))
	}
	return l
}

func (m *menuMethods) GetLayout(parent int32, depth int32, names []string) (uint32, menuLayout, *dbus.Error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.layout[parent] == nil {
		return 0, menuLayout{}, dbus.MakeFailedError(errors.New("no such item"))
	}
	if depth < 0 {
		depth = 1 << 30
	}
	return m.revision, m.build(parent, depth), nil
}

type groupProps struct {
	ID    int32
	Props map[string]dbus.Variant
}

func (m *menuMethods) GetGroupProperties(ids []int32, names []string) ([]groupProps, *dbus.Error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []groupProps
	for _, id := range ids {
		if n := m.layout[id]; n != nil {
			out = append(out, groupProps{id, n.props})
		}
	}
	return out, nil
}

func (m *menuMethods) GetProperty(id int32, name string) (dbus.Variant, *dbus.Error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if n := m.layout[id]; n != nil {
		if v, ok := n.props[name]; ok {
			return v, nil
		}
	}
	return dbus.Variant{}, dbus.MakeFailedError(errors.New("no such property"))
}

func (m *menuMethods) Event(id int32, event string, data dbus.Variant, ts uint32) *dbus.Error {
	if event == "clicked" {
		m.ids.clicked(id)
	}
	return nil
}

type menuEvent struct {
	ID    int32
	Event string
	Data  dbus.Variant
	Time  uint32
}

func (m *menuMethods) EventGroup(events []menuEvent) ([]int32, *dbus.Error) {
	var missing []int32
	for _, e := range events {
		m.mu.Lock()
		_, ok := m.layout[e.ID]
		m.mu.Unlock()
		if !ok {
			missing = append(missing, e.ID)
			continue
		}
		m.Event(e.ID, e.Event, e.Data, e.Time)
	}
	return missing, nil
}

func (m *menuMethods) AboutToShow(id int32) (bool, *dbus.Error) { return false, nil }

func (m *menuMethods) AboutToShowGroup(ids []int32) ([]int32, []int32, *dbus.Error) {
	return []int32{}, []int32{}, nil
}
