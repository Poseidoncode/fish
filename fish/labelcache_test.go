// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"strconv"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
)

// TestLabelCacheGrowsWithScreen keeps a screen with more labels than
// labelCacheSize replaying them all from the second frame on.
func TestLabelCacheGrowsWithScreen(t *testing.T) {
	th := NewTheme()
	n := 3 * labelCacheSize
	labels := make([]string, n)
	for i := range labels {
		labels[i] = "Label " + strconv.Itoa(i)
	}
	var ops op.Ops
	now := time.Unix(1e6, 0)
	frame := func() {
		ops.Reset()
		now = now.Add(16 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(200, 40)}}
		for _, l := range labels {
			Text(th, Caption, l).Layout(gtx)
		}
	}
	frame()
	th.labels.misses = 0
	frame()
	if m := th.labels.misses; m != 0 {
		t.Errorf("the second frame of %d labels shaped %d of them again", n, m)
	}
	// A smaller screen lets the cache shrink back over two generations.
	labels = labels[:10]
	for i := 0; i < 4*labelCacheSize/len(labels); i++ {
		frame()
	}
	if got := len(th.labels.cur) + len(th.labels.prev); got > 2*labelCacheSize {
		t.Errorf("%d labels kept after the screen shrank to 10", got)
	}
}
