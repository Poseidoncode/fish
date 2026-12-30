// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

//go:embed assets
var assets embed.FS

var layout = template.Must(template.New("page").ParseFS(assets, "assets/page.html"))

// markdown renders md, which came from the file src, rewriting its
// links for the site. It returns the HTML and the images it links to.
func markdown(src string, md []byte, bySource map[string]page) ([]byte, []string, error) {
	gm := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)
	doc := gm.Parser().Parse(text.NewReader(md))
	var images []string
	err := ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			addr, asset := resolve(src, string(n.Destination), bySource)
			n.Destination = []byte(addr)
			if asset != "" {
				images = append(images, asset)
			}
		case *ast.Image:
			addr, asset := resolve(src, string(n.Destination), bySource)
			n.Destination = []byte(addr)
			if asset != "" {
				images = append(images, asset)
			}
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		return nil, nil, err
	}
	var buf bytes.Buffer
	if err := gm.Renderer().Render(&buf, md, doc); err != nil {
		return nil, nil, err
	}
	return buf.Bytes(), images, nil
}

// navItem is one entry of the side bar.
type navItem struct {
	Title, Href string
	Current     bool
}

type navSection struct {
	Title string
	Items []navItem
}

// pageData fills assets/page.html.
type pageData struct {
	Lang      string
	Title     string
	Site      string // the site's name in this language
	Base      string // from the page to the site's root, such as "../"
	Nav       []navSection
	Other     string // the same page in the other language
	OtherName string
	Note      string // shown above the text, such as "not translated yet"
	Body      template.HTML
}

// strings of the site's frame, by language.
var frame = map[string]map[string]string{
	"en": {
		"site":         "Fish UI for Gio",
		"other":        "中文",
		"untranslated": "",
		"api-note":     "",
	},
	"zh-TW": {
		"site":         "Fish UI for Gio",
		"other":        "English",
		"untranslated": "這頁還沒有中文版，以下是英文原文。",
		"api-note":     "API 參考來自程式碼裡的英文說明，所以只有英文。",
	},
}

func otherLang(lang string) string {
	if lang == "en" {
		return "zh-TW"
	}
	return "en"
}

// nav builds the side bar of a page in lang, marking current.
func nav(root, lang, current string) []navSection {
	var out []navSection
	for _, s := range sections {
		sec := navSection{Title: s.En}
		if lang == "zh-TW" {
			sec.Title = s.Zh
		}
		for _, p := range pages {
			if p.Section != s.En {
				continue
			}
			sec.Items = append(sec.Items, navItem{Title: navTitle(root, p, lang), Href: p.Slug + ".html", Current: p.Slug == current})
		}
		out = append(out, sec)
	}
	return out
}

// writePage renders one page of the site into out/lang/slug.html.
func writePage(root, out, lang string, p page, title string, body []byte, note string) error {
	d := pageData{
		Lang: lang, Title: title, Site: frame[lang]["site"], Base: "../",
		Nav:   nav(root, lang, p.Slug),
		Other: "../" + otherLang(lang) + "/" + p.Slug + ".html", OtherName: frame[lang]["other"],
		Note: note, Body: template.HTML(body),
	}
	return writeTemplate(filepath.Join(out, lang, p.Slug+".html"), d)
}

func writeTemplate(file string, d pageData) error {
	var buf bytes.Buffer
	if err := layout.ExecuteTemplate(&buf, "page.html", d); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, buf.Bytes(), 0o644)
}

// copyImage copies an image from the repository into the site.
func copyImage(root, out, src string) error {
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(src)))
	if err != nil {
		return fmt.Errorf("image %s: %w", src, err)
	}
	dst := filepath.Join(out, "assets", "img", strings.ReplaceAll(src, "/", "-"))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

func htmlString(b []byte) template.HTML { return template.HTML(b) }

// links returns the destinations of a document's links and images.
func links(md []byte) []string {
	gm := goldmark.New(goldmark.WithExtensions(extension.GFM))
	doc := gm.Parser().Parse(text.NewReader(md))
	var out []string
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch n := n.(type) {
			case *ast.Link:
				out = append(out, string(n.Destination))
			case *ast.Image:
				out = append(out, string(n.Destination))
			}
		}
		return ast.WalkContinue, nil
	})
	return out
}
