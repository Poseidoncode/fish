// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// The component catalog (plan M13) lists modules that work with Fish.
// Its entries are in catalog/components.json; `go run ./site catalog`
// writes docs/catalog.md and docs/catalog.zh-TW.md from them, and
// `go run ./site check` checks the entries and that the pages are up
// to date.

type catalogFile struct {
	Components []component `json:"components"`
}

type component struct {
	Name       string          `json:"name"`
	Module     string          `json:"module"`
	Summary    string          `json:"summary"`
	SummaryZh  string          `json:"summaryZh"`
	Category   string          `json:"category"`
	License    string          `json:"license"`
	Maintainer string          `json:"maintainer"`
	Repo       string          `json:"repo"`
	Docs       string          `json:"docs"`
	Platforms  []string        `json:"platforms"`
	Status     string          `json:"status"`
	Checks     componentChecks `json:"checks"`
}

// componentChecks are what the module's own tests cover, as the plan's
// component criteria ask (M11): tests, tests driven with fishtest,
// screen reader names, and a steady frame without allocations.
type componentChecks struct {
	Tests        bool `json:"tests"`
	Fishtest     bool `json:"fishtest"`
	ScreenReader bool `json:"screenReader"`
	SteadyFrame  bool `json:"steadyFrame"`
}

var (
	catalogCategories = []struct{ En, Zh string }{
		{"Charts", "圖表"},
		{"Controls", "元件"},
		{"Data", "資料"},
		{"Graphics", "繪圖"},
		{"Media", "多媒體"},
		{"Platform", "平台"},
		{"Tools", "工具"},
	}
	catalogPlatforms = []string{"linux", "windows", "macos", "android", "ios", "web"}
	platformNames    = map[string]string{"linux": "Linux", "windows": "Windows", "macos": "macOS", "android": "Android", "ios": "iOS", "web": "Web"}
	// Licenses approved by the OSI that Go modules commonly use; others
	// can be added after a look at what they ask of programs.
	catalogLicenses = []string{"Apache-2.0", "BSD-2-Clause", "BSD-3-Clause", "ISC", "MIT", "MPL-2.0", "Unlicense", "Zlib"}
	catalogStatuses = map[string][2]string{
		"stable":       {"Stable", "穩定"},
		"experimental": {"Experimental", "實驗性"},
	}
	catalogModulePath = regexp.MustCompile(`^[a-z0-9.-]+\.[a-z]{2,}(/[A-Za-z0-9._~-]+)+$`)
)

// loadCatalog reads and checks the catalog.
func loadCatalog(root string) ([]component, error) {
	data, err := os.ReadFile(filepath.Join(root, "catalog", "components.json"))
	if err != nil {
		return nil, err
	}
	var f catalogFile
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("catalog/components.json: %w", err)
	}
	var errs []error
	bad := func(c component, format string, args ...any) {
		errs = append(errs, fmt.Errorf("catalog/components.json: %s: %s", cmpOr(c.Name, c.Module, "an entry"), fmt.Sprintf(format, args...)))
	}
	seen := map[string]bool{}
	for i, c := range f.Components {
		if c.Name == "" || c.Module == "" || c.Summary == "" || c.Maintainer == "" || c.Repo == "" {
			bad(c, "name, module, summary, maintainer and repo are required")
		}
		if i > 0 && strings.ToLower(f.Components[i-1].Name) >= strings.ToLower(c.Name) {
			bad(c, "entries must be sorted by name, and names unique")
		}
		if seen[c.Module] {
			bad(c, "module listed twice")
		}
		seen[c.Module] = true
		if !catalogModulePath.MatchString(c.Module) {
			bad(c, "%q is not a module path", c.Module)
		}
		if n := utf8.RuneCountInString(c.Summary); n > 160 {
			bad(c, "the summary has %d characters; keep it under 160", n)
		}
		if n := utf8.RuneCountInString(c.SummaryZh); n > 80 {
			bad(c, "the Chinese summary has %d characters; keep it under 80", n)
		}
		if !slices.ContainsFunc(catalogCategories, func(k struct{ En, Zh string }) bool { return k.En == c.Category }) {
			bad(c, "category %q is not one of the catalog's", c.Category)
		}
		if !slices.Contains(catalogLicenses, c.License) {
			bad(c, "license %q is not one the catalog takes (%s)", c.License, strings.Join(catalogLicenses, ", "))
		}
		if _, ok := catalogStatuses[c.Status]; !ok {
			bad(c, "status %q is not stable or experimental", c.Status)
		}
		for _, u := range []string{c.Repo, c.Docs} {
			if u == "" {
				continue
			}
			if p, err := url.Parse(u); err != nil || p.Scheme != "https" || p.Host == "" {
				bad(c, "%q is not an https address", u)
			}
		}
		if len(c.Platforms) == 0 {
			bad(c, "no platforms")
		}
		for _, p := range c.Platforms {
			if !slices.Contains(catalogPlatforms, p) {
				bad(c, "platform %q is not one of %s", p, strings.Join(catalogPlatforms, ", "))
			}
		}
		if !c.Checks.Tests {
			bad(c, "the catalog lists only modules with tests")
		}
	}
	return f.Components, errors.Join(errs...)
}

func cmpOr(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}

// catalogPage returns the Markdown of the catalog page in lang.
func catalogPage(cs []component, lang string) []byte {
	zh := lang == "zh-TW"
	var b bytes.Buffer
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	w("<!-- Generated by go run ./site catalog from catalog/components.json; do not edit. -->\n\n")
	if zh {
		w("# 元件目錄\n\n")
		w("可以和 Fish 一起用的模組。每一項都有測試；下表也列出它的測試還涵蓋什麼。要加入你的模組，請照[加入目錄](catalog-submit.zh-TW.md)的說明。[English](catalog.md)\n\n")
	} else {
		w("# Component catalog\n\n")
		w("Modules that work with Fish. Each has tests; the table says what else its tests cover. To add yours, see [Adding a module](catalog-submit.md). [中文版](catalog.zh-TW.md)\n\n")
	}
	for _, k := range catalogCategories {
		var in []component
		for _, c := range cs {
			if c.Category == k.En {
				in = append(in, c)
			}
		}
		if len(in) == 0 {
			continue
		}
		if zh {
			w("## %s\n\n| 模組 | 說明 | 平台 | 狀態 | 測試涵蓋 | 授權 | 維護者 |\n| --- | --- | --- | --- | --- | --- | --- |\n", k.Zh)
		} else {
			w("## %s\n\n| Module | What it does | Platforms | Status | Tests cover | License | Maintainer |\n| --- | --- | --- | --- | --- | --- | --- |\n", k.En)
		}
		for _, c := range in {
			summary := c.Summary
			if zh && c.SummaryZh != "" {
				summary = c.SummaryZh
			}
			var plats []string
			for _, p := range catalogPlatforms {
				if slices.Contains(c.Platforms, p) {
					plats = append(plats, platformNames[p])
				}
			}
			st := catalogStatuses[c.Status][0]
			if zh {
				st = catalogStatuses[c.Status][1]
			}
			var checks []string
			for _, ck := range []struct {
				on     bool
				en, zh string
			}{
				{c.Checks.Fishtest, "fishtest", "fishtest"},
				{c.Checks.ScreenReader, "screen reader names", "螢幕閱讀器名稱"},
				{c.Checks.SteadyFrame, "no allocations per frame", "每個畫面零配置"},
			} {
				if ck.on {
					checks = append(checks, map[bool]string{false: ck.en, true: ck.zh}[zh])
				}
			}
			cover := strings.Join(checks, ", ")
			if cover == "" {
				cover = map[bool]string{false: "tests only", true: "只有一般測試"}[zh]
			}
			name := fmt.Sprintf("[%s](%s)", c.Name, c.Repo)
			if c.Docs != "" {
				name += fmt.Sprintf(" ([%s](%s))", map[bool]string{false: "docs", true: "文件"}[zh], c.Docs)
			}
			w("| %s<br>`%s` | %s | %s | %s | %s | %s | %s |\n", name, c.Module, escapeCell(summary), strings.Join(plats, ", "), st, cover, c.License, escapeCell(c.Maintainer))
		}
		w("\n")
	}
	return append(bytes.TrimRight(b.Bytes(), "\n"), '\n')
}

func escapeCell(s string) string { return strings.ReplaceAll(s, "|", `\|`) }

// writeCatalog writes the catalog pages.
func writeCatalog(root string) error {
	cs, err := loadCatalog(root)
	if err != nil {
		return err
	}
	for _, lang := range languages {
		if err := os.WriteFile(filepath.Join(root, catalogFileOf(lang)), catalogPage(cs, lang), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func catalogFileOf(lang string) string {
	if lang == "zh-TW" {
		return filepath.Join("docs", "catalog.zh-TW.md")
	}
	return filepath.Join("docs", "catalog.md")
}

// checkCatalog checks the entries and that the pages match them.
func checkCatalog(root string) error {
	cs, err := loadCatalog(root)
	if err != nil {
		return err
	}
	for _, lang := range languages {
		have, err := os.ReadFile(filepath.Join(root, catalogFileOf(lang)))
		if err != nil {
			return err
		}
		if !bytes.Equal(have, catalogPage(cs, lang)) {
			return fmt.Errorf("%s is not up to date with catalog/components.json; run go run ./site catalog", catalogFileOf(lang))
		}
	}
	return nil
}
