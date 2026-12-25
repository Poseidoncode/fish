// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"github.com/Poseidoncode/fish/fish"
)

var (
	icPhoto   = mustIcon(icons.ImagePhotoCamera)
	icShare   = mustIcon(icons.SocialShare)
	icCopy    = mustIcon(icons.ContentContentCopy)
	icFolder  = mustIcon(icons.FileFolder)
	icHome    = mustIcon(icons.ActionHome)
	icExplore = mustIcon(icons.ActionExplore)
	icPerson  = mustIcon(icons.SocialPerson)
	icInbox   = mustIcon(icons.ContentInbox)
	icFlight  = mustIcon(icons.MapsFlight)
	icPlace   = mustIcon(icons.MapsPlace)
	icBold    = mustIcon(icons.EditorFormatBold)
	icItalic  = mustIcon(icons.EditorFormatItalic)
	icUnder   = mustIcon(icons.EditorFormatUnderlined)
	icAlignL  = mustIcon(icons.EditorFormatAlignLeft)
	icAlignC  = mustIcon(icons.EditorFormatAlignCenter)
	icAlignR  = mustIcon(icons.EditorFormatAlignRight)
	icUndo    = mustIcon(icons.ContentUndo)
	icRedo    = mustIcon(icons.ContentRedo)
	icInfo    = mustIcon(icons.ActionInfoOutline)
	icArchive = mustIcon(icons.ContentArchive)
	icMenu    = mustIcon(icons.NavigationMenu)
	icBack    = mustIcon(icons.NavigationArrowBack)
	icStarB   = mustIcon(icons.ToggleStarBorder)
)

type extraState struct {
	fab       [5]widget.Clickable
	fabMenu   fish.FabMenu
	split     fish.SplitButton
	group     fish.ButtonGroup
	groupMul  fish.ButtonGroup
	groupIcon fish.ButtonGroup

	assist     [3]widget.Clickable
	suggest    [3]widget.Clickable
	entries    []string
	entryChips []fish.InputChip
	price      fish.RangeSlider
	search     fish.Search
	country    fish.Select

	menu      fish.Menu
	menuBtn   widget.Clickable
	date      fish.DateField
	time      fish.TimeField
	calendar  fish.DatePicker
	wheelA    fish.Wheel
	wheelB    fish.Wheel
	wheelC    fish.Wheel
	clockInl  fish.TimePicker
	h24       widget.Bool
	chineseDt widget.Bool

	navBar    fish.Tabs
	navRail   fish.Tabs
	railFab   widget.Clickable
	carousel  fish.Carousel
	toolIcons [8]widget.Clickable
	barBtns   [6]widget.Clickable

	bottom     fish.Sheet
	side       fish.Sheet
	drawer     fish.Sheet
	openBottom widget.Clickable
	openSide   widget.Clickable
	openDrawer widget.Clickable
	drawerNav  [4]widget.Clickable
	drawerSel  int
	sheetBtns  [3]widget.Clickable
	sheetAgree widget.Bool

	undoBtn  widget.Clickable
	richInfo widget.Clickable
	richAct  widget.Clickable
}

func (a *App) initExtra() {
	e := &a.extra
	e.group.Selected = []bool{false, true, false}
	e.groupMul.Multiple = true
	e.groupMul.Selected = []bool{true, false, true}
	e.groupIcon.Selected = []bool{true, false, false}
	e.price.Low, e.price.High = 0.2, 0.7
	e.entries = []string{"Mei Chen", "Jonas Weber", "Amara Okafor"}
	e.entryChips = make([]fish.InputChip, len(e.entries))
	e.date.Picker.Start = time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local)
	e.calendar.Range = true
	e.calendar.Start = time.Date(2026, 12, 15, 0, 0, 0, 0, time.Local)
	e.calendar.End = time.Date(2026, 12, 19, 0, 0, 0, 0, time.Local)
	e.time.Picker.Hour, e.time.Picker.Minute = 9, 30
	e.time.Set = true
	e.clockInl.Hour, e.clockInl.Minute = 14, 45
	e.wheelA.Selected, e.wheelB.Selected, e.wheelC.Selected = 3, 1, 2
	e.navRail.Selected = 1
	e.country.Selected = 2
}

// Demo opens one of the gallery's overlays, for screenshots.
func (a *App) Demo(name string) {
	e := &a.extra
	switch name {
	case "menu":
		e.menu.Open()
	case "date":
		e.date.Popup.Open()
	case "time":
		e.time.Popup.Open()
	case "bottom":
		e.bottom.Show()
	case "side":
		e.side.Show()
	case "drawer":
		e.drawer.Show()
	case "fabmenu":
		e.fabMenu.Toggle()
	case "search":
		e.search.Editor.SetText("de")
		e.search.Popup.Open()
	case "split":
		e.split.Menu.Open()
	case "menubar":
		a.more.menuBar.Open(0, 4)
	case "validate":
		a.more.fEmail.Editor.SetText("ada@")
		a.more.fPass.Editor.SetText("short")
		a.more.form.Validate(layout.Context{})
		a.more.auto.Editor.SetText("ta")
		a.more.auto.Popup.Open()
	case "scroll-adaptive":
		a.scroll.Position = layout.Position{First: len(a.sections()) - 1, Offset: 0}
		a.more.device.Selected = 0
	}
}

func (a *App) updateExtra(gtx C) {
	e := &a.extra
	if e.menuBtn.Clicked(gtx) {
		e.menu.Toggle()
	}
	if i, ok := e.menu.Chosen(); ok {
		a.toaster.Push(fish.Info, "Menu", "You picked “"+menuItems[i].Label+"”.")
	}
	if e.split.Main.Clicked(gtx) {
		a.toaster.Push(fish.Positive, "Published", "Your post is live.")
	}
	if i, ok := e.split.Menu.Chosen(); ok {
		a.toaster.Push(fish.Info, "Split button", "You picked “"+splitItems[i].Label+"”.")
	}
	if i, ok := e.fabMenu.Chosen(); ok {
		a.toaster.Push(fish.Info, "New "+fabItems[i].Label, "")
	}
	for i := range e.fab {
		if e.fab[i].Clicked(gtx) {
			a.toaster.Push(fish.Info, "FAB pressed", "")
		}
	}
	for i := range e.entryChips {
		if i < len(e.entries) && e.entryChips[i].Removed() {
			e.entries = append(e.entries[:i], e.entries[i+1:]...)
			e.entryChips = append(e.entryChips[:i], e.entryChips[i+1:]...)
			break
		}
	}
	for i := range e.suggest {
		if e.suggest[i].Clicked(gtx) {
			e.search.Editor.SetText(suggestions[i])
		}
	}
	if q, ok := e.search.Submitted(); ok {
		a.toaster.Push(fish.Info, "Search", "Searching for “"+q+"”.")
	}
	if e.openBottom.Clicked(gtx) {
		e.bottom.Show()
	}
	if e.openSide.Clicked(gtx) {
		e.side.Show()
	}
	if e.openDrawer.Clicked(gtx) || e.barBtns[0].Clicked(gtx) {
		e.drawer.Show()
	}
	for i := range e.drawerNav {
		if e.drawerNav[i].Clicked(gtx) {
			e.drawerSel = i
			e.drawer.Hide()
		}
	}
	for i := range e.sheetBtns {
		if e.sheetBtns[i].Clicked(gtx) {
			e.bottom.Hide()
			e.side.Hide()
		}
	}
	if e.undoBtn.Clicked(gtx) {
		a.toaster.PushAction(fish.Neutral, "Conversation archived", "", "Undo", "undo-archive")
	}
	for {
		k, ok := a.toaster.Action()
		if !ok {
			break
		}
		var i int
		if k == "undo-archive" {
			a.toaster.Push(fish.Positive, "Restored", "The conversation is back in your inbox.")
		} else if _, err := fmt.Sscanf(k, "swipe-%d", &i); err == nil && i >= 0 && i < len(a.more.swipes) {
			a.more.swipes[i].Reset()
		}
	}
	if e.richAct.Clicked(gtx) {
		a.toaster.Push(fish.Info, "Learn more", "Docs would open here.")
	}
}

var (
	menuItems = []fish.MenuItem{
		{Label: "Edit", Icon: icEdit, Shortcut: "Ctrl+E"},
		{Label: "Duplicate", Icon: icCopy, Shortcut: "Ctrl+D"},
		{Label: "Share", Icon: icShare},
		{Label: "Move to folder", Icon: icFolder},
		{Divider: true},
		{Label: "Archive", Icon: icArchive, Disabled: true},
		{Label: "Delete", Icon: icDelete, Danger: true, Shortcut: "Del"},
	}
	splitItems = []fish.MenuItem{
		{Label: "Schedule for later", Icon: icClock()},
		{Label: "Save as draft", Icon: icInbox},
		{Label: "Publish to team only", Icon: icGroup},
	}
	fabItems = []fish.FabMenuItem{
		{Icon: icPhoto, Label: "Photo"},
		{Icon: icFolder, Label: "Folder"},
		{Icon: icEdit, Label: "Note"},
	}
	suggestions = []string{"Design tokens", "Dark mode", "Date picker", "Dialogs", "Navigation rail", "Segmented buttons", "Sliders", "Toasts"}
)

func icClock() *widget.Icon { return mustIcon(icons.ActionSchedule) }

// ---- Buttons --------------------------------------------------------------

func (a *App) buttonsExtra(gtx C) D {
	th := a.Theme
	e := &a.extra
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, "Floating action buttons", "For the main action of a screen. Small, medium, large, tonal and extended.", func(gtx C) D {
				small := fish.FAB(th, &e.fab[0], icEdit, "Edit")
				small.Size = fish.Small
				large := fish.FAB(th, &e.fab[2], icAdd, "Add")
				large.Size = fish.Large
				tonal := fish.FAB(th, &e.fab[3], icStar, "Star")
				tonal.Tonal = true
				return fish.Wrap(gtx, fish.S5,
					small.Layout,
					fish.FAB(th, &e.fab[1], icAdd, "Add").Layout,
					large.Layout,
					tonal.Layout,
					fish.ExtendedFAB(th, &e.fab[4], icEdit, "Compose").Layout,
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, "FAB menu, split button and button groups", "The FAB menu opens a stack of related actions. The split button's arrow opens a menu.", func(gtx C) D {
				return layout.Flex{Alignment: layout.End}.Layout(gtx,
					layout.Flexed(1, func(gtx C) D {
						return fish.Column(gtx, fish.S5,
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								return fish.SplitButtonOf(th, &e.split, "Publish", splitItems...).Layout(gtx)
							},
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								return fish.ButtonGroupOf(th, &e.group, "Day", "Week", "Month").Layout(gtx)
							},
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								g := fish.ButtonGroupOf(th, &e.groupMul, "Bold", "Italic", "Underline")
								g.Icons = []*widget.Icon{icBold, icItalic, icUnder}
								return g.Layout(gtx)
							},
						)
					}),
					layout.Rigid(func(gtx C) D {
						return fish.FABMenu(th, &e.fabMenu, fabItems...).Layout(gtx)
					}),
				)
			})
		},
	)
}

// ---- Forms ----------------------------------------------------------------

func (a *App) formsExtra(gtx C) D {
	th := a.Theme
	e := &a.extra
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, "Search", "Type to filter suggestions; Enter or a click submits.", func(gtx C) D {
				sb := fish.SearchBar(th, &e.search, "Search the docs", suggestions...)
				sb.Trailing = func(gtx C) D {
					av := fish.Avatar(th, "Ada Lovelace")
					av.Size = 32
					return av.Layout(gtx)
				}
				return sb.Layout(gtx)
			})
		},
		func(gtx C) D {
			return a.section(gtx, "Range slider and select", "", func(gtx C) D {
				return fish.Grid(gtx, 2, fish.S8,
					func(gtx C) D {
						lo, hi := 20+int(e.price.Low*480+0.5), 20+int(e.price.High*480+0.5)
						return fish.Column(gtx, fish.S2,
							spread(fish.Text(th, fish.LabelText, "Price per night").Muted().Layout,
								fish.Text(th, fish.Caption, fmt.Sprintf("$%d – $%d", lo, hi)).Layout),
							fish.RangeSliderOf(th, &e.price).Layout,
						)
					},
					fish.SelectField(th, &e.country, "Country", "Japan", "South Korea", "Taiwan", "Thailand", "Vietnam").Layout,
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, "More chips", "Assist chips start actions, suggestion chips fill in text, input chips stand for entered items.", func(gtx C) D {
				var entries []layout.Widget
				for i, n := range e.entries {
					i, n := i, n
					entries = append(entries, func(gtx C) D {
						c := fish.EntryChip(th, &e.entryChips[i], n)
						c.Avatar = n
						return c.Layout(gtx)
					})
				}
				return fish.Column(gtx, fish.S3,
					func(gtx C) D {
						return fish.Wrap(gtx, fish.S2,
							fish.AssistChip(th, &e.assist[0], icFlight, "Book a flight").Layout,
							fish.AssistChip(th, &e.assist[1], icPlace, "Directions").Layout,
							fish.AssistChip(th, &e.assist[2], icClock(), "Set reminder").Layout,
						)
					},
					func(gtx C) D {
						return fish.Wrap(gtx, fish.S2,
							fish.SuggestionChip(th, &e.suggest[0], suggestions[0]).Layout,
							fish.SuggestionChip(th, &e.suggest[1], suggestions[1]).Layout,
							fish.SuggestionChip(th, &e.suggest[2], suggestions[2]).Layout,
						)
					},
					func(gtx C) D {
						if len(entries) == 0 {
							return fish.Text(th, fish.Caption, "All recipients removed.").Layout(gtx)
						}
						return fish.Wrap(gtx, fish.S2, entries...)
					},
				)
			})
		},
	)
}

// ---- Pickers --------------------------------------------------------------

func (a *App) pickers(gtx C) D {
	th := a.Theme
	e := &a.extra
	// Sections are built once and kept, so they read state when drawn.
	labels := func() fish.DateLabels {
		if e.chineseDt.Value {
			return fish.ChineseDates
		}
		return fish.EnglishDates
	}
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, "Menus", "Icons, shortcuts, dividers, disabled and destructive items.", func(gtx C) D {
				gtx.Constraints.Min = image.Point{}
				m := fish.DropdownMenu(th, &e.menu, menuItems...)
				m.Width = 240
				return m.Layout(gtx, func(gtx C) D {
					b := fish.OutlineButton(th, &e.menuBtn, "Actions")
					b.TrailIcon = mustIcon(icons.NavigationArrowDropDown)
					return b.Layout(gtx)
				})
			})
		},
		func(gtx C) D {
			return a.section(gtx, "Date and time fields", "Fields that open a calendar or a time picker.", func(gtx C) D {
				df := fish.DateInput(th, &e.date, "Check-in")
				df.Calendar.Labels = labels()
				tf := fish.TimeInput(th, &e.time, "Arrival time")
				tf.Clock.H24 = e.h24.Value
				return fish.Column(gtx, fish.S4,
					func(gtx C) D { return fish.Grid(gtx, 2, fish.S5, df.Layout, tf.Layout) },
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.Row(gtx, layout.Middle, fish.S6,
							fish.Switch(th, &e.h24, "24-hour clock").Layout,
							fish.Switch(th, &e.chineseDt, "中文日期").Layout,
						)
					},
				)
			})
		},
		func(gtx C) D {
			return fish.Grid(gtx, 2, fish.S5,
				func(gtx C) D {
					return a.section(gtx, "Calendar", "Range selection: pick a start and an end.", func(gtx C) D {
						c := fish.Calendar(th, &e.calendar)
						c.Labels = labels()
						c.Today = time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local)
						gtx.Constraints.Min = image.Point{}
						return c.Layout(gtx)
					})
				},
				func(gtx C) D {
					return fish.Column(gtx, fish.S5,
						func(gtx C) D {
							return a.section(gtx, "Time picker", "Scroll, drag or click the wheels.", func(gtx C) D {
								c := fish.Clock(th, &e.clockInl)
								c.H24 = e.h24.Value
								return layout.Center.Layout(gtx, c.Layout)
							})
						},
						func(gtx C) D {
							return a.section(gtx, "Scroll fields", "Any list of options as a wheel.", func(gtx C) D {
								sizes, colors, qty := wheelSizes, wheelColors, wheelQty
								w := func(st *fish.Wheel, items []string, width unit.Dp) layout.Widget {
									return func(gtx C) D {
										f := fish.ScrollField(th, st, items...)
										f.Width = width
										f.Rows = 3
										return f.Layout(gtx)
									}
								}
								return layout.Center.Layout(gtx, func(gtx C) D {
									return fish.Row(gtx, layout.Middle, fish.S3,
										w(&e.wheelA, sizes, 64), w(&e.wheelB, colors, 96), w(&e.wheelC, qty, 56))
								})
							})
						},
					)
				},
			)
		},
	)
}

// ---- App structure --------------------------------------------------------

func (a *App) structure(gtx C) D {
	th := a.Theme
	e := &a.extra
	sc := &th.Scheme
	// Icon button widgets are made once per button and kept.
	ib := func(c *widget.Clickable, ic *widget.Icon, desc string) layout.Widget {
		if w, ok := a.iconBtns[c]; ok {
			return w
		}
		if a.iconBtns == nil {
			a.iconBtns = make(map[*widget.Clickable]layout.Widget)
		}
		w := fish.IconButton(th, c, ic, desc).Layout
		a.iconBtns[c] = w
		return w
	}
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, "Top app bars", "Small, centered, medium and large. A tinted bar shows content scrolled under it.", func(gtx C) D {
				bar := func(size fish.AppBarSize, title string, scrolled bool) layout.Widget {
					return func(gtx C) D {
						return clipBox(gtx, th, func(gtx C) D {
							b := fish.TopAppBar(th, title, ib(&e.barBtns[1], icSearch, "Search"), ib(&e.barBtns[2], icMore, "More"))
							b.Size = size
							b.Scrolled = scrolled
							b.Navigation = ib(&e.barBtns[0], icMenu, "Menu")
							if size == fish.AppBarCentered {
								b.Navigation = ib(&e.barBtns[3], icBack, "Back")
							}
							return b.Layout(gtx)
						})
					}
				}
				return fish.Grid(gtx, 2, fish.S4,
					bar(fish.AppBarSmall, "Inbox", false),
					bar(fish.AppBarCentered, "Settings", true),
					bar(fish.AppBarMedium, "Photos", false),
					bar(fish.AppBarLarge, "Library", false),
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, "Toolbars", "Floating and docked.", func(gtx C) D {
				t := func(i int, ic *widget.Icon, d string) layout.Widget { return ib(&e.toolIcons[i], ic, d) }
				return fish.Column(gtx, fish.S4,
					func(gtx C) D {
						return layout.Center.Layout(gtx, fish.FloatingToolbar(th,
							t(0, icUndo, "Undo"), t(1, icRedo, "Redo"), t(2, icBold, "Bold"), t(3, icItalic, "Italic"),
							t(4, icAlignL, "Left"), t(5, icAlignC, "Center"), t(6, icAlignR, "Right")).Layout)
					},
					func(gtx C) D {
						return clipBox(gtx, th, fish.DockedToolbar(th,
							t(0, icUndo, "Undo"), t(1, icRedo, "Redo"), t(7, icShare, "Share")).Layout)
					},
				)
			})
		},
		func(gtx C) D {
			return fish.Grid(gtx, 2, fish.S5,
				func(gtx C) D {
					return a.section(gtx, "Navigation bar", "For narrow windows and phones.", func(gtx C) D {
						return clipBox(gtx, th, func(gtx C) D {
							return fish.Column(gtx, 0,
								func(gtx C) D {
									h := gtx.Dp(120)
									paint.FillShape(gtx.Ops, sc.Background, clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, h)}.Op())
									return layout.Center.Layout(gtx, func(gtx C) D {
										gtx.Constraints.Min.Y = h
										return layout.Center.Layout(gtx, fish.Text(th, fish.Caption, pageNames[e.navBar.Selected]).Layout)
									})
								},
								fish.NavigationBar(th, &e.navBar,
									fish.Destination{Icon: icHome, Label: "Home"},
									fish.Destination{Icon: icExplore, Label: "Explore"},
									fish.Destination{Icon: icInbox, Label: "Inbox", Badge: "3"},
									fish.Destination{Icon: icPerson, Label: "Profile", Badge: "•"},
								).Layout,
							)
						})
					})
				},
				func(gtx C) D {
					return a.section(gtx, "Navigation rail", "For medium windows, with an optional FAB.", func(gtx C) D {
						return clipBox(gtx, th, func(gtx C) D {
							gtx.Constraints.Max.Y = gtx.Dp(312)
							return layout.Flex{}.Layout(gtx,
								layout.Rigid(func(gtx C) D {
									r := fish.NavigationRail(th, &e.navRail,
										fish.Destination{Icon: icHome, Label: "Home"},
										fish.Destination{Icon: icExplore, Label: "Explore"},
										fish.Destination{Icon: icInbox, Label: "Inbox", Badge: "12"},
									)
									r.Header = func(gtx C) D {
										f := fish.FAB(th, &e.railFab, icEdit, "Compose")
										f.Tonal = true
										return f.Layout(gtx)
									}
									return r.Layout(gtx)
								}),
								layout.Flexed(1, func(gtx C) D {
									paint.FillShape(gtx.Ops, sc.Background, clip.Rect{Max: gtx.Constraints.Max}.Op())
									gtx.Constraints.Min = gtx.Constraints.Max
									return layout.Center.Layout(gtx, fish.Text(th, fish.Caption, pageNames[e.navRail.Selected]).Layout)
								}),
							)
						})
					})
				},
			)
		},
		func(gtx C) D {
			return a.section(gtx, "Carousel", "Scroll sideways, or use the arrows.", func(gtx C) D {
				return fish.CarouselOf(th, &e.carousel, len(trips), func(gtx C, i int) D {
					return tripCard(gtx, th, i)
				}).Layout(gtx)
			})
		},
		func(gtx C) D {
			return a.section(gtx, "Sheets and drawers", "Panels that slide in from an edge of the window.", func(gtx C) D {
				return fish.Wrap(gtx, fish.S3,
					fish.OutlineButton(th, &e.openBottom, "Bottom sheet").Layout,
					fish.OutlineButton(th, &e.openSide, "Side sheet").Layout,
					fish.OutlineButton(th, &e.openDrawer, "Navigation drawer").WithIcon(icMenu).Layout,
				)
			})
		},
	)
}

var pageNames = []string{"Home", "Explore", "Inbox", "Profile"}

var trips = []struct {
	place, note string
	from, to    uint32
}{
	{"Kyoto", "Temples and autumn leaves", 0xf97316, 0xdb2777},
	{"Reykjavík", "Northern lights", 0x0ea5e9, 0x6366f1},
	{"Lisbon", "Tiles, trams and pastries", 0xf59e0b, 0xef4444},
	{"Taroko Gorge", "Marble canyons", 0x10b981, 0x0ea5e9},
	{"Marrakesh", "Markets and gardens", 0xea580c, 0xa21caf},
	{"Patagonia", "Glaciers and peaks", 0x06b6d4, 0x334155},
}

func tripCard(gtx C, th *fish.Theme, i int) D {
	t := trips[i]
	sz := gtx.Constraints.Min
	// A vertical gradient in bands stands in for a photo.
	const bands = 24
	for b := 0; b < bands; b++ {
		y0, y1 := sz.Y*b/bands, sz.Y*(b+1)/bands
		c := fish.Mix(fish.RGB(t.from), fish.RGB(t.to), float32(b)/bands)
		paint.FillShape(gtx.Ops, c, clip.Rect{Min: image.Pt(0, y0), Max: image.Pt(sz.X, y1+1)}.Op())
	}
	// Darken the lower part smoothly so the caption stays readable.
	for b := 0; b < bands; b++ {
		y0 := sz.Y/3 + (sz.Y*2/3)*b/bands
		y1 := sz.Y/3 + (sz.Y*2/3)*(b+1)/bands
		a := uint8(0x70 * b / bands)
		paint.FillShape(gtx.Ops, color.NRGBA{A: a}, clip.Rect{Min: image.Pt(0, y0), Max: image.Pt(sz.X, y1)}.Op())
	}
	white := fish.RGB(0xffffff)
	return layout.SW.Layout(gtx, func(gtx C) D {
		return layout.UniformInset(fish.S5).Layout(gtx, func(gtx C) D {
			return fish.Column(gtx, 2,
				fish.Text(th, fish.Heading, t.place).WithColor(white).Layout,
				fish.Text(th, fish.Caption, t.note).WithColor(fish.WithAlpha(white, 0.85)).Layout,
			)
		})
	})
}

// clipBox draws w inside a bordered box with rounded corners.
func clipBox(gtx C, th *fish.Theme, w layout.Widget) D {
	rr := gtx.Dp(th.Radius.Lg)
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	m := recordWidget(gtx, w)
	r := image.Rectangle{Max: m.dims.Size}
	cl := clip.UniformRRect(r, rr).Push(gtx.Ops)
	m.call.Add(gtx.Ops)
	cl.Pop()
	paint.FillShape(gtx.Ops, th.Scheme.Border, clip.Stroke{Path: clip.UniformRRect(r, rr).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
	return m.dims
}

// ---- Feedback -------------------------------------------------------------

func (a *App) feedbackExtra(gtx C) D {
	th := a.Theme
	e := &a.extra
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, "Snackbar with an action", "Notifications can offer one action, such as Undo.", func(gtx C) D {
				gtx.Constraints.Min = image.Point{}
				return fish.OutlineButton(th, &e.undoBtn, "Archive conversation").WithIcon(icArchive).Layout(gtx)
			})
		},
		func(gtx C) D {
			return a.section(gtx, "Rich tooltip", "A tooltip with a title, more text and an action. It stays open while you hover it.", func(gtx C) D {
				gtx.Constraints.Min = image.Point{}
				rt := fish.RichTooltip(th, &e.richInfo, "Smart compose", "Suggestions appear as you type. Press Tab to accept one, or keep typing to ignore it.")
				rt.Action = "Learn more"
				rt.ActionClick = &e.richAct
				return rt.Layout(gtx, func(gtx C) D {
					return fish.GhostButton(th, &e.richInfo, "What is smart compose?").WithIcon(icInfo).Layout(gtx)
				})
			})
		},
	)
}

// ---- Overlays -------------------------------------------------------------

func (a *App) overlays(gtx C) {
	th := a.Theme
	e := &a.extra
	fish.BottomSheet(th, &e.bottom, "Share “Apollo”").Layout(gtx, func(gtx C) D {
		return fish.Column(gtx, fish.S4,
			fish.Text(th, fish.Body, "People with the link can view the project. Invite teammates to let them edit.").Muted().Layout,
			func(gtx C) D {
				var rows []layout.Widget
				for i, p := range people[:3] {
					p := p
					_ = i
					rows = append(rows, func(gtx C) D {
						li := fish.ListItem(th, nil, p.name, "Can edit")
						li.Leading = fish.Avatar(th, p.name).Layout
						return li.Layout(gtx)
					})
				}
				return fish.Column(gtx, 0, rows...)
			},
			func(gtx C) D {
				b := fish.Button(th, &e.sheetBtns[0], "Copy link").WithIcon(icCopy)
				b.FullWidth = true
				return b.Layout(gtx)
			},
		)
	})
	fish.SideSheet(th, &e.side, "Filters").Layout(gtx, func(gtx C) D {
		return fish.Column(gtx, fish.S5,
			fish.SelectField(th, &e.country, "Country", "Japan", "South Korea", "Taiwan", "Thailand", "Vietnam").Layout,
			func(gtx C) D {
				return fish.Column(gtx, fish.S2,
					fish.Text(th, fish.LabelText, "Price per night").Muted().Layout,
					fish.RangeSliderOf(th, &e.price).Layout,
				)
			},
			fish.Checkbox(th, &e.sheetAgree, "Free cancellation only").Layout,
			func(gtx C) D {
				gtx.Constraints.Min = image.Point{}
				return fish.Row(gtx, layout.Middle, fish.S2,
					fish.OutlineButton(th, &e.sheetBtns[1], "Reset").Layout,
					fish.Button(th, &e.sheetBtns[2], "Show 128 stays").Layout,
				)
			},
		)
	})
	fish.NavigationDrawer(th, &e.drawer).Layout(gtx, func(gtx C) D {
		labels := []string{"Inbox", "Starred", "Sent", "Archive"}
		ics := []*widget.Icon{icInbox, icStarB, icSend, icArchive}
		var rows []layout.Widget
		rows = append(rows, func(gtx C) D {
			return layout.Inset{Left: 10, Bottom: 8}.Layout(gtx, fish.Text(th, fish.Heading, "Mail").Layout)
		})
		for i := range labels {
			i := i
			rows = append(rows, func(gtx C) D {
				n := fish.NavItem(th, &e.drawerNav[i], ics[i], labels[i], e.drawerSel == i)
				if i == 0 {
					n.Badge = "24"
				}
				return n.Layout(gtx)
			})
		}
		return fish.Column(gtx, 2, rows...)
	})
}

// Wheel options, made once instead of in every frame.
var (
	wheelSizes  = []string{"XS", "S", "M", "L", "XL", "XXL"}
	wheelColors = []string{"Black", "Navy", "Olive", "Sand", "White"}
	wheelQty    = fish.NumberItems(1, 20, 1, "%d")
)
