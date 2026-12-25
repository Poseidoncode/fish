// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/Poseidoncode/fish/fish"
)

// Files opens native file dialogs. The desktop demo provides one; the
// screenshot tool leaves it nil.
type Files interface {
	Open(extensions ...string) bool
	Folder() bool
	// Poll returns the name of a file or folder the user picked.
	Poll() (name string, folder bool, err error, ok bool)
}

type person struct {
	name, team, city string
	age              int
	salary           float64
	// Cell text, formatted once rather than in every frame.
	ageText, salaryText string
}

type moreState struct {
	faqExcl  []*fish.Expander
	mdSynced bool
	// Data
	table     fish.Table
	people    []person
	tree      fish.Tree
	roots     []*fish.TreeNode
	faq       [4]fish.Expander
	step      int
	stepBtns  [2]widget.Clickable
	reorder   fish.Reorder
	tasks     []string
	swipes    []fish.Swipe
	inbox     []string
	resetMail widget.Clickable

	// Content
	md        fish.Markdown
	mdEditor  widget.Editor
	rich      fish.RichTextState
	link      [2]widget.Clickable
	photo     paint.ImageOp
	fit       fish.Tabs
	menuBar   fish.MenuBar
	lastMenu  string
	picker    fish.ColorPicker
	colorFld  fish.ColorField
	fileBtn   widget.Clickable
	folderBtn widget.Clickable
	fileName  string
	folder    string

	// Forms
	form     fish.Form
	fName    fish.Field
	fEmail   fish.Field
	fPass    fish.Field
	submit   widget.Clickable
	resetBtn widget.Clickable
	auto     fish.Autocomplete
	combo    fish.Autocomplete

	// Structure
	nav      *fish.Navigator
	navRows  [4]widget.Clickable
	navBack  widget.Clickable
	navTrans fish.Tabs
	scaffold fish.Tabs
	device   fish.Tabs

	// Foundations
	lookBtns   [5]widget.Clickable
	perf       widget.Bool
	lookSwitch widget.Bool
	lookSlider widget.Float
	hc         widget.Bool
	compact    widget.Bool
	rtl        widget.Bool
	lang       fish.Tabs
	level      *fish.Value[float32]
	online     *fish.Value[bool]
	bindA      fish.Binding[float32]
	bindB      fish.Binding[float32]
	bindC      fish.Binding[bool]
	bindD      fish.Binding[bool]
	sliderA    widget.Float
	sliderB    widget.Float
	switchA    widget.Bool
	checkB     widget.Bool
	randomBt   widget.Clickable
}

var (
	firstNames = []string{"Ada", "Linus", "Grace", "Alan", "Mei", "Jonas", "Amara", "Kenji", "Sofia", "Omar", "Priya", "Lucas", "Hana", "Diego", "Freya", "Yusuf"}
	lastNames  = []string{"Chen", "Weber", "Okafor", "Lin", "Sato", "Rossi", "Haddad", "Kim", "Novak", "Silva", "Ito", "Berg"}
	teams      = []string{"Design", "Platform", "Mobile", "Growth", "Research", "Security"}
	cities     = []string{"Taipei", "Berlin", "Lagos", "Tokyo", "Lisbon", "Toronto", "Seoul", "Nairobi", "Oslo", "Austin"}
	countries  = []string{"Argentina", "Australia", "Austria", "Belgium", "Brazil", "Canada", "Chile", "Denmark", "Egypt", "Finland", "France", "Germany", "Ghana", "Greece", "India", "Indonesia", "Ireland", "Italy", "Japan", "Kenya", "Malaysia", "Mexico", "Netherlands", "New Zealand", "Nigeria", "Norway", "Peru", "Philippines", "Poland", "Portugal", "Singapore", "South Korea", "Spain", "Sweden", "Switzerland", "Taiwan", "Thailand", "Turkey", "United Kingdom", "United States", "Vietnam"}
	swatches   = []color.NRGBA{fish.RGB(0x4f46e5), fish.RGB(0x2563eb), fish.RGB(0x0891b2), fish.RGB(0x059669), fish.RGB(0x65a30d), fish.RGB(0xd97706), fish.RGB(0xdc2626), fish.RGB(0xdb2777), fish.RGB(0x7c3aed), fish.RGB(0x475569)}
)

const sampleMarkdown = `# Release notes

Fish **1.2** brings *data* and *content* components to Gio.

## Highlights

- Sortable, virtualized **tables** that stay fast with thousands of rows
- Trees, accordions and steppers
- Markdown, rich text and ` + "`code`" + ` spans

Read more on [gioui.org](https://gioui.org).
`

func (a *App) initMore() {
	m := &a.more
	seed := uint32(7)
	rnd := func(n int) int {
		seed = seed*1664525 + 1013904223
		return int(seed>>8) % n
	}
	for i := 0; i < 1000; i++ {
		m.people = append(m.people, person{
			name:   firstNames[rnd(len(firstNames))] + " " + lastNames[rnd(len(lastNames))],
			team:   teams[rnd(len(teams))],
			city:   cities[rnd(len(cities))],
			age:    22 + rnd(40),
			salary: float64(48+rnd(140)) * 1000,
		})
		p := &m.people[len(m.people)-1]
		p.ageText = fmt.Sprint(p.age)
		p.salaryText = "$" + thousands(int(p.salary))
	}
	m.table.SortColumn, m.table.Selected = -1, 2
	node := func(label string, k fish.GlyphKind, open bool, kids ...*fish.TreeNode) *fish.TreeNode {
		n := &fish.TreeNode{Label: label, Icon: k, HasIcon: true, Children: kids}
		n.Open = open
		return n
	}
	f := func(label string) *fish.TreeNode { return node(label, fish.GlyphFile, false) }
	m.roots = []*fish.TreeNode{
		node("fish", fish.GlyphFolder, true,
			node("fonts", fish.GlyphFolder, false, f("Inter-Regular.otf"), f("Inter-Bold.otf"), f("fonts.go")),
			f("button.go"), f("table.go"), f("theme.go"),
		),
		node("gallery", fish.GlyphFolder, false, f("gallery.go"), f("more.go")),
		node("cmd", fish.GlyphFolder, false, node("gallery", fish.GlyphFolder, false, f("main.go")), node("snapshot", fish.GlyphFolder, false, f("main.go"))),
		f("README.md"),
	}
	m.tree.Selected = m.roots[0].Children[2]
	m.faq[0].Open = true
	m.step = 1
	m.tasks = []string{"Write the release notes", "Record the demo video", "Update the screenshots", "Tag version 1.2", "Announce on the forum"}
	m.inbox = []string{"Design review moved to Friday", "Your invoice for December", "New comment on “Fish tables”", "Weekly digest"}
	m.swipes = make([]fish.Swipe, len(m.inbox))
	m.md.SetText(sampleMarkdown)
	m.mdEditor.SetText(sampleMarkdown)
	m.photo = paint.NewImageOp(landscape(640, 400))
	m.picker.SetColor(fish.RGB(0x4f46e5))
	m.colorFld.Picker.SetColor(fish.RGB(0x059669))

	th := a.Theme
	m.fName.Rules = []fish.Rule{th.Required()}
	m.fEmail.Rules = []fish.Rule{th.Required(), th.EmailRule()}
	m.fPass.Rules = []fish.Rule{th.Required(), th.MinLength(8)}
	for _, e := range []*widget.Editor{&m.fName.Editor, &m.fEmail.Editor, &m.fPass.Editor} {
		e.SingleLine = true
	}
	m.fPass.Editor.Mask = '•'
	m.form.Fields = []*fish.Field{&m.fName, &m.fEmail, &m.fPass}

	m.nav = fish.NewNavigator("list")
	m.scaffold.Selected = 1
	m.device.Selected = 2

	m.level = fish.NewValue[float32](0.4)
	m.lookSlider.Value = 0.6
	m.lookSwitch.Value = true
	m.perf.Value = th.PerfOverlay
	m.online = fish.NewValue(true)
	m.bindA.Value, m.bindB.Value = m.level, m.level
	m.bindC.Value, m.bindD.Value = m.online, m.online
}

// landscape paints an original sunset scene, used as a demo photo.
func landscape(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	top, bot := fish.RGB(0x312e81), fish.RGB(0xf59e0b)
	for y := 0; y < h; y++ {
		t := float32(y) / float32(h)
		sky := fish.Mix(top, bot, t*t)
		for x := 0; x < w; x++ {
			c := sky
			dx, dy := float64(x-w*62/100), float64(y-h*58/100)
			if d := math.Hypot(dx, dy); d < float64(h)/7 {
				c = fish.RGB(0xfff1c1)
			} else if d < float64(h)/4 {
				c = fish.Mix(c, fish.RGB(0xfde68a), float32(1-(d-float64(h)/7)/(float64(h)/4-float64(h)/7))*0.5)
			}
			hill1 := float64(h)*0.66 + 18*math.Sin(float64(x)/90) + 10*math.Sin(float64(x)/31)
			hill2 := float64(h)*0.78 + 14*math.Sin(float64(x)/70+2) + 6*math.Sin(float64(x)/23)
			switch {
			case float64(y) > hill2:
				c = fish.Mix(fish.RGB(0x1e1b4b), fish.RGB(0x0f0d2e), float32(y)/float32(h))
			case float64(y) > hill1:
				c = fish.Mix(fish.RGB(0x4338ca), fish.RGB(0x312e81), float32(float64(y)-hill1)/80)
			}
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, 255
		}
	}
	return img
}

func (a *App) updateMore(gtx C) {
	m := &a.more
	th := a.Theme
	if m.stepBtns[0].Clicked(gtx) && m.step > 0 {
		m.step--
	}
	if m.stepBtns[1].Clicked(gtx) {
		if m.step < 3 {
			m.step++
		} else {
			m.step = 0
		}
	}
	if from, to, ok := m.reorder.Moved(); ok {
		fish.MoveItem(m.tasks, from, to)
	}
	for i := range m.swipes {
		if m.swipes[i].Dismissed() {
			a.toaster.PushAction(fish.Neutral, "Deleted “"+m.inbox[i]+"”", "", "Undo", fmt.Sprint("swipe-", i))
		}
	}
	if m.resetMail.Clicked(gtx) {
		for i := range m.swipes {
			m.swipes[i].Reset()
		}
	}
	// The editor's text only changes while it has focus, so read it then
	// (Text allocates a string) and once at the start.
	if gtx.Focused(&m.mdEditor) || !m.mdSynced {
		if t := m.mdEditor.Text(); t != "" {
			m.md.SetText(t)
		}
		m.mdSynced = true
	}
	for _, s := range []*fish.RichTextState{&m.rich, &m.md.RichTextState} {
		if u, ok := s.LinkClicked(); ok {
			a.openLink(u)
		}
	}
	if m.link[0].Clicked(gtx) {
		a.openLink("https://gioui.org")
	}
	if m.link[1].Clicked(gtx) {
		a.openLink("https://m3.material.io")
	}
	if id, ok := m.menuBar.Chosen(); ok {
		m.lastMenu = id
		a.toaster.Push(fish.Info, "Menu bar", "You picked “"+id+"”.")
	}
	if m.fileBtn.Clicked(gtx) {
		if a.Files == nil || !a.Files.Open(".png", ".jpg", ".txt", ".md") {
			a.toaster.Push(fish.Caution, "File dialogs", "Native dialogs are available in the desktop demo.")
		}
	}
	if m.folderBtn.Clicked(gtx) {
		if a.Files == nil || !a.Files.Folder() {
			a.toaster.Push(fish.Caution, "File dialogs", "Native dialogs are available in the desktop demo.")
		}
	}
	if a.Files != nil {
		if name, folder, err, ok := a.Files.Poll(); ok {
			switch {
			case err != nil:
				if !strings.Contains(err.Error(), "without selecting") {
					a.toaster.Push(fish.Critical, "Could not open", err.Error())
				}
			case folder:
				m.folder = name
			default:
				m.fileName = name
			}
		}
	}
	if m.submit.Clicked(gtx) {
		if m.form.Validate(gtx) {
			a.toaster.Push(fish.Positive, "Account created", "Welcome, "+m.fName.Editor.Text()+".")
		}
	}
	if m.resetBtn.Clicked(gtx) {
		for _, f := range m.form.Fields {
			f.Reset()
		}
	}
	if v, ok := m.auto.Chosen(); ok && v != "" {
		a.toaster.Push(fish.Info, "Country", v)
	}
	m.combo.Chosen()
	for i := range m.navRows {
		if m.navRows[i].Clicked(gtx) {
			m.nav.Push("detail", i)
		}
	}
	if m.navBack.Clicked(gtx) {
		m.nav.Pop()
	}
	if m.hc.Update(gtx) {
		th.SetHighContrast(m.hc.Value)
	}
	if m.perf.Update(gtx) {
		th.PerfOverlay = m.perf.Value
	}
	if m.compact.Update(gtx) {
		th.Density = fish.Comfortable
		if m.compact.Value {
			th.Density = fish.Compact
		}
	}
	if m.rtl.Update(gtx) {
		th.RTL = m.rtl.Value
	}
	if m.lang.Changed() {
		th.Strings = fish.EnglishStrings
		if m.lang.Selected == 1 {
			th.Strings = fish.ChineseStrings
		}
		m.fName.Rules = []fish.Rule{th.Required()}
		m.fEmail.Rules = []fish.Rule{th.Required(), th.EmailRule()}
		m.fPass.Rules = []fish.Rule{th.Required(), th.MinLength(8)}
	}
	if m.randomBt.Clicked(gtx) {
		// Simulates data arriving from elsewhere, such as a network
		// goroutine: the bound widgets follow.
		m.level.Set(float32(gtx.Now.UnixNano()%1000) / 1000)
		m.online.Set(!m.online.Get())
	}
}

// openLink opens u in the browser in the desktop demo.
func (a *App) openLink(u string) {
	if a.Files != nil {
		_ = fish.OpenURL(u)
	}
	a.toaster.Push(fish.Info, "Opening link", u)
}

// ---- Data -----------------------------------------------------------------

func (a *App) data(gtx C) D {
	th := a.Theme
	m := &a.more
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, "Data table", "1,000 rows drawn lazily. Click a header to sort, click a row or use the arrow keys to select.", func(gtx C) D {
				cols := []fish.TableColumn{
					{Title: "Name", Weight: 2, Sortable: true},
					{Title: "Team", Sortable: true},
					{Title: "City", Sortable: true},
					{Title: "Age", Width: 72, Align: text.End, Sortable: true},
					{Title: "Salary", Width: 120, Align: text.End, Sortable: true},
				}
				t := fish.DataTable(th, &m.table, cols, len(m.people), func(gtx C, row, col int) D {
					p := m.people[row]
					switch col {
					case 0:
						return fish.Row(gtx, layout.Middle, 10,
							av(th, p.name, 26),
							fish.TableText(th, p.name, text.Start),
						)
					case 1:
						return fish.Badge(th, intentFor(p.team), p.team).Layout(gtx)
					case 2:
						return fish.TableText(th, p.city, text.Start)(gtx)
					case 3:
						return fish.TableText(th, p.ageText, text.End)(gtx)
					}
					return fish.TableText(th, p.salaryText, text.End)(gtx)
				})
				t.Striped = true
				t.Less = func(x, y, col int) bool {
					p, q := m.people[x], m.people[y]
					switch col {
					case 0:
						return p.name < q.name
					case 1:
						return p.team < q.team
					case 2:
						return p.city < q.city
					case 3:
						return p.age < q.age
					}
					return p.salary < q.salary
				}
				return fish.Column(gtx, fish.S3,
					func(gtx C) D {
						return clipBox(gtx, th, func(gtx C) D {
							gtx.Constraints.Max.Y = gtx.Dp(360)
							gtx.Constraints.Min.Y = gtx.Constraints.Max.Y
							return t.Layout(gtx)
						})
					},
					func(gtx C) D {
						msg := "No row selected."
						if s := m.table.Selected; s >= 0 && s < len(m.people) {
							msg = "Selected: " + m.people[s].name + ", " + m.people[s].team + " team in " + m.people[s].city + "."
						}
						return fish.Text(th, fish.Caption, msg).Layout(gtx)
					},
				)
			})
		},
		func(gtx C) D {
			return fish.Grid(gtx, 2, fish.S5,
				func(gtx C) D {
					return a.section(gtx, "Tree view", "Arrow keys move, Right opens a folder and Left closes it.", func(gtx C) D {
						gtx.Constraints.Max.Y = gtx.Dp(300)
						gtx.Constraints.Min.Y = gtx.Constraints.Max.Y
						return fish.TreeView(th, &m.tree, m.roots...).Layout(gtx)
					})
				},
				func(gtx C) D {
					return a.section(gtx, "Accordion", "Only one answer stays open at a time.", func(gtx C) D {
						qs := [][2]string{
							{"Is Fish free to use?", "Yes. Fish is dual licensed under the Unlicense and MIT, like Gio itself."},
							{"Does it replace Gio?", "No. Fish is a widget and theme layer on top of Gio's layout, text and GPU renderer."},
							{"Can I use my own colors?", "Pick one of six accents, or build a Scheme from any color you like."},
							{"Which platforms work?", "Every platform Gio supports: Windows, macOS, Linux, Android, iOS and the web."},
						}
						if m.faqExcl == nil {
							m.faqExcl = []*fish.Expander{&m.faq[0], &m.faq[1], &m.faq[2], &m.faq[3]}
						}
						// Answers at even positions, dividers between them.
						return fish.ColumnFunc(gtx, 0, 2*len(qs)-1, func(gtx C, i int) (D, bool) {
							if i%2 == 1 {
								return fish.Divider(th)(gtx), true
							}
							q := qs[i/2]
							ac := fish.Accordion(th, &m.faq[i/2], q[0], fish.Text(th, fish.Body, q[1]).Muted().Layout)
							ac.Exclusive = m.faqExcl
							return ac.Layout(gtx), true
						})
					})
				},
			)
		},
		func(gtx C) D {
			return a.section(gtx, "Steppers", "Show progress through a task, across or down.", func(gtx C) D {
				steps := []string{"Account", "Workspace", "Invite team", "Done"}
				vert := fish.Stepper(th, &m.step, m.step, steps...)
				vert.Vertical = true
				vert.Content = func(gtx C) D {
					return fish.Text(th, fish.Body, stepText[m.step]).Muted().Layout(gtx)
				}
				return fish.Column(gtx, fish.S6,
					fish.Stepper(th, &m.stepBtns, m.step, steps...).Layout,
					func(gtx C) D {
						return layout.Flex{}.Layout(gtx,
							layout.Flexed(1, vert.Layout),
							layout.Rigid(func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								next := "Next"
								if m.step == 3 {
									next = "Start over"
								}
								return fish.Row(gtx, layout.Middle, fish.S2,
									fish.OutlineButton(th, &m.stepBtns[0], "Back").Layout,
									fish.Button(th, &m.stepBtns[1], next).Layout,
								)
							}),
						)
					},
				)
			})
		},
		func(gtx C) D {
			return fish.Grid(gtx, 2, fish.S5,
				func(gtx C) D {
					return a.section(gtx, "Reorder by dragging", "Drag a handle, or focus it with Tab and press Up or Down.", func(gtx C) D {
						return fish.ReorderList(th, &m.reorder, len(m.tasks), func(gtx C, i int) D {
							return layout.Inset{Top: 12, Bottom: 12, Right: 12}.Layout(gtx, func(gtx C) D {
								return fish.Row(gtx, layout.Middle, 10,
									fish.Text(th, fish.Caption, fmt.Sprint(i+1)).Layout,
									fish.Text(th, fish.Body, m.tasks[i]).Layout,
								)
							})
						}).Layout(gtx)
					})
				},
				func(gtx C) D {
					return a.section(gtx, "Swipe to delete", "Drag a message sideways past a third of its width.", func(gtx C) D {
						var rows []layout.Widget
						for i := range m.inbox {
							i := i
							rows = append(rows, func(gtx C) D {
								return fish.SwipeToDismiss(th, &m.swipes[i], func(gtx C) D {
									return fish.Card(th).Layout(gtx, func(gtx C) D {
										gtx.Constraints.Min.X = gtx.Constraints.Max.X
										return fish.Row(gtx, layout.Middle, 12,
											av(th, firstNames[i]+" "+lastNames[i], 32),
											fish.Text(th, fish.Body, m.inbox[i]).Layout,
										)
									})
								}).Layout(gtx)
							})
						}
						rows = append(rows, func(gtx C) D {
							gtx.Constraints.Min = image.Point{}
							return fish.GhostButton(th, &m.resetMail, "Bring messages back").Layout(gtx)
						})
						return fish.Column(gtx, fish.S2, rows...)
					})
				},
			)
		},
	)
}

var stepText = []string{
	"Choose a name and an email address for your account.",
	"Name the workspace your team will share.",
	"Invite people by email. You can skip this for now.",
	"You're all set. Your workspace is ready.",
}

func intentFor(team string) fish.Intent {
	switch team {
	case "Design":
		return fish.Info
	case "Platform":
		return fish.Neutral
	case "Mobile":
		return fish.Positive
	case "Growth":
		return fish.Caution
	case "Security":
		return fish.Critical
	}
	return fish.Neutral
}

func thousands(n int) string {
	s := fmt.Sprint(n)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ---- Content --------------------------------------------------------------

func (a *App) content(gtx C) D {
	th := a.Theme
	m := &a.more
	menus := []fish.MenuGroup{
		{Title: "File", Items: []fish.MenuNode{
			{MenuItem: fish.MenuItem{Label: "New file", Shortcut: "Ctrl+N"}},
			{MenuItem: fish.MenuItem{Label: "Open…", Shortcut: "Ctrl+O"}},
			{MenuItem: fish.MenuItem{Label: "Open recent"}, Children: []fish.MenuNode{
				{MenuItem: fish.MenuItem{Label: "budget-2027.csv"}},
				{MenuItem: fish.MenuItem{Label: "release-notes.md"}},
				{MenuItem: fish.MenuItem{Label: "More"}, Children: []fish.MenuNode{
					{MenuItem: fish.MenuItem{Label: "logo.svg"}},
					{MenuItem: fish.MenuItem{Label: "roadmap.md"}},
				}},
			}},
			{MenuItem: fish.MenuItem{Divider: true}},
			{MenuItem: fish.MenuItem{Label: "Export"}, Children: []fish.MenuNode{
				{MenuItem: fish.MenuItem{Label: "PDF"}, ID: "Export as PDF"},
				{MenuItem: fish.MenuItem{Label: "PNG image"}, ID: "Export as PNG"},
				{MenuItem: fish.MenuItem{Label: "HTML"}, ID: "Export as HTML"},
			}},
			{MenuItem: fish.MenuItem{Divider: true}},
			{MenuItem: fish.MenuItem{Label: "Quit", Shortcut: "Ctrl+Q"}},
		}},
		{Title: "Edit", Items: []fish.MenuNode{
			{MenuItem: fish.MenuItem{Label: "Undo", Shortcut: "Ctrl+Z"}},
			{MenuItem: fish.MenuItem{Label: "Redo", Shortcut: "Ctrl+Y", Disabled: true}},
			{MenuItem: fish.MenuItem{Divider: true}},
			{MenuItem: fish.MenuItem{Label: "Cut", Shortcut: "Ctrl+X"}},
			{MenuItem: fish.MenuItem{Label: "Copy", Shortcut: "Ctrl+C"}},
			{MenuItem: fish.MenuItem{Label: "Paste", Shortcut: "Ctrl+V"}},
		}},
		{Title: "View", Items: []fish.MenuNode{
			{MenuItem: fish.MenuItem{Label: "Show sidebar", Checked: true}},
			{MenuItem: fish.MenuItem{Label: "Zoom"}, Children: []fish.MenuNode{
				{MenuItem: fish.MenuItem{Label: "Zoom in", Shortcut: "Ctrl++"}},
				{MenuItem: fish.MenuItem{Label: "Zoom out", Shortcut: "Ctrl+-"}},
				{MenuItem: fish.MenuItem{Label: "Actual size", Shortcut: "Ctrl+0"}},
			}},
		}},
		{Title: "Help", Items: []fish.MenuNode{
			{MenuItem: fish.MenuItem{Label: "Documentation"}},
			{MenuItem: fish.MenuItem{Label: "About Fish"}},
		}},
	}
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, "Menu bar", "Desktop menus with nested submenus. Hover across titles, or use the arrow keys, Enter and Escape.", func(gtx C) D {
				return clipBox(gtx, th, func(gtx C) D {
					return fish.Column(gtx, 0,
						func(gtx C) D {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							paint.FillShape(gtx.Ops, th.Scheme.Surface, clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, gtx.Dp(42))}.Op())
							return fish.MenuBarOf(th, &m.menuBar, menus...).Layout(gtx)
						},
						fish.Divider(th),
						func(gtx C) D {
							msg := "Pick something from the menus above."
							if m.lastMenu != "" {
								msg = "Last picked: " + m.lastMenu
							}
							return layout.UniformInset(fish.S5).Layout(gtx, fish.Text(th, fish.Body, msg).Muted().Layout)
						},
					)
				})
			})
		},
		func(gtx C) D {
			return a.section(gtx, "Markdown", "Edit on the left; the preview renders headings, emphasis, lists, code and links.", func(gtx C) D {
				return fish.Grid(gtx, 2, fish.S5,
					func(gtx C) D {
						tf := fish.TextField(th, &m.mdEditor, "", "")
						return tf.Layout(gtx)
					},
					fish.MarkdownView(th, &m.md).Layout,
				)
			})
		},
		func(gtx C) D {
			return fish.Grid(gtx, 2, fish.S5,
				func(gtx C) D {
					return a.section(gtx, "Rich text and links", "Mixed weights, code and inline links in one paragraph.", func(gtx C) D {
						return fish.Column(gtx, fish.S4,
							fish.RichText(th, &m.rich,
								fish.Span{Text: "Fish keeps "},
								fish.Span{Text: "Gio's speed", Weight: 600},
								fish.Span{Text: " and adds a modern look. Call "},
								fish.Span{Text: "fish.NewTheme()", Mono: true},
								fish.Span{Text: " once, then use any component. "},
								fish.Span{Text: "Read the Gio docs", URL: "https://gioui.org/doc"},
								fish.Span{Text: " or ", Italic: true},
								fish.Span{Text: "browse Material 3", URL: "https://m3.material.io"},
								fish.Span{Text: "."},
							).Layout,
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								return fish.Row(gtx, layout.Middle, fish.S4,
									fish.Hyperlink(th, &m.link[0], "gioui.org").Layout,
									fish.Hyperlink(th, &m.link[1], "Material 3 guidelines").Layout,
								)
							},
						)
					})
				},
				func(gtx C) D {
					return a.section(gtx, "Images", "Cover or contain, rounded corners, round avatars and a placeholder.", func(gtx C) D {
						fit := widget.Cover
						if m.fit.Selected == 1 {
							fit = widget.Contain
						}
						return fish.Column(gtx, fish.S3,
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								return fish.SegmentedControl(th, &m.fit, "Cover", "Contain").Layout(gtx)
							},
							func(gtx C) D {
								img := fish.Image(th, m.photo)
								img.Fit = fit
								img.Height = 150
								return img.Layout(gtx)
							},
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								ph := fish.Image(th, paint.ImageOp{})
								ph.Width, ph.Height = 96, 56
								return fish.Row(gtx, layout.Middle, fish.S3,
									fish.AvatarImage(th, m.photo, 48).Layout,
									fish.AvatarImage(th, m.photo, 36).Layout,
									ph.Layout,
								)
							},
						)
					})
				},
			)
		},
		func(gtx C) D {
			return fish.Grid(gtx, 2, fish.S5,
				func(gtx C) D {
					return a.section(gtx, "Color picker", "Drag in the square and along the hue bar, type a hex value or pick a swatch.", func(gtx C) D {
						return fish.ColorPickerOf(th, &m.picker, swatches...).Layout(gtx)
					})
				},
				func(gtx C) D {
					return a.section(gtx, "Files and colors in forms", "The file buttons open the system's own dialogs.", func(gtx C) D {
						ff := fish.FileField(th, &m.fileBtn, "Attachment", "Choose a file")
						ff.Hint = "PNG, JPG, TXT or Markdown"
						ff.FileName = m.fileName
						fd := fish.FileField(th, &m.folderBtn, "Export folder", "Choose a folder")
						fd.Hint = "Where exported files are saved"
						fd.FileName, fd.Folder = m.folder, true
						return fish.Column(gtx, fish.S4,
							ff.Layout,
							fd.Layout,
							fish.ColorFieldOf(th, &m.colorFld, "Brand color", swatches...).Layout,
						)
					})
				},
			)
		},
	)
}

// ---- Forms ----------------------------------------------------------------

func (a *App) formsMore(gtx C) D {
	th := a.Theme
	m := &a.more
	return fish.Grid(gtx, 2, fish.S5,
		func(gtx C) D {
			return a.section(gtx, "Form validation", "Errors appear when you leave a field or submit, then update as you type.", func(gtx C) D {
				return fish.Column(gtx, fish.S4,
					fish.FormField(th, &m.fName, "Full name", "Your name").Layout,
					fish.FormField(th, &m.fEmail, "Email", "ada@example.com").Layout,
					fish.FormField(th, &m.fPass, "Password", "At least 8 characters").Layout,
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.Row(gtx, layout.Middle, fish.S2,
							fish.Button(th, &m.submit, "Create account").Layout,
							fish.GhostButton(th, &m.resetBtn, "Reset").Layout,
						)
					},
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, "Autocomplete and combo box", "Type to filter; Up and Down pick, Enter accepts.", func(gtx C) D {
				combo := fish.AutocompleteField(th, &m.combo, "Team", "Pick or type a team", teams...)
				combo.ShowAll = true
				return fish.Column(gtx, fish.S4,
					fish.AutocompleteField(th, &m.auto, "Country", "Start typing, e.g. “ta”", countries...).Layout,
					combo.Layout,
				)
			})
		},
	)
}

// ---- Structure ------------------------------------------------------------

func (a *App) structureMore(gtx C) D {
	th := a.Theme
	m := &a.more
	sc := &th.Scheme
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, "Page navigation", "A stack of pages with animated transitions. Alt+Left goes back.", func(gtx C) D {
				trans := []fish.Transition{fish.SharedAxis, fish.SlideOver, fish.Fade}
				return fish.Column(gtx, fish.S4,
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.SegmentedControl(th, &m.navTrans, "Shared axis", "Slide over", "Fade").Layout(gtx)
					},
					func(gtx C) D {
						return clipBox(gtx, th, func(gtx C) D {
							size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(300))
							gtx.Constraints = layout.Exact(size)
							paint.FillShape(gtx.Ops, sc.Background, clip.Rect{Max: size}.Op())
							nv := fish.NavigatorView(th, m.nav, a.navPage)
							nv.Transition = trans[m.navTrans.Selected]
							return nv.Layout(gtx)
						})
					},
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, "Adaptive layout", "One scaffold: a bottom bar on phones, a rail on tablets and a sidebar on desktops, chosen by width.", func(gtx C) D {
				classes := []fish.WindowClass{fish.CompactWindow, fish.MediumWindow, fish.ExpandedWindow}
				widths := []unit.Dp{360, 640, 960}
				return fish.Column(gtx, fish.S4,
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.SegmentedControl(th, &m.device, "Phone", "Tablet", "Desktop").Layout(gtx)
					},
					func(gtx C) D {
						w := min(gtx.Constraints.Max.X, gtx.Dp(widths[m.device.Selected]))
						return layout.Center.Layout(gtx, func(gtx C) D {
							gtx.Constraints = layout.Exact(image.Pt(w, gtx.Dp(340)))
							return clipBox(gtx, th, func(gtx C) D {
								gtx.Constraints = layout.Exact(image.Pt(w, gtx.Dp(340)))
								sf := fish.Scaffold(th, &m.scaffold, a.scaffoldContent,
									fish.Destination{Icon: icHome, Label: "Home"},
									fish.Destination{Icon: icInbox, Label: "Inbox", Badge: "3"},
									fish.Destination{Icon: icExplore, Label: "Explore"},
									fish.Destination{Icon: icPerson, Label: "Profile"},
								)
								sf.Title = "Fish Mail"
								sf.SidebarWidth = 200
								cls := classes[m.device.Selected]
								sf.Force = &cls
								sf.TopBar = func(gtx C) D {
									return fish.TopAppBar(th, []string{"Home", "Inbox", "Explore", "Profile"}[m.scaffold.Selected]).Layout(gtx)
								}
								return sf.Layout(gtx)
							})
						})
					},
				)
			})
		},
	)
}

func (a *App) scaffoldContent(gtx C) D {
	th := a.Theme
	return layout.UniformInset(fish.S4).Layout(gtx, func(gtx C) D {
		var rows []layout.Widget
		for i := 0; i < 3; i++ {
			i := i
			rows = append(rows, func(gtx C) D {
				return fish.Card(th).Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return fish.Row(gtx, layout.Middle, 12,
						av(th, firstNames[i+4]+" "+lastNames[i+2], 32),
						func(gtx C) D {
							return fish.Column(gtx, 2,
								fish.Text(th, fish.BodyStrong, firstNames[i+4]+" "+lastNames[i+2]).Layout,
								fish.Text(th, fish.Caption, a.more.inbox[i]).Layout,
							)
						},
					)
				})
			})
		}
		return fish.Column(gtx, fish.S3, rows...)
	})
}

func (a *App) navPage(gtx C, r fish.Route) D {
	th := a.Theme
	m := &a.more
	places := [][2]string{{"Kyoto", "Temples, gardens and quiet streets"}, {"Lisbon", "Hills, trams and the Atlantic"}, {"Reykjavík", "Northern lights and hot springs"}, {"Taipei", "Night markets and mountain trails"}}
	if r.Name == "detail" {
		i, _ := r.Arg.(int)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				b := fish.TopAppBar(th, places[i][0])
				b.Navigation = fish.IconButton(th, &m.navBack, icBack, "Back").Layout
				return b.Layout(gtx)
			}),
			layout.Flexed(1, func(gtx C) D {
				return layout.UniformInset(fish.S5).Layout(gtx, func(gtx C) D {
					return layout.Flex{Spacing: layout.SpaceEnd}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							img := fish.Image(th, m.photo)
							img.Width, img.Height = 220, 180
							return img.Layout(gtx)
						}),
						layout.Rigid(fish.Gap(fish.S5)),
						layout.Flexed(1, func(gtx C) D {
							return fish.Column(gtx, fish.S2,
								fish.Text(th, fish.Heading, places[i][0]).Layout,
								fish.Text(th, fish.Body, places[i][1]+". Use the back button or Alt+Left to return to the list.").Muted().Layout,
							)
						}),
					)
				})
			}),
		)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(fish.TopAppBar(th, "Destinations").Layout),
		layout.Flexed(1, func(gtx C) D {
			return layout.UniformInset(fish.S3).Layout(gtx, func(gtx C) D {
				var rows []layout.Widget
				for i, p := range places {
					i, p := i, p
					rows = append(rows, func(gtx C) D {
						li := fish.ListItem(th, &m.navRows[i], p[0], p[1])
						li.Leading = av(th, p[0], 34)
						li.Trailing = fish.Glyph(fish.GlyphChevronRight, 18, th.Scheme.TextSubtle)
						return li.Layout(gtx)
					})
				}
				return fish.Column(gtx, 0, rows...)
			})
		}),
	)
}

// ---- Foundations ----------------------------------------------------------

func (a *App) foundationsMore(gtx C) D {
	th := a.Theme
	m := &a.more
	m.bindA.Sync(&m.sliderA.Value)
	m.bindB.Sync(&m.sliderB.Value)
	m.bindC.Sync(&m.switchA.Value)
	m.bindD.Sync(&m.checkB.Value)
	return fish.Grid(gtx, 2, fish.S5,
		func(gtx C) D {
			return a.section(gtx, "Accessibility and language", "Settings that apply to every component.", func(gtx C) D {
				return fish.Column(gtx, fish.S4,
					fish.Switch(th, &m.hc, "High contrast").Layout,
					fish.Switch(th, &m.compact, "Compact density").Layout,
					fish.Switch(th, &m.perf, "Performance overlay").Layout,
					fish.Switch(th, &m.rtl, "Right-to-left layout").Layout,
					func(gtx C) D {
						return fish.Column(gtx, fish.S2,
							fish.Text(th, fish.LabelText, "Component language").Muted().Layout,
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								labels := []string{"English", "Chinese"}
								if a.CJK {
									labels[1] = "繁體中文"
								}
								return fish.SegmentedControl(th, &m.lang, labels...).Layout(gtx)
							},
							fish.Text(th, fish.Caption, "Changes placeholders, date names and validation messages.").Layout,
						)
					},
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, "Data binding", "Two sliders and two toggles share one value each. Change one and the other follows, even from another goroutine.", func(gtx C) D {
				return fish.Column(gtx, fish.S4,
					fish.Slider(th, &m.sliderA).Layout,
					fish.Slider(th, &m.sliderB).Layout,
					func(gtx C) D {
						return fish.Text(th, fish.Caption, fmt.Sprintf("Shared value: %.0f%%", m.level.Get()*100)).Layout(gtx)
					},
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.Row(gtx, layout.Middle, fish.S5,
							fish.Switch(th, &m.switchA, "Online").Layout,
							fish.Checkbox(th, &m.checkB, "Online").Layout,
						)
					},
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.OutlineButton(th, &m.randomBt, "Change from code").Layout(gtx)
					},
				)
			})
		},
	)
}

// Looks for the custom look section, made once so frames do not allocate.
var (
	dangerLook  = fish.Tweaks(fish.PrimaryColor(fish.RGB(0xdc2626)), fish.Rounded(0))
	pillLook    = fish.Tweaks(fish.Rounded(999), fish.TextScale(1.1))
	emeraldLook = fish.AccentTweak(fish.Emerald)
	panelLook   = fish.Tweaks(fish.DarkMode(true), fish.Dense(), fish.Rounded(6))
)

func (a *App) customLooks(gtx C) D {
	th := a.Theme
	m := &a.more
	return a.section(gtx, "Custom looks", "Theme.Override restyles one component or a whole section, like a class name or CSS variables, and leaves the rest of the window as it is.", func(gtx C) D {
		return fish.Column(gtx, fish.S5,
			func(gtx C) D {
				return fish.Column(gtx, fish.S3,
					fish.Text(th, fish.LabelText, "One component").Muted().Layout,
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.Row(gtx, layout.Middle, fish.S3,
							fish.Button(th, &m.lookBtns[0], "Default").Layout,
							func(gtx C) D {
								return th.Override(gtx, fish.Button(th, &m.lookBtns[1], "Red, square").Layout, dangerLook)
							},
							func(gtx C) D {
								return th.Override(gtx, fish.Button(th, &m.lookBtns[2], "Pill").Layout, pillLook)
							},
							func(gtx C) D {
								return th.Override(gtx, fish.Button(th, &m.lookBtns[3], "Emerald").Layout, emeraldLook)
							},
						)
					},
				)
			},
			func(gtx C) D {
				return fish.Column(gtx, fish.S3,
					fish.Text(th, fish.LabelText, "A whole section: dark, compact, small corners").Muted().Layout,
					func(gtx C) D {
						return th.Override(gtx, func(gtx C) D {
							return fish.Card(th).Layout(gtx, func(gtx C) D {
								return fish.Column(gtx, fish.S3,
									fish.Text(th, fish.Subheading, "Studio panel").Layout,
									fish.Switch(th, &m.lookSwitch, "Monitor input").Layout,
									fish.Slider(th, &m.lookSlider).Layout,
									func(gtx C) D {
										gtx.Constraints.Min = image.Point{}
										return fish.Button(th, &m.lookBtns[4], "Record").Layout(gtx)
									},
								)
							})
						}, panelLook)
					},
				)
			},
		)
	})
}

func av(th *fish.Theme, name string, size unit.Dp) layout.Widget {
	a := fish.Avatar(th, name)
	a.Size = size
	return a.Layout
}
