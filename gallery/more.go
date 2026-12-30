// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/i18n"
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
	teams      = []string{i18n.Mark("Design"), i18n.Mark("Platform"), i18n.Mark("Mobile"), i18n.Mark("Growth"), i18n.Mark("Research"), i18n.Mark("Security")}
	cities     = []string{i18n.Mark("Taipei"), i18n.Mark("Berlin"), i18n.Mark("Lagos"), i18n.Mark("Tokyo"), i18n.Mark("Lisbon"), i18n.Mark("Toronto"), i18n.Mark("Seoul"), i18n.Mark("Nairobi"), i18n.Mark("Oslo"), i18n.Mark("Austin")}
	countries  = []string{i18n.Mark("Argentina"), i18n.Mark("Australia"), i18n.Mark("Austria"), i18n.Mark("Belgium"), i18n.Mark("Brazil"), i18n.Mark("Canada"), i18n.Mark("Chile"), i18n.Mark("Denmark"), i18n.Mark("Egypt"), i18n.Mark("Finland"), i18n.Mark("France"), i18n.Mark("Germany"), i18n.Mark("Ghana"), i18n.Mark("Greece"), i18n.Mark("India"), i18n.Mark("Indonesia"), i18n.Mark("Ireland"), i18n.Mark("Italy"), i18n.Mark("Japan"), i18n.Mark("Kenya"), i18n.Mark("Malaysia"), i18n.Mark("Mexico"), i18n.Mark("Netherlands"), i18n.Mark("New Zealand"), i18n.Mark("Nigeria"), i18n.Mark("Norway"), i18n.Mark("Peru"), i18n.Mark("Philippines"), i18n.Mark("Poland"), i18n.Mark("Portugal"), i18n.Mark("Singapore"), i18n.Mark("South Korea"), i18n.Mark("Spain"), i18n.Mark("Sweden"), i18n.Mark("Switzerland"), i18n.Mark("Taiwan"), i18n.Mark("Thailand"), i18n.Mark("Turkey"), i18n.Mark("United Kingdom"), i18n.Mark("United States"), i18n.Mark("Vietnam")}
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
	m.tasks = []string{i18n.Mark("Write the release notes"), i18n.Mark("Record the demo video"), i18n.Mark("Update the screenshots"), i18n.Mark("Tag version 1.2"), i18n.Mark("Announce on the forum")}
	m.inbox = []string{i18n.Mark("Design review moved to Friday"), i18n.Mark("Your invoice for December"), i18n.Mark("New comment on “Fish tables”"), i18n.Mark("Weekly digest")}
	m.swipes = make([]fish.Swipe, len(m.inbox))
	m.md.SetText(sampleMarkdown)
	m.mdEditor.SetText(sampleMarkdown)
	m.photo = paint.NewImageOp(landscape(640, 400))
	m.picker.SetColor(fish.RGB(0x4f46e5))
	m.colorFld.Picker.SetColor(fish.RGB(0x059669))

	a.refreshRules()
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
	m.perf.Value = a.Theme.PerfOverlay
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

// refreshRules makes the form's validation rules again, so their
// messages follow the language.
func (a *App) refreshRules() {
	m := &a.more
	th := a.Theme
	m.fName.Rules = []fish.Rule{th.Required()}
	m.fEmail.Rules = []fish.Rule{th.Required(), th.EmailRule()}
	m.fPass.Rules = []fish.Rule{th.Required(), th.MinLength(8)}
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
			a.toaster.PushAction(fish.Neutral, a.Tf("Deleted “%s”", a.T(m.inbox[i])), "", a.T("Undo"), fmt.Sprint("swipe-", i))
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
		a.toaster.Push(fish.Info, a.T("Menu bar"), "You picked “"+id+"”.")
	}
	if m.fileBtn.Clicked(gtx) {
		if a.Files == nil || !a.Files.Open(".png", ".jpg", ".txt", ".md") {
			a.toaster.Push(fish.Caution, a.T("File dialogs"), a.T("Native dialogs are available in the desktop demo."))
		}
	}
	if m.folderBtn.Clicked(gtx) {
		if a.Files == nil || !a.Files.Folder() {
			a.toaster.Push(fish.Caution, a.T("File dialogs"), a.T("Native dialogs are available in the desktop demo."))
		}
	}
	if a.Files != nil {
		if name, folder, err, ok := a.Files.Poll(); ok {
			switch {
			case err != nil:
				if !strings.Contains(err.Error(), "without selecting") {
					a.toaster.Push(fish.Critical, a.T("Could not open"), err.Error())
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
			a.toaster.Push(fish.Positive, a.T("Account created"), a.Tf("Welcome, %s.", m.fName.Editor.Text()))
		}
	}
	if m.resetBtn.Clicked(gtx) {
		for _, f := range m.form.Fields {
			f.Reset()
		}
	}
	if v, ok := m.auto.Chosen(); ok && v != "" {
		a.toaster.Push(fish.Info, a.T("Country"), v)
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
		langs := a.tr.Languages()
		if m.lang.Selected < len(langs) {
			a.SetLanguage(langs[m.lang.Selected])
			m.rtl.Value = th.RTL
		}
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
	a.toaster.Push(fish.Info, a.T("Opening link"), u)
}

// ---- Data -----------------------------------------------------------------

func (a *App) data(gtx C) D {
	th := a.Theme
	m := &a.more
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, a.T("Data table"), a.T("1,000 rows drawn lazily. Click a header to sort, click a row or use the arrow keys to select."), func(gtx C) D {
				cols := []fish.TableColumn{
					{Title: a.T("Name"), Weight: 2, Sortable: true},
					{Title: a.T("Team"), Sortable: true},
					{Title: a.T("City"), Sortable: true},
					{Title: a.T("Age"), Width: 72, Align: text.End, Sortable: true},
					{Title: a.T("Salary"), Width: 120, Align: text.End, Sortable: true},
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
						return fish.Badge(th, intentFor(p.team), a.T(p.team)).Layout(gtx)
					case 2:
						return fish.TableText(th, a.T(p.city), text.Start)(gtx)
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
						msg := a.T("No row selected.")
						if s := m.table.Selected; s >= 0 && s < len(m.people) {
							msg = a.Tf("Selected: %s, %s team in %s.", m.people[s].name, a.T(m.people[s].team), a.T(m.people[s].city))
						}
						return fish.Text(th, fish.Caption, msg).Layout(gtx)
					},
				)
			})
		},
		func(gtx C) D {
			return fish.Grid(gtx, 2, fish.S5,
				func(gtx C) D {
					return a.section(gtx, a.T("Tree view"), a.T("Arrow keys move, Right opens a folder and Left closes it."), func(gtx C) D {
						gtx.Constraints.Max.Y = gtx.Dp(300)
						gtx.Constraints.Min.Y = gtx.Constraints.Max.Y
						return fish.TreeView(th, &m.tree, m.roots...).Layout(gtx)
					})
				},
				func(gtx C) D {
					return a.section(gtx, a.T("Accordion"), a.T("Only one answer stays open at a time."), func(gtx C) D {
						qs := [][2]string{
							{a.T("Is Fish free to use?"), a.T("Yes. Fish is open source under the Apache License 2.0, and Loaves under the Unlicense or MIT.")},
							{a.T("Does it replace Gio?"), a.T("No. Fish is a widget and theme layer on top of Gio's layout, text and GPU renderer.")},
							{a.T("Can I use my own colors?"), a.T("Pick one of six accents, or build a Scheme from any color you like.")},
							{a.T("Which platforms work?"), a.T("Every platform Gio supports: Windows, macOS, Linux, Android, iOS and the web.")},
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
			return a.section(gtx, a.T("Steppers"), a.T("Show progress through a task, across or down."), func(gtx C) D {
				steps := []string{a.T("Account"), a.T("Workspace"), a.T("Invite team"), a.T("Done")}
				vert := fish.Stepper(th, &m.step, m.step, steps...)
				vert.Vertical = true
				vert.Content = func(gtx C) D {
					return fish.Text(th, fish.Body, a.T(stepText[m.step])).Muted().Layout(gtx)
				}
				return fish.Column(gtx, fish.S6,
					fish.Stepper(th, &m.stepBtns, m.step, steps...).Layout,
					func(gtx C) D {
						return layout.Flex{}.Layout(gtx,
							layout.Flexed(1, vert.Layout),
							layout.Rigid(func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								next := a.T("Next")
								if m.step == 3 {
									next = a.T("Start over")
								}
								return fish.Row(gtx, layout.Middle, fish.S2,
									fish.OutlineButton(th, &m.stepBtns[0], a.T("Back")).Layout,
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
					return a.section(gtx, a.T("Reorder by dragging"), a.T("Drag a handle, or focus it with Tab and press Up or Down."), func(gtx C) D {
						return fish.ReorderList(th, &m.reorder, len(m.tasks), func(gtx C, i int) D {
							return layout.Inset{Top: 12, Bottom: 12, Right: 12}.Layout(gtx, func(gtx C) D {
								return fish.Row(gtx, layout.Middle, 10,
									fish.Text(th, fish.Caption, fmt.Sprint(i+1)).Layout,
									fish.Text(th, fish.Body, a.T(m.tasks[i])).Layout,
								)
							})
						}).Layout(gtx)
					})
				},
				func(gtx C) D {
					return a.section(gtx, a.T("Swipe to delete"), a.T("Drag a message sideways past a third of its width."), func(gtx C) D {
						var rows []layout.Widget
						for i := range m.inbox {
							i := i
							rows = append(rows, func(gtx C) D {
								return fish.SwipeToDismiss(th, &m.swipes[i], func(gtx C) D {
									return fish.Card(th).Layout(gtx, func(gtx C) D {
										gtx.Constraints.Min.X = gtx.Constraints.Max.X
										return fish.Row(gtx, layout.Middle, 12,
											av(th, firstNames[i]+" "+lastNames[i], 32),
											fish.Text(th, fish.Body, a.T(m.inbox[i])).Layout,
										)
									})
								}).Layout(gtx)
							})
						}
						rows = append(rows, func(gtx C) D {
							gtx.Constraints.Min = image.Point{}
							return fish.GhostButton(th, &m.resetMail, a.T("Bring messages back")).Layout(gtx)
						})
						return fish.Column(gtx, fish.S2, rows...)
					})
				},
			)
		},
	)
}

var stepText = []string{
	i18n.Mark("Choose a name and an email address for your account."),
	i18n.Mark("Name the workspace your team will share."),
	i18n.Mark("Invite people by email. You can skip this for now."),
	i18n.Mark("You're all set. Your workspace is ready."),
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
		{Title: a.T("File"), Items: []fish.MenuNode{
			{MenuItem: fish.MenuItem{Label: a.T("New file"), Shortcut: "Ctrl+N"}},
			{MenuItem: fish.MenuItem{Label: a.T("Open…"), Shortcut: "Ctrl+O"}},
			{MenuItem: fish.MenuItem{Label: a.T("Open recent")}, Children: []fish.MenuNode{
				{MenuItem: fish.MenuItem{Label: "budget-2027.csv"}},
				{MenuItem: fish.MenuItem{Label: "release-notes.md"}},
				{MenuItem: fish.MenuItem{Label: a.T("More")}, Children: []fish.MenuNode{
					{MenuItem: fish.MenuItem{Label: "logo.svg"}},
					{MenuItem: fish.MenuItem{Label: "roadmap.md"}},
				}},
			}},
			{MenuItem: fish.MenuItem{Divider: true}},
			{MenuItem: fish.MenuItem{Label: a.T("Export")}, Children: []fish.MenuNode{
				{MenuItem: fish.MenuItem{Label: "PDF"}, ID: "Export as PDF"},
				{MenuItem: fish.MenuItem{Label: a.T("PNG image")}, ID: "Export as PNG"},
				{MenuItem: fish.MenuItem{Label: "HTML"}, ID: "Export as HTML"},
			}},
			{MenuItem: fish.MenuItem{Divider: true}},
			{MenuItem: fish.MenuItem{Label: a.T("Quit"), Shortcut: "Ctrl+Q"}},
		}},
		{Title: a.T("Edit"), Items: []fish.MenuNode{
			{MenuItem: fish.MenuItem{Label: a.T("Undo"), Shortcut: "Ctrl+Z"}},
			{MenuItem: fish.MenuItem{Label: a.T("Redo"), Shortcut: "Ctrl+Y", Disabled: true}},
			{MenuItem: fish.MenuItem{Divider: true}},
			{MenuItem: fish.MenuItem{Label: a.T("Cut"), Shortcut: "Ctrl+X"}},
			{MenuItem: fish.MenuItem{Label: a.T("Copy"), Shortcut: "Ctrl+C"}},
			{MenuItem: fish.MenuItem{Label: a.T("Paste"), Shortcut: "Ctrl+V"}},
		}},
		{Title: a.T("View"), Items: []fish.MenuNode{
			{MenuItem: fish.MenuItem{Label: a.T("Show sidebar"), Checked: true}},
			{MenuItem: fish.MenuItem{Label: a.T("Zoom")}, Children: []fish.MenuNode{
				{MenuItem: fish.MenuItem{Label: a.T("Zoom in"), Shortcut: "Ctrl++"}},
				{MenuItem: fish.MenuItem{Label: a.T("Zoom out"), Shortcut: "Ctrl+-"}},
				{MenuItem: fish.MenuItem{Label: a.T("Actual size"), Shortcut: "Ctrl+0"}},
			}},
		}},
		{Title: a.T("Help"), Items: []fish.MenuNode{
			{MenuItem: fish.MenuItem{Label: a.T("Documentation")}},
			{MenuItem: fish.MenuItem{Label: a.T("About Fish")}},
		}},
	}
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, a.T("Menu bar"), a.T("Desktop menus with nested submenus. Hover across titles, or use the arrow keys, Enter and Escape."), func(gtx C) D {
				return clipBox(gtx, th, func(gtx C) D {
					return fish.Column(gtx, 0,
						func(gtx C) D {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							paint.FillShape(gtx.Ops, th.Scheme.Surface, clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, gtx.Dp(42))}.Op())
							return fish.MenuBarOf(th, &m.menuBar, menus...).Layout(gtx)
						},
						fish.Divider(th),
						func(gtx C) D {
							msg := a.T("Pick something from the menus above.")
							if m.lastMenu != "" {
								msg = a.Tf("Last picked: %s", a.T(m.lastMenu))
							}
							return layout.UniformInset(fish.S5).Layout(gtx, fish.Text(th, fish.Body, msg).Muted().Layout)
						},
					)
				})
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Markdown"), a.T("Edit on the left; the preview renders headings, emphasis, lists, code and links."), func(gtx C) D {
				return fish.Grid(gtx, 2, fish.S5,
					func(gtx C) D {
						tf := fish.TextField(th, &m.mdEditor, "", a.T("Markdown source"))
						return tf.Layout(gtx)
					},
					fish.MarkdownView(th, &m.md).Layout,
				)
			})
		},
		func(gtx C) D {
			return fish.Grid(gtx, 2, fish.S5,
				func(gtx C) D {
					return a.section(gtx, a.T("Rich text and links"), a.T("Mixed weights, code and inline links in one paragraph."), func(gtx C) D {
						return fish.Column(gtx, fish.S4,
							fish.RichText(th, &m.rich,
								fish.Span{Text: a.T("Fish keeps ")},
								fish.Span{Text: a.T("Gio's speed"), Weight: 600},
								fish.Span{Text: a.T(" and adds a modern look. Call ")},
								fish.Span{Text: "fish.NewTheme()", Mono: true},
								fish.Span{Text: a.T(" once, then use any component. ")},
								fish.Span{Text: a.T("Read the Gio docs"), URL: "https://gioui.org/doc"},
								fish.Span{Text: a.T(" or "), Italic: true},
								fish.Span{Text: a.T("browse Material 3"), URL: "https://m3.material.io"},
								fish.Span{Text: "."},
							).Layout,
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								return fish.Row(gtx, layout.Middle, fish.S4,
									fish.Hyperlink(th, &m.link[0], "gioui.org").Layout,
									fish.Hyperlink(th, &m.link[1], a.T("Material 3 guidelines")).Layout,
								)
							},
						)
					})
				},
				func(gtx C) D {
					return a.section(gtx, a.T("Images"), a.T("Cover or contain, rounded corners, round avatars and a placeholder."), func(gtx C) D {
						fit := widget.Cover
						if m.fit.Selected == 1 {
							fit = widget.Contain
						}
						return fish.Column(gtx, fish.S3,
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								return fish.SegmentedControl(th, &m.fit, a.T("Cover"), a.T("Contain")).Layout(gtx)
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
					return a.section(gtx, a.T("Color picker"), a.T("Drag in the square and along the hue bar, type a hex value or pick a swatch."), func(gtx C) D {
						return fish.ColorPickerOf(th, &m.picker, swatches...).Layout(gtx)
					})
				},
				func(gtx C) D {
					return a.section(gtx, a.T("Files and colors in forms"), a.T("The file buttons open the system's own dialogs."), func(gtx C) D {
						ff := fish.FileField(th, &m.fileBtn, a.T("Attachment"), a.T("Choose a file"))
						ff.Hint = a.T("PNG, JPG, TXT or Markdown")
						ff.FileName = m.fileName
						fd := fish.FileField(th, &m.folderBtn, a.T("Export folder"), a.T("Choose a folder"))
						fd.Hint = a.T("Where exported files are saved")
						fd.FileName, fd.Folder = m.folder, true
						return fish.Column(gtx, fish.S4,
							ff.Layout,
							fd.Layout,
							fish.ColorFieldOf(th, &m.colorFld, a.T("Brand color"), swatches...).Layout,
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
			return a.section(gtx, a.T("Form validation"), a.T("Errors appear when you leave a field or submit, then update as you type."), func(gtx C) D {
				return fish.Column(gtx, fish.S4,
					fish.FormField(th, &m.fName, a.T("Full name"), a.T("Your name")).Layout,
					fish.FormField(th, &m.fEmail, a.T("Email"), "ada@example.com").Layout,
					fish.FormField(th, &m.fPass, a.T("Password"), a.T("At least 8 characters")).Layout,
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.Row(gtx, layout.Middle, fish.S2,
							fish.Button(th, &m.submit, a.T("Create account")).Layout,
							fish.GhostButton(th, &m.resetBtn, a.T("Reset")).Layout,
						)
					},
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Autocomplete and combo box"), a.T("Type to filter; Up and Down pick, Enter accepts."), func(gtx C) D {
				combo := fish.AutocompleteField(th, &m.combo, a.T("Team"), a.T("Pick or type a team"), a.Ts(teams)...)
				combo.ShowAll = true
				return fish.Column(gtx, fish.S4,
					fish.AutocompleteField(th, &m.auto, a.T("Country"), a.T("Start typing, e.g. “ta”"), a.Ts(countries)...).Layout,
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
			return a.section(gtx, a.T("Page navigation"), a.T("A stack of pages with animated transitions. Alt+Left goes back."), func(gtx C) D {
				trans := []fish.Transition{fish.SharedAxis, fish.SlideOver, fish.Fade}
				return fish.Column(gtx, fish.S4,
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.SegmentedControl(th, &m.navTrans, a.T("Shared axis"), a.T("Slide over"), a.T("Fade")).Layout(gtx)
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
			return a.section(gtx, a.T("Adaptive layout"), a.T("One scaffold: a bottom bar on phones, a rail on tablets and a sidebar on desktops, chosen by width."), func(gtx C) D {
				classes := []fish.WindowClass{fish.CompactWindow, fish.MediumWindow, fish.ExpandedWindow}
				widths := []unit.Dp{360, 640, 960}
				return fish.Column(gtx, fish.S4,
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.SegmentedControl(th, &m.device, a.T("Phone"), a.T("Tablet"), a.T("Desktop")).Layout(gtx)
					},
					func(gtx C) D {
						w := min(gtx.Constraints.Max.X, gtx.Dp(widths[m.device.Selected]))
						return layout.Center.Layout(gtx, func(gtx C) D {
							gtx.Constraints = layout.Exact(image.Pt(w, gtx.Dp(340)))
							return clipBox(gtx, th, func(gtx C) D {
								gtx.Constraints = layout.Exact(image.Pt(w, gtx.Dp(340)))
								sf := fish.Scaffold(th, &m.scaffold, a.scaffoldContent,
									fish.Destination{Icon: icHome, Label: a.T("Home")},
									fish.Destination{Icon: icInbox, Label: a.T("Inbox"), Badge: "3"},
									fish.Destination{Icon: icExplore, Label: a.T("Explore")},
									fish.Destination{Icon: icPerson, Label: a.T("Profile")},
								)
								sf.Title = a.T("Fish Mail")
								sf.SidebarWidth = 200
								cls := classes[m.device.Selected]
								sf.Force = &cls
								sf.TopBar = func(gtx C) D {
									return fish.TopAppBar(th, []string{a.T("Home"), a.T("Inbox"), a.T("Explore"), a.T("Profile")}[m.scaffold.Selected]).Layout(gtx)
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
	places := [][2]string{{a.T("Kyoto"), a.T("Temples, gardens and quiet streets")}, {a.T("Lisbon"), a.T("Hills, trams and the Atlantic")}, {a.T("Reykjavík"), a.T("Northern lights and hot springs")}, {a.T("Taipei"), a.T("Night markets and mountain trails")}}
	if r.Name == "detail" {
		i, _ := r.Arg.(int)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				b := fish.TopAppBar(th, places[i][0])
				b.Navigation = fish.IconButton(th, &m.navBack, icBack, a.T("Back")).Layout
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
								fish.Text(th, fish.Body, a.Tf("%s. Use the back button or Alt+Left to return to the list.", places[i][1])).Muted().Layout,
							)
						}),
					)
				})
			}),
		)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(fish.TopAppBar(th, a.T("Destinations")).Layout),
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
			return a.section(gtx, a.T("Accessibility and language"), a.T("Settings that apply to every component."), func(gtx C) D {
				return fish.Column(gtx, fish.S4,
					fish.Switch(th, &m.hc, a.T("High contrast")).Layout,
					fish.Switch(th, &m.compact, a.T("Compact density")).Layout,
					fish.Switch(th, &m.perf, a.T("Performance overlay")).Layout,
					fish.Switch(th, &m.rtl, a.T("Right-to-left layout")).Layout,
					func(gtx C) D {
						return fish.Column(gtx, fish.S2,
							fish.Text(th, fish.LabelText, a.T("Language")).Muted().Layout,
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								return fish.SegmentedControl(th, &m.lang, a.languageLabels()...).Layout(gtx)
							},
							fish.Text(th, fish.Caption, a.T("Changes the gallery's words and Fish's own: placeholders, date names and validation messages. Arabic lays out right to left.")).Layout,
						)
					},
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Data binding"), a.T("Two sliders and two toggles share one value each. Change one and the other follows, even from another goroutine."), func(gtx C) D {
				return fish.Column(gtx, fish.S4,
					fish.Slider(th, &m.sliderA).WithLabel(a.T("Shared value")).Layout,
					fish.Slider(th, &m.sliderB).WithLabel(a.T("Shared value")).Layout,
					func(gtx C) D {
						return fish.Text(th, fish.Caption, fmt.Sprintf(a.T("Shared value: %.0f%%"), m.level.Get()*100)).Layout(gtx)
					},
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.Row(gtx, layout.Middle, fish.S5,
							fish.Switch(th, &m.switchA, a.T("Online")).Layout,
							fish.Checkbox(th, &m.checkB, a.T("Online")).Layout,
						)
					},
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.OutlineButton(th, &m.randomBt, a.T("Change from code")).Layout(gtx)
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
	return a.section(gtx, a.T("Custom looks"), a.T("Theme.Override restyles one component or a whole section, like a class name or CSS variables, and leaves the rest of the window as it is."), func(gtx C) D {
		return fish.Column(gtx, fish.S5,
			func(gtx C) D {
				return fish.Column(gtx, fish.S3,
					fish.Text(th, fish.LabelText, a.T("One component")).Muted().Layout,
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.Row(gtx, layout.Middle, fish.S3,
							fish.Button(th, &m.lookBtns[0], a.T("Default")).Layout,
							func(gtx C) D {
								return th.Override(gtx, fish.Button(th, &m.lookBtns[1], a.T("Red, square")).Layout, dangerLook)
							},
							func(gtx C) D {
								return th.Override(gtx, fish.Button(th, &m.lookBtns[2], a.T("Pill")).Layout, pillLook)
							},
							func(gtx C) D {
								return th.Override(gtx, fish.Button(th, &m.lookBtns[3], a.T("Emerald")).Layout, emeraldLook)
							},
						)
					},
				)
			},
			func(gtx C) D {
				return fish.Column(gtx, fish.S3,
					fish.Text(th, fish.LabelText, a.T("A whole section: dark, compact, small corners")).Muted().Layout,
					func(gtx C) D {
						return th.Override(gtx, func(gtx C) D {
							return fish.Card(th).Layout(gtx, func(gtx C) D {
								return fish.Column(gtx, fish.S3,
									fish.Text(th, fish.Subheading, a.T("Studio panel")).Layout,
									fish.Switch(th, &m.lookSwitch, a.T("Monitor input")).Layout,
									fish.Slider(th, &m.lookSlider).WithLabel(a.T("Input level")).Layout,
									func(gtx C) D {
										gtx.Constraints.Min = image.Point{}
										return fish.Button(th, &m.lookBtns[4], a.T("Record")).Layout(gtx)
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
