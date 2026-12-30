// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

// A sample is a fenced Go block of a page.
type sample struct {
	File string // the Markdown file
	Line int    // where the block starts
	Code string
}

// samples returns the ```go blocks of a Markdown file.
func samples(file string, md []byte) []sample {
	var out []sample
	var cur *sample
	var buf strings.Builder
	fence := ""
	for i, l := range strings.Split(string(md), "\n") {
		t := strings.TrimSpace(l)
		if cur == nil {
			if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
				f := t[:3]
				info := strings.Fields(strings.TrimLeft(t, f[:1]))
				if len(info) > 0 && info[0] == "go" {
					cur = &sample{File: file, Line: i + 1}
					buf.Reset()
				}
				fence = f
				if cur == nil {
					// Skip another language's block.
					cur = &sample{Line: -1}
				}
			}
			continue
		}
		if strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "" {
			if cur.Line > 0 {
				cur.Code = buf.String()
				out = append(out, *cur)
			}
			cur = nil
			continue
		}
		if cur.Line > 0 {
			buf.WriteString(l)
			buf.WriteByte('\n')
		}
	}
	return out
}

// isProgram reports whether a sample is a whole program.
func isProgram(code string) bool {
	for _, l := range strings.Split(code, "\n") {
		if strings.TrimSpace(l) == "package main" {
			return true
		}
	}
	return false
}

// sourceLines are the lines of the compiled Go files of the repository,
// trimmed, by file.
func sourceLines(root string) (map[string][]string, error) {
	out := map[string][]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if p != root && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" || name == "sitesamples") {
				return filepath.SkipDir
			}
			return nil
		}
		// Templates count: the template test builds every generated
		// project.
		if !strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, ".go.tmpl") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		out[filepath.ToSlash(rel)] = trimmed(string(b))
		return nil
	})
	return out, err
}

// trimmed returns the lines of code without comments, blanks and
// indentation: what the compiler sees. Comments are left out because
// the pages explain more than the programs do, often in another
// language.
func trimmed(code string) []string {
	var out []string
	inBlock := false
	for _, l := range strings.Split(code, "\n") {
		t := strings.TrimSpace(l)
		if inBlock {
			if i := strings.Index(t, "*/"); i >= 0 {
				t, inBlock = strings.TrimSpace(t[i+2:]), false
			} else {
				continue
			}
		}
		t = stripComment(t)
		if strings.HasPrefix(t, "/*") {
			if i := strings.Index(t, "*/"); i >= 0 {
				t = strings.TrimSpace(t[i+2:])
			} else {
				inBlock = true
				continue
			}
		}
		if t == "" {
			continue
		}
		// A page may show "w.Layout(gtx)" where the program returns it.
		t = strings.TrimPrefix(t, "return ")
		out = append(out, t)
	}
	return out
}

// stripComment cuts a // comment off a line and takes out /* */
// comments that end on it, leaving any in a string; it also turns runs
// of spaces into one, as gofmt lines up comments with them.
func stripComment(l string) string {
	var quote byte
	for i := 0; i < len(l); i++ {
		c := l[i]
		switch {
		case quote != 0:
			if c == '\\' && quote != '`' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '`' || c == '\'':
			quote = c
		case c == '/' && i+1 < len(l) && l[i+1] == '/':
			l = l[:i]
		case c == '/' && i+1 < len(l) && l[i+1] == '*' && i > 0:
			if j := strings.Index(l[i+2:], "*/"); j >= 0 {
				l = l[:i] + l[i+2+j+2:]
				i--
			}
		}
	}
	return strings.Join(strings.Fields(l), " ")
}

// excerptOf returns the first line of want that is not found, in
// order, in have, or "" if every line is.
func excerptOf(want, have []string) (missing string, matched int) {
	j := 0
	for i, w := range want {
		for j < len(have) && have[j] != w {
			j++
		}
		if j == len(have) {
			return w, i
		}
		j++
	}
	return "", len(want)
}

// checkFragment finds a compiled file that holds every line of a
// fragment in order.
func checkFragment(s sample, src map[string][]string) error {
	want := trimmed(s.Code)
	best, bestFile, bestMissing := -1, "", ""
	for f, have := range src {
		missing, n := excerptOf(want, have)
		if missing == "" {
			return nil
		}
		if n > best {
			best, bestFile, bestMissing = n, f, missing
		}
	}
	return fmt.Errorf("%s:%d: this Go fragment is not part of any compiled file; the closest, %s, lacks the line %q. Put the code in a program under examples/docs, or make the block a whole program", s.File, s.Line, bestFile, bestMissing)
}

// check compiles every whole program in the site's pages, finds every
// fragment in a compiled file, and resolves every link.
func check(root string, keep bool) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	src, err := sourceLines(absRoot)
	if err != nil {
		return err
	}
	bySource := pageBySource()
	var errs []error
	tmp := filepath.Join(absRoot, "internal", "sitesamples")
	if err := os.RemoveAll(tmp); err != nil {
		return err
	}
	if !keep {
		defer os.RemoveAll(tmp)
	}
	programs := map[string]sample{}
	nfrag := 0
	for _, p := range pages {
		for _, file := range []string{p.En, p.Zh} {
			if file == "" {
				continue
			}
			md, err := os.ReadFile(filepath.Join(absRoot, filepath.FromSlash(file)))
			if err != nil {
				errs = append(errs, err)
				continue
			}
			for i, s := range samples(file, md) {
				if isProgram(s.Code) {
					dir := fmt.Sprintf("%s_%d", strings.NewReplacer("/", "_", ".", "_", "-", "_").Replace(file), i)
					programs[dir] = s
					if err := os.MkdirAll(filepath.Join(tmp, dir), 0o755); err != nil {
						return err
					}
					if err := os.WriteFile(filepath.Join(tmp, dir, "main.go"), []byte(s.Code), 0o644); err != nil {
						return err
					}
					continue
				}
				nfrag++
				if err := checkFragment(s, src); err != nil {
					errs = append(errs, err)
				}
			}
			errs = append(errs, checkLinks(absRoot, file, md, bySource)...)
		}
	}
	if err := checkCatalog(absRoot); err != nil {
		errs = append(errs, err)
	}
	if len(programs) > 0 {
		cmd := exec.Command("go", "vet", "./internal/sitesamples/...")
		cmd.Dir = absRoot
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		if err := cmd.Run(); err != nil {
			// Point each error at the page it came from.
			msg := out.String()
			for dir, s := range programs {
				msg = strings.ReplaceAll(msg, "internal/sitesamples/"+dir+"/main.go:", fmt.Sprintf("%s (block at line %d), line ", s.File, s.Line))
			}
			errs = append(errs, fmt.Errorf("the whole programs in the pages do not build:\n%s", msg))
		}
	}
	fmt.Printf("site: %d whole programs built, %d fragments found in compiled files\n", len(programs), nfrag)
	return errors.Join(errs...)
}

// checkLinks reports links of a page to files that do not exist.
func checkLinks(root, file string, md []byte, bySource map[string]page) []error {
	var errs []error
	_, images, err := markdown(file, md, bySource)
	if err != nil {
		return []error{err}
	}
	for _, img := range images {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(img))); err != nil {
			errs = append(errs, fmt.Errorf("%s: image %s does not exist", file, img))
		}
	}
	for _, dest := range links(md) {
		if dest == "" || strings.HasPrefix(dest, "#") || strings.Contains(dest, "://") || strings.HasPrefix(dest, "mailto:") {
			continue
		}
		d, _, _ := strings.Cut(dest, "#")
		target := path.Clean(path.Join(path.Dir(file), d))
		if strings.HasPrefix(target, "../") {
			errs = append(errs, fmt.Errorf("%s: link %s leaves the repository", file, dest))
			continue
		}
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(target))); err != nil {
			errs = append(errs, fmt.Errorf("%s: link %s goes to %s, which does not exist", file, dest, target))
		}
	}
	return errs
}
