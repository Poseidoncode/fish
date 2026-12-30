// SPDX-License-Identifier: Apache-2.0

package doc

// Starters lists the screens Studio can start from, by name: an empty
// screen and the main screens of the settings, monitor and table
// templates of fish new.
var Starters = []string{"Empty", "Settings", "Monitor", "Table"}

// Starter returns a new screen of package pkg made from a starter.
func Starter(name, pkg string) *Screen {
	b := &builder{}
	var s *Screen
	switch name {
	case "Settings":
		s = &Screen{Package: pkg, Type: "Settings"}
		b.s = s
		s.Root = b.inset("fish.S6", b.col("fish.S4",
			b.text("Title", "Settings"),
			b.card(b.col("fish.S5",
				b.text("Heading", "General"),
				b.field("Display name", "Ada Lovelace"),
				b.field("Email (optional)", "ada@example.com"),
				b.sel("Language", "English", "繁體中文", "العربية"),
				b.divider(),
				b.text("Heading", "Appearance and notifications"),
				b.toggle(Switch, "Dark mode"),
				b.toggle(Switch, "Tell me about new versions"),
				b.toggle(Checkbox, "Send a weekly summary"),
				b.toggle(Slider, "Text size"),
			)),
			b.row("Middle", "fish.S3",
				b.button("Button", "Save"),
				b.button("GhostButton", "Revert"),
				b.muted("Caption", "All changes saved"),
			),
		))
	case "Monitor":
		s = &Screen{Package: pkg, Type: "Monitor"}
		b.s = s
		chart := b.card(b.inset("fish.S4", b.chart("Load")))
		chart.Weight = 1
		s.Root = b.inset("fish.S6", b.col("fish.S4",
			b.row("Middle", "fish.S3",
				b.text("Title", "Monitor"),
				b.weighted(b.spacer("0"), 1),
				b.badge("Positive", "Live"),
			),
			b.row("Middle", "fish.S6",
				b.gauge("CPU", "%", 100),
				b.gauge("Memory", "%", 100),
				b.gauge("Temperature", "°C", 120),
			),
			chart,
			b.muted("Caption", "Updated every second"),
		))
	case "Table":
		s = &Screen{Package: pkg, Type: "Orders"}
		b.s = s
		s.Root = b.inset("fish.S6", b.col("fish.S4",
			b.row("Middle", "fish.S3",
				b.text("Title", "Orders"),
				b.weighted(b.spacer("0"), 1),
				b.button("OutlineButton", "Export CSV"),
			),
			b.field("Search", "Customer or product"),
			b.weighted(b.table("Orders", "Customer", "Product", "Quantity:int", "Total:float", "Placed:time"), 1),
			b.muted("Caption", "Click a column title to sort; Shift-click to sort by two."),
		))
	default:
		s = NewScreen(pkg, "Screen")
		s.Root = (&builder{s: s}).inset("fish.S6", s.Root)
		return s
	}
	s.reserved = nil
	return s
}

type builder struct{ s *Screen }

func (b *builder) node(k Kind, text string) *Node {
	n := New(k)
	if text != "" || k == Text {
		n.Text = text
	}
	if k.Control() {
		n.Name = b.s.Name(text, k)
		// Names must be unique as the tree is built, before it is in
		// the screen.
		b.s.reserve(n)
	}
	return n
}

func (b *builder) col(gap string, cs ...*Node) *Node {
	n := New(Column)
	n.Gap, n.Children = gap, cs
	return n
}

func (b *builder) row(align, gap string, cs ...*Node) *Node {
	n := New(Row)
	n.Role, n.Gap, n.Children = align, gap, cs
	return n
}

func (b *builder) card(c *Node) *Node {
	n := New(Card)
	n.Children = []*Node{c}
	return n
}

func (b *builder) inset(gap string, c *Node) *Node {
	n := New(Inset)
	n.Gap, n.Children = gap, []*Node{c}
	return n
}

func (b *builder) text(role, txt string) *Node {
	n := b.node(Text, txt)
	n.Role = role
	return n
}

func (b *builder) muted(role, txt string) *Node {
	n := b.text(role, txt)
	n.Muted = true
	return n
}

func (b *builder) field(label, hint string) *Node {
	n := b.node(TextField, label)
	n.Hint = hint
	return n
}

func (b *builder) sel(label string, opts ...string) *Node {
	n := b.node(Select, label)
	n.Options = opts
	return n
}

func (b *builder) toggle(k Kind, label string) *Node { return b.node(k, label) }

func (b *builder) button(variant, txt string) *Node {
	n := b.node(Button, txt)
	n.Role = variant
	return n
}

func (b *builder) badge(intent, txt string) *Node {
	n := b.node(Badge, txt)
	n.Role = intent
	return n
}

func (b *builder) divider() *Node { return New(Divider) }

func (b *builder) spacer(gap string) *Node {
	n := New(Spacer)
	n.Gap = gap
	return n
}

func (b *builder) weighted(n *Node, w float32) *Node {
	n.Weight = w
	return n
}

func (b *builder) gauge(label, unit string, max float64) *Node {
	n := b.node(Gauge, label)
	n.Hint, n.Max = unit, max
	return n
}

func (b *builder) chart(title string) *Node { return b.node(Chart, title) }

func (b *builder) table(name string, cols ...string) *Node {
	n := b.node(Table, name)
	n.Text = ""
	n.Options = cols
	return n
}
