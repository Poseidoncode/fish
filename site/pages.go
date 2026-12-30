// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// A page is one Markdown document of the site, in English and, if it
// has one, in Traditional Chinese.
type page struct {
	Slug    string // the file name without .html
	Section string // its group in the side bar
	En, Zh  string // the Markdown files, relative to the root; Zh may be empty
	// Generated pages have no Markdown; build fills them in.
	Generated bool
	// Nav is the title in the side bar, if it should differ from the
	// document's first heading.
	Nav, NavZh string
}

// Sections, in side-bar order, with their Chinese names.
var sections = []struct{ En, Zh string }{
	{"Start", "開始"},
	{"Guides", "指南"},
	{"Cookbook", "範例食譜"},
	{"Moving to Fish", "轉換到 Fish"},
	{"Reference", "參考"},
}

var pages = []page{
	{Slug: "index", Section: "Start", En: "README.md", Zh: "README.zh-TW.md", Nav: "Overview", NavZh: "總覽"},
	{Slug: "quickstart", Section: "Start", En: "docs/quickstart.md", Zh: "docs/quickstart.zh-TW.md"},
	{Slug: "tutorial", Section: "Start", En: "docs/tutorial.md", Zh: "docs/tutorial.zh-TW.md"},
	{Slug: "gallery", Section: "Start", Generated: true, Nav: "Gallery", NavZh: "元件展示"},

	{Slug: "theming", Section: "Guides", En: "docs/guide/theming.md", Zh: "docs/guide/theming.zh-TW.md"},
	{Slug: "i18n", Section: "Guides", En: "docs/i18n.md", Zh: "docs/i18n.zh-TW.md"},
	{Slug: "desktop-integration", Section: "Guides", En: "docs/desktop-integration.md", Zh: "docs/desktop-integration.zh-TW.md"},
	{Slug: "packaging", Section: "Guides", En: "docs/packaging.md", Zh: "docs/packaging.zh-TW.md"},
	{Slug: "testing", Section: "Guides", En: "docs/testing.md", Zh: "docs/testing.zh-TW.md"},
	{Slug: "data", Section: "Guides", En: "docs/data.md", Zh: "docs/data.zh-TW.md"},
	{Slug: "studio", Section: "Guides", En: "docs/studio.md", Zh: "docs/studio.zh-TW.md"},
	{Slug: "documents", Section: "Guides", En: "docs/documents.md", Zh: "docs/documents.zh-TW.md"},
	{Slug: "mobile", Section: "Guides", En: "docs/mobile.md", Zh: "docs/mobile.zh-TW.md"},

	{Slug: "cookbook", Section: "Cookbook", En: "docs/cookbook/README.md", Nav: "All recipes", NavZh: "全部食譜"},
	{Slug: "cookbook-navigation", Section: "Cookbook", En: "docs/cookbook/navigation.md"},
	{Slug: "cookbook-form-validation", Section: "Cookbook", En: "docs/cookbook/form-validation.md"},
	{Slug: "cookbook-large-table", Section: "Cookbook", En: "docs/cookbook/large-table.md"},
	{Slug: "cookbook-live-chart", Section: "Cookbook", En: "docs/cookbook/live-chart.md"},
	{Slug: "cookbook-background-loading", Section: "Cookbook", En: "docs/cookbook/background-loading.md"},
	{Slug: "cookbook-split-layout", Section: "Cookbook", En: "docs/cookbook/split-layout.md"},
	{Slug: "cookbook-alarms", Section: "Cookbook", En: "docs/cookbook/alarms.md"},
	{Slug: "cookbook-theming", Section: "Cookbook", En: "docs/cookbook/theming.md"},
	{Slug: "cookbook-ui-tests", Section: "Cookbook", En: "docs/cookbook/ui-tests.md"},
	{Slug: "cookbook-studio-screen", Section: "Cookbook", En: "docs/cookbook/studio-screen.md"},
	{Slug: "cookbook-notes", Section: "Cookbook", En: "docs/cookbook/notes.md"},
	{Slug: "cookbook-kiosk", Section: "Cookbook", En: "docs/cookbook/kiosk.md"},

	{Slug: "migration", Section: "Moving to Fish", En: "docs/migration.md", Zh: "docs/migration.zh-TW.md"},

	{Slug: "api", Section: "Reference", Generated: true, Nav: "API reference", NavZh: "API 參考"},
	{Slug: "performance", Section: "Reference", Generated: true, Nav: "Performance", NavZh: "效能"},
	{Slug: "data-scenarios", Section: "Reference", En: "docs/bench/data-scenarios.md", Zh: "docs/bench/data-scenarios.zh-TW.md"},
	{Slug: "catalog", Section: "Reference", En: "docs/catalog.md", Zh: "docs/catalog.zh-TW.md"},
	{Slug: "catalog-submit", Section: "Reference", En: "docs/catalog-submit.md", Zh: "docs/catalog-submit.zh-TW.md"},
	{Slug: "lts", Section: "Reference", En: "docs/lts.md", Zh: "docs/lts.zh-TW.md"},
	{Slug: "support-policy", Section: "Reference", En: "docs/support-policy.md", Zh: "docs/support-policy.zh-TW.md"},
	{Slug: "support", Section: "Reference", En: "docs/support.md", Nav: "Platforms and screen readers", NavZh: "平台與螢幕閱讀器"},
	{Slug: "governance", Section: "Reference", En: "docs/governance.md", Zh: "docs/governance.zh-TW.md"},
}

// languages of the site: the folder and the html lang.
var languages = []string{"en", "zh-TW"}

// source returns the Markdown file of p in lang, and whether it is a
// translation (false means the English text stands in).
func (p page) source(lang string) (string, bool) {
	if lang == "zh-TW" && p.Zh != "" {
		return p.Zh, true
	}
	return p.En, lang == "en"
}

// pageBySource maps a Markdown file, relative to the root and with
// forward slashes, to its page.
func pageBySource() map[string]page {
	m := map[string]page{}
	for _, p := range pages {
		if p.En != "" {
			m[p.En] = p
		}
		if p.Zh != "" {
			m[p.Zh] = p
		}
	}
	return m
}

// title returns the text of the document's first level-one heading.
func heading1(md []byte) string {
	for _, l := range bytes.Split(md, []byte("\n")) {
		if s := string(l); strings.HasPrefix(s, "# ") {
			return strings.TrimSpace(s[2:])
		}
	}
	return ""
}

// navTitle is the page's name in the side bar.
func navTitle(root string, p page, lang string) string {
	if lang == "zh-TW" && p.NavZh != "" {
		return p.NavZh
	}
	if p.Nav != "" {
		return p.Nav
	}
	src, _ := p.source(lang)
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(src)))
	if err != nil {
		return p.Slug
	}
	t := heading1(b)
	// "Fish cookbook: Live chart" reads as "Live chart" in the side bar.
	if i := strings.LastIndex(t, ": "); i >= 0 {
		t = t[i+2:]
	}
	return t
}

// repoURL is where links to files that are not pages go.
const repoURL = "https://github.com/Poseidoncode/fish"

// resolve turns a link in the Markdown file src into the site's address
// for it, seen from a page in a language folder. Images are copied into
// the site and their new address returned in asset.
func resolve(src, dest string, bySource map[string]page) (addr, asset string) {
	if dest == "" || strings.HasPrefix(dest, "#") || strings.Contains(dest, "://") || strings.HasPrefix(dest, "mailto:") {
		return dest, ""
	}
	frag := ""
	if i := strings.IndexByte(dest, '#'); i >= 0 {
		dest, frag = dest[:i], dest[i:]
	}
	target := path.Clean(path.Join(path.Dir(src), dest))
	if strings.HasPrefix(target, "../") {
		return repoURL, ""
	}
	if p, ok := bySource[target]; ok {
		return p.Slug + ".html" + frag, ""
	}
	switch strings.ToLower(path.Ext(target)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp":
		name := strings.ReplaceAll(target, "/", "-")
		return "../assets/img/" + name, target
	}
	kind := "blob"
	if path.Ext(target) == "" {
		kind = "tree"
	}
	return repoURL + "/" + kind + "/main/" + target + frag, ""
}
