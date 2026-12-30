// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/i18n"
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
		a.toaster.Push(fish.Info, a.T("Menu"), a.Tf("You picked “%s”.", a.T(menuItems[i].Label)))
	}
	if e.split.Main.Clicked(gtx) {
		a.toaster.Push(fish.Positive, a.T("Published"), a.T("Your post is live."))
	}
	if i, ok := e.split.Menu.Chosen(); ok {
		a.toaster.Push(fish.Info, a.T("Split button"), a.Tf("You picked “%s”.", a.T(splitItems[i].Label)))
	}
	if i, ok := e.fabMenu.Chosen(); ok {
		a.toaster.Push(fish.Info, a.Tf("New %s", a.T(fabItems[i].Label)), "")
	}
	for i := range e.fab {
		if e.fab[i].Clicked(gtx) {
			a.toaster.Push(fish.Info, a.T("FAB pressed"), "")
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
			e.search.Editor.SetText(a.T(suggestions[i]))
		}
	}
	if q, ok := e.search.Submitted(); ok {
		a.toaster.Push(fish.Info, a.T("Search"), a.Tf("Searching for “%s”.", q))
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
		a.toaster.PushAction(fish.Neutral, a.T("Conversation archived"), "", a.T("Undo"), "undo-archive")
	}
	for {
		k, ok := a.toaster.Action()
		if !ok {
			break
		}
		var i int
		if k == "undo-archive" {
			a.toaster.Push(fish.Positive, a.T("Restored"), a.T("The conversation is back in your inbox."))
		} else if _, err := fmt.Sscanf(k, "swipe-%d", &i); err == nil && i >= 0 && i < len(a.more.swipes) {
			a.more.swipes[i].Reset()
		}
	}
	if e.richAct.Clicked(gtx) {
		a.toaster.Push(fish.Info, a.T("Learn more"), a.T("Docs would open here."))
	}
}

var (
	menuItems = []fish.MenuItem{
		{Label: i18n.Mark("Edit"), Icon: icEdit, Shortcut: "Ctrl+E"},
		{Label: i18n.Mark("Duplicate"), Icon: icCopy, Shortcut: "Ctrl+D"},
		{Label: i18n.Mark("Share"), Icon: icShare},
		{Label: i18n.Mark("Move to folder"), Icon: icFolder},
		{Divider: true},
		{Label: i18n.Mark("Archive"), Icon: icArchive, Disabled: true},
		{Label: i18n.Mark("Delete"), Icon: icDelete, Danger: true, Shortcut: "Del"},
	}
	splitItems = []fish.MenuItem{
		{Label: i18n.Mark("Schedule for later"), Icon: icClock()},
		{Label: i18n.Mark("Save as draft"), Icon: icInbox},
		{Label: i18n.Mark("Publish to team only"), Icon: icGroup},
	}
	fabItems = []fish.FabMenuItem{
		{Icon: icPhoto, Label: i18n.Mark("Photo")},
		{Icon: icFolder, Label: i18n.Mark("Folder")},
		{Icon: icEdit, Label: i18n.Mark("Note")},
	}
	suggestions = []string{i18n.Mark("Design tokens"), i18n.Mark("Dark mode"), i18n.Mark("Date picker"), i18n.Mark("Dialogs"), i18n.Mark("Navigation rail"), i18n.Mark("Segmented buttons"), i18n.Mark("Sliders"), i18n.Mark("Toasts")}
)

func icClock() *widget.Icon { return mustIcon(icons.ActionSchedule) }

// ---- Buttons --------------------------------------------------------------

func (a *App) buttonsExtra(gtx C) D {
	th := a.Theme
	e := &a.extra
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, a.T("Floating action buttons"), a.T("For the main action of a screen. Small, medium, large, tonal and extended."), func(gtx C) D {
				small := fish.FAB(th, &e.fab[0], icEdit, a.T("Edit"))
				small.Size = fish.Small
				large := fish.FAB(th, &e.fab[2], icAdd, a.T("Add"))
				large.Size = fish.Large
				tonal := fish.FAB(th, &e.fab[3], icStar, a.T("Star"))
				tonal.Tonal = true
				return fish.Wrap(gtx, fish.S5,
					small.Layout,
					fish.FAB(th, &e.fab[1], icAdd, a.T("Add")).Layout,
					large.Layout,
					tonal.Layout,
					fish.ExtendedFAB(th, &e.fab[4], icEdit, a.T("Compose")).Layout,
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("FAB menu, split button and button groups"), a.T("The FAB menu opens a stack of related actions. The split button's arrow opens a menu."), func(gtx C) D {
				return layout.Flex{Alignment: layout.End}.Layout(gtx,
					layout.Flexed(1, func(gtx C) D {
						return fish.Column(gtx, fish.S5,
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								return fish.SplitButtonOf(th, &e.split, a.T("Publish"), a.menuT(splitItems)...).Layout(gtx)
							},
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								return fish.ButtonGroupOf(th, &e.group, a.T("Day"), a.T("Week"), a.T("Month")).Layout(gtx)
							},
							func(gtx C) D {
								gtx.Constraints.Min = image.Point{}
								g := fish.ButtonGroupOf(th, &e.groupMul, a.T("Bold"), a.T("Italic"), a.T("Underline"))
								g.Icons = []*widget.Icon{icBold, icItalic, icUnder}
								return g.Layout(gtx)
							},
						)
					}),
					layout.Rigid(func(gtx C) D {
						return fish.FABMenu(th, &e.fabMenu, a.fabT(fabItems)...).Layout(gtx)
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
			return a.section(gtx, a.T("Search"), a.T("Type to filter suggestions; Enter or a click submits."), func(gtx C) D {
				sb := fish.SearchBar(th, &e.search, a.T("Search the docs"), a.Ts(suggestions)...)
				sb.Trailing = func(gtx C) D {
					av := fish.Avatar(th, a.T("Ada Lovelace"))
					av.Size = 32
					return av.Layout(gtx)
				}
				return sb.Layout(gtx)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Range slider and select"), "", func(gtx C) D {
				return fish.Grid(gtx, 2, fish.S8,
					func(gtx C) D {
						lo, hi := 20+int(e.price.Low*480+0.5), 20+int(e.price.High*480+0.5)
						return fish.Column(gtx, fish.S2,
							spread(fish.Text(th, fish.LabelText, a.T("Price per night")).Muted().Layout,
								fish.Text(th, fish.Caption, fmt.Sprintf(a.T("$%d – $%d"), lo, hi)).Layout),
							fish.RangeSliderOf(th, &e.price).WithLabel(a.T("Price per night")).Layout,
						)
					},
					fish.SelectField(th, &e.country, a.T("Country"), a.T("Japan"), a.T("South Korea"), a.T("Taiwan"), a.T("Thailand"), a.T("Vietnam")).Layout,
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("More chips"), a.T("Assist chips start actions, suggestion chips fill in text, input chips stand for entered items."), func(gtx C) D {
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
							fish.AssistChip(th, &e.assist[0], icFlight, a.T("Book a flight")).Layout,
							fish.AssistChip(th, &e.assist[1], icPlace, a.T("Directions")).Layout,
							fish.AssistChip(th, &e.assist[2], icClock(), a.T("Set reminder")).Layout,
						)
					},
					func(gtx C) D {
						return fish.Wrap(gtx, fish.S2,
							fish.SuggestionChip(th, &e.suggest[0], a.T(suggestions[0])).Layout,
							fish.SuggestionChip(th, &e.suggest[1], a.T(suggestions[1])).Layout,
							fish.SuggestionChip(th, &e.suggest[2], a.T(suggestions[2])).Layout,
						)
					},
					func(gtx C) D {
						if len(entries) == 0 {
							return fish.Text(th, fish.Caption, a.T("All recipients removed.")).Layout(gtx)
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
		return th.Strings.Dates
	}
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, a.T("Menus"), a.T("Icons, shortcuts, dividers, disabled and destructive items."), func(gtx C) D {
				gtx.Constraints.Min = image.Point{}
				m := fish.DropdownMenu(th, &e.menu, a.menuT(menuItems)...)
				m.Width = 240
				return m.Layout(gtx, func(gtx C) D {
					b := fish.OutlineButton(th, &e.menuBtn, a.T("Actions"))
					b.TrailIcon = mustIcon(icons.NavigationArrowDropDown)
					return b.Layout(gtx)
				})
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Date and time fields"), a.T("Fields that open a calendar or a time picker."), func(gtx C) D {
				df := fish.DateInput(th, &e.date, a.T("Check-in"))
				df.Calendar.Labels = labels()
				tf := fish.TimeInput(th, &e.time, a.T("Arrival time"))
				tf.Clock.H24 = e.h24.Value
				return fish.Column(gtx, fish.S4,
					func(gtx C) D { return fish.Grid(gtx, 2, fish.S5, df.Layout, tf.Layout) },
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.Row(gtx, layout.Middle, fish.S6,
							fish.Switch(th, &e.h24, a.T("24-hour clock")).Layout,
							fish.Switch(th, &e.chineseDt, a.T("中文日期")).Layout,
						)
					},
				)
			})
		},
		func(gtx C) D {
			return fish.Grid(gtx, 2, fish.S5,
				func(gtx C) D {
					return a.section(gtx, a.T("Calendar"), a.T("Range selection: pick a start and an end."), func(gtx C) D {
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
							return a.section(gtx, a.T("Time picker"), a.T("Scroll, drag or click the wheels."), func(gtx C) D {
								c := fish.Clock(th, &e.clockInl)
								c.H24 = e.h24.Value
								return layout.Center.Layout(gtx, c.Layout)
							})
						},
						func(gtx C) D {
							return a.section(gtx, a.T("Scroll fields"), a.T("Any list of options as a wheel."), func(gtx C) D {
								sizes, colors, qty := wheelSizes, a.Ts(wheelColors), wheelQty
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
			return a.section(gtx, a.T("Top app bars"), a.T("Small, centered, medium and large. A tinted bar shows content scrolled under it."), func(gtx C) D {
				bar := func(size fish.AppBarSize, title string, scrolled bool) layout.Widget {
					return func(gtx C) D {
						return clipBox(gtx, th, func(gtx C) D {
							b := fish.TopAppBar(th, title, ib(&e.barBtns[1], icSearch, a.T("Search")), ib(&e.barBtns[2], icMore, a.T("More")))
							b.Size = size
							b.Scrolled = scrolled
							b.Navigation = ib(&e.barBtns[0], icMenu, a.T("Menu"))
							if size == fish.AppBarCentered {
								b.Navigation = ib(&e.barBtns[3], icBack, a.T("Back"))
							}
							return b.Layout(gtx)
						})
					}
				}
				return fish.Grid(gtx, 2, fish.S4,
					bar(fish.AppBarSmall, a.T("Inbox"), false),
					bar(fish.AppBarCentered, a.T("Settings"), true),
					bar(fish.AppBarMedium, a.T("Photos"), false),
					bar(fish.AppBarLarge, a.T("Library"), false),
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Toolbars"), a.T("Floating and docked."), func(gtx C) D {
				t := func(i int, ic *widget.Icon, d string) layout.Widget { return ib(&e.toolIcons[i], ic, d) }
				return fish.Column(gtx, fish.S4,
					func(gtx C) D {
						return layout.Center.Layout(gtx, fish.FloatingToolbar(th,
							t(0, icUndo, a.T("Undo")), t(1, icRedo, a.T("Redo")), t(2, icBold, a.T("Bold")), t(3, icItalic, a.T("Italic")),
							t(4, icAlignL, a.T("Left")), t(5, icAlignC, a.T("Center")), t(6, icAlignR, a.T("Right"))).Layout)
					},
					func(gtx C) D {
						return clipBox(gtx, th, fish.DockedToolbar(th,
							t(0, icUndo, a.T("Undo")), t(1, icRedo, a.T("Redo")), t(7, icShare, a.T("Share"))).Layout)
					},
				)
			})
		},
		func(gtx C) D {
			return fish.Grid(gtx, 2, fish.S5,
				func(gtx C) D {
					return a.section(gtx, a.T("Navigation bar"), a.T("For narrow windows and phones."), func(gtx C) D {
						return clipBox(gtx, th, func(gtx C) D {
							return fish.Column(gtx, 0,
								func(gtx C) D {
									h := gtx.Dp(120)
									paint.FillShape(gtx.Ops, sc.Background, clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, h)}.Op())
									return layout.Center.Layout(gtx, func(gtx C) D {
										gtx.Constraints.Min.Y = h
										return layout.Center.Layout(gtx, fish.Text(th, fish.Caption, a.T(pageNames[e.navBar.Selected])).Layout)
									})
								},
								fish.NavigationBar(th, &e.navBar,
									fish.Destination{Icon: icHome, Label: a.T("Home")},
									fish.Destination{Icon: icExplore, Label: a.T("Explore")},
									fish.Destination{Icon: icInbox, Label: a.T("Inbox"), Badge: "3"},
									fish.Destination{Icon: icPerson, Label: a.T("Profile"), Badge: "•"},
								).Layout,
							)
						})
					})
				},
				func(gtx C) D {
					return a.section(gtx, a.T("Navigation rail"), a.T("For medium windows, with an optional FAB."), func(gtx C) D {
						return clipBox(gtx, th, func(gtx C) D {
							gtx.Constraints.Max.Y = gtx.Dp(312)
							return layout.Flex{}.Layout(gtx,
								layout.Rigid(func(gtx C) D {
									r := fish.NavigationRail(th, &e.navRail,
										fish.Destination{Icon: icHome, Label: a.T("Home")},
										fish.Destination{Icon: icExplore, Label: a.T("Explore")},
										fish.Destination{Icon: icInbox, Label: a.T("Inbox"), Badge: "12"},
									)
									r.Header = func(gtx C) D {
										f := fish.FAB(th, &e.railFab, icEdit, a.T("Compose"))
										f.Tonal = true
										return f.Layout(gtx)
									}
									return r.Layout(gtx)
								}),
								layout.Flexed(1, func(gtx C) D {
									paint.FillShape(gtx.Ops, sc.Background, clip.Rect{Max: gtx.Constraints.Max}.Op())
									gtx.Constraints.Min = gtx.Constraints.Max
									return layout.Center.Layout(gtx, fish.Text(th, fish.Caption, a.T(pageNames[e.navRail.Selected])).Layout)
								}),
							)
						})
					})
				},
			)
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Carousel"), a.T("Scroll sideways, or use the arrows."), func(gtx C) D {
				return fish.CarouselOf(th, &e.carousel, len(trips), func(gtx C, i int) D {
					return tripCard(gtx, th, i, a.T)
				}).Layout(gtx)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Sheets and drawers"), a.T("Panels that slide in from an edge of the window."), func(gtx C) D {
				return fish.Wrap(gtx, fish.S3,
					fish.OutlineButton(th, &e.openBottom, a.T("Bottom sheet")).Layout,
					fish.OutlineButton(th, &e.openSide, a.T("Side sheet")).Layout,
					fish.OutlineButton(th, &e.openDrawer, a.T("Navigation drawer")).WithIcon(icMenu).Layout,
				)
			})
		},
	)
}

var pageNames = []string{i18n.Mark("Home"), i18n.Mark("Explore"), i18n.Mark("Inbox"), i18n.Mark("Profile")}

var trips = []struct {
	place, note string
	from, to    uint32
}{
	{i18n.Mark("Kyoto"), i18n.Mark("Temples and autumn leaves"), 0xf97316, 0xdb2777},
	{i18n.Mark("Reykjavík"), i18n.Mark("Northern lights"), 0x0ea5e9, 0x6366f1},
	{i18n.Mark("Lisbon"), i18n.Mark("Tiles, trams and pastries"), 0xf59e0b, 0xef4444},
	{i18n.Mark("Taroko Gorge"), i18n.Mark("Marble canyons"), 0x10b981, 0x0ea5e9},
	{i18n.Mark("Marrakesh"), i18n.Mark("Markets and gardens"), 0xea580c, 0xa21caf},
	{i18n.Mark("Patagonia"), i18n.Mark("Glaciers and peaks"), 0x06b6d4, 0x334155},
}

func tripCard(gtx C, th *fish.Theme, i int, tr func(string) string) D {
	t := trips[i]
	t.place, t.note = tr(t.place), tr(t.note)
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
			return a.section(gtx, a.T("Snackbar with an action"), a.T("Notifications can offer one action, such as Undo."), func(gtx C) D {
				gtx.Constraints.Min = image.Point{}
				return fish.OutlineButton(th, &e.undoBtn, a.T("Archive conversation")).WithIcon(icArchive).Layout(gtx)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Rich tooltip"), a.T("A tooltip with a title, more text and an action. It stays open while you hover it."), func(gtx C) D {
				gtx.Constraints.Min = image.Point{}
				rt := fish.RichTooltip(th, &e.richInfo, a.T("Smart compose"), a.T("Suggestions appear as you type. Press Tab to accept one, or keep typing to ignore it."))
				rt.Action = a.T("Learn more")
				rt.ActionClick = &e.richAct
				return rt.Layout(gtx, func(gtx C) D {
					return fish.GhostButton(th, &e.richInfo, a.T("What is smart compose?")).WithIcon(icInfo).Layout(gtx)
				})
			})
		},
	)
}

// ---- Overlays -------------------------------------------------------------

func (a *App) overlays(gtx C) {
	th := a.Theme
	e := &a.extra
	fish.BottomSheet(th, &e.bottom, a.T("Share “Apollo”")).Layout(gtx, func(gtx C) D {
		return fish.Column(gtx, fish.S4,
			fish.Text(th, fish.Body, a.T("People with the link can view the project. Invite teammates to let them edit.")).Muted().Layout,
			func(gtx C) D {
				var rows []layout.Widget
				for i, p := range people[:3] {
					p := p
					_ = i
					rows = append(rows, func(gtx C) D {
						li := fish.ListItem(th, nil, p.name, a.T("Can edit"))
						li.Leading = fish.Avatar(th, p.name).Layout
						return li.Layout(gtx)
					})
				}
				return fish.Column(gtx, 0, rows...)
			},
			func(gtx C) D {
				b := fish.Button(th, &e.sheetBtns[0], a.T("Copy link")).WithIcon(icCopy)
				b.FullWidth = true
				return b.Layout(gtx)
			},
		)
	})
	fish.SideSheet(th, &e.side, a.T("Filters")).Layout(gtx, func(gtx C) D {
		return fish.Column(gtx, fish.S5,
			fish.SelectField(th, &e.country, a.T("Country"), a.T("Japan"), a.T("South Korea"), a.T("Taiwan"), a.T("Thailand"), a.T("Vietnam")).Layout,
			func(gtx C) D {
				return fish.Column(gtx, fish.S2,
					fish.Text(th, fish.LabelText, a.T("Price per night")).Muted().Layout,
					fish.RangeSliderOf(th, &e.price).WithLabel(a.T("Price per night")).Layout,
				)
			},
			fish.Checkbox(th, &e.sheetAgree, a.T("Free cancellation only")).Layout,
			func(gtx C) D {
				gtx.Constraints.Min = image.Point{}
				return fish.Row(gtx, layout.Middle, fish.S2,
					fish.OutlineButton(th, &e.sheetBtns[1], a.T("Reset")).Layout,
					fish.Button(th, &e.sheetBtns[2], a.T("Show 128 stays")).Layout,
				)
			},
		)
	})
	fish.NavigationDrawer(th, &e.drawer).Layout(gtx, func(gtx C) D {
		labels := []string{a.T("Inbox"), a.T("Starred"), a.T("Sent"), a.T("Archive")}
		ics := []*widget.Icon{icInbox, icStarB, icSend, icArchive}
		var rows []layout.Widget
		rows = append(rows, func(gtx C) D {
			return layout.Inset{Left: 10, Bottom: 8}.Layout(gtx, fish.Text(th, fish.Heading, a.T("Mail")).Layout)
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
	wheelColors = []string{i18n.Mark("Black"), i18n.Mark("Navy"), i18n.Mark("Olive"), i18n.Mark("Sand"), i18n.Mark("White")}
	wheelQty    = fish.NumberItems(1, 20, 1, "%d")
)
