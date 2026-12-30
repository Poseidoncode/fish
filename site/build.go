// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// build writes the whole site into out.
func buildSite(root, out string, gallery bool, bench []string) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	absOut, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if rel, err := filepath.Rel(absOut, absRoot); err == nil && !strings.HasPrefix(rel, "..") {
		return fmt.Errorf("-out %s holds the repository; pick a folder of its own", out)
	}
	if err := os.RemoveAll(absOut); err != nil {
		return err
	}
	bySource := pageBySource()
	// The gallery page shows the overview screenshot.
	images := map[string]bool{"docs/screenshots/overview-light.png": true}

	var pkgs []*apiPackage
	for _, dir := range libraries {
		a, err := loadAPI(absRoot, dir)
		if err != nil {
			return fmt.Errorf("API of %s: %w", dir, err)
		}
		pkgs = append(pkgs, a)
	}
	benchFiles, err := loadBench(append([]string{filepath.Join(absRoot, "bench", "results")}, bench...))
	if err != nil {
		return err
	}

	for _, lang := range languages {
		for _, p := range pages {
			var body []byte
			title := navTitle(absRoot, p, lang)
			note := ""
			switch p.Slug {
			case "api":
				body = apiIndex(pkgs, lang)
				note = frame[lang]["api-note"]
			case "performance":
				body = perfPage(benchFiles, lang)
			case "gallery":
				body = galleryPage(lang, gallery)
			default:
				src, translated := p.source(lang)
				md, err := os.ReadFile(filepath.Join(absRoot, filepath.FromSlash(src)))
				if err != nil {
					return err
				}
				var imgs []string
				body, imgs, err = markdown(src, md, bySource)
				if err != nil {
					return fmt.Errorf("%s: %w", src, err)
				}
				for _, i := range imgs {
					images[i] = true
				}
				if t := heading1(md); t != "" {
					title = t
				}
				if !translated {
					note = frame[lang]["untranslated"]
				}
			}
			if err := writePage(absRoot, absOut, lang, p, title, body, note); err != nil {
				return err
			}
		}
		for _, a := range pkgs {
			p := page{Slug: strings.TrimSuffix(apiFile(a.Dir), ".html")}
			// The reference pages are under api in the side bar.
			d := pageData{
				Lang: lang, Title: a.Doc.ImportPath, Site: frame[lang]["site"], Base: "../",
				Nav:   nav(absRoot, lang, "api"),
				Other: "../" + otherLang(lang) + "/" + p.Slug + ".html", OtherName: frame[lang]["other"],
				Note: frame[lang]["api-note"], Body: htmlString(a.page()),
			}
			if err := writeTemplate(filepath.Join(absOut, lang, p.Slug+".html"), d); err != nil {
				return err
			}
		}
	}
	for img := range images {
		if err := copyImage(absRoot, absOut, img); err != nil {
			return err
		}
	}
	css, err := assets.ReadFile("assets/style.css")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(absOut, "assets", "style.css"), css, 0o644); err != nil {
		return err
	}
	index, _ := assets.ReadFile("assets/index.html")
	if err := os.WriteFile(filepath.Join(absOut, "index.html"), index, 0o644); err != nil {
		return err
	}
	// GitHub Pages would otherwise run Jekyll over the site.
	if err := os.WriteFile(filepath.Join(absOut, ".nojekyll"), nil, 0o644); err != nil {
		return err
	}
	if gallery {
		if err := buildGallery(absRoot, filepath.Join(absOut, "gallery")); err != nil {
			return err
		}
	}
	return nil
}

// buildGallery builds cmd/gallery for the browser into dir.
func buildGallery(root, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", filepath.Join(dir, "main.wasm"), "./cmd/gallery")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("building the gallery for the browser: %w", err)
	}
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return fmt.Errorf("go env GOROOT: %w", err)
	}
	goroot := strings.TrimSpace(string(out))
	var js []byte
	for _, p := range []string{"lib/wasm/wasm_exec.js", "misc/wasm/wasm_exec.js"} {
		if js, err = os.ReadFile(filepath.Join(goroot, p)); err == nil {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("wasm_exec.js: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "wasm_exec.js"), js, 0o644); err != nil {
		return err
	}
	page, _ := assets.ReadFile("assets/gallery.html")
	return os.WriteFile(filepath.Join(dir, "index.html"), page, 0o644)
}

// galleryPage introduces the gallery and opens it.
func galleryPage(lang string, built bool) []byte {
	if lang == "zh-TW" {
		s := `<h1>元件展示</h1>
<p>元件展示是 Fish 每個元件的互動導覽：表單、表格、圖表、對話框、主題，以及五種語言（包括由右到左的阿拉伯文）。</p>
`
		if built {
			s += `<p><a href="../gallery/index.html">在瀏覽器裡開啟元件展示</a>（WebAssembly，約 19 MB，需要支援 WebGL 的瀏覽器）。網址後面加上 <code>?lang=ja</code> 或 <code>?dark=1</code> 可以換語言或深色主題。瀏覽器版還不會載入中文、日文與阿拉伯文的字型，這些文字要在桌面版才看得到。</p>
`
		}
		s += `<p>在自己的電腦上執行：</p>
<pre><code>go run github.com/Poseidoncode/fish/cmd/gallery@latest -lang zh-TW
</code></pre>
<p><img src="../assets/img/docs-screenshots-overview-light.png" alt="元件展示的總覽頁"></p>
`
		return []byte(s)
	}
	s := `<h1>Gallery</h1>
<p>The gallery is an interactive tour of every Fish component: forms, tables, charts, dialogs, theming, and five languages, Arabic right to left among them.</p>
`
	if built {
		s += `<p><a href="../gallery/index.html">Open the gallery in your browser</a> (WebAssembly, about 19 MB, needs a browser with WebGL). Add <code>?lang=de</code> or <code>?dark=1</code> to the address for another language or the dark theme. The browser version doesn't load fonts for Chinese, Japanese and Arabic yet; the desktop version shows them.</p>
`
	}
	s += `<p>On your own computer:</p>
<pre><code>go run github.com/Poseidoncode/fish/cmd/gallery@latest
</code></pre>
<p><img src="../assets/img/docs-screenshots-overview-light.png" alt="The gallery's overview page"></p>
`
	return []byte(s)
}
