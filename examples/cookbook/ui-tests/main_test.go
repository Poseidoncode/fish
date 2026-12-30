// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"testing"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

// -update records the screenshots in testdata again.
var _ = flag.Bool("update", false, "record the screenshots again")

// open returns the recipe's window without a display.
func open(t *testing.T) (*fishtest.Window, *ui) {
	th := fish.NewTheme()
	u := newUI(th)
	w := fishtest.New(t, u.Layout, fishtest.Theme(th), fishtest.Size(480, 560))
	return w, u
}

func TestAddWithEnterAndButton(t *testing.T) {
	w, u := open(t)
	w.Find("New task").Type("Buy milk")
	w.Press("Enter")
	w.WaitFor("Buy milk")
	w.Find("New task").Type("Call Ada")
	w.Find("Add").Click()
	w.WaitFor("Call Ada")
	if len(u.tasks) != 2 || !w.Has("2 left") {
		t.Fatalf("%d tasks:\n%s", len(u.tasks), w.Dump())
	}
	// Empty text adds nothing.
	w.Find("Add").Click()
	if len(u.tasks) != 2 {
		t.Errorf("an empty entry added a task")
	}
}

func TestCheckClearAndDelete(t *testing.T) {
	w, _ := open(t)
	for _, s := range []string{"One", "Two", "Three"} {
		w.Find("New task").Type(s)
		w.Press("Enter")
	}
	two := w.FindBy(fishtest.All(fishtest.Name("Two"), fishtest.Role("checkbox")))
	two.Click()
	if !two.Selected() {
		t.Fatal("the check box of Two isn't checked")
	}
	w.WaitFor("2 left")
	w.Find("Clear done").Click()
	w.WaitGone("Two")
	// The delete buttons are icons with a description.
	w.FindBy(fishtest.Description("Delete One")).Click()
	w.WaitFor("Deleted") // the toast
	w.WaitGone("One")
	if !w.Has("Three") || !w.Has("1 left") {
		t.Errorf("after deleting:\n%s", w.Dump())
	}
}

// TestLooks compares the window with testdata/list.png. Without a GPU
// it is skipped.
func TestLooks(t *testing.T) {
	w, _ := open(t)
	for _, s := range []string{"Water the plants", "Write the report", "Book a table"} {
		w.Find("New task").Type(s)
		w.Press("Enter")
	}
	w.Find("Write the report").Click()
	w.Match("list")
}

// TestRecordedSession replays testdata/session.json. Record it again by
// hand with
//
//	go test ./examples/cookbook/ui-tests -run RecordedSession -fishtest.record
func TestRecordedSession(t *testing.T) {
	th := fish.NewTheme()
	u := newUI(th)
	w := fishtest.Replay(t, "testdata/session.json", u.Layout, fishtest.Theme(th))
	if len(u.tasks) != 1 || u.tasks[0].text != "Feed the cat" || !u.tasks[0].done.Value {
		t.Errorf("after the session:\n%s", w.Dump())
	}
}
