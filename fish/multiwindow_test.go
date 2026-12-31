// SPDX-License-Identifier: Apache-2.0

package fish_test

import (
	"sync"
	"testing"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

// Two windows are two goroutines, each with its own Theme (and so its own
// text shaper) and its own state. Under -race this fails if a Theme or
// anything it makes were shared in a way that isn't safe.
func TestTwoWindowsAtOnce(t *testing.T) {
	var wg sync.WaitGroup
	for _, name := range []string{"first", "second"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			th := fish.NewTheme(fish.WithSystemFonts(false))
			if name == "second" {
				th.Scheme = fish.DarkScheme(fish.Indigo)
			}
			var btn widget.Clickable
			clicks := 0
			w := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
				if btn.Clicked(gtx) {
					clicks++
				}
				return fish.Button(th, &btn, name).Layout(gtx)
			}, fishtest.Theme(th), fishtest.Size(240, 120))
			for range 20 {
				w.Find(name).Click()
			}
			if clicks != 20 {
				t.Errorf("%s: %d clicks, want 20", name, clicks)
			}
		}()
	}
	wg.Wait()
}
