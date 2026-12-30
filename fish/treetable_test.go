// SPDX-License-Identifier: Apache-2.0

package fish_test

import (
	"testing"

	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/text"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

// files is a folder listing for the tree table's tests.
func files() []*fish.TreeNode {
	file := func(name, size, date string) *fish.TreeNode {
		return &fish.TreeNode{Label: name, Icon: fish.GlyphFile, HasIcon: true, Value: [2]string{size, date}}
	}
	folder := func(name, date string, children ...*fish.TreeNode) *fish.TreeNode {
		return &fish.TreeNode{Label: name, Icon: fish.GlyphFolder, HasIcon: true, Value: [2]string{"", date}, Children: children}
	}
	src := folder("src", "Dec 20", file("main.go", "4 KB", "Dec 20"), file("app.go", "12 KB", "Dec 18"),
		folder("ui", "Dec 19", file("table.go", "9 KB", "Dec 19")))
	return []*fish.TreeNode{src, folder("docs", "Dec 2", file("README.md", "3 KB", "Dec 2")), file("go.mod", "1 KB", "Nov 30")}
}

var treeColumns = []fish.TableColumn{{Title: "Name", Weight: 3}, {Title: "Size", Align: text.End}, {Title: "Modified"}}

func treeTable(th *fish.Theme, t *fish.Tree, roots []*fish.TreeNode, rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if rtl {
			gtx.Locale = system.Locale{Language: "ar", Direction: system.RTL}
		}
		return fish.TreeTable(th, t, treeColumns, func(gtx layout.Context, n *fish.TreeNode, col int) layout.Dimensions {
			v := n.Value.([2]string)
			l := fish.Text(th, fish.Body, v[col-1])
			if col == 2 {
				l = l.Muted()
			}
			l.Alignment = treeColumns[col].Align
			return l.Layout(gtx)
		}, roots...).Layout(gtx)
	}
}

func TestTreeTableKeys(t *testing.T) {
	th := fish.NewTheme(fish.WithSystemFonts(false))
	var tree fish.Tree
	roots := files()
	w := fishtest.New(t, treeTable(th, &tree, roots, false), fishtest.Theme(th), fishtest.Size(640, 360))
	w.Find("src").Click()
	if tree.Selected != roots[0] {
		t.Fatalf("selected %v", tree.Selected)
	}
	w.Press("Right")
	w.WaitFor("main.go")
	w.Press("Down")
	if tree.Selected == nil || tree.Selected.Label != "main.go" {
		t.Fatalf("Down selected %v", tree.Selected)
	}
	w.Press("Left") // to the parent
	w.Press("Left") // closes it
	w.WaitGone("main.go")
	if w.Has("4 KB") {
		t.Error("a closed folder's cells still show")
	}
	// The open button is its own control, named for screen readers.
	w.FindBy(fishtest.All(fishtest.Name("Expand"), fishtest.Description("docs"))).Click()
	w.WaitFor("README.md")
	w.WaitFor("3 KB")
}

func TestTreeTableGolden(t *testing.T) {
	for _, c := range []struct {
		name      string
		dark, rtl bool
	}{{"treetable-light", false, false}, {"treetable-dark", true, false}, {"treetable-rtl", false, true}} {
		t.Run(c.name, func(t *testing.T) {
			th := fish.NewTheme(fish.WithDark(c.dark), fish.WithSystemFonts(false))
			var tree fish.Tree
			roots := files()
			roots[0].Open, roots[0].Children[2].Open = true, true
			tree.Selected = roots[0].Children[1]
			w := fishtest.New(t, treeTable(th, &tree, roots, c.rtl), fishtest.Theme(th), fishtest.Size(560, 320))
			w.Match(c.name, fishtest.Dir("testdata/golden"))
		})
	}
}
