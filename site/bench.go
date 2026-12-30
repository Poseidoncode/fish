// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// benchFile is one results file, as bench/run.sh and the CI write them.
type benchFile struct {
	Name    string   // the file name without .txt, such as "v1.4-monitoring"
	Header  []string // its comment lines and the cpu line
	Results []benchResult
	Units   []string // every unit in the file, in order of first use
	GPU     bool     // drawn with a GPU backend (software or real)
	Real    bool     // a real GPU, not Mesa llvmpipe or another software one
	// Raw is the file's text, shown as it is when it holds no
	// go test benchmark lines, such as canvasbench's tables or a
	// benchstat comparison.
	Raw string
}

// benchResult is one benchmark, with the median of its runs per unit.
type benchResult struct {
	Name    string
	Pkg     string
	Metrics map[string]float64
}

var benchLine = regexp.MustCompile(`^(Benchmark\S+?)(?:-\d+)?\s+\d+\s+(.+)$`)

// parseBench reads a results file.
func parseBench(name string, data []byte) benchFile {
	f := benchFile{Name: name, Raw: string(data)}
	runs := map[string]map[string][]float64{}
	var order []string
	pkg := ""
	unitSeen := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case strings.HasPrefix(line, "#"):
			f.Header = append(f.Header, strings.TrimSpace(strings.TrimPrefix(line, "#")))
		case strings.HasPrefix(line, "cpu:"):
			f.Header = append(f.Header, line)
		case strings.HasPrefix(line, "pkg:"):
			pkg = strings.TrimSpace(strings.TrimPrefix(line, "pkg:"))
		}
		m := benchLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		key := pkg + " " + m[1]
		if runs[key] == nil {
			runs[key] = map[string][]float64{}
			order = append(order, key)
		}
		fields := strings.Fields(m[2])
		for i := 0; i+1 < len(fields); i += 2 {
			v, err := strconv.ParseFloat(fields[i], 64)
			if err != nil {
				continue
			}
			u := fields[i+1]
			runs[key][u] = append(runs[key][u], v)
			if !unitSeen[u] {
				unitSeen[u] = true
				f.Units = append(f.Units, u)
			}
		}
	}
	for _, key := range order {
		p, n, _ := strings.Cut(key, " ")
		r := benchResult{Name: n, Pkg: p, Metrics: map[string]float64{}}
		for u, vs := range runs[key] {
			sort.Float64s(vs)
			r.Metrics[u] = vs[len(vs)/2]
		}
		f.Results = append(f.Results, r)
	}
	all := strings.ToLower(strings.Join(f.Header, " ") + " " + name)
	f.GPU = strings.Contains(all, "gpu") || strings.Contains(all, "llvmpipe") || strings.Contains(all, "canvas")
	soft := strings.Contains(all, "llvmpipe") || strings.Contains(all, "software") || strings.Contains(all, "swiftshader")
	f.Real = f.GPU && !soft && strings.Contains(all, "gpu:")
	return f
}

// version orders file names such as v1.12-x after v1.10-y and v1.2-z.
func version(name string) []int {
	m := regexp.MustCompile(`^v(\d+)\.(\d+)(?:\.(\d+))?`).FindStringSubmatch(name)
	if m == nil {
		return nil
	}
	var v []int
	for _, s := range m[1:] {
		n, _ := strconv.Atoi(s)
		v = append(v, n)
	}
	return v
}

func newer(a, b string) bool {
	va, vb := version(a), version(b)
	for i := 0; i < len(va) && i < len(vb); i++ {
		if va[i] != vb[i] {
			return va[i] > vb[i]
		}
	}
	if len(va) != len(vb) {
		return len(va) > len(vb)
	}
	return a < b
}

// loadBench reads every results file in the given files and folders.
func loadBench(paths []string) ([]benchFile, error) {
	var out []benchFile
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		files := []string{p}
		if st.IsDir() {
			files, _ = filepath.Glob(filepath.Join(p, "*.txt"))
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			bf := parseBench(strings.TrimSuffix(filepath.Base(f), ".txt"), b)
			if len(bf.Results) > 0 || strings.TrimSpace(bf.Raw) != "" {
				out = append(out, bf)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return newer(out[i].Name, out[j].Name) })
	return out, nil
}

// formatMetric writes a value in its unit, with times in the largest
// unit that keeps them above one.
func formatMetric(v float64, unit string) string {
	if unit == "ns/op" {
		switch {
		case v >= 1e6:
			return strconv.FormatFloat(v/1e6, 'f', 2, 64) + " ms"
		case v >= 1e3:
			return strconv.FormatFloat(v/1e3, 'f', 1, 64) + " µs"
		}
		return strconv.FormatFloat(v, 'f', 0, 64) + " ns"
	}
	if v == float64(int64(v)) && v < 1e15 {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func unitName(u string) string {
	if u == "ns/op" {
		return "time/op"
	}
	return u
}

// perfPage renders the performance page.
func perfPage(files []benchFile, lang string) []byte {
	var w bytes.Buffer
	zh := lang == "zh-TW"
	real := false
	for _, f := range files {
		real = real || f.Real
	}
	if zh {
		w.WriteString(`<h1>效能</h1>
<p>這頁由每次發行的基準測試結果自動產生。每個結果檔記錄了它來自哪台機器、哪個 Go 與 Gio 版本；不同機器的數字不能直接比較。測試方法與目標寫在 <a href="` + repoURL + `/blob/main/bench/README.md">bench/README.md</a>。</p>
`)
		if !real {
			w.WriteString(`<p class="note">目前所有 GPU 數字都來自軟體繪圖（Mesa llvmpipe），還沒有實體 GPU 的數字。</p>` + "\n")
		}
	} else {
		w.WriteString(`<h1>Performance</h1>
<p>This page is made from each release's benchmark results. Each file says which machine, Go and Gio it came from; numbers from different machines don't compare. How the benchmarks work and their targets are in <a href="` + repoURL + `/blob/main/bench/README.md">bench/README.md</a>.</p>
`)
		if !real {
			w.WriteString(`<p class="note">Every GPU number so far comes from software drawing (Mesa llvmpipe); there is no number from a real GPU yet.</p>` + "\n")
		}
	}
	w.WriteString("<ul>\n")
	for _, f := range files {
		fmt.Fprintf(&w, "<li><a href=\"#%s\">%s</a></li>\n", f.Name, f.Name)
	}
	w.WriteString("</ul>\n")
	for _, f := range files {
		fmt.Fprintf(&w, "<h2 id=\"%s\">%s</h2>\n", html.EscapeString(f.Name), html.EscapeString(f.Name))
		if len(f.Results) == 0 {
			fmt.Fprintf(&w, "<pre>%s</pre>\n", html.EscapeString(strings.TrimRight(f.Raw, "\n")))
			continue
		}
		for _, h := range f.Header {
			fmt.Fprintf(&w, "<p><code>%s</code></p>\n", html.EscapeString(h))
		}
		w.WriteString("<table><thead><tr><th>Benchmark</th>")
		for _, u := range f.Units {
			fmt.Fprintf(&w, "<th class=\"num\">%s</th>", html.EscapeString(unitName(u)))
		}
		w.WriteString("</tr></thead><tbody>\n")
		for _, r := range f.Results {
			fmt.Fprintf(&w, "<tr><td><code>%s</code></td>", html.EscapeString(r.Name))
			for _, u := range f.Units {
				v, ok := r.Metrics[u]
				s := ""
				if ok {
					s = formatMetric(v, u)
				}
				fmt.Fprintf(&w, "<td class=\"num\">%s</td>", html.EscapeString(s))
			}
			w.WriteString("</tr>\n")
		}
		w.WriteString("</tbody></table>\n")
	}
	return w.Bytes()
}
