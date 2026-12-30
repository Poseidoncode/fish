// SPDX-License-Identifier: Apache-2.0

package dash

import (
	"cmp"
	"fmt"
	"image"
	"slices"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/text"

	"github.com/Poseidoncode/fish/charts"
	"github.com/Poseidoncode/fish/fish"
)

// stats are the numbers on the overview page, formatted once whenever
// the data changes.
type stats struct {
	revenue, active, avg, churn string
	revenueDelta, activeDelta   string
	avgDelta, churnDelta        string
	top                         [5]int // indices of the biggest spenders
	topSpent                    [5]string
}

func computeStats(cs []Customer) stats {
	var s stats
	total, paying := 0, 0
	for i := range cs {
		total += cs[i].Spent
		if cs[i].Plan > 0 {
			paying++
		}
	}
	s.revenue = compactMoney(total / 12)
	s.active = thousands(paying)
	if len(cs) > 0 {
		s.avg = money(total / len(cs))
	} else {
		s.avg = money(0)
	}
	s.churn = "1.8%"
	s.revenueDelta, s.activeDelta, s.avgDelta, s.churnDelta = "+12.4%", "+3.1%", "+0.8%", "+0.4%"
	idx := make([]int, len(cs))
	for i := range idx {
		idx[i] = i
	}
	slices.SortFunc(idx, func(a, b int) int { return cmp.Compare(cs[b].Spent, cs[a].Spent) })
	for i := range s.top {
		if i < len(idx) {
			s.top[i] = idx[i]
			s.topSpent[i] = cs[idx[i]].SpentText
		} else {
			s.top[i] = -1
		}
	}
	return s
}

func (a *App) overview(gtx C) D {
	th := a.Theme
	tx := a.tx
	st := &a.stats
	cols := 4
	if fish.Breakpoint(gtx) != fish.ExpandedWindow {
		cols = 2
	}
	return fish.Column(gtx, fish.S6,
		func(gtx C) D { return a.heading(gtx, tx.Overview) },
		func(gtx C) D {
			return fish.Grid(gtx, cols, fish.S5,
				func(gtx C) D { return a.statCard(gtx, 0, tx.Revenue, st.revenue, st.revenueDelta, fish.Positive) },
				func(gtx C) D { return a.statCard(gtx, 1, tx.ActiveCustomers, st.active, st.activeDelta, fish.Positive) },
				func(gtx C) D { return a.statCard(gtx, 2, tx.AvgSpend, st.avg, st.avgDelta, fish.Positive) },
				func(gtx C) D { return a.statCard(gtx, 3, tx.Churn, st.churn, st.churnDelta, fish.Critical) },
			)
		},
		func(gtx C) D {
			c := fish.Card(th)
			return c.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return fish.Column(gtx, fish.S3,
					fish.Text(th, fish.Heading, tx.DailyRevenue).Layout,
					func(gtx C) D {
						gtx.Constraints = layout.Exact(image.Pt(gtx.Constraints.Max.X, gtx.Dp(220)))
						return charts.LineChart(th, &a.revChart, charts.Line{Name: tx.PerDay, Data: a.revenue, Fill: true}).Layout(gtx)
					},
				)
			})
		},
		func(gtx C) D {
			c := fish.Card(th)
			return c.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return fish.Column(gtx, fish.S3,
					fish.Text(th, fish.Heading, tx.TopCustomers).Layout,
					func(gtx C) D {
						return fish.ColumnFunc(gtx, 0, len(st.top), func(gtx C, i int) (D, bool) {
							ci := st.top[i]
							if ci < 0 {
								return D{}, false
							}
							c := &a.customers[ci]
							li := fish.ListItem(th, nil, c.Name, c.City)
							li.Trailing = fish.Text(th, fish.BodyStrong, st.topSpent[i]).Layout
							return li.Layout(gtx), true
						})
					},
				)
			})
		},
	)
}

// statCard shows one number with a sparkline of its last 30 days.
func (a *App) statCard(gtx C, i int, title, value, delta string, intent fish.Intent) D {
	th := a.Theme
	c := fish.Card(th)
	return c.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return fish.Column(gtx, fish.S2,
			func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, fish.Text(th, fish.LabelText, title).Muted().Layout),
					layout.Rigid(fish.Badge(th, intent, delta).Layout),
				)
			},
			func(gtx C) D {
				l := fish.Text(th, fish.Title, value)
				l.MaxLines = 1
				return l.Layout(gtx)
			},
			func(gtx C) D {
				gtx.Constraints = layout.Exact(image.Pt(gtx.Constraints.Max.X, gtx.Dp(36)))
				return charts.Sparkline(th, &a.trendState[i], a.trends[i]).Layout(gtx)
			},
			fish.Text(th, fish.Caption, a.tx.VsLastMonth).Layout,
		)
	})
}

func (a *App) list(gtx C) D {
	th := a.Theme
	tx := a.tx
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx C) D { return a.heading(gtx, tx.Customers) }),
				layout.Rigid(func(gtx C) D {
					b := fish.OutlineButton(th, &a.export, tx.Export).WithIcon(icDownload)
					if a.Files == nil {
						gtx = gtx.Disabled()
					}
					return b.Layout(gtx)
				}),
			)
		}),
		layout.Rigid(fish.Gap(fish.S4)),
		layout.Rigid(func(gtx C) D {
			f := fish.TextField(th, &a.search, "", tx.SearchCustomers)
			f.Leading = icSearch
			f.Helper = a.countText
			return f.Layout(gtx)
		}),
		layout.Rigid(fish.Gap(fish.S4)),
		layout.Flexed(1, func(gtx C) D {
			t := fish.DataTable(th, &a.table, a.columns, len(a.filtered), a.cellFn)
			t.Less = a.lessFn
			t.Key = a.keyFn
			t.Striped = true
			return t.Layout(gtx)
		}),
	)
}

func (a *App) cell(gtx C, row, col int) D {
	th := a.Theme
	c := &a.customers[a.filtered[row]]
	switch col {
	case 0:
		return fish.TableText(th, c.IDText, text.Start)(gtx)
	case 1:
		return fish.TableText(th, c.Name, text.Start)(gtx)
	case 2:
		return fish.TableText(th, c.City, text.Start)(gtx)
	case 3:
		return fish.Badge(th, planIntent(c.Plan), a.tx.Plans[c.Plan]).Layout(gtx)
	}
	return fish.TableText(th, c.SpentText, text.End)(gtx)
}

func planIntent(p int) fish.Intent {
	switch p {
	case 1:
		return fish.Info
	case 2:
		return fish.Positive
	}
	return fish.Neutral
}

// key identifies a row by customer ID, so the selection follows the
// customer when a search changes the rows.
func (a *App) key(row int) any { return a.customers[a.filtered[row]].ID }

func (a *App) less(x, y, col int) bool {
	cx, cy := &a.customers[a.filtered[x]], &a.customers[a.filtered[y]]
	switch col {
	case 0:
		return cx.ID < cy.ID
	case 1:
		return cx.Name < cy.Name
	case 2:
		return cx.City < cy.City
	case 3:
		return cx.Plan < cy.Plan
	}
	return cx.Spent < cy.Spent
}

func (a *App) detail(gtx C) D {
	th := a.Theme
	tx := a.tx
	if a.shown < 0 || a.shown >= len(a.customers) {
		return D{}
	}
	c := &a.customers[a.shown]
	return fish.Column(gtx, fish.S5,
		func(gtx C) D {
			return fish.Row(gtx, layout.Middle, fish.S3,
				fish.IconButton(th, &a.back, icBack, tx.Back).Layout,
				func(gtx C) D { return a.heading(gtx, c.Name) },
			)
		},
		func(gtx C) D {
			card := fish.Card(th)
			return card.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return fish.Column(gtx, 0,
					fish.ListItem(th, nil, tx.ColID, c.IDText).Layout,
					fish.ListItem(th, nil, tx.Email, c.Email).Layout,
					fish.ListItem(th, nil, tx.City, c.City).Layout,
					fish.ListItem(th, nil, tx.ColPlan, tx.Plans[c.Plan]).Layout,
					fish.ListItem(th, nil, tx.ColSpent, c.SpentText).Layout,
				)
			})
		},
		func(gtx C) D {
			return fish.Start(gtx, fish.DangerButton(th, &a.remove, tx.Delete).WithIcon(icDelete).Layout)
		},
	)
}

func (a *App) deleteDialog(gtx C) D {
	th := a.Theme
	tx := a.tx
	name := ""
	if a.shown >= 0 && a.shown < len(a.customers) {
		name = a.customers[a.shown].Name
	}
	title := ""
	if a.modal.Visible() {
		title = fmt.Sprintf(tx.DeleteTitle, name)
	}
	return fish.Dialog(th, &a.modal, title, tx.DeleteBody).Layout(gtx, nil,
		fish.OutlineButton(th, &a.cancel, tx.Cancel).Layout,
		fish.DangerButton(th, &a.delete, tx.Delete).Layout,
	)
}

func (a *App) newCustomer(gtx C) D {
	th := a.Theme
	tx := a.tx
	return fish.Column(gtx, fish.S5,
		func(gtx C) D { return a.heading(gtx, tx.NewCustomer) },
		func(gtx C) D {
			gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(560))
			return fish.Column(gtx, fish.S4,
				fish.FormField(th, &a.name, tx.Name, tx.NamePlaceholder).Layout,
				fish.FormField(th, &a.email, tx.Email, tx.EmailPlaceholder).Layout,
				fish.SelectField(th, &a.plan, tx.Plan, tx.Plans[:]...).Layout,
				func(gtx C) D {
					f := fish.TextField(th, &a.notes, tx.Notes, "")
					f.Helper = tx.NotesHelper
					return f.Layout(gtx)
				},
				func(gtx C) D {
					return fish.Row(gtx, layout.Middle, fish.S3,
						fish.Button(th, &a.save, tx.Save).Layout,
						fish.GhostButton(th, &a.clear, tx.Clear).Layout,
					)
				},
			)
		},
	)
}

var languages = []string{"English", "繁體中文"}

func (a *App) settings(gtx C) D {
	th := a.Theme
	tx := a.tx
	return fish.Column(gtx, fish.S5,
		func(gtx C) D { return a.heading(gtx, tx.Settings) },
		func(gtx C) D {
			gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(560))
			card := fish.Card(th)
			return card.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return fish.Column(gtx, fish.S4,
					fish.Text(th, fish.Heading, tx.Appearance).Layout,
					fish.Switch(th, &a.dark, tx.Dark).Layout,
					fish.Switch(th, &a.contrast, tx.HighContrast).Layout,
					fish.Text(th, fish.LabelText, tx.Accent).Muted().Layout,
					func(gtx C) D {
						return fish.WrapFunc(gtx, fish.S4, len(a.accentNames), func(gtx C, i int) (D, bool) {
							n := a.accentNames[i]
							return fish.Radio(th, &a.accent, n, n).Layout(gtx), true
						})
					},
					fish.SelectField(th, &a.language, tx.Language, languages...).Layout,
					func(gtx C) D {
						if a.lang != Chinese || a.CJK {
							return D{}
						}
						return fish.Text(th, fish.Caption, tx.NoFont).Muted().Layout(gtx)
					},
				)
			})
		},
	)
}
