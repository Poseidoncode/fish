# Fish UI for Gio（繁體中文說明）

**Fish 是為 [Gio](https://gioui.org)（Go 語言的即時模式 GUI 工具包）打造的現代化元件與主題庫。**

Gio 的核心非常優秀：速度快、可跨平台（Linux、macOS、Windows、Android、iOS、WebAssembly）。但它內建的 `widget/material` 外觀較舊。Fish 保留 Gio 的核心，換上一套現代設計：中性色的底、可自選的主色、Inter 字型、8dp 圓角、柔和陰影，以及每個互動都有的流暢動畫，並支援淺色與深色模式。

截圖請見 [docs/screenshots](docs/screenshots)。

> Fish 是建立在 Gio 之上的獨立專案，並非 Gio 官方專案。

## 試用

不用下載專案，直接看全部元件（需要 Go 1.25 以上）：

```sh
go run github.com/Poseidoncode/fish/cmd/gallery@latest
```

或在下載的專案裡執行：

```sh
go run ./cmd/gallery          # 展示全部元件，可切換深淺色與主色
go run ./cmd/gallery -dark
go run ./cmd/hello            # 最小的 Fish 程式
```

## 安裝

```sh
go get github.com/Poseidoncode/fish/fish@latest
```

需要 Go 1.25 以上，搭配原版 `gioui.org` 即可使用。

### 搭配 Fish 版 Gio 更快（選用）

為 Fish 改良過的 Gio 發佈在 `github.com/Poseidoncode/gio`，例如繪圖次數更少，Linux 也不需要 cgo。想使用的話，在你程式的 `go.mod` 加一行：

```
replace gioui.org => github.com/Poseidoncode/gio v0.10.3-fish.1
```

它的套件名稱仍是 `gioui.org`，所以程式裡所有用到 Gio 的套件會一起換成這個版本，其他什麼都不用改。Go 只會讀取正在編譯的程式本身的 replace 設定，所以要不要用由你決定；刪掉這一行就回到原版。改動清單請見它的 README-FISH.md。

## 使用方式

下面是放在視窗裡的內容。要一個能直接開視窗的完整程式，請從 [cmd/hello/main.go](cmd/hello/main.go) 開始。

```go
th := fish.NewTheme() // 或 fish.NewTheme(fish.WithDark(true), fish.WithAccent(fish.Emerald))

fish.Column(gtx, fish.S4,
    fish.Text(th, fish.Heading, "設定").Layout,
    fish.TextField(th, &email, "電子郵件", "you@example.com").Layout,
    fish.Switch(th, &notify, "電子郵件通知").Layout,
    fish.Button(th, &save, "儲存").Layout,
)
```

用法和 Gio 一致：狀態（`widget.Clickable`、`widget.Bool`、`widget.Editor` 等）由你的程式持有，樣式在每一幀建立。動畫不需要額外狀態，`Theme` 會自動記住每個元件的過渡效果。

## 效能面板

設定 `th.PerfOverlay = true`、執行時加上環境變數 `FISH_PERF=1`，或用 `-perf` 啟動示範程式，`Theme.Root` 就會在右下角顯示一個小面板：每秒幀數、排版花的時間（平均和最慢）、每幀的記憶體配置次數，以及上一幀有多少區塊（`Boundary`）和文字是直接從快取畫出來的。`th.Perf()` 會回傳同樣的數字，可以寫進紀錄或測試。面板每秒只更新兩次文字，其他時候不配置記憶體。

## 自訂外觀

`Theme.Override` 只改畫面中一部分的主題設定，其他地方維持原樣。包住一個元件就只改它，像 CSS 的 class；包住整個區塊就讓那一區有自己的風格，像在容器上設定 CSS 變數：

```go
var danger = fish.Tweaks(fish.PrimaryColor(fish.RGB(0xdc2626)), fish.Rounded(0))
var panel = fish.Tweaks(fish.DarkMode(true), fish.Dense(), fish.Rounded(6))

th.Override(gtx, fish.Button(th, &del, "Delete").Layout, danger) // 只改一顆按鈕
th.Override(gtx, sidebar, panel)                                  // 整個區塊
```

內建的微調有 `Rounded`（圓角）、`PrimaryColor` 等顏色、`AccentTweak`（強調色）、`DarkMode`（深淺色）、`Colors`（直接改任何顏色）、`TextScale`（字級）、`Typeface`（字型）和 `Dense`（緊湊），`Tweaks` 可以把多個組合起來；任何 `func(*fish.Theme)` 也都能當作微調。微調依順序套用，所以會重建整套配色的 `DarkMode` 和 `AccentTweak` 要放在最前面。微調在畫面迴圈外建立一次，就能維持每幀零配置，覆寫範圍內的快取也照常運作。

## 元件

Fish 涵蓋 [Material 3](https://m3.material.io/components) 元件清單中的全部元件（以 Fish 自己的視覺風格呈現），另外還有幾個額外元件。

- 按鈕：主要、次要、外框、幽靈、危險五種與三種尺寸；圖示按鈕；FAB（小、中、大、色調）、Extended FAB、FAB 選單；分割按鈕；按鈕群組；分段控制
- 輸入：文字輸入框、搜尋列（含建議清單）、下拉選擇、滑桿、範圍滑桿、勾選框、單選、開關
- 晶片：篩選、輔助、建議、輸入（可移除）
- 選擇器：月曆（單日或區間，支援中文標籤）、日期欄位、時間選擇器（12 或 24 小時）、時間欄位、滾輪選擇
- 選單與浮層：下拉選單、對話框、底部面板（可拖曳關閉）、側邊面板、滑出式側邊導覽、提示框、豐富提示框
- 導覽：上方工具列（四種大小）、浮動與固定工具列、底部導覽列、窄側欄、分頁、側邊導覽項目、清單列
- 回饋：進度條、轉圈、徽章、通知（可加「復原」等動作）
- 顯示與排版：文字層級、卡片、輪播、頭像、分隔線、線條圖示、Column／Row／Wrap／Grid（視窗變窄時自動減少欄數）
- 資料：可排序、只畫看得到的列的資料表格（上千列也流暢）、樹狀清單、摺疊面板、步驟條（橫式或直式）、拖曳排序清單、滑動刪除
- 內容：Markdown 顯示、圖文混排（粗體、斜體、程式碼、連結）、超連結、圖片（填滿或完整顯示、圓角）、圓形頭像圖片
- 表單：欄位驗證（必填、最少字數、電子郵件、自訂規則）、自動完成與下拉組合框、色彩選擇器、檔案選擇欄位
- 桌面與頁面：選單列（含多層子選單）、頁面堆疊與切換動畫、依視窗寬度自動切換底部導覽列／窄側欄／側邊欄的版面
- 檔案：`fish/files` 套件，開啟作業系統原生的開檔、存檔、選資料夾視窗，不會卡住畫面

選單、選擇器、面板和對話框都可以按 Esc 或點外面關閉。

## 框架功能

參考 Flutter 與 Fyne 後補上的框架層功能：

- `Theme.Root`：把視窗內容包在裡面，浮層會在快超出視窗時自動翻到另一側，也套用由右至左的版面
- 焦點框只在用鍵盤操作時出現，用滑鼠點不會出現
- 鍵盤操作：滑桿、範圍滑桿、選單與選單列、月曆（方向鍵換日、PageUp／PageDown 換月）、分頁、滾輪、表格、樹狀清單、拖曳排序清單、色彩選擇器
- 無障礙：按鈕、分頁、清單列、選單項目、樹狀節點、日期、滑桿都有讀屏用的標籤與狀態
- 多語系：`Theme.Strings` 可切換元件自己顯示的文字（內建英文與繁體中文）
- 由右至左：`Theme.RTL` 會鏡像所有元件，包括表格、月曆、選單列、側邊面板、富文字與頁面切換方向；滑桿、進度條、調色盤的漸層與時鐘的時、分維持由左至右
- 密度與高對比：`Theme.Density = fish.Compact` 讓元件更緊湊；`WithHighContrast` 切換為高對比配色
- 資料綁定：`Value[T]` 可從任何 goroutine 更新，綁定的元件會跟著變
- 效能：陰影改用預先算好的模糊貼圖並快取；外觀沒變的文字直接重用上一幀的結果；圖示每種大小與顏色只畫一次；`fish.Cache` 可快取任何靜態區塊；`fish.Boundary` 會自己判斷：內容沒變就重用上一幀，讀取的 `Value` 改變、滑鼠移入、裡面的元件有焦點或正在動畫時才即時排版，示範程式的每個區塊都用了它，區塊沒變的幀再快 1.3–1.7 倍，設定 `Theme.DebugBoundaries` 或環境變數 `FISH_DEBUG_BOUNDARIES=1` 會用綠框（重用）和橘框（即時排版）標出每個區塊；每幀記憶體配置有測試把關，`Row`、`Column`、`Wrap`、`Grid` 不再讓傳入的元件配置到 heap，另有 `RowFunc`、`ColumnFunc`、`WrapFunc`，示範程式每幀配置從約 100–120 次降到 34–64 次，剩下的來自 Gio 輸入路由裡的排序，換掉後快取中的幀完全不配置；在 1 倍螢幕上文字自動加粗一級。實測每幀 CPU 時間快 1.1–2.2 倍，每幀記憶體用量少 1.4–10.8 倍，配置次數約減半

## 中文字型

Inter 不含中文字。加入系統中的中文字型即可：

```go
faces, err := fonts.LoadOne(`C:\Windows\Fonts\msjh.ttc`, "CJK") // 或使用 fonts.FindCJK() 自動尋找
th := fish.NewTheme(fish.WithFallbackFonts(faces...))
```

示範程式會自動尋找微軟正黑體、蘋方、Noto Sans CJK 等字型，並在背景載入，視窗不必等字型就能開啟。`LoadOne` 只讀取字型集合中的第一個字型，記憶體從 116MB 降到 39MB。

## 測試

```sh
go test ./...                                                     # 單元、互動與截圖比對測試
EGL_PLATFORM=surfaceless go run ./cmd/snapshot                    # 產生每一頁的截圖
EGL_PLATFORM=surfaceless go test ./gallery -run Golden -update    # 更新基準截圖
```

## 授權

Fish 採 Apache License 2.0（見 LICENSE 和 NOTICE），Gio 本身仍是 Unlicense 或 MIT 雙授權。內嵌的 Inter 字型採 SIL Open Font License 1.1；程式碼用的 Go Mono 字型採 Go 字型的 BSD 授權；Markdown 功能使用 `gioui.org/x`（Unlicense 或 MIT）與 goldmark（MIT）。
