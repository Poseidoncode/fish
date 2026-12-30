// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Poseidoncode/fish/cmd/fish/internal/po"
)

func init() {
	register(command{name: "i18n", args: "extract|update|new|check [flags]", short: "collect the words to translate into locales/messages.pot, merge them into the PO files, start a language, check translations", run: runI18n})
}

func runI18n(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "help" {
		fmt.Fprint(stderr, `Usage: fish i18n <command> [flags]

  extract   collect the words passed to T, Tf, C, N, CN and Mark into
            locales/messages.pot
  update    extract, then merge messages.pot into every locales/*.po
  new LANG  start locales/LANG.po from messages.pot, such as "fish i18n new ja"
  check     count what each language translates and find broken
            translations, such as a dropped verb; exits with 1 on errors

Run "fish i18n <command> -h" for its flags. See docs/i18n.md.
`)
		if len(args) == 0 {
			return errUsage
		}
		return nil
	}
	switch args[0] {
	case "extract":
		return i18nExtract(args[1:], stdout, stderr)
	case "update":
		return i18nUpdate(args[1:], stdout, stderr)
	case "new":
		return i18nNew(args[1:], stdout, stderr)
	case "check":
		return i18nCheck(args[1:], stdout, stderr)
	}
	fmt.Fprintf(stderr, "fish i18n: unknown command %q\n", args[0])
	return errUsage
}

// i18nFuncs says which call arguments hold what: the methods of
// i18n.Bundle and the Mark function, by name.
var i18nFuncs = map[string][]string{
	"T":    {"msg"},
	"Tf":   {"msg"},
	"C":    {"ctx", "msg"},
	"N":    {"msg", "plural"},
	"CN":   {"ctx", "msg", "plural"},
	"Mark": {"msg"},
}

func i18nFlags(name, args, short string, stderr io.Writer) (*flag.FlagSet, *string) {
	fs := newFlags("i18n "+name, args, short, stderr)
	dir := fs.String("dir", "locales", "the folder of the PO files")
	return fs, dir
}

func i18nExtract(args []string, stdout, stderr io.Writer) error {
	fs, dir := i18nFlags("extract", "[-dir locales] [-o file] [-funcs T,Tf,...] [folder ...]", "collect the words to translate from the Go files under the folders (default .) into a PO template", stderr)
	out := fs.String("o", "", "the template to write (default <dir>/messages.pot; - for standard output)")
	funcs := fs.String("funcs", "", "more functions or methods to read, as name:args with args from msg, plural and ctx, such as tr:msg,Plural:msg:plural")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := addFuncs(*funcs); err != nil {
		return err
	}
	roots := fs.Args()
	if len(roots) == 0 {
		roots = []string{"."}
	}
	pot, warnings, err := extract(roots)
	if err != nil {
		return err
	}
	for _, w := range warnings {
		fmt.Fprintln(stderr, "warning:", w)
	}
	path := *out
	if path == "" {
		path = filepath.Join(*dir, "messages.pot")
	}
	var b bytes.Buffer
	pot.WriteTo(&b)
	if path == "-" {
		_, err := stdout.Write(b.Bytes())
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s: %d messages\n", path, len(pot.Messages))
	return nil
}

func addFuncs(spec string) error {
	for _, f := range strings.Split(spec, ",") {
		if f = strings.TrimSpace(f); f == "" {
			continue
		}
		parts := strings.Split(f, ":")
		if len(parts) < 2 {
			return fmt.Errorf("-funcs: %q needs name:args", f)
		}
		for _, a := range parts[1:] {
			if a != "msg" && a != "plural" && a != "ctx" && a != "_" {
				return fmt.Errorf("-funcs: %q: argument %q is not msg, plural, ctx or _", f, a)
			}
		}
		i18nFuncs[parts[0]] = parts[1:]
	}
	return nil
}

// extract reads the Go files under roots and returns a template.
func extract(roots []string) (*po.File, []string, error) {
	pot := &po.File{HeaderComments: []string{"Words to translate, collected by \"fish i18n extract\"."}}
	pot.SetHeader("Project-Id-Version", projectName(roots[0]))
	pot.SetHeader("MIME-Version", "1.0")
	pot.SetHeader("Content-Type", "text/plain; charset=UTF-8")
	pot.SetHeader("Content-Transfer-Encoding", "8bit")
	byKey := map[string]*po.Message{}
	var warnings []string
	fset := token.NewFileSet()
	for _, root := range roots {
		root = strings.TrimSuffix(root, "/...")
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			name := d.Name()
			if d.IsDir() {
				if path != root && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" || name == "vendor" || name == "node_modules") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if err != nil {
				return err
			}
			rel := refPath(root, path)
			warnings = append(warnings, extractFile(fset, f, rel, pot, byKey)...)
			return nil
		})
		if err != nil {
			return nil, nil, err
		}
	}
	return pot, warnings, nil
}

func extractFile(fset *token.FileSet, f *ast.File, rel string, pot *po.File, byKey map[string]*po.Message) []string {
	var warnings []string
	// Comments that start with "TRANSLATORS:" go to the translators, from
	// the line just above a call or the same line.
	notes := map[int]string{}
	for _, cg := range f.Comments {
		text := strings.TrimSpace(cg.Text())
		if i := strings.Index(text, "TRANSLATORS:"); i >= 0 {
			notes[fset.Position(cg.End()).Line] = strings.Join(strings.Fields(text[i:]), " ")
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		var name string
		switch fun := call.Fun.(type) {
		case *ast.SelectorExpr:
			name = fun.Sel.Name
		case *ast.Ident:
			name = fun.Name
		default:
			return true
		}
		roles, ok := i18nFuncs[name]
		if !ok || len(call.Args) < len(roles) {
			return true
		}
		pos := fset.Position(call.Pos())
		m := &po.Message{}
		for i, role := range roles {
			if role == "_" {
				continue
			}
			s, ok := literal(call.Args[i])
			if !ok {
				// Only a string literal can be collected. T(name) with a
				// variable is normal (the words were marked elsewhere),
				// so only say so for the context and plural.
				if role != "msg" {
					warnings = append(warnings, fmt.Sprintf("%s:%d: %s's %s is not a string literal", rel, pos.Line, name, role))
				}
				return true
			}
			switch role {
			case "msg":
				m.ID = s
			case "plural":
				m.Plural = s
			case "ctx":
				m.Context = s
			}
		}
		if m.ID == "" {
			return true
		}
		ref := fmt.Sprintf("%s:%d", rel, pos.Line)
		k := m.Context + "\x04" + m.ID
		if old, ok := byKey[k]; ok {
			old.References = append(old.References, ref)
			if old.Plural == "" && m.Plural != "" {
				old.Plural = m.Plural
			}
			m = old
		} else {
			byKey[k] = m
			m.References = []string{ref}
			pot.Messages = append(pot.Messages, m)
		}
		if note, ok := notes[pos.Line-1]; ok && !slices.Contains(m.Extracted, note) {
			m.Extracted = append(m.Extracted, note)
		} else if note, ok := notes[pos.Line]; ok && !slices.Contains(m.Extracted, note) {
			m.Extracted = append(m.Extracted, note)
		}
		if (verbs(m.ID) > 0 || verbs(m.Plural) > 0 || m.Plural != "") && !m.HasFlag("go-format") {
			m.Flags = append(m.Flags, "go-format")
		}
		return true
	})
	return warnings
}

// refPath names a file in references: relative to the current folder
// when it is inside it, else relative to the folder searched.
func refPath(root, path string) string {
	if wd, err := os.Getwd(); err == nil {
		if abs, err := filepath.Abs(path); err == nil {
			if r, err := filepath.Rel(wd, abs); err == nil && !strings.HasPrefix(r, "..") {
				return filepath.ToSlash(r)
			}
		}
	}
	if r, err := filepath.Rel(root, path); err == nil {
		return filepath.ToSlash(r)
	}
	return filepath.ToSlash(path)
}

// literal returns the value of a string literal or of literals joined
// with +.
func literal(e ast.Expr) (string, bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(e.Value)
		return s, err == nil
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}
		a, ok1 := literal(e.X)
		b, ok2 := literal(e.Y)
		return a + b, ok1 && ok2
	case *ast.ParenExpr:
		return literal(e.X)
	}
	return "", false
}

// projectName returns the name in fish.json, or the folder's name.
func projectName(dir string) string {
	if cfg, err := loadConfig(dir); err == nil && cfg.Name != "" {
		return cfg.Name
	}
	abs, _ := filepath.Abs(dir)
	return filepath.Base(abs)
}

func readPO(path string) (*po.File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := po.ParsePO(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

func writePO(path string, f *po.File) error {
	var b bytes.Buffer
	f.WriteTo(&b)
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func poFiles(dir string) ([]string, error) {
	m, err := filepath.Glob(filepath.Join(dir, "*.po"))
	sort.Strings(m)
	return m, err
}

func langOf(path string, f *po.File) string {
	if l := f.Header("Language"); l != "" {
		return l
	}
	return strings.TrimSuffix(filepath.Base(path), ".po")
}

func i18nUpdate(args []string, stdout, stderr io.Writer) error {
	fs, dir := i18nFlags("update", "[-dir locales] [folder ...]", "extract the words, then merge them into every PO file: new words are added untranslated and words no longer used are kept as obsolete", stderr)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := i18nExtract(append([]string{"-dir", *dir}, fs.Args()...), stdout, stderr); err != nil {
		return err
	}
	pot, err := readPO(filepath.Join(*dir, "messages.pot"))
	if err != nil {
		return err
	}
	files, err := poFiles(*dir)
	if err != nil {
		return err
	}
	for _, path := range files {
		f, err := readPO(path)
		if err != nil {
			return err
		}
		_, n := po.PluralForms(langOf(path, f))
		if h := f.Header("Plural-Forms"); h != "" {
			n = npluralsOf(h, n)
		}
		merged := po.Merge(f, pot, n)
		if err := writePO(path, merged); err != nil {
			return err
		}
		s := stats(merged)
		fmt.Fprintf(stdout, "%s: %d translated, %d fuzzy, %d untranslated\n", path, s.translated, s.fuzzy, s.untranslated)
	}
	return nil
}

func npluralsOf(header string, def int) int {
	if i := strings.Index(header, "nplurals="); i >= 0 {
		rest := header[i+len("nplurals="):]
		if j := strings.IndexByte(rest, ';'); j > 0 {
			if n, err := strconv.Atoi(strings.TrimSpace(rest[:j])); err == nil {
				return n
			}
		}
	}
	return def
}

func i18nNew(args []string, stdout, stderr io.Writer) error {
	fs, dir := i18nFlags("new", "[-dir locales] LANG", "start a translation for LANG, a language tag such as ja, de or pt-BR, from messages.pot", stderr)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return errUsage
	}
	lang := strings.ReplaceAll(fs.Arg(0), "_", "-")
	if lang == "" || strings.ContainsAny(lang, `/\. `) {
		return fmt.Errorf("%q is not a language tag", fs.Arg(0))
	}
	path := filepath.Join(*dir, lang+".po")
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s exists; \"fish i18n update\" keeps it up to date", path)
	}
	pot, err := readPO(filepath.Join(*dir, "messages.pot"))
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("no %s yet; run \"fish i18n extract\" first", filepath.Join(*dir, "messages.pot"))
	} else if err != nil {
		return err
	}
	header, n := po.PluralForms(lang)
	f := &po.File{HeaderComments: []string{"Translation into " + lang + "."}}
	f.SetHeader("Project-Id-Version", pot.Header("Project-Id-Version"))
	f.SetHeader("Language", lang)
	f.SetHeader("MIME-Version", "1.0")
	f.SetHeader("Content-Type", "text/plain; charset=UTF-8")
	f.SetHeader("Content-Transfer-Encoding", "8bit")
	f.SetHeader("Plural-Forms", header)
	f = po.Merge(f, pot, n)
	if err := writePO(path, f); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s: %d messages to translate (%d plural forms)\n", path, len(f.Messages), n)
	return nil
}

type poStats struct{ translated, fuzzy, untranslated int }

func stats(f *po.File) poStats {
	var s poStats
	for _, m := range f.Messages {
		switch {
		case m.Obsolete:
		case m.Fuzzy():
			s.fuzzy++
		case m.Translated():
			s.translated++
		default:
			s.untranslated++
		}
	}
	return s
}

func i18nCheck(args []string, stdout, stderr io.Writer) error {
	fs, dir := i18nFlags("check", "[-dir locales] [-strict]", "count what each language translates and report translations that would break: a dropped or changed % verb, or a wrong number of plural forms", stderr)
	strict := fs.Bool("strict", false, "also fail when a message is untranslated or fuzzy")
	if err := fs.Parse(args); err != nil {
		return err
	}
	files, err := poFiles(*dir)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no PO files in %s", *dir)
	}
	var pot *po.File
	if p, err := readPO(filepath.Join(*dir, "messages.pot")); err == nil {
		pot = p
	}
	problems := 0
	for _, path := range files {
		f, err := readPO(path)
		if err != nil {
			return err
		}
		lang := langOf(path, f)
		_, n := po.PluralForms(lang)
		if h := f.Header("Plural-Forms"); h != "" {
			n = npluralsOf(h, n)
		}
		s := stats(f)
		missing := 0
		if pot != nil {
			// A set of the file's messages: Lookup searches them all, once
			// for each message of the template.
			have := make(map[[2]string]bool, len(f.Messages))
			for _, m := range f.Messages {
				if !m.Obsolete {
					have[[2]string{m.Context, m.ID}] = true
				}
			}
			for _, m := range pot.Messages {
				if !have[[2]string{m.Context, m.ID}] {
					missing++
				}
			}
		}
		line := fmt.Sprintf("%s (%s): %d translated, %d fuzzy, %d untranslated", path, lang, s.translated, s.fuzzy, s.untranslated)
		if missing > 0 {
			line += fmt.Sprintf(", %d not in the file (run fish i18n update)", missing)
		}
		fmt.Fprintln(stdout, line)
		for _, m := range f.Messages {
			if m.Obsolete || !m.Translated() {
				continue
			}
			where := strings.Join(m.References, " ")
			if where == "" {
				where = strconv.Quote(m.ID)
			}
			if m.Plural != "" && len(m.Str) != n {
				fmt.Fprintf(stdout, "  %s: %d plural forms, the language has %d\n", where, len(m.Str), n)
				problems++
			}
			if !m.HasFlag("go-format") {
				continue
			}
			for i, s := range m.Str {
				src := m.ID
				if m.Plural != "" && i > 0 {
					src = m.Plural
				}
				if msg := verbMismatch(src, s, m.Plural != ""); msg != "" {
					fmt.Fprintf(stdout, "  %s: %s in %q\n", where, msg, s)
					problems++
				}
			}
		}
		if *strict && (s.fuzzy > 0 || s.untranslated > 0 || missing > 0) {
			problems++
		}
	}
	if problems > 0 {
		return fmt.Errorf("%d problems", problems)
	}
	return nil
}

// verbs counts the % verbs of a format, ignoring %%.
func verbs(s string) int { return len(verbList(s)) }

// verbList returns the verb letters of a format in argument order,
// honoring explicit indexes such as %[2]s.
func verbList(s string) map[int]byte {
	out := map[int]byte{}
	next := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			continue
		}
		i++
		if i < len(s) && s[i] == '%' {
			continue
		}
		// The space flag is left out: "92% of" is prose, not a verb.
		for i < len(s) && strings.IndexByte("+-#0123456789.*[]", s[i]) >= 0 {
			if s[i] == '[' {
				if j := strings.IndexByte(s[i:], ']'); j > 0 {
					if idx, err := strconv.Atoi(s[i+1 : i+j]); err == nil {
						next = idx - 1
					}
					i += j
				}
			}
			i++
		}
		if i < len(s) && strings.IndexByte("vTtbcdoOqxXUeEfFgGsp", s[i]) >= 0 {
			out[next] = s[i]
			next++
		}
	}
	return out
}

// verbMismatch reports a translation whose verbs would format the
// arguments wrongly. A plural form may drop the count (the first
// argument), as in "one file".
func verbMismatch(src, tr string, plural bool) string {
	a, b := verbList(src), verbList(tr)
	for i, v := range b {
		w, ok := a[i]
		if !ok {
			return fmt.Sprintf("argument %d is not in the source", i+1)
		}
		if w != v {
			return fmt.Sprintf("%%%c for argument %d, the source has %%%c", v, i+1, w)
		}
	}
	for i := range a {
		if _, ok := b[i]; !ok && !(plural && i == 0) {
			return fmt.Sprintf("argument %d is missing", i+1)
		}
	}
	return ""
}
