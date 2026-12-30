// SPDX-License-Identifier: Apache-2.0

// Package gallery is a demo application that shows every fish component.
// It is shared by the desktop demo (cmd/gallery) and the headless
// screenshot tool (cmd/snapshot).
package gallery

import (
	"image"
	"image/color"
	"time"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/i18n"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

// Page identifies a gallery page.
type Page int

const (
	Overview Page = iota
	Buttons
	Forms
	Pickers
	Navigation
	Structure
	Data
	Content
	Feedback
	Foundations
	ThemeEditor
	numPages
)

var pageInfo = [numPages]struct {
	title, desc string
	icon        *widget.Icon
}{
	{i18n.Mark("Overview"), i18n.Mark("A sample dashboard built only from Fish components."), mustIcon(icons.ActionDashboard)},
	{i18n.Mark("Buttons"), i18n.Mark("Emphasis levels, sizes, FABs, split buttons and button groups."), mustIcon(icons.ActionTouchApp)},
	{i18n.Mark("Forms"), i18n.Mark("Text fields, sliders, check boxes, radios, switches and chips."), mustIcon(icons.ContentCreate)},
	{i18n.Mark("Pickers"), i18n.Mark("Menus, selects, dates, times and scroll fields."), mustIcon(icons.ActionDateRange)},
	{i18n.Mark("Navigation"), i18n.Mark("Tabs, segmented controls, list rows and avatars."), mustIcon(icons.NavigationApps)},
	{i18n.Mark("App structure"), i18n.Mark("App bars, toolbars, navigation bars and rails, carousels and sheets."), mustIcon(icons.ActionViewList)},
	{i18n.Mark("Data"), i18n.Mark("Tables, trees, accordions, steppers, reordering and swipe to delete."), mustIcon(icons.ActionViewModule)},
	{i18n.Mark("Content"), i18n.Mark("Menu bars, Markdown, rich text, links, images, colors and files."), mustIcon(icons.EditorInsertDriveFile)},
	{i18n.Mark("Feedback"), i18n.Mark("Progress, badges, tooltips, snackbars and dialogs."), mustIcon(icons.SocialNotifications)},
	{i18n.Mark("Foundations"), i18n.Mark("Color tokens and the type scale behind every component."), mustIcon(icons.ImagePalette)},
	{i18n.Mark("Theme editor"), i18n.Mark("Build a theme, preview it and copy the Go code."), mustIcon(icons.ImageColorLens)},
}

var (
	icAdd      = mustIcon(icons.ContentAdd)
	icDownload = mustIcon(icons.FileFileDownload)
	icSend     = mustIcon(icons.ContentSend)
	icDelete   = mustIcon(icons.ActionDelete)
	icSearch   = mustIcon(icons.ActionSearch)
	icMail     = mustIcon(icons.CommunicationEmail)
	icLock     = mustIcon(icons.ActionLock)
	icArrow    = mustIcon(icons.NavigationArrowForward)
	icStar     = mustIcon(icons.ToggleStar)
	icSettings = mustIcon(icons.ActionSettings)
	icMore     = mustIcon(icons.NavigationMoreHoriz)
	icMoon     = mustIcon(icons.ImageBrightness2)
	icSun      = mustIcon(icons.ImageWBSunny)
	icBell     = mustIcon(icons.SocialNotificationsNone)
	icFavorite = mustIcon(icons.ActionFavorite)
	icChevron  = mustIcon(icons.NavigationChevronRight)
	icGroup    = mustIcon(icons.SocialGroup)
	icMoney    = mustIcon(icons.EditorAttachMoney)
	icTrend    = mustIcon(icons.ActionTrendingUp)
	icEdit     = mustIcon(icons.EditorModeEdit)
)

func mustIcon(data []byte) *widget.Icon {
	ic, err := widget.NewIcon(data)
	if err != nil {
		panic(err)
	}
	return ic
}

// App is the gallery's state.
type App struct {
	Theme *fish.Theme
	Page  Page
	// CJK reports whether a font for Chinese text is loaded, which turns
	// on a bilingual sample on the Foundations page.
	CJK bool
	// Arabic reports whether a font with Arabic letters is loaded, which
	// shows the Arabic language by its own name.
	Arabic bool

	tr                              *i18n.Bundle
	tsLang                          string
	tsCache                         map[*string][]string
	menuCache                       map[*fish.MenuItem][]fish.MenuItem
	fabCache                        map[*fish.FabMenuItem][]fish.FabMenuItem
	langLabels                      []string
	langLabelsCJK, langLabelsArabic bool

	nav        [numPages]widget.Clickable
	themeBtn   widget.Clickable
	bellBtn    widget.Clickable
	modeTabs   fish.Tabs
	accents    [6]widget.Clickable
	scroll     widget.List
	headerBtns [2]widget.Clickable

	btn       [24]widget.Clickable
	iconBtn   [6]widget.Clickable
	loading   time.Time // when saving is done
	name      widget.Editor
	email     widget.Editor
	password  widget.Editor
	disabled  widget.Editor
	bio       widget.Editor
	search    widget.Editor
	volume    widget.Float
	quality   widget.Float
	numW      fish.NumberField
	numH      fish.NumberField
	numAlpha  fish.NumberField
	numAngle  fish.NumberField
	agree     widget.Bool
	updates   widget.Bool
	betaOpt   widget.Bool
	plan      widget.Enum
	wifi      widget.Bool
	bluetooth widget.Bool
	focusMode widget.Bool
	chips     [5]widget.Bool

	tabs    fish.Tabs
	seg     fish.Tabs
	seg2    fish.Tabs
	rows    [5]widget.Clickable
	cards   [3]widget.Clickable
	current int

	toaster   fish.Toaster
	toastBtn  [4]widget.Clickable
	modal     fish.Modal
	openModal widget.Clickable
	cancel    widget.Clickable
	confirm   widget.Clickable
	progress  float32
	stepBtn   widget.Clickable

	notify widget.Bool
	sync   widget.Bool

	extra  extraState
	more   moreState
	editor themeEditor

	// Files opens native file dialogs; nil in the screenshot tool.
	Files Files
	// collect, when set, receives page sections instead of drawing them.
	collect *[]layout.Widget
	// staticCache keeps drawings of sections that never change.
	staticCache [2]fish.Cache
	// NoBoundaries lays every section out live in every frame, for
	// comparing against the default, where each section is a Boundary.
	NoBoundaries bool
	bounds       map[Page][]*fish.Boundary
	// Widgets built once, so frames don't allocate closures.
	pageItems map[Page][]layout.Widget
	navItems  []layout.Widget
	dotItems  []layout.Widget
	iconBtns  map[*widget.Clickable]layout.Widget
}

// boundary returns the Boundary of section i of the current page.
func (a *App) boundary(i int) *fish.Boundary {
	if a.bounds == nil {
		a.bounds = make(map[Page][]*fish.Boundary)
	}
	bs := a.bounds[a.Page]
	for len(bs) <= i {
		bs = append(bs, new(fish.Boundary))
	}
	a.bounds[a.Page] = bs
	return bs[i]
}

// New returns the gallery with its demo data.
func New(th *fish.Theme) *App {
	a := &App{Theme: th, progress: 0.62, tr: newBundle()}
	a.editor.tr = a.tr
	a.scroll.Axis = layout.Vertical
	for _, e := range []*widget.Editor{&a.name, &a.email, &a.password, &a.disabled, &a.search} {
		e.SingleLine = true
	}
	a.name.SetText("Ada Lovelace")
	a.disabled.SetText("Read only value")
	a.password.SetText("hunter2")
	a.password.Mask = '•'
	a.volume.Value = 0.65
	a.quality.Value = 0.5
	a.numW.Value, a.numH.Value, a.numAlpha.Value, a.numAngle.Value = 1920, 1080, 85, 0
	a.agree.Value = true
	a.betaOpt.Value = false
	a.updates.Value = true
	a.plan.Value = "pro"
	a.wifi.Value = true
	a.focusMode.Value = true
	a.chips[0].Value = true
	a.chips[2].Value = true
	a.seg.Selected = 1
	a.notify.Value = true
	a.current = 1
	a.initExtra()
	a.initMore()
	if th.Dark() {
		a.modeTabs.Selected = 1
	}
	return a
}

// Toast shows a demo notification.
func (a *App) Toast(i fish.Intent, title, msg string) { a.toaster.Push(i, title, msg) }

// OpenDialog opens the demo dialog.
func (a *App) OpenDialog() { a.modal.Show() }

func (a *App) update(gtx C) {
	th := a.Theme
	a.updateExtra(gtx)
	a.updateMore(gtx)
	for i := range a.nav {
		if a.nav[i].Clicked(gtx) {
			a.Page = Page(i)
			a.scroll.Position = layout.Position{}
		}
	}
	if a.themeBtn.Clicked(gtx) {
		th.SetDark(!th.Dark())
		a.modeTabs.Selected = map[bool]int{false: 0, true: 1}[th.Dark()]
	}
	if a.modeTabs.Changed() {
		th.SetDark(a.modeTabs.Selected == 1)
	}
	for i := range a.accents {
		if a.accents[i].Clicked(gtx) {
			th.SetAccent(fish.Accents[i].Accent)
		}
	}
	if a.bellBtn.Clicked(gtx) {
		a.toaster.Push(fish.Info, a.T("You're all caught up"), a.T("No new notifications since this morning."))
	}
	if a.btn[13].Clicked(gtx) {
		a.loading = gtx.Now.Add(2 * time.Second)
	}
	intents := []fish.Intent{fish.Info, fish.Positive, fish.Caution, fish.Critical}
	texts := [][2]string{
		{a.T("New version available"), a.T("Fish 1.1 adds date pickers and menus.")},
		{a.T("Changes saved"), a.T("Your profile was updated.")},
		{a.T("Storage almost full"), a.T("You have used 92% of your 10 GB plan.")},
		{a.T("Upload failed"), a.T("The server could not be reached. Try again.")},
	}
	for i := range a.toastBtn {
		if a.toastBtn[i].Clicked(gtx) {
			a.toaster.Push(intents[i], texts[i][0], texts[i][1])
		}
	}
	if a.openModal.Clicked(gtx) {
		a.modal.Show()
	}
	if a.cancel.Clicked(gtx) {
		a.modal.Hide()
	}
	if a.confirm.Clicked(gtx) {
		a.modal.Hide()
		a.toaster.Push(fish.Critical, a.T("Project deleted"), a.T("“Apollo” and its 24 files were removed."))
	}
	if a.stepBtn.Clicked(gtx) {
		a.progress += 0.19
		if a.progress > 1.001 {
			a.progress = 0.05
		}
	}
	for i := range a.rows {
		if a.rows[i].Clicked(gtx) {
			a.current = i
		}
	}
	if a.headerBtns[1].Clicked(gtx) {
		a.toaster.Push(fish.Positive, a.T("Project created"), a.T("“Untitled project” is ready."))
	}
	if a.headerBtns[0].Clicked(gtx) {
		a.toaster.Push(fish.Info, a.T("Export started"), a.T("We'll email you the CSV when it's ready."))
	}
}

// Layout draws the whole window.
func (a *App) Layout(gtx C) D {
	return a.Theme.Root(gtx, a.layout)
}

func (a *App) layout(gtx C) D {
	a.update(gtx)
	th := a.Theme
	paint.Fill(gtx.Ops, th.Scheme.Background)
	full := gtx.Constraints.Max
	nav := a.sidebar
	if fish.Breakpoint(gtx) != fish.ExpandedWindow {
		nav = a.compactRail
	}
	fish.Row(gtx, layout.Start, 0,
		nav,
		func(gtx C) D {
			gtx.Constraints.Min = gtx.Constraints.Max
			return a.main(gtx)
		},
	)
	gtx.Constraints = layout.Exact(full)
	fish.Dialog(th, &a.modal, a.T("Delete “Apollo”?"),
		a.T("This permanently removes the project, its 24 files and its history. This cannot be undone.")).
		Layout(gtx, func(gtx C) D {
			return fish.Checkbox(th, &a.betaOpt, a.T("Also delete the linked repository")).Layout(gtx)
		},
			fish.OutlineButton(th, &a.cancel, a.T("Cancel")).Layout,
			fish.DangerButton(th, &a.confirm, a.T("Delete project")).WithIcon(icDelete).Layout,
		)
	a.overlays(gtx)
	fish.Toasts(th, &a.toaster).Layout(gtx)
	return D{Size: full}
}

func (a *App) sidebar(gtx C) D {
	th := a.Theme
	sc := &th.Scheme
	w := gtx.Dp(248)
	h := gtx.Constraints.Max.Y
	paint.FillShape(gtx.Ops, sc.Surface, clip.Rect{Max: image.Pt(w, h)}.Op())
	paint.FillShape(gtx.Ops, sc.Border, clip.Rect{Min: image.Pt(w-max(1, gtx.Dp(1)), 0), Max: image.Pt(w, h)}.Op())
	gtx.Constraints = layout.Exact(image.Pt(w-gtx.Dp(1), h))
	return layout.UniformInset(fish.S4).Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Left: 6, Top: 4, Bottom: fish.S6}.Layout(gtx, a.brand)
			}),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Left: 10, Bottom: fish.S2}.Layout(gtx, fish.Text(th, fish.Overline, a.T("COMPONENTS")).Layout)
			}),
			layout.Rigid(func(gtx C) D {
				if a.navItems == nil {
					for i := range a.nav {
						a.navItems = append(a.navItems, func(gtx C) D {
							n := fish.NavItem(th, &a.nav[i], pageInfo[i].icon, a.T(pageInfo[i].title), a.Page == Page(i))
							if Page(i) == Feedback {
								n.Badge = "4"
							}
							return n.Layout(gtx)
						})
					}
				}
				return fish.Column(gtx, 2, a.navItems...)
			}),
			layout.Flexed(1, func(gtx C) D { return D{Size: gtx.Constraints.Min} }),
			layout.Rigid(a.appearance),
		)
	})
}

// compactRail replaces the sidebar in narrow windows.
func (a *App) compactRail(gtx C) D {
	th := a.Theme
	sc := &th.Scheme
	w := gtx.Dp(72)
	h := gtx.Constraints.Max.Y
	paint.FillShape(gtx.Ops, sc.Surface, clip.Rect{Max: image.Pt(w, h)}.Op())
	paint.FillShape(gtx.Ops, sc.Border, clip.Rect{Min: image.Pt(w-max(1, gtx.Dp(1)), 0), Max: image.Pt(w, h)}.Op())
	var items []layout.Widget
	for i := range a.nav {
		i := i
		items = append(items, func(gtx C) D {
			return fish.Tooltip(th, &a.nav[i], a.T(pageInfo[i].title)).Layout(gtx, func(gtx C) D {
				b := fish.IconButton(th, &a.nav[i], pageInfo[i].icon, a.T(pageInfo[i].title))
				if a.Page == Page(i) {
					b.Kind = fish.Secondary
				}
				return b.Layout(gtx)
			})
		})
	}
	gtx.Constraints = layout.Exact(image.Pt(w, h))
	layout.N.Layout(gtx, func(gtx C) D {
		return layout.Inset{Top: fish.S4}.Layout(gtx, func(gtx C) D {
			return fish.Column(gtx, fish.S2, items...)
		})
	})
	return D{Size: image.Pt(w, h)}
}

func (a *App) brand(gtx C) D {
	th := a.Theme
	return fish.Row(gtx, layout.Middle, 10,
		func(gtx C) D {
			s := gtx.Dp(32)
			r := image.Rectangle{Max: image.Pt(s, s)}
			base := th.Scheme.Primary.Base
			paint.FillShape(gtx.Ops, base, clip.UniformRRect(r, gtx.Dp(9)).Op(gtx.Ops))
			// A four-point star as the logo mark.
			c := float32(s) / 2
			var p clip.Path
			p.Begin(gtx.Ops)
			p.MoveTo(pt(c, c-11))
			p.QuadTo(pt(c+1.5, c-1.5), pt(c+11, c))
			p.QuadTo(pt(c+1.5, c+1.5), pt(c, c+11))
			p.QuadTo(pt(c-1.5, c+1.5), pt(c-11, c))
			p.QuadTo(pt(c-1.5, c-1.5), pt(c, c-11))
			p.Close()
			paint.FillShape(gtx.Ops, th.Scheme.Primary.On, clip.Outline{Path: p.End()}.Op())
			return D{Size: r.Max}
		},
		func(gtx C) D {
			return fish.Column(gtx, 0,
				fish.Text(th, fish.Subheading, a.T("Fish UI")).Layout,
				fish.Text(th, fish.Caption, a.T("Modern widgets for Gio")).Layout,
			)
		},
	)
}

func pt(x, y float32) (p f32Point) { return f32Point{X: x, Y: y} }

func (a *App) appearance(gtx C) D {
	th := a.Theme
	return fish.Card(th).Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return fish.Column(gtx, fish.S3,
			fish.Text(th, fish.LabelText, a.T("Appearance")).Layout,
			func(gtx C) D {
				s := fish.SegmentedControl(th, &a.modeTabs, a.Ts(modeLabels)...)
				s.Fill = true
				return s.Layout(gtx)
			},
			func(gtx C) D {
				gtx.Constraints.Min = image.Point{}
				if a.dotItems == nil {
					for i := range a.accents {
						a.dotItems = append(a.dotItems, func(gtx C) D { return a.accentDot(gtx, i) })
					}
				}
				return fish.Row(gtx, layout.Middle, 8, a.dotItems...)
			},
		)
	})
}

func (a *App) accentDot(gtx C, i int) D {
	th := a.Theme
	acc := fish.Accents[i].Accent
	col := acc.Light
	if th.Dark() {
		col = acc.Dark
	}
	selected := th.Accent == acc
	return fish.Tooltip(th, &a.accents[i], fish.Accents[i].Name).Layout(gtx, func(gtx C) D {
		return a.accents[i].Layout(gtx, func(gtx C) D {
			// Screen readers hear the swatches as a set of choices.
			semantic.RadioButton.Add(gtx.Ops)
			semantic.LabelOp(fish.Accents[i].Name).Add(gtx.Ops)
			semantic.SelectedOp(selected).Add(gtx.Ops)
			s := gtx.Dp(22)
			sel := th.AnimateBool(gtx, &a.accents[i], 9, selected, th.Motion.Normal)
			hov := th.AnimateBool(gtx, &a.accents[i], 10, a.accents[i].Hovered(), th.Motion.Fast)
			c := image.Pt(s/2, s/2)
			if sel > 0 {
				circle(gtx, c, s/2, fish.WithAlpha(col, sel))
				circle(gtx, c, s/2-gtx.Dp(2), th.Scheme.Surface)
			}
			r := int(float32(s/2-gtx.Dp(4)) + float32(gtx.Dp(1))*hov)
			circle(gtx, c, r, col)
			return D{Size: image.Pt(s, s)}
		})
	})
}

func circle(gtx C, c image.Point, r int, col color.NRGBA) {
	paint.FillShape(gtx.Ops, col, clip.Ellipse{Min: c.Sub(image.Pt(r, r)), Max: c.Add(image.Pt(r, r))}.Op(gtx.Ops))
}

func (a *App) main(gtx C) D {
	th := a.Theme
	// Each section is its own list item, so only the sections on screen
	// are laid out and drawn; long pages cost no more than short ones.
	// Sections are collected once per page; they read state when drawn.
	items := a.pageItems[a.Page]
	if items == nil {
		items = append([]layout.Widget{a.header}, a.sections()...)
		if a.pageItems == nil {
			a.pageItems = make(map[Page][]layout.Widget)
		}
		a.pageItems[a.Page] = items
	}
	pad := fish.S10
	if fish.Breakpoint(gtx) != fish.ExpandedWindow {
		pad = fish.S5
	}
	return fish.List(th, &a.scroll).Layout(gtx, len(items), func(gtx C, i int) D {
		in := layout.Inset{Top: fish.S5, Left: pad, Right: pad}
		switch {
		case i == 0:
			in.Top = fish.S8
		case i == len(items)-1:
			in.Bottom = fish.S12
		}
		if i == 1 {
			in.Top = fish.S6
		}
		return in.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(1080))
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			if a.NoBoundaries {
				return items[i](gtx)
			}
			// Each section replays its last drawing while nothing in it
			// changes; hovering, focus and animation lay it out live.
			return a.boundary(i).Layout(gtx, th, items[i])
		})
	})
}

// stack lays out a page's sections in a column, or, while the gallery
// collects sections for its lazy list, hands them over instead.
func (a *App) stack(gtx C, children ...layout.Widget) D {
	if a.collect != nil {
		*a.collect = append(*a.collect, children...)
		return D{}
	}
	return fish.Column(gtx, fish.S5, children...)
}

// collect returns the sections that page function f would stack.
func (a *App) collectFrom(f func(C) D) []layout.Widget {
	var out []layout.Widget
	a.collect = &out
	f(C{})
	a.collect = nil
	return out
}

// sections returns the current page as a list of independent sections.
func (a *App) sections() []layout.Widget {
	c := a.collectFrom
	cat := func(parts ...[]layout.Widget) []layout.Widget {
		var out []layout.Widget
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	one := func(w layout.Widget) []layout.Widget { return []layout.Widget{w} }
	switch a.Page {
	case Overview:
		return c(a.overview)
	case Buttons:
		return cat(c(a.buttons), c(a.buttonsExtra))
	case Forms:
		return cat(c(a.forms), one(a.formsMore), c(a.formsExtra))
	case Pickers:
		return c(a.pickers)
	case Navigation:
		return c(a.navigation)
	case Structure:
		return cat(c(a.structure), c(a.structureMore))
	case Data:
		return c(a.data)
	case Content:
		return c(a.content)
	case Feedback:
		return cat(c(a.feedback), c(a.feedbackExtra))
	case Foundations:
		return cat(one(a.customLooks), one(a.foundationsMore), c(a.foundations))
	case ThemeEditor:
		return c(a.themeEditor)
	}
	return nil
}

func (a *App) header(gtx C) D {
	th := a.Theme
	info := pageInfo[a.Page]
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, func(gtx C) D {
			return fish.Column(gtx, 4,
				fish.Text(th, fish.Title, a.T(info.title)).Layout,
				fish.Text(th, fish.Body, a.T(info.desc)).Muted().Layout,
			)
		}),
		layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min = image.Point{}
			ic := icMoon
			tip := a.T("Switch to dark mode")
			if th.Dark() {
				ic, tip = icSun, a.T("Switch to light mode")
			}
			// The Overview page adds two buttons before the bell and the
			// theme switch.
			first := 2
			if a.Page == Overview {
				first = 0
			}
			return fish.RowFunc(gtx, layout.Middle, fish.S2, 4-first, func(gtx C, i int) (D, bool) {
				switch i + first {
				case 0:
					return fish.OutlineButton(th, &a.headerBtns[0], a.T("Export")).WithIcon(icDownload).Layout(gtx), true
				case 1:
					return fish.Button(th, &a.headerBtns[1], a.T("New project")).WithIcon(icAdd).Layout(gtx), true
				case 2:
					return fish.Tooltip(th, &a.bellBtn, a.T("Notifications")).Layout(gtx, func(gtx C) D {
						return fish.IconButton(th, &a.bellBtn, icBell, a.T("Notifications")).Layout(gtx)
					}), true
				}
				return fish.Tooltip(th, &a.themeBtn, tip).Layout(gtx, func(gtx C) D {
					return fish.IconButton(th, &a.themeBtn, ic, tip).Layout(gtx)
				}), true
			})
		}),
	)
}

// section draws a titled card filling the width.
func (a *App) section(gtx C, title, desc string, body layout.Widget) D {
	th := a.Theme
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return fish.Card(th).Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return fish.Column(gtx, fish.S5,
			func(gtx C) D {
				return fish.Column(gtx, 2,
					fish.Text(th, fish.Subheading, title).Layout,
					func(gtx C) D {
						if desc == "" {
							return D{}
						}
						return fish.Text(th, fish.Caption, desc).Layout(gtx)
					},
				)
			},
			body,
		)
	})
}

func label(th *fish.Theme, s string) layout.Widget {
	return fish.Text(th, fish.Overline, s).Layout
}

// modeLabels are the appearance choices; a shared slice keeps frames from
// allocating a new one.
var modeLabels = []string{i18n.Mark("Light"), i18n.Mark("Dark")}
