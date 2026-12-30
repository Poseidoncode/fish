// SPDX-License-Identifier: Apache-2.0

package cooktest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEveryRecipeIsDocumented checks that each recipe in
// examples/cookbook has a page in docs/cookbook that the index links to,
// and that each page belongs to a recipe.
func TestEveryRecipeIsDocumented(t *testing.T) {
	root := filepath.Join("..", "..", "..", "..")
	recipes, err := os.ReadDir(filepath.Join(root, "examples", "cookbook"))
	if err != nil {
		t.Fatal(err)
	}
	index, err := os.ReadFile(filepath.Join(root, "docs", "cookbook", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	names := map[string]bool{}
	for _, r := range recipes {
		if !r.IsDir() || r.Name() == "internal" {
			continue
		}
		n++
		names[r.Name()+".md"] = true
		doc := r.Name() + ".md"
		b, err := os.ReadFile(filepath.Join(root, "docs", "cookbook", doc))
		if err != nil {
			t.Errorf("recipe %s has no page: %v", r.Name(), err)
			continue
		}
		if !strings.Contains(string(b), "examples/cookbook/"+r.Name()) {
			t.Errorf("%s does not link to its program", doc)
		}
		if !strings.Contains(string(index), "("+doc+")") {
			t.Errorf("the cookbook index does not link to %s", doc)
		}
		if _, err := os.Stat(filepath.Join(root, "examples", "cookbook", r.Name(), "main_test.go")); err != nil {
			t.Errorf("recipe %s has no tests", r.Name())
		}
	}
	if n < 6 {
		t.Errorf("the cookbook has %d recipes; the v1.5 plan asks for at least 6", n)
	}
	pages, _ := filepath.Glob(filepath.Join(root, "docs", "cookbook", "*.md"))
	for _, p := range pages {
		if b := filepath.Base(p); b != "README.md" && !names[b] {
			t.Errorf("page %s has no recipe", b)
		}
	}
}
