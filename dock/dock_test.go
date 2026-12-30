// SPDX-License-Identifier: Apache-2.0

package dock

import (
	"fmt"
	"image"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

// shape writes a layout compactly: groups as [a b*], with the front
// panel starred, splits as (H x y) or (V x y).
func shape(n *Node) string {
	if n == nil {
		return "nil"
	}
	if n.IsSplit() {
		a := "H"
		if n.Axis == layout.Vertical {
			a = "V"
		}
		return "(" + a + " " + shape(n.First) + " " + shape(n.Second) + ")"
	}
	var b strings.Builder
	b.WriteString("[")
	for i, p := range n.Panels {
		if i > 0 {
			b.WriteString(" ")
		}
		b.WriteString(p)
		if i == n.Active {
			b.WriteString("*")
		}
	}
	b.WriteString("]")
	return b.String()
}

func TestMove(t *testing.T) {
	layoutOf := func() (*Node, *Node, *Node) {
		a, b := Group("tools"), Group("layers", "history", "color")
		return Row(0.3, a, b), a, b
	}
	for _, c := range []struct {
		name string
		do   func() *Node
		want string
	}{
		{"tab to another group", func() *Node { r, a, _ := layoutOf(); return move(r, "history", a, Center, -1) }, "(H [tools history*] [layers* color])"},
		{"last tab empties its group", func() *Node { r, _, b := layoutOf(); return move(r, "tools", b, Center, 0) }, "[tools* layers history color]"},
		{"to the right of a group", func() *Node { r, a, _ := layoutOf(); return move(r, "color", a, Right, -1) }, "(H (H [tools*] [color*]) [layers* history])"},
		{"below its own group", func() *Node { r, _, b := layoutOf(); return move(r, "history", b, Bottom, -1) }, "(H [tools*] (V [layers* color] [history*]))"},
		{"reorder within a group", func() *Node { r, _, b := layoutOf(); return move(r, "layers", b, Center, 3) }, "(H [tools*] [history color layers*])"},
		{"an only panel beside itself", func() *Node { r, a, _ := layoutOf(); return move(r, "tools", a, Left, -1) }, "(H [tools*] [layers* history color])"},
		{"unknown panel", func() *Node { r, a, _ := layoutOf(); return move(r, "nope", a, Center, -1) }, "(H [tools*] [layers* history color])"},
	} {
		if got := shape(c.do()); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestSaveLoad(t *testing.T) {
	var w Workspace
	w.Root = Row(0.25, Group("tools"), Column(0.6, Group("canvas"), Group("layers", "history")))
	w.Root.Second.Second.Active = 1
	w.Root.split.Ratio = 0.4 // as if the user moved the divider
	data, err := w.Save()
	if err != nil {
		t.Fatal(err)
	}
	var w2 Workspace
	if err := w2.Load(data); err != nil {
		t.Fatal(err)
	}
	if shape(w2.Root) != shape(w.Root) || w2.Root.Ratio != 0.4 || w2.Root.Second.Ratio != 0.6 {
		t.Fatalf("loaded %s ratio %v, saved %s", shape(w2.Root), w2.Root.Ratio, data)
	}
	// Unknown and repeated panels are dropped, and empty groups go.
	if err := w2.Load([]byte(`{"axis":0,"First":{"panels":["old"]},"Second":{"panels":["tools","tools","canvas"],"active":5}}`), "tools", "canvas"); err != nil {
		t.Fatal(err)
	}
	if got := shape(w2.Root); got != "[tools canvas*]" {
		t.Fatalf("pruned layout %s", got)
	}
	for _, bad := range []string{`nope`, `null`, `{"First":{"panels":["a"]}}`} {
		if err := w2.Load([]byte(bad)); err == nil {
			t.Errorf("Load(%s) did not fail", bad)
		}
	}
}

func TestShowClose(t *testing.T) {
	var w Workspace
	w.Root = Row(0, Group("a"), Group("b", "c"))
	w.Show("c")
	if !w.Front("c") {
		t.Fatal("Show did not bring c to the front")
	}
	w.Close("a")
	if got := shape(w.Root); got != "[b c*]" {
		t.Fatalf("after Close(a): %s", got)
	}
	w.Show("a")
	if got := shape(w.Root); got != "[b c a*]" || !w.Has("a") {
		t.Fatalf("after Show(a): %s", got)
	}
	w.Close("a")
	w.Close("b")
	w.Close("c")
	if w.Root != nil {
		t.Fatalf("all closed: %s", shape(w.Root))
	}
	w.Show("z")
	if got := shape(w.Root); got != "[z*]" {
		t.Fatalf("Show into an empty workspace: %s", got)
	}
}

type harness struct {
	th  *fish.Theme
	w   Workspace
	r   input.Router
	ops op.Ops
	now time.Time
}

func (h *harness) panels() []Panel {
	ps := []Panel{}
	for _, id := range []string{"tools", "layers", "history", "color"} {
		ps = append(ps, Panel{ID: id, Title: strings.ToUpper(id[:1]) + id[1:], Closable: id == "color", Floatable: id == "history", Content: func(gtx layout.Context) layout.Dimensions {
			return fish.Text(h.th, fish.Body, "Panel "+id).Layout(gtx)
		}})
	}
	return ps
}

func (h *harness) frame() {
	h.ops.Reset()
	h.now = h.now.Add(16 * time.Millisecond)
	gtx := layout.Context{Ops: &h.ops, Now: h.now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(801, 400)), Source: h.r.Source()}
	h.th.Root(gtx, WorkspaceOf(h.th, &h.w, h.panels()...).Layout)
	h.r.Frame(&h.ops)
}

func (h *harness) frames(n int) {
	for i := 0; i < n; i++ {
		h.frame()
	}
}

func newHarness() *harness {
	h := &harness{th: fish.NewTheme(fish.WithSystemFonts(false)), now: time.Unix(1e6, 0)}
	h.w.Root = Row(0.5, Group("tools"), Group("layers", "history", "color"))
	return h
}

func (h *harness) drag(from, to f32.Point) {
	h.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: from})
	h.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: from})
	h.frame()
	// A small move over the tab starts the drag, as a hand does.
	h.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: from.Add(f32.Pt(2, 1))})
	h.frame()
	for i := 1; i <= 6; i++ {
		h.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: from.Add(to.Sub(from).Mul(float32(i) / 6))})
		h.frame()
	}
	h.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: to})
	h.frames(4)
}

func TestWorkspaceDragAndTabs(t *testing.T) {
	h := newHarness()
	h.frames(2)
	// The right group's tabs start at x = 401; "Layers" is the first.
	right := h.w.Root.Second
	if len(right.tags) != 3 {
		t.Fatalf("%d tabs", len(right.tags))
	}
	// A click on the second tab brings it to the front.
	h.r.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(475, 16)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(475, 16)},
	)
	h.frames(2)
	if right.Active != 1 || !h.w.Changed() {
		t.Fatalf("after clicking the second tab: %s", shape(h.w.Root))
	}
	// Drag "Layers" onto the left group's bottom zone.
	h.drag(f32.Pt(420, 16), f32.Pt(200, 380))
	if got := shape(h.w.Root); got != "(H (V [tools*] [layers*]) [history* color])" {
		t.Fatalf("after dragging Layers below Tools: %s", got)
	}
	if h.w.Dragging() != "" {
		t.Fatal("still dragging after the drop")
	}
	// Drag "Tools" onto the right group's tab strip, after its tabs.
	h.drag(f32.Pt(420-400+5, 16), f32.Pt(780, 16))
	if got := shape(h.w.Root); got != "(H [layers*] [history color tools*])" {
		t.Fatalf("after dragging Tools to the tab strip: %s", got)
	}
	// A drag back to where it started only chooses the tab.
	h.drag(f32.Pt(420, 16), f32.Pt(420, 16))
	if got := shape(h.w.Root); got != "(H [layers*] [history* color tools])" {
		t.Fatalf("a drag back to its own tab: %s", got)
	}
}

func TestWorkspaceCloseAndKeys(t *testing.T) {
	h := newHarness()
	h.frames(2)
	right := h.w.Root.Second
	// Keys: focus the first right tab, then Right twice.
	h.r.Source().Execute(key.FocusCmd{Tag: &right.tags[0]})
	h.frame()
	h.r.Queue(key.Event{Name: key.NameRightArrow, State: key.Press}, key.Event{Name: key.NameRightArrow, State: key.Press})
	h.frames(2)
	if right.Active != 2 {
		t.Fatalf("after two Right presses: %s", shape(h.w.Root))
	}
	// "Color" is closable. Its close button sits at the end of its tab,
	// whose width depends on the font, so look for it from the right.
	closed := false
	for px := 790; px > 401 && !closed; px -= 3 {
		h.r.Queue(
			pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(float32(px), 16)},
			pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(float32(px), 16)},
		)
		h.frames(2)
		if id, ok := h.w.Closed(); ok {
			if id != "color" {
				t.Fatalf("closed %q", id)
			}
			closed = true
		}
	}
	if !closed || h.w.Has("color") {
		t.Fatalf("Color was not closed: %s", shape(h.w.Root))
	}
	if got := shape(h.w.Root); got != "(H [tools*] [layers history*])" {
		t.Fatalf("after closing Color: %s", got)
	}
	if !reflect.DeepEqual(h.w.Root.Second.Panels, []string{"layers", "history"}) {
		t.Fatal("panels changed")
	}
}

// A quick hand: the first move after the press already leaves the tab.
func TestWorkspaceQuickDrag(t *testing.T) {
	h := newHarness()
	h.w.Root = Row(0.5, Group("tools", "layers"), Group("history"))
	h.frames(2)
	from := f32.Pt(80, 16) // the Layers tab
	h.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: from})
	h.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: from})
	h.frame()
	for i := 1; i <= 8; i++ {
		h.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(float32(80+i*85), float32(16+i*30))})
		h.frame()
	}
	h.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(760, 256)})
	h.frames(4)
	if got := shape(h.w.Root); got != "(H [tools*] (H [history*] [layers*]))" {
		t.Fatalf("after a quick drag to the right side of History: %s", got)
	}
}

func TestFloatAndDock(t *testing.T) {
	var w Workspace
	w.Root = Row(0.5, Group("tools"), Group("layers", "history"))
	w.Float("history")
	if got := shape(w.Root); got != "(H [tools*] [layers*])" {
		t.Fatalf("after floating History: %s", got)
	}
	if !w.Floats("history") || !w.Has("history") || !w.Front("history") || len(w.Floating) != 1 {
		t.Fatal("History must be in a floating group")
	}
	w.Float("tools")
	if got := shape(w.Root); got != "[layers*]" || len(w.Floating) != 2 {
		t.Fatalf("after floating Tools: %s, %d floating", got, len(w.Floating))
	}
	// Saved and loaded, in the new form and the old.
	data, err := w.Save()
	if err != nil {
		t.Fatal(err)
	}
	var w2 Workspace
	if err := w2.Load(data, "tools", "layers"); err != nil {
		t.Fatal(err)
	}
	if got := shape(w2.Root); got != "[layers*]" || len(w2.Floating) != 1 || w2.Floating[0].Group.Panels[0] != "tools" {
		t.Fatalf("loaded: %s, %d floating (history is unknown and dropped)", got, len(w2.Floating))
	}
	if err := w2.Load([]byte(`{"panels":["a","b"],"active":1}`)); err != nil || shape(w2.Root) != "[a b*]" || len(w2.Floating) != 0 {
		t.Fatalf("an old layout loads: %v %s", err, shape(w2.Root))
	}
	// Docked back: into the layout; the empty float goes away.
	w.Dock("history")
	if w.Floats("history") || !w.Has("history") || len(w.Floating) != 1 {
		t.Fatalf("after docking History: %s, %d floating", shape(w.Root), len(w.Floating))
	}
	w.Close("tools")
	if w.Has("tools") || len(w.Floating) != 0 {
		t.Fatal("closing a floating panel removes it and its window")
	}
}

// The float button on a tab, the dock button in the floating window, and
// dragging a tab out of the workspace.
func TestFloatButtonsAndDragOut(t *testing.T) {
	h := newHarness()
	h.frames(2)
	// The History tab's float button: look along the right group's tabs.
	for px := 401; px < 800 && !h.w.Floats("history"); px += 3 {
		h.r.Queue(
			pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(float32(px), 16)},
			pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(float32(px), 16)},
		)
		h.frames(2)
	}
	if !h.w.Floats("history") {
		t.Fatalf("no float button floated History: %s", shape(h.w.Root))
	}
	// Its window: the dock button puts it back.
	var r input.Router
	var ops op.Ops
	f := h.w.Floating[0]
	floatFrame := func() {
		ops.Reset()
		h.now = h.now.Add(16 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Now: h.now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(300, 300)), Source: r.Source()}
		h.th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
			return WorkspaceOf(h.th, &h.w, h.panels()...).FloatLayout(gtx, f)
		})
		r.Frame(&ops)
	}
	floatFrame()
	for px := 0; px < 300 && h.w.Floats("history"); px += 3 {
		r.Queue(
			pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(float32(px), 16)},
			pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(float32(px), 16)},
		)
		floatFrame()
		floatFrame()
	}
	if h.w.Floats("history") || !h.w.Has("history") || len(h.w.Floating) != 0 {
		t.Fatalf("the dock button didn't put History back: %s", shape(h.w.Root))
	}
	h.frames(2)
	// Dragging History out of the workspace floats it; Tools is not
	// floatable and stays.
	h.w.Root = Row(0.5, Group("tools"), Group("history", "layers"))
	h.frames(2)
	h.drag(f32.Pt(415, 16), f32.Pt(900, 200))
	if !h.w.Floats("history") {
		t.Fatalf("dragging History out didn't float it: %s", shape(h.w.Root))
	}
	h.drag(f32.Pt(15, 16), f32.Pt(900, 200))
	if h.w.Floats("tools") || !h.w.Has("tools") {
		t.Fatalf("Tools is not floatable: %s", shape(h.w.Root))
	}
}

// BenchmarkManyTabs draws a group of 500 tabs. Each tab finds its panel
// by ID through a map, not by going through every panel.
func BenchmarkManyTabs(b *testing.B) {
	ps := make([]Panel, 500)
	ids := make([]string, len(ps))
	for i := range ps {
		ids[i] = fmt.Sprintf("p%d", i)
		ps[i] = Panel{ID: ids[i], Title: fmt.Sprintf("Panel %d", i), Content: func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Min} }}
	}
	w := &Workspace{Root: Group(ids...)}
	th := fish.NewTheme()
	win := fishtest.New(b, func(gtx layout.Context) layout.Dimensions {
		return WorkspaceOf(th, w, ps...).Layout(gtx)
	}, fishtest.Theme(th), fishtest.Size(4000, 1000))
	win.Frames(2)
	for b.Loop() {
		win.Frame()
	}
}
