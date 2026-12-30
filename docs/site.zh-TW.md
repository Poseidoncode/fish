# 文件網站

Fish 的網站由 [`site`](../site) 這個小 Go 程式從本儲存庫的 Markdown 產生，再由 `.github/workflows/pages.yml` 透過 GitHub Pages 發布。[English](site.md)

```sh
go run ./site build -out _site            # 頁面、API 參考、效能頁
go run ./site build -out _site -gallery   # 加上瀏覽器版的元件展示
go run ./site check                       # 範例能編譯、連結都存在
```

用瀏覽器打開 `_site/index.html` 即可；元件展示需要網頁伺服器，例如 `python3 -m http.server -d _site`。

## 網站內容

- **頁面：** README、快速入門、教學、各指南、範例食譜、遷移指南、支援政策、治理。清單與側欄在 [`site/pages.go`](../site/pages.go)。每頁有英文檔，有中文的話是 `*.zh-TW.md`；沒有中文的頁面在中文那一側顯示英文原文並加註說明。
- **API 參考：** 每個函式庫套件的每個公開名稱，連同說明與範例，用 `go/doc` 從原始碼產生。
- **效能：** `bench/results` 裡的每個檔案，新的版本在前；發行標籤時另外加上 CI 剛跑的結果（[bench/README.md](../bench/README.md)）。
- **元件展示：** 編譯成 WebAssembly 的 `cmd/gallery`，需要支援 WebGL 的瀏覽器；`?lang=de` 與 `?dark=1` 可以選語言和主題。

## 檢查的規則

`go run ./site check` 在 CI 裡執行，遇到以下情況就失敗：

- 頁面上的 ` ```go ` 區塊既不是能建置的完整程式，也不是某個會編譯的檔案的一部分。「一部分」是指去掉註解與縮排後，它的每一行都依序出現在儲存庫的同一個 `.go` 檔裡（`.go.tmpl` 範本也算，它們的測試會建置）。通常把程式碼放在 [`examples/docs`](../examples/docs) 的程式裡；頁面可以省略中間的行，也可以把程式裡 `return` 的 `w.Layout(gtx)` 寫成單獨一行；
- 頁面的連結指向不存在的檔案或圖片。

`internal/doccheck` 在 `go test` 裡再加兩條規則：函式庫套件的每個公開名稱都有說明註解，而 `examples` 清單裡最常用的名稱都有 `Example` 函式。

## 發布

這個流程在每次推送到 `main` 以及推送標籤時執行。發布需要在儲存庫設定裡開啟 GitHub Pages，並把來源設為「GitHub Actions」。
