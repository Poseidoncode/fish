// SPDX-License-Identifier: Apache-2.0

// Package doc is Fish Studio's document: a screen as a tree of nodes,
// the readable Go code made from it, and that code read back after a
// person edited it. The Go file is the document; Studio keeps no other
// format, so a screen can be changed in Studio or in an editor, in any
// order.
//
// Generate writes a struct holding the screen's state, a constructor,
// a Layout method made of ordinary Fish calls and, if the screen has
// one, a newTheme function. Parse reads such a file back. What it
// recognizes becomes nodes again; code it doesn't recognize, inside the
// layout or around it (fields, statements in the constructor, other
// functions, comments), is kept as it is and written back unchanged.
package doc

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
)

// Kind is the type of a node.
type Kind string

// The kinds of node Studio draws and writes.
const (
	Column    Kind = "column"    // children stacked down; fish.Column or a vertical layout.Flex
	Row       Kind = "row"       // children side by side; fish.Row or a horizontal layout.Flex
	Card      Kind = "card"      // one child on a card; fish.Card
	Inset     Kind = "inset"     // one child with space around it; layout.UniformInset
	Text      Kind = "text"      // fish.Text
	Button    Kind = "button"    // fish.Button, OutlineButton or GhostButton
	TextField Kind = "textfield" // fish.FormField
	Switch    Kind = "switch"    // fish.Switch
	Checkbox  Kind = "checkbox"  // fish.Checkbox
	Slider    Kind = "slider"    // fish.Slider
	Select    Kind = "select"    // fish.SelectField
	Badge     Kind = "badge"     // fish.Badge
	Divider   Kind = "divider"   // fish.Divider
	Spacer    Kind = "spacer"    // fish.Gap
	Gauge     Kind = "gauge"     // controls.GaugeOf
	Chart     Kind = "chart"     // charts.LineChart fed by a data.Stream
	Table     Kind = "table"     // data.GridView of a data.View
	Code      Kind = "code"      // Go code Studio keeps as it is
)

// Containers are the kinds that hold children.
func (k Kind) Container() bool {
	return k == Column || k == Row || k == Card || k == Inset
}

// Control reports whether nodes of the kind keep state in a field of
// the screen's struct, which needs a name.
func (k Kind) Control() bool {
	switch k {
	case Button, TextField, Switch, Checkbox, Slider, Select, Gauge, Chart, Table:
		return true
	}
	return false
}

// Kinds lists the kinds Studio's palette offers, in order.
var Kinds = []Kind{Column, Row, Card, Inset, Text, Button, TextField, Switch, Checkbox, Slider, Select, Badge, Divider, Spacer, Gauge, Chart, Table}

// Node is one widget of a screen.
type Node struct {
	Kind Kind
	// Name is the field of the screen's struct that holds a control's
	// state, such as "save" for a button.
	Name string
	// Text is a text's or button's text, or a control's label.
	Text string
	// Hint is a text field's placeholder or a gauge's unit.
	Hint string
	// Role is a text's role ("Title", "Body", …), a button's variant
	// ("Button", "OutlineButton", "GhostButton"), a badge's intent
	// ("Info", "Positive", …) or a row's alignment ("Middle", …).
	Role string
	// Muted draws a text in the muted color.
	Muted bool
	// Gap is the space between a column's or row's children, a spacer's
	// size or an inset's padding, as Go code: "fish.S4" or "unit.Dp(10)".
	Gap string
	// Weight is the node's share of the space left in its column or
	// row; zero takes only what the node needs.
	Weight float32
	// Options are a select's choices, or a table's columns as "Name" or
	// "Name:int" (int, float, string, time).
	Options []string
	// Min and Max are a gauge's range.
	Min, Max float64
	// Size is how many points a chart's stream keeps.
	Size int
	// Code is the Go source of a Code node.
	Code string
	// Dims marks Code that is a layout.Dimensions expression using gtx,
	// rather than a layout.Widget.
	Dims bool
	// Comment holds comment lines written just before the node.
	Comment  string
	Children []*Node

	// flex keeps a column or row that was written as layout.Flex
	// that way, even with no weighted child.
	flex bool
}

// New returns a node of a kind with the defaults Studio's palette uses.
func New(k Kind) *Node {
	n := &Node{Kind: k}
	switch k {
	case Column, Row:
		n.Gap = "fish.S3"
		if k == Row {
			n.Role = "Middle"
		}
	case Inset:
		n.Gap = "fish.S4"
	case Text:
		n.Text, n.Role = "Text", "Body"
	case Button:
		n.Text, n.Role = "Button", "Button"
	case TextField:
		n.Text, n.Hint = "Label", ""
	case Switch, Checkbox:
		n.Text = "Option"
	case Slider:
		n.Text = "Level"
	case Select:
		n.Text, n.Options = "Choice", []string{"One", "Two", "Three"}
	case Badge:
		n.Text, n.Role = "New", "Info"
	case Spacer:
		n.Gap = "fish.S4"
	case Gauge:
		n.Text, n.Hint, n.Min, n.Max = "Level", "%", 0, 100
	case Chart:
		n.Text, n.Size = "Series", 4096
	case Table:
		n.Options = []string{"Name", "Value:float"}
	}
	return n
}

// Clone returns a deep copy of n.
func (n *Node) Clone() *Node {
	c := *n
	c.Options = slices.Clone(n.Options)
	c.Children = make([]*Node, len(n.Children))
	for i, ch := range n.Children {
		c.Children[i] = ch.Clone()
	}
	if n.Children == nil {
		c.Children = nil
	}
	return &c
}

// Walk calls f for n and every node below it, parents first; f returns
// false to skip a node's children.
func (n *Node) Walk(f func(n, parent *Node) bool) { n.walk(nil, f) }

func (n *Node) walk(parent *Node, f func(n, parent *Node) bool) {
	if !f(n, parent) {
		return
	}
	for _, c := range n.Children {
		c.walk(n, f)
	}
}

// Screen is one screen: its package, the name of its type, its tree and
// theme, and the code around it that Studio keeps as it is.
type Screen struct {
	Package string
	// Type is the struct's name, such as "Settings"; the constructor is
	// New+Type.
	Type string
	Root *Node
	// Theme, if set, adds a newTheme function.
	Theme *Theme

	// What Parse keeps for Generate.
	docs    map[string]string
	fields  []entry  // the struct's fields, in order
	init    []entry  // the constructor's statements between s := … and return s
	order   []string // "type", "new", "layout", "theme" or raw declarations
	imports string   // the read file's import declaration
	header  string   // what came before the package clause
	pkgNote string   // a comment at the end of the package clause's line
	read    bool     // made by Parse
	// reserved holds names taken while a tree is built outside the
	// screen.
	reserved map[string]bool
	// rawLayout, rawNew and rawType hold a declaration Studio couldn't
	// read; it is written back as it was.
	rawLayout, rawNew, rawType string
}

// entry is a field or statement: Go code kept as it was, or the name
// of a node whose code Generate writes.
type entry struct {
	raw  string
	node string
}

// LayoutKept reports whether Parse couldn't read the screen's Layout
// method and keeps it as it was written; Studio then can't change the
// layout.
func (s *Screen) LayoutKept() bool { return s.rawLayout != "" }

// NewScreen returns an empty screen: a column with a title.
func NewScreen(pkg, typ string) *Screen {
	root := New(Column)
	root.Gap = "fish.S4"
	title := New(Text)
	title.Text, title.Role = typ, "Title"
	root.Children = []*Node{title}
	return &Screen{Package: pkg, Type: typ, Root: root}
}

// Name returns a name for a control's field made from text, such as
// "displayName" for "Display name", unique among the screen's names.
func (s *Screen) Name(text string, k Kind) string {
	// Up to three words, without the small ones: "Send a weekly
	// summary" becomes sendWeeklySummary.
	var words []string
	for _, w := range strings.FieldsFunc(text, func(r rune) bool {
		return !(r < 0x80 && (unicode.IsLetter(r) || unicode.IsDigit(r)))
	}) {
		if len(words) > 0 && smallWords[strings.ToLower(w)] {
			continue
		}
		if len(words) < 3 {
			words = append(words, w)
		}
	}
	var b strings.Builder
	for i, w := range words {
		if i == 0 {
			// "CPU" becomes "cpu", "Display" "display".
			if strings.ToUpper(w) == w {
				w = strings.ToLower(w)
			} else {
				w = strings.ToLower(w[:1]) + w[1:]
			}
			w = strings.TrimLeft(w, "0123456789")
		} else {
			w = strings.ToUpper(w[:1]) + w[1:]
		}
		b.WriteString(w)
	}
	base := b.String()
	if base == "" || keyword(base) {
		base = string(k)
	}
	used := map[string]bool{"th": true}
	for k := range s.reserved {
		used[k] = true
	}
	if s.Root != nil {
		s.Root.Walk(func(n, _ *Node) bool {
			if n.Name != "" {
				for _, f := range fieldsOf(n) {
					used[f.name] = true
				}
			}
			return true
		})
	}
	name := base
	for i := 2; used[name] || used[name+"Value"] || used[name+"Data"] || used[name+"View"]; i++ {
		name = fmt.Sprintf("%s%d", base, i)
	}
	return name
}

var smallWords = map[string]bool{"a": true, "an": true, "the": true, "me": true, "my": true, "about": true, "of": true,
	"to": true, "for": true, "and": true, "or": true, "in": true, "on": true, "with": true, "optional": true}

func keyword(s string) bool {
	switch s {
	case "break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough", "for", "func",
		"go", "goto", "if", "import", "interface", "map", "package", "range", "return", "select", "struct",
		"switch", "type", "var":
		return true
	}
	return false
}

// field is a field of the screen's struct that a node owns.
type field struct{ name, typ string }

// fieldsOf returns the struct fields a node keeps its state in.
func fieldsOf(n *Node) []field {
	switch n.Kind {
	case Button:
		return []field{{n.Name, "widget.Clickable"}}
	case TextField:
		return []field{{n.Name, "fish.Field"}}
	case Switch, Checkbox:
		return []field{{n.Name, "widget.Bool"}}
	case Slider:
		return []field{{n.Name, "widget.Float"}}
	case Select:
		return []field{{n.Name, "fish.Select"}}
	case Gauge:
		return []field{{n.Name, "controls.Gauge"}, {n.Name + "Value", "float64"}}
	case Chart:
		return []field{{n.Name, "charts.Chart"}, {n.Name + "Data", "*data.Stream"}}
	case Table:
		return []field{{n.Name, "data.Grid"}, {n.Name + "View", "*data.View"}}
	}
	return nil
}

// Problems returns what keeps the screen from being written as Go: a
// control without a name, two controls with one name, a container with
// the wrong number of children.
func (s *Screen) Problems() []string {
	var ps []string
	seen := map[string]bool{}
	s.Root.Walk(func(n, _ *Node) bool {
		if n.Kind.Control() {
			if !isIdent(n.Name) {
				ps = append(ps, fmt.Sprintf("the %s %q needs a name that is a Go identifier", n.Kind, n.Text))
			}
			for _, f := range fieldsOf(n) {
				if seen[f.name] {
					ps = append(ps, fmt.Sprintf("the name %q is used twice", f.name))
				}
				seen[f.name] = true
			}
		}
		if (n.Kind == Card || n.Kind == Inset) && len(n.Children) != 1 {
			ps = append(ps, fmt.Sprintf("a %s holds exactly one widget; this one holds %d", n.Kind, len(n.Children)))
		}
		return true
	})
	return ps
}

func isIdent(s string) bool {
	if s == "" || keyword(s) {
		return false
	}
	for i, r := range s {
		if !(unicode.IsLetter(r) || r == '_' || i > 0 && unicode.IsDigit(r)) {
			return false
		}
	}
	return true
}

// Clone returns a deep copy of s, for undo.
func (s *Screen) Clone() *Screen {
	c := *s
	c.Root = s.Root.Clone()
	if s.Theme != nil {
		t := *s.Theme
		c.Theme = &t
	}
	c.docs = maps.Clone(s.docs)
	c.fields = slices.Clone(s.fields)
	c.init = slices.Clone(s.init)
	c.order = slices.Clone(s.order)
	return &c
}

// Path returns the indexes that lead from the root to n, or nil if n
// isn't in the tree.
func (s *Screen) Path(n *Node) []int {
	var path []int
	var find func(at *Node) bool
	find = func(at *Node) bool {
		if at == n {
			return true
		}
		for i, c := range at.Children {
			path = append(path, i)
			if find(c) {
				return true
			}
			path = path[:len(path)-1]
		}
		return false
	}
	if find(s.Root) {
		return append([]int{}, path...)
	}
	return nil
}

// At returns the node a path leads to, or nil.
func (s *Screen) At(path []int) *Node {
	n := s.Root
	for _, i := range path {
		if i < 0 || i >= len(n.Children) {
			return nil
		}
		n = n.Children[i]
	}
	return n
}

// Parent returns n's parent and n's index in it, or nil for the root.
func (s *Screen) Parent(n *Node) (*Node, int) {
	path := s.Path(n)
	if len(path) == 0 {
		return nil, -1
	}
	return s.At(path[:len(path)-1]), path[len(path)-1]
}

func (s *Screen) reserve(n *Node) {
	if s.reserved == nil {
		s.reserved = map[string]bool{}
	}
	for _, f := range fieldsOf(n) {
		s.reserved[f.name] = true
	}
}
