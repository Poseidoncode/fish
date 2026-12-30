// SPDX-License-Identifier: Apache-2.0

package dash

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/Poseidoncode/fish/charts"
)

// Customer is one row of the customer table. Text fields are formatted
// once, when the data is made, so frames don't format numbers.
type Customer struct {
	ID        int
	Name      string
	Email     string
	City      string
	Plan      int // index into plans
	Spent     int // in cents
	IDText    string
	SpentText string
	lower     string // lower-case name, email and city, for search
}

var (
	firstNames = []string{"Ada", "Alan", "Grace", "Linus", "Margaret", "Ken", "Barbara", "Dennis", "Frances", "John", "Radia", "Edsger", "Hedy", "Donald", "Katherine", "Tim", "Yukihiro", "Guido", "Rob", "Shafi", "陳", "林", "黃", "張", "李", "王", "佐藤", "鈴木", "김", "박"}
	lastNames  = []string{"Lovelace", "Turing", "Hopper", "Torvalds", "Hamilton", "Thompson", "Liskov", "Ritchie", "Allen", "Backus", "Perlman", "Dijkstra", "Lamarr", "Knuth", "Johnson", "Berners-Lee", "Matsumoto", "van Rossum", "Pike", "Goldwasser", "怡君", "志明", "雅婷", "家豪", "美玲", "建宏", "花子", "太郎", "민준", "서연"}
	cities     = []string{"Taipei", "Kaohsiung", "Taichung", "Tokyo", "Osaka", "Seoul", "Singapore", "Berlin", "London", "New York", "San Francisco", "Toronto", "Sydney", "Paris", "Amsterdam"}
)

// plans are the subscription plans, in the language-neutral order used
// by Customer.Plan.
const numPlans = 3

// latinNames is how many names at the start of firstNames and lastNames
// are written in Latin letters.
const latinNames = 20

// makeCustomers returns n customers made from a fixed seed, so every run
// and every test sees the same data. With latin, names use only Latin
// letters, for screenshots that must not depend on the fonts installed.
func makeCustomers(n int, latin bool) []Customer {
	r := rand.New(rand.NewPCG(1, 2))
	cs := make([]Customer, n)
	nf, nl := len(firstNames), len(lastNames)
	if latin {
		nf, nl = latinNames, latinNames
	}
	for i := range cs {
		f := firstNames[r.IntN(nf)]
		l := lastNames[r.IntN(nl)]
		c := &cs[i]
		c.ID = 100001 + i
		c.Name = f + " " + l
		c.Email = fmt.Sprintf("customer%d@example.com", c.ID)
		c.City = cities[r.IntN(len(cities))]
		c.Plan = r.IntN(numPlans)
		c.Spent = r.IntN(500000)
		c.IDText = fmt.Sprintf("#%d", c.ID)
		c.SpentText = money(c.Spent)
		c.lower = strings.ToLower(c.Name + "\x00" + c.Email + "\x00" + c.City)
	}
	return cs
}

// money formats cents as dollars with thousands separators.
func money(cents int) string {
	d := cents / 100
	s := fmt.Sprintf("%d", d)
	var b strings.Builder
	b.WriteByte('$')
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(ch)
	}
	fmt.Fprintf(&b, ".%02d", cents%100)
	return b.String()
}

// compactMoney formats cents as dollars in thousands or millions, such
// as $20.8M, for numbers that must fit a narrow card.
func compactMoney(cents int) string {
	d := float64(cents) / 100
	switch {
	case d >= 1e6:
		return fmt.Sprintf("$%.1fM", d/1e6)
	case d >= 1e4:
		return fmt.Sprintf("$%.1fK", d/1e3)
	}
	return money(cents)
}

// thousands formats n with thousands separators.
func thousands(n int) string {
	s := fmt.Sprintf("%d", n)
	var b strings.Builder
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(ch)
	}
	return b.String()
}

// trendEnd is the last day of the sample charts.
var trendEnd = time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)

// makeTrends returns 30 days of values for each stat card and 90 days of
// daily revenue, from a fixed seed.
func makeTrends() (cards [4]*charts.Points, revenue *charts.Points) {
	r := rand.New(rand.NewPCG(9, 10))
	day := func(i, n int) float64 { return float64(trendEnd.AddDate(0, 0, i-n+1).Unix()) }
	for k := range cards {
		p := &charts.Points{}
		v := 50.0
		drift := []float64{0.8, 0.3, 0.2, 0.15}[k]
		for i := 0; i < 30; i++ {
			v += drift + r.NormFloat64()*2
			p.X = append(p.X, day(i, 30))
			p.Y = append(p.Y, v)
		}
		cards[k] = p
	}
	revenue = &charts.Points{}
	for i := 0; i < 90; i++ {
		weekly := 1 + 0.25*math.Sin(float64(i)*2*math.Pi/7)
		v := (52000 + float64(i)*180) * weekly * (1 + r.NormFloat64()*0.05)
		revenue.X = append(revenue.X, day(i, 90))
		revenue.Y = append(revenue.Y, math.Round(v))
	}
	return cards, revenue
}
