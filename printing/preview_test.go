// SPDX-License-Identifier: Apache-2.0

package printing_test

import (
	"fmt"
	"testing"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
	"github.com/Poseidoncode/fish/printing"
)

func TestPreview(t *testing.T) {
	th := fish.NewTheme(fish.WithSystemFonts(false))
	var blocks []layout.Widget
	blocks = append(blocks, fish.Text(th, fish.Title, "Shift report").Layout)
	for i := range 60 {
		blocks = append(blocks, fish.Text(th, fish.Body, fmt.Sprintf("%02d:00  Oven 180 °C, line speed 12 m/min, no alarms.", i%24)).Layout)
	}
	doc := printing.Document{Page: printing.Page{Paper: printing.A5}, Pages: printing.Paginate(6, blocks...)}
	var p printing.Preview
	w := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
		return printing.PreviewOf(th, &p, doc).Layout(gtx)
	}, fishtest.Theme(th), fishtest.Size(480, 640))
	if p.Pages() < 2 {
		t.Fatalf("%d pages", p.Pages())
	}
	w.WaitFor(fmt.Sprintf("Page 1 of %d", p.Pages()))
	// The page is a scaled picture; Loaves filters scaled
	// images a little differently, so about 2% of pixels change.
	w.Match("preview", fishtest.Dir("testdata"), fishtest.Tolerance(0.03))
	w.Find("Next").Click()
	w.WaitFor(fmt.Sprintf("Page 2 of %d", p.Pages()))
	if p.Page != 1 {
		t.Errorf("page %d after Next", p.Page)
	}
	w.Find("Previous").Click()
	w.WaitFor(fmt.Sprintf("Page 1 of %d", p.Pages()))
}
