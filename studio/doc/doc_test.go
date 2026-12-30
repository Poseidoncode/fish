// SPDX-License-Identifier: Apache-2.0

package doc

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// every returns a screen with a node of every kind.
func every() *Screen {
	s := NewScreen("ui", "Everything")
	s.Theme = &Theme{Dark: true, Accent: "Emerald", Radius: 12, Scale: 1.125, Compact: true}
	add := func(parent *Node, k Kind, text string) *Node {
		n := New(k)
		if text != "" {
			n.Text = text
		}
		if k.Control() {
			n.Name = s.Name(n.Text, k)
		}
		parent.Children = append(parent.Children, n)
		return n
	}
	root := s.Root
	card := add(root, Card, "")
	col := add(card, Column, "")
	add(col, TextField, "Display name").Hint = "Ada"
	add(col, Switch, "Notifications")
	add(col, Checkbox, "Weekly digest")
	add(col, Slider, "Volume")
	add(col, Select, "Language")
	row := add(col, Row, "")
	add(row, Badge, "Beta").Role = "Positive"
	add(row, Spacer, "").Weight = 1
	b := add(row, Button, "Save")
	b.Comment = "// Save writes the settings."
	add(row, Button, "Cancel").Role = "GhostButton"
	add(root, Divider, "")
	in := add(root, Inset, "")
	t := add(in, Text, "Muted note")
	t.Muted, t.Role = true, "Caption"
	charts := add(root, Row, "")
	g := add(charts, Gauge, "CPU")
	g.Max = 400
	add(charts, Chart, "Load").Weight = 2
	tab := add(root, Table, "Orders")
	tab.Text = ""
	tab.Options = []string{"Customer", "Total:float", "Items:int", "Placed:time"}
	tab.Weight = 1
	root.Children = append(root.Children, &Node{Kind: Code, Code: "fish.Text(th, fish.Body, s.status()).Layout"})
	return s
}

func generate(t *testing.T, s *Screen) []byte {
	t.Helper()
	src, err := Generate(s)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

func TestRoundTrip(t *testing.T) {
	s := every()
	src := generate(t, s)
	s2, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if s2.LayoutKept() {
		t.Fatalf("Parse kept the layout as written:\n%s", src)
	}
	if !reflect.DeepEqual(strip(s.Root), strip(s2.Root)) {
		t.Errorf("tree changed:\n%s\n%s", dump(s.Root), dump(s2.Root))
	}
	if !reflect.DeepEqual(s.Theme, s2.Theme) {
		t.Errorf("theme %+v, read back %+v", s.Theme, s2.Theme)
	}
	if again := generate(t, s2); !bytes.Equal(src, again) {
		t.Errorf("written again differently:\n%s\n----\n%s", src, again)
	}
}

func TestGeneratedCompiles(t *testing.T) {
	src := generate(t, every())
	// status is the function the screen's Code node calls.
	src = append(src, "\nfunc (s *Everything) status() string { return \"ok\" }\n"...)
	compile(t, map[string][]byte{"ui.go": src})
}

// compile builds and vets files as package ui in a module next to Fish.
func compile(t *testing.T, files map[string][]byte) {
	t.Helper()
	if testing.Short() {
		t.Skip("builds a module")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	gomod := "module example.com/screens\n\ngo 1.24\n\nrequire (\n\tgithub.com/Poseidoncode/loaves v0.1.0\n\tgithub.com/Poseidoncode/fish v1.2.0\n)\n\nreplace github.com/Poseidoncode/fish => " + root + "\n"
	sum, err := os.ReadFile("../../go.sum")
	if err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644))
	must(os.WriteFile(filepath.Join(dir, "go.sum"), sum, 0o644))
	must(os.MkdirAll(filepath.Join(dir, "ui"), 0o755))
	for name, src := range files {
		must(os.WriteFile(filepath.Join(dir, "ui", name), src, 0o644))
	}
	for _, args := range [][]string{{"build", "./..."}, {"vet", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOPROXY=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %s: %v\n%s\n%s", args[0], err, out, files["ui.go"])
		}
	}
	for name, src := range files {
		if f, _ := format.Source(src); !bytes.Equal(f, src) {
			t.Errorf("%s isn't gofmt'd", name)
		}
	}
}

// TestHandEdits edits a generated file the way a person would, reads it
// back, changes the screen in Studio and checks the edits survive.
func TestHandEdits(t *testing.T) {
	src := string(generate(t, every()))
	edits := []struct{ old, new string }{
		// A comment of their own above the type, a field and a statement.
		{"type Everything struct {", "type Everything struct {\n\t// saved counts saves.\n\tsaved int\n\tlast  string // last error"},
		{"\treturn s\n}", "\ts.last = \"none\"\n\t// Start with notifications on.\n\ts.notifications.Value = true\n\treturn s\n}"},
		// A changed label.
		{`"Weekly digest"`, `"Monthly digest"`},
		// Code Studio doesn't know, in the layout.
		{"layout.Rigid(fish.Divider(th)),", "layout.Rigid(fish.Divider(th)),\n\t\t// Status line.\n\t\tlayout.Rigid(func(gtx layout.Context) layout.Dimensions {\n\t\t\tif s.saved == 0 {\n\t\t\t\treturn layout.Dimensions{}\n\t\t\t}\n\t\t\treturn fish.Text(th, fish.Caption, \"Saved\").Layout(gtx)\n\t\t}),\n\t\tlayout.Rigid(fish.Gap(fish.S4)),"},
		// Their own helper.
		{"// Layout draws the screen.\n", "// Save writes the settings.\nfunc (s *Everything) Save() { s.saved++ }\n\n// Layout draws the screen.\n"},
	}
	for _, e := range edits {
		if !strings.Contains(src, e.old) {
			t.Fatalf("%q not in the generated file:\n%s", e.old, src)
		}
		src = strings.Replace(src, e.old, e.new, 1)
	}
	src += "\nfunc (s *Everything) status() string { return \"ok\" }\n"
	edited, err := format.Source([]byte(src))
	if err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	s, err := Parse(edited)
	if err != nil {
		t.Fatal(err)
	}
	if s.LayoutKept() {
		t.Fatal("Parse kept the layout as written")
	}
	if out := generate(t, s); !bytes.Equal(out, edited) {
		t.Fatalf("read back and written again, the file changed:\n%s\n----\n%s", edited, out)
	}
	if !strings.Contains(dump(s.Root), "Monthly digest") {
		t.Error("the changed label wasn't read")
	}
	// Now change the screen in Studio: add a button, rename one, drop
	// the gauge.
	more := New(Button)
	more.Text, more.Name = "Reset", "reset"
	s.Root.Children = append(s.Root.Children, more)
	var drop func(n *Node)
	drop = func(n *Node) {
		var kept []*Node
		for _, c := range n.Children {
			if c.Kind != Gauge {
				drop(c)
				kept = append(kept, c)
			}
		}
		n.Children = kept
	}
	drop(s.Root)
	out := generate(t, s)
	for _, want := range []string{"saved int", "last string // last error", "// Start with notifications on.", "s.notifications.Value = true",
		"func (s *Everything) Save()", "// Status line.", "if s.saved == 0", `"Reset"`, "reset widget.Clickable"} {
		if !strings.Contains(strings.Join(strings.Fields(string(out)), " "), want) {
			t.Errorf("%q missing after a change in Studio:\n%s", want, out)
		}
	}
	if bytes.Contains(out, []byte("controls.Gauge")) {
		t.Errorf("the dropped gauge's field is still there:\n%s", out)
	}
	compile(t, map[string][]byte{"ui.go": out})
}

func TestUnreadableLayoutIsKept(t *testing.T) {
	src := []byte(`package ui

import (
	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
)

type Odd struct {
	th *fish.Theme
	n  int
}

func (s *Odd) Layout(gtx layout.Context) layout.Dimensions {
	if s.n > 0 {
		return layout.Dimensions{}
	}
	return fish.Text(s.th, fish.Body, "odd").Layout(gtx)
}
`)
	s, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if !s.LayoutKept() {
		t.Fatal("an unusual Layout should be kept as written")
	}
	if out := generate(t, s); !bytes.Equal(out, src) {
		t.Errorf("changed:\n%s", out)
	}
}

func TestNotAScreen(t *testing.T) {
	if _, err := Parse([]byte("package x\n\nfunc F() {}\n")); err != ErrNotScreen {
		t.Errorf("err = %v", err)
	}
}

// strip clears what a round trip doesn't keep.
func strip(n *Node) *Node {
	c := n.Clone()
	c.Walk(func(n, _ *Node) bool {
		if n.Children != nil && len(n.Children) == 0 {
			n.Children = nil
		}
		n.flex = false
		return true
	})
	return c
}

func dump(n *Node) string {
	var b strings.Builder
	var walk func(n *Node, d int)
	walk = func(n *Node, d int) {
		b.WriteString(strings.Repeat("  ", d))
		b.WriteString(string(n.Kind) + " " + n.Name + " " + n.Text + " " + n.Role + " " + n.Gap + "\n")
		for _, c := range n.Children {
			walk(c, d+1)
		}
	}
	walk(n, 0)
	return b.String()
}

func TestName(t *testing.T) {
	s := NewScreen("ui", "T")
	for text, want := range map[string]string{"Display name": "displayName", "CPU": "cpu", "Save": "save", "2nd try": "ndTry", "": "button", "type": "button", "Ünïcode": "nCode"} {
		if got := s.Name(text, Button); got != want {
			t.Errorf("Name(%q) = %q, want %q", text, got, want)
		}
	}
}

// TestStarters checks the starting screens write compiling code that
// reads back.
func TestStarters(t *testing.T) {
	files := map[string][]byte{}
	for _, name := range Starters {
		s := Starter(name, "ui")
		if name == "Empty" {
			s.Type = "Empty"
		}
		src := generate(t, s)
		back, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if back.LayoutKept() {
			t.Errorf("%s: layout kept as written", name)
		}
		if !reflect.DeepEqual(strip(s.Root), strip(back.Root)) {
			t.Errorf("%s: tree changed:\n%s\n%s", name, dump(s.Root), dump(back.Root))
		}
		if again := generate(t, back); !bytes.Equal(again, src) {
			t.Errorf("%s: written again differently", name)
		}
		files[strings.ToLower(name)+".go"] = src
	}
	compile(t, files)
}

// TestCookbookScreen reads the cookbook's screen, which Studio wrote and
// a person then edited, and checks Studio writes it back unchanged.
func TestCookbookScreen(t *testing.T) {
	path := "../../examples/cookbook/studio-screen/settings.go"
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout may turn line ends into CRLF; Studio writes LF.
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	s, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if s.LayoutKept() {
		t.Fatal("layout kept as written")
	}
	if out := generate(t, s); !bytes.Equal(out, src) {
		t.Errorf("%s changes when Studio writes it again:\n%s", path, out)
	}
	// The hand-written status line is a Code node in the tree.
	found := false
	s.Root.Walk(func(n, _ *Node) bool {
		found = found || n.Kind == Code && strings.Contains(n.Code, "s.status")
		return true
	})
	if !found {
		t.Errorf("no Code node for the status line:\n%s", dump(s.Root))
	}
}

// TestCRLF reads a file with Windows line ends.
func TestCRLF(t *testing.T) {
	src := generate(t, every())
	s, err := Parse(bytes.ReplaceAll(src, []byte("\n"), []byte("\r\n")))
	if err != nil {
		t.Fatal(err)
	}
	if s.LayoutKept() {
		t.Fatal("layout kept as written")
	}
	if out := generate(t, s); !bytes.Equal(out, src) {
		t.Errorf("written back:\n%s", out)
	}
}

// BenchmarkParseLarge reads a screen of 3,000 widgets in one column. Each
// child's comments are found by binary search among the file's comments
// and its argument is known, so the time grows with the widgets, not
// with their square.
func BenchmarkParseLarge(b *testing.B) {
	s := NewScreen("ui", "Big")
	for i := 0; i < 3000; i++ {
		c := New(Text)
		c.Text = fmt.Sprintf("Label %d", i)
		if i%2 == 0 {
			c = New(Button)
			c.Text = fmt.Sprintf("Save %d", i)
			c.Name = fmt.Sprintf("save%d", i)
		}
		c.Comment = fmt.Sprintf("// note %d", i)
		s.Root.Children = append(s.Root.Children, c)
	}
	src, err := Generate(s)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if _, err := Parse(src); err != nil {
			b.Fatal(err)
		}
	}
}
