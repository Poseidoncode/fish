// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"text/template"
	"unicode"
)

//go:embed all:templates
var templateFS embed.FS

// templates describes the starting points of "fish new".
var templates = map[string]struct {
	short, description string
}{
	"monitor":  {"a monitoring console: gauges, a live chart with limits and an alarm list", "A monitoring console with live gauges, a chart with limits and an alarm list."},
	"table":    {"a data table tool: 50,000 searchable, sortable rows, a detail pane and CSV export", "A data tool with a large searchable table, a detail pane and CSV export."},
	"settings": {"a settings window: sections, validated fields, switches, saved to the user's config folder", "A settings window with sections, validated fields and switches."},
}

// project is the data the templates see.
type project struct {
	Name        string // the directory's name, such as "plant-monitor"
	Module      string // the module path
	Title       string // the window title, such as "Plant Monitor"
	AppID       string // a reverse-domain identifier, such as "com.example.plantmonitor"
	Description string
	Template    string
}

func init() {
	names := make([]string, 0, len(templates))
	for n := range templates {
		names = append(names, n)
	}
	sort.Strings(names)
	register(command{name: "new", args: "[flags] <directory>", short: "create a project from a template (" + strings.Join(names, ", ") + ")", run: runNew})
}

func runNew(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("new", "[flags] <directory>", "Create a Fish project in a new directory.", stderr)
	tmpl := fs.String("template", "monitor", "the template: monitor, table or settings")
	module := fs.String("module", "", "the module path; default: the directory's name")
	title := fs.String("title", "", "the window title; default: made from the directory's name")
	id := fs.String("id", "", "the application identifier, in reverse-domain form; default: com.example.<name>")
	local := fs.String("fish", "", "use the Fish checkout in this directory instead of a released Fish (a replace line in go.mod)")
	loaves := fs.String("loaves", os.Getenv("FISH_LOAVES"), "use Loaves from this directory or module@version instead of the version Fish requires (a replace line in go.mod; default $FISH_LOAVES)")
	tidy := fs.Bool("tidy", true, "run \"go mod tidy\" after writing the files")
	list := fs.Bool("list", false, "list the templates and stop")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *list {
		names := make([]string, 0, len(templates))
		for n := range templates {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			fmt.Fprintf(stdout, "%-9s %s\n", n, templates[n].short)
		}
		return nil
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return errUsage
	}
	t, ok := templates[*tmpl]
	if !ok {
		return fmt.Errorf("unknown template %q; \"fish new -list\" lists them", *tmpl)
	}
	dir := fs.Arg(0)
	name := filepath.Base(filepath.Clean(dir))
	if !validName(name) {
		return fmt.Errorf("%q is not a usable project name: use the letters a to z, digits, '-' and '_', starting with a letter (the window title can be anything: -title)", name)
	}
	if reserved[strings.ToLower(cmpOr(*module, name))] {
		return fmt.Errorf("%q is a word the go command reserves; pick another name or set -module", cmpOr(*module, name))
	}
	if *title != "" && strings.ContainsFunc(*title, unicode.IsControl) {
		return fmt.Errorf("the title %q has a line break or another control character", *title)
	}
	if *id != "" && !validID(*id) {
		return fmt.Errorf("%q is not a usable application identifier: use reverse-domain form, such as com.example.app, with parts of letters, digits and '_' that start with a letter", *id)
	}
	entries, err := os.ReadDir(dir)
	if err == nil && len(entries) > 0 {
		return fmt.Errorf("%s exists and is not empty", dir)
	}
	// Don't leave a half-written project behind when something fails.
	created := errors.Is(err, os.ErrNotExist)
	done := false
	defer func() {
		if !done && created {
			os.RemoveAll(dir)
		}
	}()
	p := project{
		Name:        name,
		Module:      cmpOr(*module, name),
		Title:       cmpOr(*title, titleOf(name)),
		AppID:       cmpOr(*id, "com.example."+idPart(name)),
		Description: t.description,
		Template:    *tmpl,
	}
	if err := writeProject(dir, p); err != nil {
		return err
	}
	if err := writeGoMod(dir, p, *local, *loaves); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "icon.png"), defaultIcon(), 0o644); err != nil {
		return err
	}
	if *tidy {
		cmd := exec.Command("go", "mod", "tidy")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off")
		cmd.Stdout, cmd.Stderr = stderr, stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("go mod tidy in %s: %w", dir, err)
		}
	}
	done = true
	fmt.Fprintf(stdout, "Created %s from the %s template.\n\n  cd %s\n  fish run\n\n", dir, *tmpl, dir)
	return nil
}

// writeProject renders the common files and the template's own into dir.
func writeProject(dir string, p project) error {
	for _, root := range []string{"templates/common", "templates/" + p.Template} {
		err := fs.WalkDir(templateFS, root, func(name string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel := strings.TrimPrefix(name, root+"/")
			out := filepath.Join(dir, filepath.FromSlash(outName(rel)))
			data, err := templateFS.ReadFile(name)
			if err != nil {
				return err
			}
			if strings.HasSuffix(rel, ".tmpl") {
				data, err = render(name, data, p)
				if err != nil {
					return err
				}
				if strings.HasSuffix(out, ".go") {
					// Names filled in can change the alignment.
					if data, err = format.Source(data); err != nil {
						return fmt.Errorf("template %s: %w", name, err)
					}
				}
			}
			if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
				return err
			}
			return os.WriteFile(out, data, 0o644)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// outName maps a template file's name to the project's: ".tmpl" goes,
// and a leading "dot-" in any element becomes ".", since the go command
// leaves dot files out of embedded directories it reads with all:
// only, and some tools skip them.
func outName(rel string) string {
	rel = strings.TrimSuffix(rel, ".tmpl")
	parts := strings.Split(rel, "/")
	for i, s := range parts {
		if strings.HasPrefix(s, "dot-") {
			parts[i] = "." + strings.TrimPrefix(s, "dot-")
		}
	}
	return path.Join(parts...)
}

func render(name string, data []byte, p project) ([]byte, error) {
	t, err := template.New(name).Delims("[[", "]]").Option("missingkey=error").Funcs(template.FuncMap{
		// gostr and json write a string's contents inside the quotes of
		// a Go string and of a JSON string.
		"gostr": func(s string) string { q := strconv.Quote(s); return q[1 : len(q)-1] },
		"json": func(s string) (string, error) {
			var b bytes.Buffer
			enc := json.NewEncoder(&b)
			enc.SetEscapeHTML(false)
			if err := enc.Encode(s); err != nil {
				return "", err
			}
			q := strings.TrimSpace(b.String())
			return q[1 : len(q)-1], nil
		},
	}).Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("template %s: %w", name, err)
	}
	var b bytes.Buffer
	if err := t.Execute(&b, p); err != nil {
		return nil, fmt.Errorf("template %s: %w", name, err)
	}
	return b.Bytes(), nil
}

// writeGoMod writes go.mod. With local set, Fish comes from that
// checkout; its charts module too, if charts has a go.mod of its own
// there (after the release split, ADR-003). loaves, if set, replaces
// the Loaves module.
func writeGoMod(dir string, p project, local, loaves string) error {
	var b strings.Builder
	fmt.Fprintf(&b, "module %s\n\ngo 1.25.0\n\nrequire (\n\tgithub.com/Poseidoncode/fish %s\n\tgithub.com/Poseidoncode/fish/fishapp %s\n)\n", p.Module, fishVersion, fishappVersion)
	if local != "" {
		abs, err := filepath.Abs(local)
		if err != nil {
			return err
		}
		if _, err := os.Stat(filepath.Join(abs, "fish", "theme.go")); err != nil {
			return fmt.Errorf("-fish %s: not a Fish checkout (no fish/theme.go)", local)
		}
		fmt.Fprintf(&b, "\nreplace github.com/Poseidoncode/fish => %s\n", filepath.ToSlash(abs))
		if _, err := os.Stat(filepath.Join(abs, "fishapp", "go.mod")); err == nil {
			fmt.Fprintf(&b, "\nreplace github.com/Poseidoncode/fish/fishapp => %s\n", filepath.ToSlash(filepath.Join(abs, "fishapp")))
		}
		if _, err := os.Stat(filepath.Join(abs, "charts", "go.mod")); err == nil {
			fmt.Fprintf(&b, "\nrequire github.com/Poseidoncode/fish/charts v0.0.0\n\nreplace github.com/Poseidoncode/fish/charts => %s\n", filepath.ToSlash(filepath.Join(abs, "charts")))
		}
	}
	if loaves != "" {
		target := loaves
		if mod, ver, ok := strings.Cut(loaves, "@"); ok {
			target = mod + " " + ver
		} else if abs, err := filepath.Abs(loaves); err == nil {
			target = filepath.ToSlash(abs)
		}
		fmt.Fprintf(&b, "\nreplace github.com/Poseidoncode/loaves => %s\n", target)
	}
	return os.WriteFile(filepath.Join(dir, "go.mod"), []byte(b.String()), 0o644)
}

// reserved are names the go command gives a meaning of its own, so
// they can't be module paths.
var reserved = map[string]bool{"std": true, "cmd": true, "all": true, "tool": true, "work": true, "main": true}

var nameRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

func validName(s string) bool { return nameRE.MatchString(s) }

// idRE matches a reverse-domain identifier of two or more parts.
var idRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)

func validID(s string) bool { return idRE.MatchString(s) }

// titleOf turns "plant-monitor" into "Plant Monitor".
func titleOf(name string) string {
	words := strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' })
	for i, w := range words {
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

// idPart turns "plant-monitor" into "plantmonitor", for identifiers.
func idPart(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func cmpOr(s, def string) string {
	if s != "" {
		return s
	}
	return def
}
