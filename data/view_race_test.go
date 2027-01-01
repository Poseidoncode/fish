// SPDX-License-Identifier: Apache-2.0

package data

import (
	"runtime"
	"testing"
	"time"
)

// settle waits until v's work counts as done, without the pauses of
// Wait: what goes wrong in the moment after that shows here.
func settle(v *View) {
	for {
		v.mu.Lock()
		idle := v.cancel == nil && !v.stale
		v.mu.Unlock()
		if idle {
			return
		}
		runtime.Gosched()
	}
}

// TestDoneWithResult checks that the result of a computation is there
// once the view says that no work is under way.
func TestDoneWithResult(t *testing.T) {
	v := NewView(testFrame(50))
	early := 0
	const n = 5000
	for i := range n {
		v.SetSort(3, i%2 == 0)
		settle(v)
		v.Sync()
		if r := v.ui; r.req.sortCol != 3 || r.req.desc != (i%2 == 0) {
			early++
		}
	}
	if early > 0 {
		t.Errorf("the view said that it was done before it had the result, %d times of %d", early, n)
	}
}

// TestLastRequestCounts checks that the result of a request doesn't
// replace that of a later one.
func TestLastRequestCounts(t *testing.T) {
	v := NewView(testFrame(50))
	late := 0
	const n = 2000
	for range n {
		v.SetSort(3, true)
		settle(v)
		v.SetSort(-1, false)
		time.Sleep(20 * time.Microsecond)
		if !v.cur.Load().req.identity() {
			late++
		}
	}
	if late > 0 {
		t.Errorf("the view stayed sorted after SetSort(-1), %d times of %d", late, n)
	}
}

// TestCancelledWorkIsSilent checks that a computation that a later
// request ended doesn't say that it is busy, which nothing would ever
// take back.
func TestCancelledWorkIsSilent(t *testing.T) {
	v := NewView(testFrame(50))
	stuck := 0
	const n = 50
	for range n {
		v.SetSort(3, true)
		v.SetSort(-1, false)
		time.Sleep(time.Millisecond)
		if _, _, busy := v.Busy(); busy {
			stuck++
		}
	}
	if stuck > 0 {
		t.Errorf("an idle view said that it was busy, %d times of %d", stuck, n)
	}
}

// TestSyncKeepsNewResult checks that Sync, which shows appended rows at
// once while the view has no order, doesn't put them in place of a
// result that arrives at the same time.
func TestSyncKeepsNewResult(t *testing.T) {
	f := testFrame(20)
	v := NewView(f)
	lost := 0
	const n = 20000
	for i := range n {
		f.Append(int64(i), "item", "Tools", 1.0, time.Unix(0, 0))
		v.SetSort(3, true)
		for range i % 64 {
			runtime.Gosched()
		}
		v.Sync()
		settle(v)
		if v.Sync(); v.ui.req.sortCol != 3 {
			lost++
		}
		v.SetSort(-1, false)
		if i%500 == 499 {
			v.Close()
			f = testFrame(20)
			v = NewView(f)
		}
	}
	if lost > 0 {
		t.Errorf("the view lost the result of SetSort, %d times of %d", lost, n)
	}
}

// TestWaitForAppendedRows checks that a sorted view isn't done before it
// has the rows appended to its frame.
func TestWaitForAppendedRows(t *testing.T) {
	f := testFrame(50)
	views := make([]*View, 200)
	for i := range views {
		views[i] = NewView(f)
		views[i].SetSort(3, true)
	}
	early := 0
	const rounds = 3
	for i := range rounds {
		for _, v := range views {
			settle(v)
		}
		time.Sleep(250 * time.Millisecond) // the next rows needn't wait
		f.Append(int64(i), "item", "Tools", 1.0, time.Unix(0, 0))
		for _, v := range views {
			settle(v)
			if v.Sync(); v.Len() != f.Len() {
				early++
			}
		}
	}
	if early > 0 {
		t.Errorf("the view said that it was done before it had the new row, %d times of %d", early, rounds*len(views))
	}
}

// TestDroppedViewOfAStream checks that a view that the program dropped is
// freed while rows still come in.
func TestDroppedViewOfAStream(t *testing.T) {
	f := testFrame(50)
	freed := make(chan struct{})
	func() {
		v := NewView(f)
		v.SetSort(3, true)
		settle(v)
		runtime.AddCleanup(v, func(c chan struct{}) { close(c) }, freed)
	}()
	deadline := time.Now().Add(3 * time.Second)
	for i := 0; time.Now().Before(deadline); i++ {
		f.Append(int64(i), "item", "Tools", 1.0, time.Unix(0, 0))
		if i%2000 == 0 {
			runtime.GC()
		}
		select {
		case <-freed:
			t.Logf("freed after %d rows", i)
			return
		default:
		}
	}
	t.Error("a view that nobody uses any more stays in memory")
}
