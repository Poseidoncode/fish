// SPDX-License-Identifier: Apache-2.0

package studio

import (
	"strconv"
	"strings"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/studio/doc"
	"github.com/Poseidoncode/fish/studio/render"
)

// load fills the inspector's fields from the selected node, when the
// selection or the document changed under them.
func (s *Studio) load() {
	if s.loaded == s.sel && s.loadedV == s.version && s.sel != nil {
		return
	}
	if s.loaded == s.sel && s.sel != nil {
		// The node was edited through the fields: keep what is typed.
		s.loadedV = s.version
		return
	}
	s.loaded, s.loadedV = s.sel, s.version
	n := s.sel
	if n == nil {
		n = &doc.Node{}
	}
	set := func(f *fish.Field, v string) {
		if f.Editor.Text() != v {
			f.Editor.SetText(v)
		}
	}
	set(&s.fText, n.Text)
	set(&s.fHint, n.Hint)
	set(&s.fName, n.Name)
	sep := ", "
	set(&s.fOpts, strings.Join(n.Options, sep))
	set(&s.fMin, num(n.Min))
	set(&s.fMax, num(n.Max))
	set(&s.fWeight, num(float64(n.Weight)))
	set(&s.fType, s.screen.Type)
	set(&s.fPkg, s.screen.Package)
	s.muted.Value = n.Muted
	s.role.Selected = indexOf(s.roleOptions(n), n.Role)
	s.gap.Selected = indexOf(render.Gaps, n.Gap)
	s.align.Selected = indexOf(render.Alignments, n.Role)
	t := s.screen.Theme
	s.useTheme.Value = t != nil
	if t == nil {
		t = &doc.DefaultTheme
	}
	s.dark.Value, s.hc.Value, s.compact.Value = t.Dark, t.HighContrast, t.Compact
	s.accent.Selected = indexOf(accentNames(), t.Accent)
	s.radius.Value = t.Radius / 24
	s.scale.Value = (t.Scale - 0.85) / 0.45
}

func num(f float64) string { return strconv.FormatFloat(f, 'g', -1, 64) }

func indexOf(list []string, v string) int {
	for i, s := range list {
		if s == v {
			return i
		}
	}
	return -1
}

func accentNames() []string {
	names := make([]string, len(fish.Accents))
	for i, a := range fish.Accents {
		names[i] = a.Name
	}
	return names
}

// roleOptions are the choices of the role dropdown for a node.
func (s *Studio) roleOptions(n *doc.Node) []string {
	switch n.Kind {
	case doc.Text:
		return render.Roles
	case doc.Badge:
		return render.Intents
	case doc.Button:
		return render.Variants
	}
	return nil
}

// apply copies the fields into the selected node and the screen.
func (s *Studio) apply(gtx layout.Context) {
	n := s.sel
	text := func(f *fish.Field, key string, v *string) {
		if t := f.Editor.Text(); t != *v {
			s.change(key)
			*v = t
		}
	}
	if n != nil {
		text(&s.fText, "text", &n.Text)
		text(&s.fHint, "hint", &n.Hint)
		if n.Kind.Control() {
			text(&s.fName, "name", &n.Name)
		}
		if n.Kind == doc.Select || n.Kind == doc.Table {
			var opts []string
			for _, o := range strings.Split(s.fOpts.Editor.Text(), ",") {
				if o = strings.TrimSpace(o); o != "" {
					opts = append(opts, o)
				}
			}
			if strings.Join(opts, "\x00") != strings.Join(n.Options, "\x00") {
				s.change("options")
				n.Options = opts
			}
		}
		if n.Kind == doc.Gauge {
			if v, ok := parseFloat(s.fMin.Editor.Text()); ok && v != n.Min {
				s.change("min")
				n.Min = v
			}
			if v, ok := parseFloat(s.fMax.Editor.Text()); ok && v != n.Max {
				s.change("max")
				n.Max = v
			}
		}
		if v, ok := parseFloat(s.fWeight.Editor.Text()); ok && v >= 0 && float32(v) != n.Weight {
			s.change("weight")
			n.Weight = float32(v)
		}
		if s.muted.Update(gtx) {
			s.change("")
			n.Muted = s.muted.Value
		}
		if s.role.Changed() {
			if opts := s.roleOptions(n); s.role.Selected >= 0 && s.role.Selected < len(opts) {
				s.change("")
				n.Role = opts[s.role.Selected]
			}
		}
		if s.align.Changed() && s.align.Selected >= 0 {
			s.change("")
			n.Role = render.Alignments[s.align.Selected]
		}
		if s.gap.Changed() && s.gap.Selected >= 0 {
			s.change("")
			n.Gap = render.Gaps[s.gap.Selected]
		}
	}
	if t := s.fType.Editor.Text(); t != s.screen.Type && t != "" {
		s.change("type")
		s.screen.Type = t
	}
	if p := s.fPkg.Editor.Text(); p != s.screen.Package && p != "" {
		s.change("package")
		s.screen.Package = p
	}
	// The theme.
	if s.useTheme.Update(gtx) {
		s.change("")
		if s.useTheme.Value {
			t := doc.DefaultTheme
			s.screen.Theme = &t
		} else {
			s.screen.Theme = nil
		}
	}
	if t := s.screen.Theme; t != nil {
		if s.dark.Update(gtx) {
			s.change("")
			t.Dark = s.dark.Value
		}
		if s.hc.Update(gtx) {
			s.change("")
			t.HighContrast = s.hc.Value
		}
		if s.compact.Update(gtx) {
			s.change("")
			t.Compact = s.compact.Value
		}
		if s.accent.Changed() && s.accent.Selected >= 0 {
			s.change("")
			t.Accent = accentNames()[s.accent.Selected]
		}
		// Sliders snap to whole dp and to steps of 5%.
		if r := float32(int(s.radius.Value*24 + 0.5)); r != t.Radius {
			s.change("radius")
			t.Radius = r
		}
		if sc := float32(int((0.85+0.45*s.scale.Value)*20+0.5)) / 20; sc != t.Scale {
			s.change("scale")
			t.Scale = sc
		}
	}
}

// inspector shows the selected node's properties, or the screen's.
func (s *Studio) inspector(gtx layout.Context) layout.Dimensions {
	th := s.th
	s.load()
	s.apply(gtx)
	n := s.sel
	var rows []layout.Widget
	add := func(w ...layout.Widget) { rows = append(rows, w...) }
	field := func(f *fish.Field, label, hint string) layout.Widget {
		return fish.FormField(th, f, label, hint).Layout
	}
	sel := func(st *fish.Select, label string, opts []string) layout.Widget {
		return fish.SelectField(th, st, label, opts...).Layout
	}
	if n == nil || n == s.screen.Root {
		add(fish.Text(th, fish.Heading, "Screen").Layout,
			field(&s.fType, "Type name", "Settings"),
			field(&s.fPkg, "Package", "ui"),
		)
	}
	if n != nil {
		add(fish.Text(th, fish.Heading, kindNames[n.Kind]).Layout)
		switch n.Kind {
		case doc.Text, doc.Badge, doc.Button:
			add(field(&s.fText, "Text", ""), sel(&s.role, map[doc.Kind]string{doc.Text: "Role", doc.Badge: "Intent", doc.Button: "Style"}[n.Kind], s.roleOptions(n)))
			if n.Kind == doc.Text {
				add(fish.Switch(th, &s.muted, "Muted color").Layout)
			}
		case doc.TextField:
			add(field(&s.fText, "Label", ""), field(&s.fHint, "Placeholder", ""))
		case doc.Switch, doc.Checkbox, doc.Slider:
			add(field(&s.fText, "Label", ""))
		case doc.Select:
			add(field(&s.fText, "Label", ""), field(&s.fOpts, "Choices", "One, Two, Three"))
		case doc.Gauge:
			add(field(&s.fText, "Label", ""), field(&s.fHint, "Unit", "%"), field(&s.fMin, "From", "0"), field(&s.fMax, "To", "100"))
		case doc.Chart:
			add(field(&s.fText, "Series name", ""))
		case doc.Table:
			add(func(gtx layout.Context) layout.Dimensions {
				f := fish.FormField(th, &s.fOpts, "Columns", "Name, Total:float")
				f.Helper = "Add :int, :float or :time after a name for numbers and times."
				return f.Layout(gtx)
			})
		case doc.Column, doc.Spacer, doc.Inset:
			label := map[doc.Kind]string{doc.Column: "Space between", doc.Spacer: "Size", doc.Inset: "Padding"}[n.Kind]
			add(sel(&s.gap, label, render.Gaps))
		case doc.Row:
			add(sel(&s.gap, "Space between", render.Gaps), sel(&s.align, "Align", render.Alignments))
		case doc.Code:
			add(fish.Text(th, fish.Body, "Go code Studio keeps as it is. Change it in your editor; Studio reads it back.").Muted().Layout,
				func(gtx layout.Context) layout.Dimensions {
					var ls []layout.Widget
					for _, l := range strings.Split(n.Code, "\n") {
						l := strings.ReplaceAll(l, "\t", "  ")
						ls = append(ls, func(gtx layout.Context) layout.Dimensions { return mono(gtx, th, l) })
					}
					return fish.Column(gtx, 0, ls...)
				})
		}
		if n.Kind.Control() {
			add(func(gtx layout.Context) layout.Dimensions {
				f := fish.FormField(th, &s.fName, "Field name", "save")
				f.Helper = "The field of the screen's struct that holds this widget's state."
				return f.Layout(gtx)
			})
		}
		if parent, _ := s.screen.Parent(n); parent != nil && (parent.Kind == doc.Column || parent.Kind == doc.Row) {
			add(func(gtx layout.Context) layout.Dimensions {
				f := fish.FormField(th, &s.fWeight, "Share of free space", "0")
				f.Helper = "0 takes only the space the widget needs."
				return f.Layout(gtx)
			})
		}
	}
	if n == nil || n == s.screen.Root {
		add(fish.Divider(th), fish.Text(th, fish.Heading, "Theme").Layout,
			fish.Switch(th, &s.useTheme, "Write a newTheme function").Layout)
		if s.screen.Theme != nil {
			add(fish.Switch(th, &s.dark, "Dark").Layout,
				sel(&s.accent, "Accent", accentNames()),
				fish.Slider(th, &s.radius).WithLabel("Corner radius: "+num(float64(s.screen.Theme.Radius))+" dp").Layout,
				fish.Slider(th, &s.scale).WithLabel("Text size: "+strconv.Itoa(int(s.screen.Theme.Scale*100+0.5))+"%").Layout,
				fish.Switch(th, &s.compact, "Compact").Layout,
				fish.Switch(th, &s.hc, "High contrast").Layout,
			)
		}
	}
	if ps := s.screen.Problems(); len(ps) > 0 {
		add(fish.Divider(th), fish.Text(th, fish.Heading, "Can't write the code yet").Layout)
		for _, p := range ps {
			add(fish.Text(th, fish.Body, p).Layout)
		}
	}
	return fish.List(th, &s.inspectList).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Inset{Left: fish.S4, Right: fish.S4, Top: fish.S2, Bottom: fish.S2}.Layout(gtx, rows[i])
	})
}
