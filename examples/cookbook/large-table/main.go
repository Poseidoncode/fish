// SPDX-License-Identifier: Apache-2.0

// Command large-table is the cookbook recipe for a table of 100,000
// rows: the table draws only the rows in view, a search box filters as
// you type, headers sort, and the selection follows the record when the
// rows change. See docs/cookbook/large-table.md.
//
//	go run ./examples/cookbook/large-table
package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Large table"), app.Size(unit.Dp(1000), unit.Dp(720)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := fish.NewTheme()
	ui := newUI(th, makeOrders(100_000))
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, ui.Layout)
			e.Frame(gtx.Ops)
		}
	}
}

// order is one record. The text of its cells is made once, when the
// record is created, so drawing a row allocates nothing.
type order struct {
	ID       int
	Customer string
	City     string
	Cents    int64

	idText, totalText string
	search            string // lowercase text the search box matches
}

func makeOrders(n int) []order {
	first := []string{"Ada", "Grace", "Linus", "Margaret", "Alan", "Barbara", "Ken", "Frances"}
	last := []string{"Lovelace", "Hopper", "Torvalds", "Hamilton", "Turing", "Liskov", "Thompson", "Allen"}
	cities := []string{"Taipei", "Berlin", "Lisbon", "Austin", "Osaka", "Nairobi", "Toronto", "Lima"}
	r := rand.New(rand.NewPCG(1, 2))
	out := make([]order, n)
	for i := range out {
		o := &out[i]
		o.ID = 100000 + i
		o.Customer = first[r.IntN(len(first))] + " " + last[r.IntN(len(last))]
		o.City = cities[r.IntN(len(cities))]
		o.Cents = int64(r.IntN(500_000))
		o.idText = strconv.Itoa(o.ID)
		o.totalText = fmt.Sprintf("$%d.%02d", o.Cents/100, o.Cents%100)
		o.search = strings.ToLower(o.idText + " " + o.Customer + " " + o.City)
	}
	return out
}

var columns = []fish.TableColumn{
	{Title: "Order", Width: 110, Sortable: true},
	{Title: "Customer", Weight: 2, Sortable: true},
	{Title: "City", Sortable: true},
	{Title: "Total", Align: text.End, Sortable: true},
}

type ui struct {
	th     *fish.Theme
	orders []order
	// view holds the indices of the orders that match the search, in
	// data order; the table sorts on top of it.
	view   []int
	query  string
	search fish.Search
	table  fish.Table
}

func newUI(th *fish.Theme, orders []order) *ui {
	u := &ui{th: th, orders: orders}
	u.table.Selected = -1
	u.table.SortColumn = -1
	u.filter("")
	return u
}

// filter rebuilds the view for query, reusing its memory.
func (u *ui) filter(query string) {
	u.query = query
	q := strings.ToLower(strings.TrimSpace(query))
	u.view = u.view[:0]
	for i := range u.orders {
		if q == "" || strings.Contains(u.orders[i].search, q) {
			u.view = append(u.view, i)
		}
	}
	u.table.Resort() // the rows changed, so sort them again
}

func (u *ui) Layout(gtx layout.Context) layout.Dimensions {
	// Gio leaves the window clear; paint the theme's background first.
	paint.Fill(gtx.Ops, u.th.Scheme.Background)
	th := u.th
	return layout.UniformInset(fish.S6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return fish.Row(gtx, layout.Middle, fish.S4,
					fish.Text(th, fish.Title, "Orders").Layout,
					func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Max.X = gtx.Dp(360)
						return fish.SearchBar(th, &u.search, "Search orders, customers, cities").Layout(gtx)
					},
				)
			}),
			layout.Rigid(fish.Gap(fish.S2)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return fish.Text(th, fish.Caption, u.summary()).Muted().Layout(gtx)
			}),
			layout.Rigid(fish.Gap(fish.S4)),
			layout.Flexed(1, u.drawTable),
		)
	})
}

func (u *ui) summary() string {
	s := fmt.Sprintf("%d of %d orders", len(u.view), len(u.orders))
	if i := u.selected(); i >= 0 {
		s += fmt.Sprintf(" · selected %d, %s", u.orders[i].ID, u.orders[i].Customer)
	}
	return s
}

// selected returns the index of the selected order, or -1.
func (u *ui) selected() int {
	if s := u.table.Selected; s >= 0 && s < len(u.view) {
		return u.view[s]
	}
	return -1
}

func (u *ui) drawTable(gtx layout.Context) layout.Dimensions {
	// The search bar was laid out above, so a change typed this frame
	// is seen here and the table shows it at once.
	if u.search.Changed() {
		u.filter(u.search.Editor.Text())
	}
	t := fish.DataTable(u.th, &u.table, columns, len(u.view), u.cell)
	t.Less = u.less
	t.Key = u.key
	t.Striped = true
	return t.Layout(gtx)
}

func (u *ui) cell(gtx layout.Context, row, col int) layout.Dimensions {
	o := &u.orders[u.view[row]]
	switch col {
	case 0:
		return fish.TableText(u.th, o.idText, text.Start)(gtx)
	case 1:
		return fish.TableText(u.th, o.Customer, text.Start)(gtx)
	case 2:
		return fish.TableText(u.th, o.City, text.Start)(gtx)
	default:
		return fish.TableText(u.th, o.totalText, text.End)(gtx)
	}
}

func (u *ui) less(a, b, col int) bool {
	x, y := &u.orders[u.view[a]], &u.orders[u.view[b]]
	switch col {
	case 0:
		return x.ID < y.ID
	case 1:
		return x.Customer < y.Customer
	case 2:
		return x.City < y.City
	default:
		return x.Cents < y.Cents
	}
}

func (u *ui) key(row int) any { return u.orders[u.view[row]].ID }
