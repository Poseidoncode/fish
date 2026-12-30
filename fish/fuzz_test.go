// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"testing"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
)

// FuzzMarkdown checks that no Markdown, however odd, makes MarkdownView
// panic when it is parsed and laid out.
func FuzzMarkdown(f *testing.F) {
	for _, s := range []string{
		"# Title\n\nSome *emphasis*, `code` and a [link](https://example.com).\n",
		"- a\n  - b\n    1. c\n\n> quote\n\n```go\nfunc main() {}\n```\n",
		"| a | b |\n|---|---|\n| 1 | 2 |\n",
		"<b>html</b> &amp; ***\n___\n![img](x.png)\n",
		"中文 **粗體** 與 _斜體_\n",
	} {
		f.Add(s)
	}
	th := NewTheme()
	f.Fuzz(func(t *testing.T, src string) {
		var m Markdown
		m.SetText(src)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(400, 300))}
		th.Root(gtx, MarkdownView(th, &m).Layout)
	})
}

// FuzzEvalNumber checks that no text typed or pasted into a number
// field makes its sum parser panic or overflow the stack.
func FuzzEvalNumber(f *testing.F) {
	for _, s := range []string{"12", "2*(3+4)", "1.234,5", "--2", "((((1))))", "10÷4 px"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		evalNumber(s, '.', ',', "px")
		evalNumber(s, ',', '.', "")
	})
}
