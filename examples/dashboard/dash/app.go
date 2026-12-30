// SPDX-License-Identifier: Apache-2.0

// Package dash is the Fish dashboard example: a small customer
// management tool built only from Fish's public API. The program in the
// parent directory opens it in a window; the tests here render it without
// one.
package dash

import (
	"encoding/csv"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"github.com/Poseidoncode/fish/charts"
	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/files"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

// Pages of the sidebar, in order.
const (
	PageOverview = iota
	PageCustomers
	PageNewCustomer
	PageSettings
	numPages
)

// Languages offered on the settings page.
const (
	English = iota
	Chinese
)

// NumCustomers is the size of the sample data.
const NumCustomers = 100_000

// Files opens native save dialogs. *files.Dialogs implements it; tests
// leave it nil.
type Files interface {
	Save(name string) bool
	Result() (files.Result, bool)
}

// App is the whole dashboard. Create it with New.
type App struct {
	Theme *fish.Theme
	// Files, if set, lets the user export the customer table.
	Files Files
	// CJK reports whether a font for Chinese, Japanese and Korean text
	// is loaded. Without one, the settings page says so.
	CJK bool

	tx    *texts
	lang  int
	tabs  fish.Tabs
	dests [numPages]fish.Destination

	customers []Customer
	stats     stats

	// Overview charts.
	trends     [4]*charts.Points // the last 30 days of each stat card
	trendState [4]charts.Chart
	revenue    *charts.Points // daily revenue of the last 90 days
	revChart   charts.Chart

	// Customer list.
	nav       *fish.Navigator
	search    widget.Editor
	query     string
	filtered  []int // indices into customers, in data order
	table     fish.Table
	columns   []fish.TableColumn
	export    widget.Clickable
	countText string

	// Customer detail.
	back, remove   widget.Clickable
	cancel, delete widget.Clickable
	modal          fish.Modal
	shown          int // index into customers of the detail page

	// New customer form.
	name, email fish.Field
	plan        fish.Select
	notes       widget.Editor
	form        fish.Form
	save, clear widget.Clickable

	// Settings.
	dark, contrast widget.Bool
	accent         widget.Enum
	language       fish.Select
	accentNames    []string

	toaster fish.Toaster
	scrolls [numPages]widget.List

	// Method values made once, so frames don't allocate them.
	contentFn, customerPageFn, listFn, detailFn, formFn, settingsFn, overviewFn layout.Widget
	cellFn                                                                      func(gtx C, row, col int) D
	pageItemFn                                                                  func(gtx C, i int) D
	pageW                                                                       layout.Widget
	routeFn                                                                     func(gtx C, r fish.Route) D
	lessFn                                                                      func(a, b, col int) bool
	keyFn                                                                       func(row int) any
}

var (
	icOverview  = mustIcon(icons.ActionDashboard)
	icCustomers = mustIcon(icons.SocialGroup)
	icAdd       = mustIcon(icons.SocialPersonAdd)
	icSettings  = mustIcon(icons.ActionSettings)
	icSearch    = mustIcon(icons.ActionSearch)
	icDownload  = mustIcon(icons.FileFileDownload)
	icBack      = mustIcon(icons.NavigationArrowBack)
	icDelete    = mustIcon(icons.ActionDelete)
)

func mustIcon(data []byte) *widget.Icon {
	ic, err := widget.NewIcon(data)
	if err != nil {
		panic(err)
	}
	return ic
}

// New returns a dashboard drawn with th, filled with NumCustomers
// customers.
func New(th *fish.Theme) *App {
	return newApp(th, NumCustomers, false)
}

func newApp(th *fish.Theme, n int, latin bool) *App {
	a := &App{Theme: th, tx: &english, nav: fish.NewNavigator("list")}
	a.customers = makeCustomers(n, latin)
	a.stats = computeStats(a.customers)
	a.trends, a.revenue = makeTrends()
	a.revChart.XTime = true
	a.search.SingleLine = true
	a.table.SortColumn, a.table.Selected = -1, -1
	a.name.Rules = []fish.Rule{th.Required(), th.MinLength(2)}
	a.email.Rules = []fish.Rule{th.Required(), th.EmailRule()}
	a.email.Editor.SingleLine = true
	a.name.Editor.SingleLine = true
	a.form.Fields = []*fish.Field{&a.name, &a.email}
	a.dark.Value = th.Dark()
	a.accent.Value = fish.Accents[0].Name
	for _, ac := range fish.Accents {
		a.accentNames = append(a.accentNames, ac.Name)
	}
	a.contentFn = a.content
	a.customerPageFn = a.customerPage
	a.listFn = a.list
	a.detailFn = a.detail
	a.formFn = a.newCustomer
	a.settingsFn = a.settings
	a.overviewFn = a.overview
	a.cellFn = a.cell
	a.pageItemFn = a.pageItem
	a.routeFn = a.route
	a.lessFn = a.less
	a.keyFn = a.key
	a.setLanguage(English)
	a.refilter()
	return a
}

// SetPage shows page p, one of the Page constants.
func (a *App) SetPage(p int) { a.tabs.Selected = p }

// SetLanguage switches the dashboard and Fish's own words to English or
// Chinese.
func (a *App) SetLanguage(l int) { a.setLanguage(l) }

// Search filters the customer table as if the user typed q.
func (a *App) Search(q string) {
	a.search.SetText(q)
	a.query = "\x00" // force a refilter
}

// ShowCustomer opens the detail page of the customer at index i of the
// data.
func (a *App) ShowCustomer(i int) {
	a.tabs.Selected = PageCustomers
	a.shown = i
	a.nav.Push("detail", nil)
}

func (a *App) setLanguage(l int) {
	a.lang = l
	a.tx = &english
	a.Theme.Strings = fish.EnglishStrings
	if l == Chinese {
		a.tx = &chinese
		a.Theme.Strings = fish.ChineseStrings
	}
	a.language.Selected = l
	tx := a.tx
	a.dests = [numPages]fish.Destination{
		{Icon: icOverview, Label: tx.Overview},
		{Icon: icCustomers, Label: tx.Customers},
		{Icon: icAdd, Label: tx.NewCustomer},
		{Icon: icSettings, Label: tx.Settings},
	}
	a.columns = []fish.TableColumn{
		{Title: tx.ColID, Width: 96, Sortable: true},
		{Title: tx.ColName, Weight: 2, Sortable: true},
		{Title: tx.ColCity, Sortable: true},
		{Title: tx.ColPlan, Width: 110, Sortable: true},
		{Title: tx.ColSpent, Width: 130, Align: text.End, Sortable: true},
	}
	a.updateCount()
}

func (a *App) refilter() {
	q := strings.ToLower(strings.TrimSpace(a.search.Text()))
	a.query = q
	a.filtered = a.filtered[:0]
	for i := range a.customers {
		if q == "" || strings.Contains(a.customers[i].lower, q) {
			a.filtered = append(a.filtered, i)
		}
	}
	// The rows changed; sort them again. The table's Key keeps the
	// selection on the same customer.
	a.table.Resort()
	a.table.List.Position = layout.Position{}
	a.updateCount()
}

func (a *App) updateCount() {
	a.countText = fmt.Sprintf(a.tx.Matches, thousands(len(a.filtered)), thousands(len(a.customers)))
}

// Layout draws the dashboard over the whole window.
func (a *App) Layout(gtx C) D {
	return a.Theme.Root(gtx, a.layout)
}

func (a *App) layout(gtx C) D {
	a.update(gtx)
	th := a.Theme
	full := gtx.Constraints.Max
	s := fish.Scaffold(th, &a.tabs, a.contentFn, a.dests[:]...)
	s.Title = a.tx.App
	s.Layout(gtx)
	gtx.Constraints = layout.Exact(full)
	a.deleteDialog(gtx)
	fish.Toasts(th, &a.toaster).Layout(gtx)
	return D{Size: full}
}

func (a *App) update(gtx C) {
	th := a.Theme
	tx := a.tx
	for {
		ev, ok := a.search.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.ChangeEvent); ok {
			a.query = "\x00"
		}
	}
	if a.query == "\x00" {
		a.refilter()
	}
	if a.table.SelectionChanged() && a.table.Selected >= 0 && a.table.Selected < len(a.filtered) {
		a.shown = a.filtered[a.table.Selected]
		a.nav.Push("detail", nil)
	}
	if a.export.Clicked(gtx) && a.Files != nil {
		a.Files.Save("customers.csv")
	}
	if a.Files != nil {
		if r, ok := a.Files.Result(); ok {
			a.finishExport(r)
		}
	}
	if a.back.Clicked(gtx) {
		a.nav.Pop()
	}
	if a.remove.Clicked(gtx) {
		a.modal.Show()
	}
	if a.cancel.Clicked(gtx) {
		a.modal.Hide()
	}
	if a.delete.Clicked(gtx) {
		a.modal.Hide()
		name := a.customers[a.shown].Name
		a.customers = slices.Delete(a.customers, a.shown, a.shown+1)
		a.stats = computeStats(a.customers)
		a.nav.Pop()
		a.refilter()
		a.toaster.Push(fish.Positive, tx.Deleted, fmt.Sprintf(tx.DeletedBody, name))
	}
	if a.save.Clicked(gtx) {
		if a.form.Validate(gtx) {
			a.addCustomer()
		} else {
			a.toaster.Push(fish.Caution, tx.Invalid, tx.InvalidBody)
		}
	}
	if a.clear.Clicked(gtx) {
		a.name.Reset()
		a.email.Reset()
		a.notes.SetText("")
	}
	if a.dark.Update(gtx) {
		th.SetDark(a.dark.Value)
	}
	if a.contrast.Update(gtx) {
		th.SetHighContrast(a.contrast.Value)
	}
	if a.accent.Update(gtx) {
		for _, ac := range fish.Accents {
			if ac.Name == a.accent.Value {
				th.SetAccent(ac.Accent)
			}
		}
	}
	if a.language.Changed() {
		a.setLanguage(a.language.Selected)
	}
}

func (a *App) addCustomer() {
	tx := a.tx
	c := Customer{
		ID:    100001 + len(a.customers),
		Name:  strings.TrimSpace(a.name.Editor.Text()),
		Email: strings.TrimSpace(a.email.Editor.Text()),
		City:  cities[0],
		Plan:  max(0, a.plan.Selected),
	}
	c.IDText = "#" + strconv.Itoa(c.ID)
	c.SpentText = money(0)
	c.lower = strings.ToLower(c.Name + "\x00" + c.Email + "\x00" + c.City)
	a.customers = append(a.customers, c)
	a.stats = computeStats(a.customers)
	a.refilter()
	a.name.Reset()
	a.email.Reset()
	a.notes.SetText("")
	a.toaster.Push(fish.Positive, tx.Saved, fmt.Sprintf(tx.SavedBody, c.Name))
}

func (a *App) finishExport(r files.Result) {
	tx := a.tx
	if r.Canceled() {
		return
	}
	if r.Err != nil {
		a.toaster.Push(fish.Critical, tx.ExportFailed, r.Err.Error())
		return
	}
	err := writeCSV(r.Writer, a.customers, a.filtered, tx)
	if cerr := r.Writer.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		a.toaster.Push(fish.Critical, tx.ExportFailed, err.Error())
		return
	}
	name := r.Name
	if name == "" {
		name = "customers.csv"
	}
	a.toaster.Push(fish.Positive, tx.ExportDone, fmt.Sprintf(tx.ExportDoneBody, thousands(len(a.filtered)), name))
}

type writer interface{ Write([]byte) (int, error) }

// writeCSV writes the customers at the indices rows as CSV.
func writeCSV(w writer, cs []Customer, rows []int, tx *texts) error {
	cw := csv.NewWriter(w)
	cw.Write([]string{tx.ColID, tx.ColName, tx.Email, tx.ColCity, tx.ColPlan, tx.ColSpent})
	for _, i := range rows {
		c := &cs[i]
		cw.Write([]string{strconv.Itoa(c.ID), c.Name, c.Email, c.City, tx.Plans[c.Plan], strconv.FormatFloat(float64(c.Spent)/100, 'f', 2, 64)})
	}
	cw.Flush()
	return cw.Error()
}

func (a *App) content(gtx C) D {
	switch a.tabs.Selected {
	case PageCustomers:
		return a.customerPageFn(gtx)
	case PageNewCustomer:
		return a.scrollPage(gtx, PageNewCustomer, a.formFn)
	case PageSettings:
		return a.scrollPage(gtx, PageSettings, a.settingsFn)
	}
	return a.scrollPage(gtx, PageOverview, a.overviewFn)
}

// page pads a page that fills the window.
func (a *App) page(gtx C, w layout.Widget) D {
	return layout.UniformInset(fish.S6).Layout(gtx, w)
}

// scrollPage pads a page and lets it scroll vertically when it is taller
// than the window.
func (a *App) scrollPage(gtx C, p int, w layout.Widget) D {
	l := &a.scrolls[p]
	l.Axis = layout.Vertical
	a.pageW = w
	return fish.List(a.Theme, l).Layout(gtx, 1, a.pageItemFn)
}

func (a *App) pageItem(gtx C, _ int) D {
	gtx.Constraints.Min.Y = 0
	return layout.UniformInset(fish.S6).Layout(gtx, a.pageW)
}

func (a *App) customerPage(gtx C) D {
	return fish.NavigatorView(a.Theme, a.nav, a.routeFn).Layout(gtx)
}

func (a *App) route(gtx C, r fish.Route) D {
	if r.Name == "detail" {
		return a.page(gtx, a.detailFn)
	}
	return a.page(gtx, a.listFn)
}

func (a *App) heading(gtx C, title string) D {
	return fish.Text(a.Theme, fish.Title, title).Layout(gtx)
}
