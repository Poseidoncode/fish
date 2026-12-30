# 支援政策

Fish 承諾什麼、承諾多久。[English](support-policy.md)
這些是以現在的人力做得到的承諾；專案成長後會跟著擴大（docs/governance.md）。

## 版本

Fish 採用[語意化版本](https://semver.org/lang/zh-TW/)。每個模組有自己的版本：

| 模組 | 匯入路徑 | 狀態 |
| --- | --- | --- |
| Fish | `github.com/Poseidoncode/fish`（套件 `fish`、`fish/files`、`fish/fonts`、`controls`、`canvas`、`dock`、`i18n`、`fishtest`、`data`、`printing`、`richedit`） | v1；`i18n`、`fishtest`、`data`、`printing`、`richedit` 與 `fish.TreeTable` 為實驗性 |
| 圖表 | `github.com/Poseidoncode/fish/charts` | v0，實驗性 |
| 像素引擎 | `github.com/Poseidoncode/fish/raster` | v0，實驗性 |
| fish 指令 | `github.com/Poseidoncode/fish/cmd/fish` | v0 |
| 桌面整合與自動更新 | `github.com/Poseidoncode/fish/fishapp` | v0，實驗性 |
| Fish Studio | `github.com/Poseidoncode/fish/studio` | v0，實驗性；寫出的程式碼可能改變 |

### 穩定與實驗性

- **穩定**的名稱（v1 模組裡、沒標實驗性的）在同一個主版本內不做不相容的修改。用 v1.x 編得過的程式，之後每個 v1.y 都編得過。
- **實驗性**的名稱會在文件註解裡註明；套件文件註明實驗性時，整個套件都是。它們在任何小版本都可能改，CHANGELOG 會說明怎麼調整。
- v0 模組全部都是實驗性。

小版本仍可能改的：修正錯誤（即使有程式依賴那個錯誤）；外觀（顏色、間距、動畫），程式不該逐像素比對 Fish 自己的畫面；
在只有 Fish 實作的介面上加方法；以及文件寫明未定義的行為。

### 棄用

要移除的穩定名稱會先標上 `// Deprecated: use X instead.`，並且**至少保留兩個小版本**仍可使用，
只在下一個主版本才真正移除。CHANGELOG 會列出每一項棄用和替代做法。

## 哪些版本收修正

| 版本 | 錯誤修正 | 安全修正 |
| --- | --- | --- |
| 最新小版本（例如 1.3.x） | 有 | 有 |
| 前一個小版本（1.2.x） | 無 | 1.3.0 發佈後 6 個月內有 |
| 更舊的版本 | 無 | 無 |

修正以修補版本（1.3.1）發佈。目前沒有長期支援版本；等專案有穩定資金和更多維護者（長期計畫的關卡 G3），才會開始每年一個 LTS。提案見 [docs/lts.zh-TW.md](lts.zh-TW.md)。

## Go

和 Go 本身一樣，支援最新的兩個 Go 主版本。新的 Go 發佈後，三個中最舊的可能在 Fish 下一個小版本停止支援，
不會在修補版本這麼做。`go.mod` 寫明可用的最舊 Go，CI 測最新和最舊兩個。

## Loaves

Fish 建立在 Loaves（`github.com/Poseidoncode/loaves`）上，這是和 Fish 一起維護的 Gio 分支：每個 Fish 版本都能搭配它 `go.mod` 裡的 Loaves 版本，CI 也會測。
Gio 發新版時，值得的改動會帶進 Loaves，Fish 在下一個小版本改用有這些改動的 Loaves 版本。

## 平台

| 等級 | 平台 | 意思 |
| --- | --- | --- |
| 1 | Windows 10 與 11（amd64、arm64）、macOS 13 以上（arm64、amd64）、Linux 的 X11 或 Wayland（amd64、arm64） | 每次修改都在 CI 測試；錯誤會擋住發版。 |
| 2 | Android 10 以上、iOS 15 以上、目前瀏覽器裡的 WebAssembly | CI 會編譯；發版前手動試用。錯誤會修，但不擋發版。 |
| 3 | FreeBSD、OpenBSD、其他處理器的 Linux | Gio 能用的地方應該能用；沒有測試。歡迎修正。 |

各平台細節（輸入法、螢幕閱讀器、筆、實機試過什麼）見 docs/support.md。

## 回應時間

| | 目標 |
| --- | --- |
| issue 或 pull request 第一次回覆 | 7 天 |
| 安全回報第一次回覆 | 7 天（見 SECURITY.md） |
| 安全問題修正 | 90 天，嚴重的更快 |

這些是志工維護的專案的目標，不是合約條款。
