// SPDX-License-Identifier: Apache-2.0

// Package studio is Fish Studio's window: an outline of the screen, a
// palette of widgets, a live preview, an inspector for the selected
// widget and the screen's theme, and the Go code Studio writes.
package studio

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/fonts"
	"github.com/Poseidoncode/fish/studio/doc"
	"github.com/Poseidoncode/fish/studio/render"
)

// Host is what Studio needs from the program around it: file dialogs.
// Open and SaveAs start a dialog; the program calls Studio.Load or
// Studio.Saved when it ends.
type Host interface {
	Open()
	SaveAs(name string, src []byte)
}

// Studio is the window's state.
type Studio struct {
	th   *fish.Theme
	Host Host

	screen *doc.Screen
	// Path is the file the screen is saved in; empty until it is saved.
	Path  string
	saved []byte
	// savedV counts changes of saved; dirty caches Dirty for the toolbar
	// at version dirtyV and savedV dirtySaved.
	savedV             int
	dirty, dirtyKnown  bool
	dirtyV, dirtySaved int

	undo, redo []snapshot
	editKey    string // the property being typed in, to merge keystrokes into one undo step

	sel     *doc.Node
	loaded  *doc.Node // the node the inspector's fields show
	loadedV int
	version int

	preview        render.Preview
	previewTheme   *fish.Theme
	previewThemeOf doc.Theme
	toasts         fish.Toaster
	keys           fish.Shortcuts

	// Widgets.
	newMenu                     fish.Menu
	newBtn, openBtn, saveBtn    widget.Clickable
	undoBtn, redoBtn            widget.Clickable
	mode                        fish.ButtonGroup
	tabs                        fish.Tabs
	outer, inner                fish.Split
	palette                     []widget.Clickable
	outline                     []widget.Clickable
	outlineList, paletteList    widget.List
	inspectList, codeList       widget.List
	up, down, del, dup, wrap    widget.Clickable
	fText, fHint, fName, fOpts  fish.Field
	fMin, fMax, fWeight         fish.Field
	fType, fPkg                 fish.Field
	role, gap, align            fish.Select
	muted                       widget.Bool
	useTheme, dark, hc, compact widget.Bool
	accent                      fish.Select
	radius, scale               widget.Float
}

type snapshot struct {
	screen *doc.Screen
	sel    []int
}

// New returns Studio with a new screen made from the Settings starter.
func New(th *fish.Theme) *Studio {
	s := &Studio{th: th}
	s.outer.Ratio, s.inner.Ratio = 0.24, 0.66
	s.mode.Selected = []bool{true, false}
	s.outlineList.Axis = layout.Vertical
	s.paletteList.Axis = layout.Vertical
	s.inspectList.Axis = layout.Vertical
	s.codeList.Axis = layout.Vertical
	s.keys.Add("undo", fish.Shortcut{Name: "Z", Modifiers: key.ModShortcut})
	s.keys.Add("redo", fish.Shortcut{Name: "Z", Modifiers: key.ModShortcut | key.ModShift}, fish.Shortcut{Name: "Y", Modifiers: key.ModShortcut})
	s.keys.Add("save", fish.Shortcut{Name: "S", Modifiers: key.ModShortcut})
	s.keys.Add("open", fish.Shortcut{Name: "O", Modifiers: key.ModShortcut})
	s.keys.Add("delete", fish.Shortcut{Name: key.NameDeleteForward}, fish.Shortcut{Name: key.NameDeleteBackward})
	for _, f := range []*fish.Field{&s.fText, &s.fHint, &s.fName, &s.fOpts, &s.fMin, &s.fMax, &s.fWeight, &s.fType, &s.fPkg} {
		f.Editor.SingleLine = true
	}
	s.Reset(doc.Starter("Settings", "ui"))
	return s
}

// Screen returns the screen being edited.
func (s *Studio) Screen() *doc.Screen { return s.screen }

// Reset starts over with a new, unsaved screen.
func (s *Studio) Reset(sc *doc.Screen) {
	s.screen, s.Path, s.saved = sc, "", nil
	s.savedV++
	s.undo, s.redo = nil, nil
	s.selectNode(nil)
	s.version++
}

// Load opens a screen from a Go file's source. name is its path, if
// Studio can write it back there.
func (s *Studio) Load(name string, src []byte) error {
	sc, err := doc.Parse(src)
	if err != nil {
		if errors.Is(err, doc.ErrNotScreen) {
			return fmt.Errorf("%s holds no screen Studio can read. Studio opens Go files it wrote, and files written like them", filepath.Base(name))
		}
		return err
	}
	s.Reset(sc)
	s.Path = name
	if out, err := doc.Generate(sc); err == nil {
		s.saved = out
		s.savedV++
	}
	if sc.LayoutKept() {
		s.toasts.Push(fish.Caution, "Layout kept as written", "Studio couldn't read this screen's Layout method, so it keeps it as written. The rest can be changed here.")
	}
	return nil
}

// Source returns the Go code of the screen.
func (s *Studio) Source() ([]byte, error) { return doc.Generate(s.screen) }

// Dirty reports whether the screen changed since it was opened or saved.
func (s *Studio) Dirty() bool {
	src, err := s.Source()
	return err != nil || !bytes.Equal(src, s.saved)
}

// dirtyCached is Dirty for the toolbar, which asks in every frame: it
// writes the screen as Go again only after an edit or a save, as writing
// and formatting a large screen takes milliseconds.
func (s *Studio) dirtyCached() bool {
	if s.dirtyKnown && s.dirtyV == s.version && s.dirtySaved == s.savedV {
		return s.dirty
	}
	s.dirty, s.dirtyKnown, s.dirtyV, s.dirtySaved = s.Dirty(), true, s.version, s.savedV
	return s.dirty
}

// Saved tells Studio that src was saved at path.
func (s *Studio) Saved(path string, src []byte) {
	s.Path, s.saved = path, src
	s.savedV++
	msg := ""
	if path != "" {
		msg = filepath.Base(path)
	}
	s.toasts.Push(fish.Positive, "Saved", msg)
}

// Save writes the screen to its file, or asks where to save it.
func (s *Studio) Save() {
	src, err := s.Source()
	if err != nil {
		s.toasts.Push(fish.Critical, "Not saved", err.Error())
		return
	}
	if s.Path == "" {
		if s.Host != nil {
			s.Host.SaveAs(strings.ToLower(s.screen.Type)+".go", src)
		}
		return
	}
	if err := os.WriteFile(s.Path, src, 0o644); err != nil {
		s.toasts.Push(fish.Critical, "Not saved", err.Error())
		return
	}
	s.Saved(s.Path, src)
}

// Selected returns the selected node.
func (s *Studio) Selected() *doc.Node { return s.sel }

func (s *Studio) selectNode(n *doc.Node) {
	s.sel = n
	s.preview.Selected = n
	s.editKey = ""
}

// change records an undo step before an edit. Edits with the same key
// in a row, such as the keystrokes typed into one field, make one step.
func (s *Studio) change(key string) {
	s.version++
	if key != "" && key == s.editKey {
		return
	}
	s.editKey = key
	s.undo = append(s.undo, snapshot{screen: s.screen.Clone(), sel: s.screen.Path(s.sel)})
	if len(s.undo) > 200 {
		s.undo = s.undo[1:]
	}
	s.redo = nil
}

// Undo takes back the last edit.
func (s *Studio) Undo() { s.step(&s.undo, &s.redo) }

// Redo makes the edit Undo took back again.
func (s *Studio) Redo() { s.step(&s.redo, &s.undo) }

func (s *Studio) step(from, to *[]snapshot) {
	if len(*from) == 0 {
		return
	}
	last := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	*to = append(*to, snapshot{screen: s.screen.Clone(), sel: s.screen.Path(s.sel)})
	s.screen = last.screen
	s.selectNode(s.screen.At(last.sel))
	s.loaded = nil
	s.version++
}

// Add puts a new node of kind k after the selection, or into it when
// it is an empty column, row, card or inset; it returns the node.
func (s *Studio) Add(k doc.Kind) *doc.Node {
	if s.screen.LayoutKept() {
		return nil
	}
	s.change("")
	n := doc.New(k)
	if k.Control() {
		n.Name = s.screen.Name(n.Text, k)
		if k == doc.Table {
			n.Name = s.screen.Name("table", k)
		}
	}
	target := s.sel
	if target == nil {
		target = s.screen.Root
		for target.Kind == doc.Inset || target.Kind == doc.Card {
			if len(target.Children) == 0 {
				break
			}
			target = target.Children[0]
		}
	}
	switch {
	case (target.Kind == doc.Column || target.Kind == doc.Row) && (target == s.screen.Root || len(target.Children) == 0 || s.sel == nil):
		target.Children = append(target.Children, n)
	case (target.Kind == doc.Card || target.Kind == doc.Inset) && len(target.Children) == 0:
		target.Children = []*doc.Node{n}
	default:
		parent, i := s.screen.Parent(target)
		if parent == nil || parent.Kind == doc.Card || parent.Kind == doc.Inset {
			// The root, or the only child of a card: wrap both in a column.
			col := doc.New(doc.Column)
			col.Children = []*doc.Node{target, n}
			if parent == nil {
				s.screen.Root = col
			} else {
				parent.Children[i] = col
			}
		} else {
			parent.Children = slices.Insert(parent.Children, i+1, n)
		}
	}
	s.selectNode(n)
	return n
}

// Delete removes the selected node.
func (s *Studio) Delete() {
	parent, i := s.screen.Parent(s.sel)
	if parent == nil {
		return
	}
	s.change("")
	parent.Children = slices.Delete(parent.Children, i, i+1)
	if len(parent.Children) > 0 {
		s.selectNode(parent.Children[min(i, len(parent.Children)-1)])
	} else {
		s.selectNode(parent)
	}
}

// Move moves the selected node up (-1) or down (+1) among its siblings.
func (s *Studio) Move(d int) {
	parent, i := s.screen.Parent(s.sel)
	if parent == nil || i+d < 0 || i+d >= len(parent.Children) {
		return
	}
	s.change("")
	parent.Children[i], parent.Children[i+d] = parent.Children[i+d], parent.Children[i]
}

// Duplicate puts a copy of the selected node after it, with new names.
func (s *Studio) Duplicate() {
	parent, i := s.screen.Parent(s.sel)
	if parent == nil || parent.Kind == doc.Card || parent.Kind == doc.Inset {
		return
	}
	s.change("")
	c := s.sel.Clone()
	c.Walk(func(n, _ *doc.Node) bool {
		if n.Kind.Control() {
			n.Name = s.screen.Name(n.Name, n.Kind)
		}
		return true
	})
	parent.Children = slices.Insert(parent.Children, i+1, c)
	s.selectNode(c)
}

// Wrap puts the selected node on a card.
func (s *Studio) Wrap() {
	n := s.sel
	if n == nil {
		return
	}
	s.change("")
	card := doc.New(doc.Card)
	card.Weight, n.Weight = n.Weight, 0
	card.Children = []*doc.Node{n}
	if parent, i := s.screen.Parent(n); parent != nil {
		parent.Children[i] = card
	} else {
		s.screen.Root = card
	}
	s.selectNode(card)
}

// Layout draws the window.
func (s *Studio) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	s.update(gtx)
	paint.Fill(gtx.Ops, th.Scheme.Background)
	full := gtx.Constraints.Max
	d := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(s.toolbar),
		layout.Rigid(fish.Divider(th)),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if s.tabs.Selected == 1 {
				return s.code(gtx)
			}
			return fish.SplitOf(th, &s.outer, s.left, fish.SplitOf(th, &s.inner, s.center, s.inspector).Layout).Layout(gtx)
		}),
	)
	for _, e := range s.keys.Update(gtx, th) {
		if e.Kind != fish.ShortcutPress {
			continue
		}
		switch e.ID {
		case "undo":
			s.Undo()
		case "redo":
			s.Redo()
		case "save":
			s.Save()
		case "open":
			if s.Host != nil {
				s.Host.Open()
			}
		case "delete":
			s.Delete()
		}
	}
	gtx.Constraints = layout.Exact(full)
	fish.Toasts(th, &s.toasts).Layout(gtx)
	return d
}

// update handles the clicks of the last frame.
func (s *Studio) update(gtx layout.Context) {
	if i, ok := s.newMenu.Chosen(); ok {
		s.Reset(doc.Starter(doc.Starters[i], "ui"))
	}
	if s.newBtn.Clicked(gtx) {
		s.newMenu.Toggle()
	}
	if s.openBtn.Clicked(gtx) && s.Host != nil {
		s.Host.Open()
	}
	if s.saveBtn.Clicked(gtx) {
		s.Save()
	}
	if s.undoBtn.Clicked(gtx) {
		s.Undo()
	}
	if s.redoBtn.Clicked(gtx) {
		s.Redo()
	}
	if s.mode.Changed() {
		s.preview.Design = s.mode.Index() != 1
	}
	s.preview.Design = s.mode.Index() != 1
	if n := s.preview.Picked; n != nil {
		s.preview.Picked = nil
		s.selectNode(n)
	}
	for i := range s.palette {
		if s.palette[i].Clicked(gtx) {
			s.Add(doc.Kinds[i])
		}
	}
	if s.up.Clicked(gtx) {
		s.Move(-1)
	}
	if s.down.Clicked(gtx) {
		s.Move(1)
	}
	if s.del.Clicked(gtx) {
		s.Delete()
	}
	if s.dup.Clicked(gtx) {
		s.Duplicate()
	}
	if s.wrap.Clicked(gtx) {
		s.Wrap()
	}
}

func (s *Studio) toolbar(gtx layout.Context) layout.Dimensions {
	th := s.th
	name := "Untitled"
	if s.Path != "" {
		name = filepath.Base(s.Path)
	}
	if s.dirtyCached() {
		name += " (changed)"
	}
	items := make([]fish.MenuItem, len(doc.Starters))
	for i, st := range doc.Starters {
		items[i] = fish.MenuItem{Label: "New " + strings.ToLower(st) + " screen"}
	}
	return layout.Inset{Left: fish.S4, Right: fish.S4, Top: fish.S2, Bottom: fish.S2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(fish.Text(th, fish.Subheading, "Fish Studio").Layout),
			layout.Rigid(fish.Gap(fish.S4)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return fish.DropdownMenu(th, &s.newMenu, items...).Layout(gtx, fish.GhostButton(th, &s.newBtn, "New").Layout)
			}),
			layout.Rigid(fish.GhostButton(th, &s.openBtn, "Open").Layout),
			layout.Rigid(fish.GhostButton(th, &s.saveBtn, "Save").Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if len(s.undo) == 0 {
					gtx = gtx.Disabled()
				}
				return fish.GhostButton(th, &s.undoBtn, "Undo").Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if len(s.redo) == 0 {
					gtx = gtx.Disabled()
				}
				return fish.GhostButton(th, &s.redoBtn, "Redo").Layout(gtx)
			}),
			layout.Rigid(fish.Gap(fish.S3)),
			layout.Flexed(1, fish.Text(th, fish.Caption, name).Muted().Layout),
			layout.Rigid(fish.TabBar(th, &s.tabs, "Design", "Code").Layout),
		)
	})
}

// left is the palette above the outline.
func (s *Studio) left(gtx layout.Context) layout.Dimensions {
	th := s.th
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(fish.S3).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return fish.Column(gtx, fish.S2,
					fish.Text(th, fish.LabelText, "Add").Layout,
					s.paletteGrid,
				)
			})
		}),
		layout.Rigid(fish.Divider(th)),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: fish.S3, Right: fish.S3, Top: fish.S3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return fish.Row(gtx, layout.Middle, fish.S1,
					fish.Text(th, fish.LabelText, "Outline").Layout,
				)
			})
		}),
		layout.Flexed(1, s.outlineView),
	)
}

// kindNames are the palette's labels.
var kindNames = map[doc.Kind]string{
	doc.Column: "Column", doc.Row: "Row", doc.Card: "Card", doc.Inset: "Padding",
	doc.Text: "Text", doc.Button: "Button", doc.TextField: "Text field", doc.Switch: "Switch",
	doc.Checkbox: "Checkbox", doc.Slider: "Slider", doc.Select: "Dropdown", doc.Badge: "Badge",
	doc.Divider: "Divider", doc.Spacer: "Space", doc.Gauge: "Gauge", doc.Chart: "Line chart",
	doc.Table: "Table", doc.Code: "Go code",
}

func (s *Studio) paletteGrid(gtx layout.Context) layout.Dimensions {
	th := s.th
	if len(s.palette) < len(doc.Kinds) {
		s.palette = make([]widget.Clickable, len(doc.Kinds))
	}
	// Two buttons a row.
	var rows []layout.Widget
	for i := 0; i < len(doc.Kinds); i += 2 {
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			cell := func(j int) layout.FlexChild {
				return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if j >= len(doc.Kinds) {
						return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, 0)}
					}
					b := fish.OutlineButton(th, &s.palette[j], kindNames[doc.Kinds[j]])
					b.Size, b.FullWidth = fish.Small, true
					if s.screen.LayoutKept() {
						gtx = gtx.Disabled()
					}
					return b.Layout(gtx)
				})
			}
			return layout.Flex{}.Layout(gtx, cell(i), layout.Rigid(fish.Gap(fish.S1)), cell(i+1))
		})
	}
	return fish.Column(gtx, fish.S1, rows...)
}

// outlineView lists the tree, indented.
func (s *Studio) outlineView(gtx layout.Context) layout.Dimensions {
	th := s.th
	type row struct {
		n     *doc.Node
		depth int
	}
	// Depths come from the walk itself: asking Screen.Path for each node
	// would search the tree once per node.
	var rows []row
	var add func(n *doc.Node, depth int)
	add = func(n *doc.Node, depth int) {
		rows = append(rows, row{n, depth})
		for _, c := range n.Children {
			add(c, depth+1)
		}
	}
	if s.screen.Root != nil {
		add(s.screen.Root, 0)
	}
	if len(s.outline) < len(rows) {
		s.outline = append(s.outline, make([]widget.Clickable, len(rows)-len(s.outline))...)
	}
	for i, r := range rows {
		if s.outline[i].Clicked(gtx) {
			s.selectNode(r.n)
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return fish.List(th, &s.outlineList).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
				r := rows[i]
				it := fish.ListItem(th, &s.outline[i], describe(r.n), "")
				it.Selected = r.n == s.sel
				return layout.Inset{Left: unit.Dp(12 * r.depth)}.Layout(gtx, it.Layout)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			parent, _ := s.screen.Parent(s.sel)
			if parent == nil {
				gtx = gtx.Disabled()
			}
			return layout.UniformInset(fish.S2).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				small := func(c *widget.Clickable, txt string) layout.Widget {
					b := fish.GhostButton(th, c, txt)
					b.Size = fish.Small
					return b.Layout
				}
				return fish.Row(gtx, layout.Middle, fish.S1,
					small(&s.up, "Up"), small(&s.down, "Down"), small(&s.dup, "Copy"),
					small(&s.wrap, "Card"), small(&s.del, "Delete"),
				)
			})
		}),
	)
}

// describe names a node in the outline.
func describe(n *doc.Node) string {
	k := kindNames[n.Kind]
	switch {
	case n.Kind == doc.Code:
		first, _, _ := strings.Cut(strings.TrimSpace(n.Code), "\n")
		if len(first) > 28 {
			first = first[:27] + "…"
		}
		return k + ": " + first
	case n.Text != "":
		return k + ": " + n.Text
	case n.Name != "":
		return k + ": " + n.Name
	}
	return k
}

func (s *Studio) center(gtx layout.Context) layout.Dimensions {
	th := s.th
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: fish.S3, Right: fish.S3, Top: fish.S2, Bottom: fish.S2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, fish.Text(th, fish.Caption, "Preview: click a widget to select it, or switch to Try it to use the widgets.").Muted().Layout),
					layout.Rigid(fish.ButtonGroupOf(th, &s.mode, "Select", "Try it").Layout),
				)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			// The preview gets its own theme, the screen's.
			pth := th
			if s.screen.Theme != nil {
				pth = s.themeFor(s.screen.Theme)
			}
			return pth.Root(gtx, func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
				return s.preview.Layout(gtx, pth, s.screen)
			})
		}),
	)
}

// themeFor builds a screen's theme once for each change.
func (s *Studio) themeFor(t *doc.Theme) *fish.Theme {
	if s.previewTheme == nil || s.previewThemeOf != *t {
		s.previewTheme, s.previewThemeOf = t.Build(), *t
	}
	return s.previewTheme
}

// code shows the Go file.
func (s *Studio) code(gtx layout.Context) layout.Dimensions {
	th := s.th
	src, err := s.Source()
	text := string(src)
	if err != nil {
		text = err.Error()
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	return layout.UniformInset(fish.S4).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return fish.List(th, &s.codeList).Layout(gtx, len(lines), func(gtx layout.Context, i int) layout.Dimensions {
			return mono(gtx, th, strings.ReplaceAll(lines[i], "\t", "    "))
		})
	})
}

func mono(gtx layout.Context, th *fish.Theme, s string) layout.Dimensions {
	m := op.Record(gtx.Ops)
	paint.ColorOp{Color: th.Scheme.Text}.Add(gtx.Ops)
	col := m.Stop()
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	if s == "" {
		s = " "
	}
	return widget.Label{MaxLines: 1}.Layout(gtx, th.Shaper, font.Font{Typeface: fonts.Mono}, th.Type[fish.Caption].Size, s, col)
}

func parseFloat(s string) (float64, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f, err == nil
}

// Problem shows an error.
func (s *Studio) Problem(title string, err error) {
	s.toasts.Push(fish.Critical, title, err.Error())
}
