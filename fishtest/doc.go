// SPDX-License-Identifier: Apache-2.0

// Package fishtest drives Fish windows from tests: it finds controls by
// their accessible names, clicks, types, drags, scrolls and presses
// keys, waits for the interface to change, and compares screenshots
// with recorded ones. A session recorded by a person in a real window
// can be replayed as a test.
//
// The same Window runs without a display, on a simulated clock, in any
// "go test" (New), or drives a real window on the screen (Live). Tests
// written against one work against the other.
//
//	func TestSave(t *testing.T) {
//		th := fish.NewTheme()
//		u := ui.New(th)
//		w := fishtest.New(t, u.Layout, fishtest.Theme(th))
//		w.Find("Name").Type("Ada")
//		w.Find("Save").Click()
//		w.WaitFor("Saved")
//		w.Match("after-save") // testdata/after-save.png
//	}
//
// Controls are found through Gio's semantic tree, the same tree that
// screen readers read, so a control a test can find is one a screen
// reader can announce. Names are matched exactly; Role, Contains and
// the other Matchers narrow a search.
//
// Without a display the clock moves 16 ms per frame and nothing waits
// for real time, so animations and timeouts are quick and the results
// don't depend on the machine. Screenshots need a GPU without a display
// (Mesa's software renderer is enough; on Linux set
// EGL_PLATFORM=surfaceless); where none is available, Screenshot and
// Match skip the test. Recorded screenshots are written on the first
// run, and again with -fishtest.update, -update or FISHTEST_UPDATE=1.
//
// The package is Experimental: its API may change in any minor release
// (docs/support-policy.md).
package fishtest
