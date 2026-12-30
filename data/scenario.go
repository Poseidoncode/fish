// SPDX-License-Identifier: Apache-2.0

package data

import (
	"math/rand/v2"
	"time"
)

// Scenario returns the data of the public benchmark scenarios
// (docs/bench/data-scenarios.md): n rows of an inventory log with an
// ID, a product name, a category, a value and a time. The rows are the
// same on every machine, so results from other programs and frameworks
// that make the same rows can be compared.
func Scenario(n int) *Frame {
	f := NewFrame(
		Col("ID", Int).Sized(110),
		Col("Name", String).Weighted(2),
		Col("Category", String),
		Col("Value", Float).Format(Fixed(2)),
		Col("Time", Time).Format(TimeLayout("2006-01-02 15:04:05", nil)).Sized(170),
	)
	names := scenarioNames()
	r := rand.New(rand.NewPCG(2026, 12))
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).UnixNano()
	const block = 1 << 16
	ids := make([]int64, 0, block)
	ns := make([]string, 0, block)
	cs := make([]string, 0, block)
	vs := make([]float64, 0, block)
	ts := make([]int64, 0, block)
	f.Grow(n)
	flush := func() {
		times := make([]time.Time, len(ts))
		for i, t := range ts {
			times[i] = time.Unix(0, t).UTC()
		}
		f.AppendColumns(ids, ns, cs, vs, times)
		ids, ns, cs, vs, ts = ids[:0], ns[:0], cs[:0], vs[:0], ts[:0]
	}
	for i := range n {
		k := r.IntN(len(names))
		ids = append(ids, int64(i+1))
		ns = append(ns, names[k])
		cs = append(cs, ScenarioCategories[k%len(ScenarioCategories)])
		vs = append(vs, float64(r.IntN(1_000_000))/100)
		ts = append(ts, start+int64(i)*int64(time.Second))
		if len(ids) == block {
			flush()
		}
	}
	if len(ids) > 0 {
		flush()
	}
	return f
}

// ScenarioCategories are the categories of the scenario's rows.
var ScenarioCategories = []string{"Electrical", "Hardware", "Tools", "Garden", "Paint", "Plumbing", "Lighting", "Safety"}

// scenarioNames are 1024 product names: an adjective and a product.
func scenarioNames() []string {
	adj := []string{"Cordless", "Heavy-duty", "Compact", "Outdoor", "Flexible", "Steel", "Smart", "Quiet",
		"Folding", "Magnetic", "Brass", "Waterproof", "Rapid", "Precision", "Classic", "Mini",
		"Industrial", "Ergonomic", "Adjustable", "Rechargeable", "Insulated", "Galvanized", "Portable", "Dual",
		"Pro", "Ultra", "Basic", "Turbo", "Silent", "Slim", "Wide", "Long"}
	prod := []string{"drill", "hose", "switch", "anchor", "saw", "LED strip", "hammer", "ladder",
		"wrench", "sander", "valve", "brush", "clamp", "lamp", "glove", "tape",
		"pliers", "level", "chisel", "router", "rake", "shovel", "faucet", "fuse",
		"socket", "cable", "nozzle", "roller", "hinge", "lock", "fan", "helmet"}
	out := make([]string, 0, len(adj)*len(prod))
	for _, a := range adj {
		for _, p := range prod {
			out = append(out, a+" "+p)
		}
	}
	return out
}
