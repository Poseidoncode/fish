// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"testing"
)

// FuzzMarkdown builds a document from the fuzzer's bytes, writes it as
// Markdown and reads it back: the text, styles and paragraph kinds stay
// the same, and reading arbitrary Markdown never panics.
func FuzzMarkdown(f *testing.F) {
	f.Add([]byte("a\x00b\x01c"), "# x\n\n- y\n- z\n\n1. n\n\n> q **b** *i* <u>u</u> ~~s~~ `c`")
	f.Add([]byte{0, 0, 0}, "")
	f.Add([]byte("\\*`<#-1."), "a\nb\n\n\nc")
	f.Fuzz(func(t *testing.T, ops []byte, md string) {
		var e Editor
		e.SetMarkdown(md)
		_ = e.Markdown()
		_ = e.Text()

		var d Editor
		d.init()
		// Each byte: low 3 bits pick an action, the rest its argument.
		for _, b := range ops {
			arg := b >> 3
			switch b & 7 {
			case 0, 1, 2:
				rs := []rune("ab #-1.\\*~`<>u中")
				d.Insert(string(rs[int(arg)%len(rs)]))
			case 3:
				d.Insert("\n")
			case 4:
				d.SetBlock(Block(arg % 7))
			case 5:
				d.SetCaret(int(arg), int(arg)/2)
				d.ToggleStyle(order[int(arg)%len(order)])
			case 6:
				d.SetCaret(int(arg), int(arg))
			case 7:
				if arg&1 == 0 {
					d.Undo()
				} else {
					d.Redo()
				}
			}
			if n := d.Len(); len([]rune(d.Text())) != n {
				t.Fatalf("Len %d, text has %d runes", n, len([]rune(d.Text())))
			}
			for i, p := range d.paras {
				if len(p.text) != len(p.marks) {
					t.Fatalf("paragraph %d: %d runes, %d marks", i, len(p.text), len(p.marks))
				}
			}
		}
		md1 := d.Markdown()
		var r Editor
		r.SetMarkdown(md1)
		if len(r.paras) != len(d.paras) {
			t.Fatalf("%d paragraphs became %d\nmarkdown %q", len(d.paras), len(r.paras), md1)
		}
		for i := range d.paras {
			a, b := d.paras[i], r.paras[i]
			if string(a.text) != string(b.text) || a.block != b.block {
				t.Fatalf("paragraph %d: %q kind %d became %q kind %d\nmarkdown %q", i, string(a.text), a.block, string(b.text), b.block, md1)
			}
			for j := range a.marks {
				if a.marks[j] != b.marks[j] {
					t.Fatalf("paragraph %d rune %d: styles %b became %b\nmarkdown %q", i, j, a.marks[j], b.marks[j], md1)
				}
			}
		}
		if md2 := r.Markdown(); md2 != md1 {
			t.Fatalf("markdown changed:\n%q\n%q", md1, md2)
		}
	})
}
