# 把模組加入目錄

[元件目錄](catalog.zh-TW.md)列出可以和 Fish 一起用的模組，來自 Fish 的維護者，也來自任何人。[English](catalog-submit.md)

## 模組需要什麼

- 一個 Go 模組，有公開的程式庫，並使用目錄接受的開源授權：Apache-2.0、BSD-2-Clause、BSD-3-Clause、ISC、MIT、MPL-2.0、Unlicense 或 Zlib。
- 有測試，能和最新的 Fish 版本一起通過，並由模組自己的 CI 執行。
- 一句簡短的英文說明（160 個字元以內），能的話也附中文說明（80 個字以內）。
- 誠實列出平台：只列模組能編譯、而且有人實際跑過的平台。

表格另外會顯示幾項，方便讀者比較：測試是否用 `fishtest` 操作、是否檢查螢幕閱讀器名稱、是否檢查穩定畫面不配置記憶體。這些是 Fish 自己的元件會通過的檢查（[docs/rfc/widgets.md](rfc/widgets.md)），不是必要條件，但會列出來。

## 怎麼加入

1. 在 `catalog/components.json` 加一筆，依名稱的字母順序排列。
2. 執行 `go run ./site catalog` 產生 docs/catalog.md 和 docs/catalog.zh-TW.md，再執行 `go run ./site check`，它會檢查每一筆資料。
3. 開一個 pull request。維護者會確認程式庫、授權和測試都和描述相符。

程式庫消失，或連續兩個 Fish 次要版本測試都不通過的項目會被移除；移除前會先通知列出的維護者。
