// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"fmt"
	"image"
	"image/color"

	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/i18n"
)

// ---- Overview -------------------------------------------------------------

func (a *App) overview(gtx C) D {
	th := a.Theme
	return a.stack(gtx,
		func(gtx C) D {
			return fish.Grid(gtx, 3, fish.S5,
				func(gtx C) D {
					return a.stat(gtx, 0, icMoney, a.T("Monthly revenue"), "$48,210", "+12.4%", fish.Positive, []float32{.3, .45, .4, .55, .5, .62, .58, .7, .66, .8, .74, .9})
				},
				func(gtx C) D {
					return a.stat(gtx, 1, icGroup, a.T("Active users"), "8,912", "+3.1%", fish.Positive, []float32{.5, .52, .48, .6, .58, .55, .63, .61, .66, .64, .7, .72})
				},
				func(gtx C) D {
					return a.stat(gtx, 2, icTrend, a.T("Churn rate"), "1.8%", "+0.4%", fish.Critical, []float32{.2, .25, .22, .3, .28, .35, .3, .38, .36, .42, .4, .46})
				},
			)
		},
		func(gtx C) D {
			return layout.Flex{Alignment: layout.Start}.Layout(gtx,
				layout.Flexed(3, a.activity),
				layout.Rigid(fish.Gap(fish.S5)),
				layout.Flexed(2, func(gtx C) D {
					return fish.Column(gtx, fish.S5, a.quickSettings, a.projects)
				}),
			)
		},
		func(gtx C) D {
			_ = th
			return D{}
		},
	)
}

func (a *App) stat(gtx C, i int, ic *widget.Icon, title, value, delta string, intent fish.Intent, bars []float32) D {
	th := a.Theme
	sc := &th.Scheme
	c := fish.Card(th)
	c.Clickable = &a.cards[i]
	return c.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return fish.Column(gtx, fish.S4,
			func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						s := gtx.Dp(32)
						r := image.Rectangle{Max: image.Pt(s, s)}
						paint.FillShape(gtx.Ops, sc.Primary.Soft, clip.UniformRRect(r, gtx.Dp(8)).Op(gtx.Ops))
						is := gtx.Dp(18)
						gtx.Constraints = layout.Exact(image.Pt(is, is))
						st := opOffset(gtx, (s-is)/2)
						ic.Layout(gtx, sc.Primary.OnSoft)
						st.Pop()
						return D{Size: r.Max}
					}),
					layout.Rigid(fish.Gap(fish.S3)),
					layout.Flexed(1, fish.Text(th, fish.LabelText, title).Muted().Layout),
					layout.Rigid(func(gtx C) D {
						b := fish.Badge(th, intent, delta)
						return b.Layout(gtx)
					}),
				)
			},
			func(gtx C) D {
				return layout.Flex{Alignment: layout.End}.Layout(gtx,
					layout.Flexed(1, func(gtx C) D {
						return fish.Column(gtx, 2,
							fish.Text(th, fish.Title, value).Layout,
							fish.Text(th, fish.Caption, a.T("vs. last month")).Layout,
						)
					}),
					layout.Rigid(func(gtx C) D { return sparkBars(gtx, th, bars, intent) }),
				)
			},
		)
	})
}

func sparkBars(gtx C, th *fish.Theme, vals []float32, intent fish.Intent) D {
	sc := &th.Scheme
	bw, gap, h := gtx.Dp(5), gtx.Dp(3), gtx.Dp(36)
	base := sc.Primary.Base
	if intent == fish.Critical {
		base = sc.Danger.Base
	}
	for i, v := range vals {
		bh := int(float32(h) * v)
		x := i * (bw + gap)
		col := fish.WithAlpha(base, 0.25)
		if i == len(vals)-1 {
			col = base
		}
		r := image.Rect(x, h-bh, x+bw, h)
		paint.FillShape(gtx.Ops, col, clip.UniformRRect(r, gtx.Dp(2)).Op(gtx.Ops))
	}
	return D{Size: image.Pt(len(vals)*(bw+gap)-gap, h)}
}

var people = []struct{ name, action, when string }{
	{"Mei Chen", i18n.Mark("merged “Redesign settings page”"), i18n.Mark("2 min ago")},
	{"Jonas Weber", i18n.Mark("commented on “Dark mode contrast”"), i18n.Mark("18 min ago")},
	{"Amara Okafor", i18n.Mark("opened “Tooltip delay is too long”"), i18n.Mark("1 hour ago")},
	{"Diego Ramírez", i18n.Mark("deployed v1.4.2 to production"), i18n.Mark("3 hours ago")},
	{"Yuki Tanaka", i18n.Mark("invited 3 people to Apollo"), i18n.Mark("Yesterday")},
}

func (a *App) activity(gtx C) D {
	th := a.Theme
	return a.section(gtx, a.T("Recent activity"), a.T("What your team did today"), func(gtx C) D {
		return fish.ColumnFunc(gtx, 2, len(people), func(gtx C, i int) (D, bool) {
			p := people[i]
			li := fish.ListItem(th, &a.rows[i], p.name, a.T(p.action))
			li.Leading = fish.Avatar(th, p.name).Layout
			li.Selected = a.current == i
			li.Trailing = fish.Text(th, fish.Caption, a.T(p.when)).Layout
			return li.Layout(gtx), true
		})
	})
}

func (a *App) quickSettings(gtx C) D {
	th := a.Theme
	return a.section(gtx, a.T("Quick settings"), "", func(gtx C) D {
		return fish.Column(gtx, fish.S4,
			spread(fish.Text(th, fish.Body, a.T("Email notifications")).Layout, namedSwitch(th, &a.notify, a.T("Email notifications"))),
			spread(fish.Text(th, fish.Body, a.T("Auto-sync files")).Layout, namedSwitch(th, &a.sync, a.T("Auto-sync files"))),
			fish.Divider(th),
			func(gtx C) D {
				return fish.Column(gtx, fish.S2,
					spread(fish.Text(th, fish.Body, a.T("Volume")).Layout,
						fish.Text(th, fish.Caption, fmt.Sprintf("%d%%", int(a.volume.Value*100+0.5))).Layout),
					fish.Slider(th, &a.volume).WithLabel(a.T("Volume")).Layout,
				)
			},
		)
	})
}

func (a *App) projects(gtx C) D {
	th := a.Theme
	return a.section(gtx, a.T("Projects"), a.T("Progress this sprint"), func(gtx C) D {
		return fish.ColumnFunc(gtx, fish.S4, len(sprintProjects), func(gtx C, i int) (D, bool) {
			it := sprintProjects[i]
			return fish.Column(gtx, 6,
				spread(fish.Text(th, fish.BodyStrong, a.T(it.name)).Layout,
					fish.Text(th, fish.Caption, it.pct).Layout),
				fish.ProgressBar(th, nil, it.p).Layout,
			), true
		})
	})
}

// spread puts l at the start and r at the end of a row.
func spread(l, r layout.Widget) layout.Widget {
	return func(gtx C) D {
		if gtx.Locale.Direction == system.RTL {
			// Right to left: the label starts at the right edge and the
			// value sits at the left.
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(r),
				layout.Flexed(1, l),
			)
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, l),
			layout.Rigid(r),
		)
	}
}

// ---- Buttons --------------------------------------------------------------

func (a *App) buttons(gtx C) D {
	th := a.Theme
	b := &a.btn
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, a.T("Variants"), a.T("Pick one primary action per view; use the others for everything else."), func(gtx C) D {
				return fish.Wrap(gtx, fish.S3,
					fish.Button(th, &b[0], a.T("Primary")).Layout,
					fish.SecondaryButton(th, &b[1], a.T("Secondary")).Layout,
					fish.OutlineButton(th, &b[2], a.T("Outline")).Layout,
					fish.GhostButton(th, &b[3], a.T("Ghost")).Layout,
					fish.DangerButton(th, &b[4], a.T("Destructive")).Layout,
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Sizes"), a.T("Small, medium and large share the same proportions."), func(gtx C) D {
				return fish.Wrap(gtx, fish.S3,
					fish.Button(th, &b[5], a.T("Small")).WithSize(fish.Small).Layout,
					fish.Button(th, &b[6], a.T("Medium")).Layout,
					fish.Button(th, &b[7], a.T("Large")).WithSize(fish.Large).Layout,
					fish.OutlineButton(th, &b[8], a.T("Small")).WithSize(fish.Small).Layout,
					fish.OutlineButton(th, &b[9], a.T("Medium")).Layout,
					fish.OutlineButton(th, &b[10], a.T("Large")).WithSize(fish.Large).Layout,
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Icons and loading"), a.T("Click “Save changes” to see its loading state."), func(gtx C) D {
				save := fish.Button(th, &b[13], a.T("Save changes"))
				save.Loading = gtx.Now.Before(a.loading)
				next := fish.SecondaryButton(th, &b[12], a.T("Continue"))
				next.TrailIcon = icArrow
				return fish.Wrap(gtx, fish.S3,
					fish.Button(th, &b[11], a.T("Send message")).WithIcon(icSend).Layout,
					next.Layout,
					save.Layout,
					fish.OutlineButton(th, &b[14], a.T("Download")).WithIcon(icDownload).Layout,
					fish.GhostButton(th, &b[15], a.T("Favorite")).WithIcon(icFavorite).Layout,
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Disabled"), a.T("Disabled controls keep their shape but drop their color."), func(gtx C) D {
				gtx = gtx.Disabled()
				return fish.Wrap(gtx, fish.S3,
					fish.Button(th, &b[16], a.T("Primary")).Layout,
					fish.SecondaryButton(th, &b[17], a.T("Secondary")).Layout,
					fish.OutlineButton(th, &b[18], a.T("Outline")).Layout,
					fish.DangerButton(th, &b[19], a.T("Destructive")).Layout,
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Icon buttons"), a.T("Square or round, in any variant. Hover them to see their tooltips."), func(gtx C) D {
				ib := func(i int, ic *widget.Icon, desc string, k fish.ButtonKind, round bool) layout.Widget {
					return func(gtx C) D {
						s := fish.IconButton(th, &a.iconBtn[i], ic, desc)
						s.Kind = k
						s.Round = round
						return fish.Tooltip(th, &a.iconBtn[i], desc).Layout(gtx, s.Layout)
					}
				}
				return fish.Wrap(gtx, fish.S3,
					ib(0, icEdit, a.T("Edit"), fish.Ghost, false),
					ib(1, icSettings, a.T("Settings"), fish.Outline, false),
					ib(2, icStar, a.T("Star"), fish.Secondary, false),
					ib(3, icAdd, a.T("Add"), fish.Primary, true),
					ib(4, icDelete, a.T("Delete"), fish.Destructive, true),
					ib(5, icMore, a.T("More"), fish.Ghost, true),
				)
			})
		},
	)
}

// ---- Forms ----------------------------------------------------------------

func (a *App) forms(gtx C) D {
	th := a.Theme
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, a.T("Text fields"), a.T("Click into a field to see its focus ring."), func(gtx C) D {
				email := fish.TextField(th, &a.email, a.T("Email"), "you@example.com")
				email.Leading = icMail
				email.Helper = a.T("We'll never share your email.")
				pw := fish.TextField(th, &a.password, a.T("Password"), "")
				pw.Leading = icLock
				pw.Error = a.T("Use at least 8 characters.")
				search := fish.TextField(th, &a.search, a.T("Search"), a.T("Search components…"))
				search.Leading = icSearch
				return fish.Column(gtx, fish.S5,
					func(gtx C) D {
						return fish.Grid(gtx, 2, fish.S5,
							fish.TextField(th, &a.name, a.T("Full name"), "Jane Doe").Layout,
							email.Layout,
							pw.Layout,
							func(gtx C) D {
								return fish.TextField(th, &a.disabled, a.T("Workspace ID"), "").Layout(gtx.Disabled())
							},
						)
					},
					search.Layout,
					fish.TextField(th, &a.bio, a.T("About you"), a.T("Write a few sentences…")).Layout,
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Sliders"), a.T("Free and stepped."), func(gtx C) D {
				q := fish.Slider(th, &a.quality).WithLabel(a.T("Render quality"))
				q.Steps = 4
				return fish.Grid(gtx, 2, fish.S8,
					func(gtx C) D {
						return fish.Column(gtx, fish.S2,
							spread(fish.Text(th, fish.LabelText, a.T("Volume")).Muted().Layout,
								fish.Text(th, fish.Caption, fmt.Sprintf("%d%%", int(a.volume.Value*100+0.5))).Layout),
							fish.Slider(th, &a.volume).WithLabel(a.T("Volume")).Layout,
						)
					},
					func(gtx C) D {
						names := []string{a.T("Low"), a.T("Medium"), a.T("High"), a.T("Ultra"), a.T("Max")}
						return fish.Column(gtx, fish.S2,
							spread(fish.Text(th, fish.LabelText, a.T("Render quality")).Muted().Layout,
								fish.Text(th, fish.Caption, names[int(a.quality.Value*4+0.5)]).Layout),
							q.Layout,
						)
					},
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Number fields"), a.T("Drag sideways to change, Shift for big steps and Alt for small ones; click to type, sums such as 1920/2 included."), func(gtx C) D {
				w := fish.NumberInput(th, &a.numW, "W")
				w.Min, w.Max, w.Unit = 1, 16384, "px"
				h := fish.NumberInput(th, &a.numH, "H")
				h.Min, h.Max, h.Unit = 1, 16384, "px"
				op := fish.NumberInput(th, &a.numAlpha, a.T("Opacity"))
				op.Min, op.Max, op.Unit = 0, 100, "%"
				rot := fish.NumberInput(th, &a.numAngle, a.T("Angle"))
				rot.Min, rot.Max, rot.Unit, rot.Decimals, rot.Step = -180, 180, "°", 1, 0.5
				return fish.Grid(gtx, 4, fish.S4, w.Layout, h.Layout, op.Layout, rot.Layout)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Selection"), a.T("Check boxes, radio buttons and switches, with optional descriptions."), func(gtx C) D {
				cb := fish.Checkbox(th, &a.updates, a.T("Product updates"))
				cb.Description = a.T("A short email when we ship something new.")
				r1 := fish.Radio(th, &a.plan, "free", a.T("Free"))
				r1.Description = a.T("Up to 3 projects")
				r2 := fish.Radio(th, &a.plan, "pro", a.T("Pro"))
				r2.Description = a.T("Unlimited projects, $12/month")
				r3 := fish.Radio(th, &a.plan, "team", a.T("Team"))
				r3.Description = a.T("Shared workspaces and roles")
				return fish.Grid(gtx, 3, fish.S6,
					func(gtx C) D {
						return fish.Column(gtx, fish.S4,
							label(th, a.T("CHECK BOXES")),
							fish.Checkbox(th, &a.agree, a.T("I accept the terms")).Layout,
							cb.Layout,
							fish.Checkbox(th, &a.betaOpt, a.T("Join the beta")).Layout,
							func(gtx C) D { return fish.Checkbox(th, &a.agree, a.T("Disabled")).Layout(gtx.Disabled()) },
						)
					},
					func(gtx C) D {
						return fish.Column(gtx, fish.S4, label(th, a.T("RADIO BUTTONS")), r1.Layout, r2.Layout, r3.Layout)
					},
					func(gtx C) D {
						return fish.Column(gtx, fish.S4,
							label(th, a.T("SWITCHES")),
							fish.Switch(th, &a.wifi, a.T("Wi-Fi")).Layout,
							fish.Switch(th, &a.bluetooth, a.T("Bluetooth")).Layout,
							fish.Switch(th, &a.focusMode, a.T("Focus mode")).Layout,
							func(gtx C) D { return fish.Switch(th, &a.wifi, a.T("Disabled")).Layout(gtx.Disabled()) },
						)
					},
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Chips"), a.T("Toggleable filters."), func(gtx C) D {
				names := []string{a.T("Design"), a.T("Engineering"), a.T("Marketing"), a.T("Sales"), a.T("Support")}
				var ws []layout.Widget
				for i := range a.chips {
					i := i
					ws = append(ws, fish.Chip(th, &a.chips[i], names[i]).Layout)
				}
				return fish.Wrap(gtx, fish.S2, ws...)
			})
		},
	)
}

// ---- Navigation -----------------------------------------------------------

func (a *App) navigation(gtx C) D {
	th := a.Theme
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, a.T("Tabs"), a.T("The indicator slides to the selected tab."), func(gtx C) D {
				panels := []string{
					a.T("Overview of the account: plan, usage and billing contact."),
					a.T("Members can be invited by email and given a role."),
					a.T("Every change in the last 90 days, newest first."),
					a.T("Danger zone: transfer or delete the workspace."),
				}
				return fish.Column(gtx, fish.S4,
					func(gtx C) D {
						t := fish.TabBar(th, &a.tabs, a.T("General"), a.T("Members"), a.T("Activity"), a.T("Advanced"))
						t.Fill = true
						return t.Layout(gtx)
					},
					fish.Text(th, fish.Body, panels[a.tabs.Selected]).Muted().Layout,
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Segmented controls"), a.T("For switching views of the same content."), func(gtx C) D {
				return fish.Wrap(gtx, fish.S6,
					fish.SegmentedControl(th, &a.seg, a.T("Day"), a.T("Week"), a.T("Month"), a.T("Year")).Layout,
					fish.SegmentedControl(th, &a.seg2, a.T("List"), a.T("Board"), a.T("Calendar")).Layout,
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("List rows"), a.T("Rows highlight on hover and show the selection."), func(gtx C) D {
				var rows []layout.Widget
				for i, p := range people[:4] {
					i, p := i, p
					rows = append(rows, func(gtx C) D {
						li := fish.ListItem(th, &a.rows[i], p.name, a.T(p.action))
						li.Leading = fish.Avatar(th, p.name).Layout
						li.Selected = a.current == i
						li.Trailing = func(gtx C) D {
							gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(18), gtx.Dp(18)))
							return icChevron.Layout(gtx, th.Scheme.TextSubtle)
						}
						return li.Layout(gtx)
					})
				}
				return fish.Column(gtx, 2, rows...)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Avatars"), a.T("Initials on a color derived from the name."), func(gtx C) D {
				var ws []layout.Widget
				names := []string{"Mei Chen", "Jonas Weber", "Amara Okafor", "Diego Ramírez", "Yuki Tanaka", "Sam Lee"}
				sizes := []unit.Dp{48, 40, 36, 32, 28, 24}
				for i, n := range names {
					av := fish.Avatar(th, n)
					av.Size = sizes[i]
					ws = append(ws, av.Layout)
				}
				return fish.Wrap(gtx, fish.S3, ws...)
			})
		},
	)
}

// ---- Feedback -------------------------------------------------------------

func (a *App) feedback(gtx C) D {
	th := a.Theme
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, a.T("Notifications"), a.T("Toasts stack in the corner and dismiss themselves."), func(gtx C) D {
				return fish.Wrap(gtx, fish.S3,
					fish.OutlineButton(th, &a.toastBtn[0], a.T("Info")).Layout,
					fish.OutlineButton(th, &a.toastBtn[1], a.T("Success")).Layout,
					fish.OutlineButton(th, &a.toastBtn[2], a.T("Warning")).Layout,
					fish.OutlineButton(th, &a.toastBtn[3], a.T("Error")).Layout,
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Dialog"), a.T("Modal confirmation with a dimmed backdrop. Escape or a click outside closes it."), func(gtx C) D {
				gtx.Constraints.Min = image.Point{}
				return fish.DangerButton(th, &a.openModal, a.T("Delete project…")).WithIcon(icDelete).Layout(gtx)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Progress"), a.T("Determinate bars animate to new values."), func(gtx C) D {
				ind := fish.ProgressBar(th, nil, 0)
				ind.Indeterminate = true
				return fish.Column(gtx, fish.S5,
					func(gtx C) D {
						return fish.Column(gtx, fish.S2,
							spread(fish.Text(th, fish.LabelText, a.T("Uploading 24 files")).Muted().Layout,
								fish.Text(th, fish.Caption, fmt.Sprintf("%d%%", int(a.progress*100+0.5))).Layout),
							fish.ProgressBar(th, &a.progress, a.progress).Layout,
						)
					},
					func(gtx C) D {
						return fish.Column(gtx, fish.S2, fish.Text(th, fish.LabelText, a.T("Preparing workspace")).Muted().Layout, ind.Layout)
					},
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						sp := func(s unit.Dp) layout.Widget {
							return func(gtx C) D {
								x := fish.Spinner(th)
								x.Size = s
								x.Track = th.Scheme.SurfaceSunken
								return x.Layout(gtx)
							}
						}
						return fish.Row(gtx, layout.Middle, fish.S5,
							fish.SecondaryButton(th, &a.stepBtn, a.T("Advance progress")).Layout,
							sp(16), sp(24), sp(32),
						)
					},
				)
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Badges"), a.T("Soft, solid and with a status dot."), func(gtx C) D {
				intents := [...]fish.Intent{fish.Neutral, fish.Info, fish.Positive, fish.Caution, fish.Critical}
				names := [...]string{a.T("Draft"), a.T("In review"), a.T("Active"), a.T("Pending"), a.T("Failed")}
				// kind 0 is soft, 1 solid and 2 with a dot.
				badges := func(gtx C, kind int) D {
					return fish.WrapFunc(gtx, fish.S2, len(intents), func(gtx C, i int) (D, bool) {
						b := fish.Badge(th, intents[i], names[i])
						b.Solid, b.Dot = kind == 1, kind == 2
						return b.Layout(gtx), true
					})
				}
				return fish.Column(gtx, fish.S3,
					func(gtx C) D { return badges(gtx, 0) },
					func(gtx C) D { return badges(gtx, 1) },
					func(gtx C) D { return badges(gtx, 2) },
				)
			})
		},
	)
}

// ---- Foundations ----------------------------------------------------------

func (a *App) foundations(gtx C) D {
	th := a.Theme
	sc := &th.Scheme
	return a.stack(gtx,
		func(gtx C) D {
			return a.section(gtx, a.T("Color tokens"), a.T("Generated from the accent; switch the theme or accent in the sidebar."), func(gtx C) D {
				// Static content: drawn once, then replayed.
				return a.staticCache[0].Layout(gtx, th, a.CJK, func(gtx C) D {
					sw := []struct {
						name string
						c    color.NRGBA
					}{
						{a.T("Background"), sc.Background}, {a.T("Surface"), sc.Surface}, {a.T("Sunken"), sc.SurfaceSunken}, {a.T("Border"), sc.Border},
						{a.T("Text"), sc.Text}, {a.T("Text muted"), sc.TextMuted}, {a.T("Primary"), sc.Primary.Base}, {a.T("Primary soft"), sc.Primary.Soft},
						{a.T("Success"), sc.Success.Base}, {a.T("Warning"), sc.Warning.Base}, {a.T("Danger"), sc.Danger.Base}, {a.T("Inverse"), sc.Inverse},
					}
					var ws []layout.Widget
					for _, s := range sw {
						s := s
						ws = append(ws, func(gtx C) D { return swatch(gtx, th, s.name, s.c) })
					}
					return fish.Grid(gtx, 4, fish.S4, ws...)
				})
			})
		},
		func(gtx C) D {
			return a.section(gtx, a.T("Type scale"), a.T("Inter, with tuned sizes, weights and line heights."), func(gtx C) D {
				// Static content: drawn once, then replayed.
				return a.staticCache[1].Layout(gtx, th, a.CJK, func(gtx C) D {
					roles := []struct {
						r    fish.TextRole
						name string
					}{
						{fish.Display, a.T("Display")}, {fish.Title, a.T("Title")}, {fish.Heading, a.T("Heading")},
						{fish.Subheading, a.T("Subheading")}, {fish.Body, a.T("Body")}, {fish.LabelText, a.T("Label")}, {fish.Caption, a.T("Caption")},
					}
					var ws []layout.Widget
					for _, r := range roles {
						r := r
						ws = append(ws, func(gtx C) D {
							spec := th.Type[r.r]
							return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
								layout.Rigid(func(gtx C) D {
									gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(140), gtx.Constraints.Max.Y))
									gtx.Constraints.Min.Y = 0
									return fish.Text(th, fish.Caption, fmt.Sprintf("%s · %v", r.name, float32(spec.Size))).Layout(gtx)
								}),
								layout.Flexed(1, func(gtx C) D {
									l := fish.Text(th, r.r, a.T("The quick brown fox jumps over the lazy dog"))
									l.MaxLines = 1
									l.Color = sc.Text
									return l.Layout(gtx)
								}),
							)
						})
					}
					if a.CJK {
						ws = append(ws, func(gtx C) D {
							return fish.Column(gtx, fish.S2,
								fish.Divider(th),
								fish.Text(th, fish.Heading, "現代化介面，為每個人而設計").Layout,
								fish.Text(th, fish.Body, "Fish 支援中文與其他語言：只要載入對應字型，所有元件都能正確顯示。").Muted().Layout,
							)
						})
					}
					return fish.Column(gtx, fish.S3, ws...)
				})
			})
		},
	)
}

func swatch(gtx C, th *fish.Theme, name string, c color.NRGBA) D {
	return fish.Column(gtx, 6,
		func(gtx C) D {
			w, h := gtx.Constraints.Max.X, gtx.Dp(56)
			r := image.Rectangle{Max: image.Pt(w, h)}
			rr := gtx.Dp(th.Radius.Md)
			paint.FillShape(gtx.Ops, c, clip.UniformRRect(r, rr).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, th.Scheme.Border, clip.Stroke{Path: clip.UniformRRect(r, rr).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
			return D{Size: r.Max}
		},
		fish.Text(th, fish.LabelText, name).Layout,
		fish.Text(th, fish.Caption, fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)).Layout,
	)
}

// sprintProjects are the demo projects, with their percentages formatted once.
var sprintProjects = []struct {
	name, pct string
	p         float32
}{{i18n.Mark("Apollo website"), "82%", 0.82}, {i18n.Mark("Mobile app v2"), "46%", 0.46}, {i18n.Mark("Design system"), "64%", 0.64}}

// namedSwitch is a switch whose label is drawn beside it in the row.
func namedSwitch(th *fish.Theme, b *widget.Bool, name string) layout.Widget {
	s := fish.Switch(th, b, "")
	s.AccessibleName = name
	return s.Layout
}
