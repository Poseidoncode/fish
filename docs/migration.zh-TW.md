# 從 Fyne、Wails 或 Qt Widgets 轉換到 Fish

各工具包的概念在 Fish 裡叫什麼，以及哪裡的做法不一樣。[English](migration.md)

## 最大的不同：即時模式

Fish 建立在 [Gio](https://gioui.org) 之上，每一幀都依照程式的狀態重畫整個視窗。沒有自己存在的元件物件，也沒有回呼：每個元件的狀態就是你結構裡的一個普通值，負責排版一幀的程式碼，也同時詢問上一幀之後發生了什麼事。

```go
if u.start.Clicked(gtx) {
	u.running = !u.running
	u.ends = u.now().Add(time.Duration(lengths[u.length.Selected]) * time.Minute)
}
```

下面大部分的對照都源自這一點：Fyne、Wails 或 Qt 會呼叫你的地方，Fish 讓你自己問（`Clicked`、`Changed`、`Update`、`Submitted`）；它們維護一棵元件樹的地方，你只要保存狀態，再寫一個負責排版的函式。需要時間的工作放進 goroutine，把結果交回來並呼叫 `w.Invalidate()`；見[背景載入食譜](cookbook/background-loading.md)。

[教學](tutorial.zh-TW.md)完整示範了一個程式的樣子。

## 從 Fyne

| Fyne | Fish |
| --- | --- |
| `app.New()`、`a.NewWindow`、`w.ShowAndRun()` | 在 goroutine 裡 `new(app.Window)`、`app.Main()`，以及處理 `w.Event()` 的迴圈 |
| `w.SetContent(...)` | 每一幀負責排版的函式，例如 `th.Root(gtx, u.Layout)` |
| `widget.NewButton(label, func)` | `fish.Button(th, &click, label)` 加上 `if click.Clicked(gtx)` |
| `widget.NewEntry()`、`NewPasswordEntry` | 以 `widget.Editor` 搭配 `fish.TextField(th, &editor, label, placeholder)`（密碼請設定它的 `Mask`） |
| `widget.NewSelect`、`NewCheck`、`NewRadioGroup` | `fish.SelectField`、`fish.Checkbox`、`fish.Radio` |
| `widget.NewSlider`、`NewProgressBar` | `fish.Slider`、`fish.ProgressBar` |
| 帶驗證的 `widget.NewForm` | `fish.Form` 與 `fish.FormField`，使用 `Required`、`MinLength`、`EmailRule` 或自訂規則 |
| `widget.NewList`、`NewTable`、`NewTree` | `fish.List`、`fish.DataTable`（可排序，十萬列以上）、`fish.TreeView` |
| `container.NewVBox`、`NewHBox` | `fish.Column`、`fish.Row`，或 Gio 的 `layout.Flex` |
| `container.NewBorder` | `fish.Scaffold`（依視窗寬度調整的導覽）或 `layout.Flex` |
| `container.NewAppTabs` | `fish.TabBar` 加上它切換的內容 |
| `container.NewHSplit`、`NewVSplit` | `fish.SplitOf` |
| `dialog.ShowConfirm`、`ShowInformation` | `fish.Dialog` 搭配 `fish.Modal` |
| `dialog.ShowFileOpen` | `fish/files`（系統自己的對話框） |
| `binding` 資料繫結 | 不需要：排版函式每一幀都會讀你的值 |
| `theme.Theme` 與 `fyne.Theme` 覆寫 | `fish.NewTheme` 的選項、`Theme.SetAccent` 等方法，單一區域用 `Tweaks` 與 `Override`（[主題](guide/theming.zh-TW.md)） |
| `desktop.App` 系統匣、`SendNotification` | `fishapp.NewTray`、`fishapp.Notify`（[桌面整合](desktop-integration.zh-TW.md)） |
| `a.Preferences()` | 自己的檔案；`fish new` 的 `settings` 範本會把 JSON 存在使用者的設定資料夾 |
| `lang` 翻譯 | `i18n`，使用 gettext PO 檔與 `fish i18n`（[翻譯](i18n.zh-TW.md)） |
| `fyne package`、`fyne release` | `fish package`（Windows、macOS、Linux 安裝檔、簽章、更新清單） |
| `test.NewWindow`、`test.Tap` | 在測試裡用自己的 `layout.Context` 排版幾幀；`Clickable.Click()`；不需要顯示器的截圖 |
| `canvas.Image`、`canvas.Raster` | `fish.Image`，大型可縮放的圖片用 `canvas.ViewOf` |

## 從 Wails

Wails 把網頁放進原生視窗，再接上 Go。Fish 則直接用 Go 畫出視窗，所以整個程式都是 Go：沒有 HTML、CSS、JavaScript 建置，也沒有網頁檢視元件，視窗不需要瀏覽器引擎就能開啟。

| Wails | Fish |
| --- | --- |
| 前端（React、Vue、Svelte…） | 用 Go 每一幀排版的 Fish 元件 |
| 從 JavaScript 呼叫繫結的 Go 方法 | 在排版程式碼或 goroutine 裡直接呼叫 Go |
| 從 Go 送到頁面的 `runtime.EventsEmit` | 修改視窗讀取的狀態，然後 `w.Invalidate()` |
| 用 CSS 處理顏色、間距與深色模式 | 主題：強調色、密度、圓角與深色配色集中在一處，單一區域用 `Override` |
| 表格與表單的元件庫 | `fish.DataTable`、`fish.Form`、`fish.DateInput`、`charts.LineChart`，以及[元件展示](https://github.com/Poseidoncode/fish/tree/main/cmd/gallery)裡的其他元件 |
| `runtime.OpenFileDialog`、`SaveFileDialog` | `fish/files` |
| `runtime.WindowSetTitle`、`WindowSetSize` | `w.Option(app.Title(...), app.Size(...))` |
| `runtime.WindowSetDarkTheme` 或 `prefers-color-scheme` | `fishapp.WatchAppearance` 與 `Theme.SetDark` |
| 應用程式選單（`menu.NewMenu`） | 視窗裡的 `fish.MenuBarOf`；macOS 上另有 `fishapp` 處理系統選單列 |
| 系統匣、通知、只執行一份（Wails v3 或外掛） | `fishapp.NewTray`、`fishapp.Notify`、`fishapp.SingleInstance` |
| JavaScript 的 i18n 函式庫 | `i18n` 與 PO 檔，連 Fish 元件本身的文字也一起翻譯 |
| `wails build`、NSIS 安裝程式 | `fish package`：Windows 的安裝程式、zip 與 `.exe`；macOS 的 `.app` 與 `.dmg`；Linux 的 `.deb`、`.tar.gz` 與 AppImage |
| 會即時重新載入的 `wails dev` | `fish run -watch`，每次存檔都會重新建置並重啟 |
| 在瀏覽器裡測試頁面 | 不需要顯示器的 Go 測試：排版幾幀、點擊、輸入、比對截圖 |

放棄的是：網頁生態系（任何 npm 元件、瀏覽器的文字與排版引擎），以及和網頁版共用頁面。得到的是：單一語言、更小更快的程式，也不必維護網頁檢視元件。

## 從 Qt Widgets

| Qt Widgets | Fish |
| --- | --- |
| `QApplication`、`QMainWindow` | `app.Main()`、`app.Window`、`fish.TopAppBar`，以及依視窗寬度調整導覽的 `fish.Scaffold` |
| 信號與槽 | 在每一幀裡詢問：`Clicked`、`Changed`、`Update`、`Submitted` |
| `QVBoxLayout`、`QHBoxLayout`、`QGridLayout` | `fish.Column`、`fish.Row`、Gio 的 `layout.Flex`，格狀排版用 `github.com/Poseidoncode/loaves/x/outlay` |
| `QPushButton`、`QToolButton` | `fish.Button`（以及 `SecondaryButton`、`OutlineButton`、`GhostButton`、`DangerButton`）、`fish.IconButton` |
| `QLineEdit`、`QTextEdit` | 以 `widget.Editor` 搭配 `fish.TextField`（單行或多行），顯示有樣式的文字用 `fish.RichText` |
| `QComboBox`、`QCheckBox`、`QRadioButton` | `fish.SelectField` 或 `fish.AutocompleteField`、`fish.Checkbox`、`fish.Radio` |
| `QSpinBox`、`QDoubleSpinBox`、`QSlider` | `fish.NumberInput`、`fish.Slider`、`fish.RangeSliderOf` |
| `QDateEdit`、`QTimeEdit`、`QColorDialog` | `fish.DateInput`、`fish.TimeInput`、`fish.ColorPickerOf` |
| `QTabWidget`、`QStackedWidget` | `fish.TabBar`、帶路由的 `fish.Navigator` |
| 搭配模型的 `QTableView` | `fish.DataTable`：你提供列數和每個儲存格的函式，資料留在你自己的結構裡 |
| `QTreeView`、`QListView` | `fish.TreeView`、`fish.List` |
| `QSplitter`、`QDockWidget` | `fish.SplitOf`、`dock.WorkspaceOf`（面板可停靠、浮動並儲存版面） |
| `QMenuBar`、`QToolBar`、`QAction` 快捷鍵 | `fish.MenuBarOf`、`fish.DockedToolbar`、`fish.Shortcuts` |
| `QDialog`、`QMessageBox`、`QFileDialog` | `fish.Dialog`、`fish/files` |
| `QSystemTrayIcon` | `fishapp.NewTray` |
| `QSettings` | 自己的檔案；參考 `fish new` 的 `settings` 範本 |
| `tr()`、Qt Linguist 的 `.ts` 檔 | `tr.T()` 與 gettext PO 檔；Poedit 等任何 PO 編輯器都能用（[翻譯](i18n.zh-TW.md)） |
| Qt 樣式表、`QPalette` | 主題、`Tweaks` 與 `Override`（[主題](guide/theming.zh-TW.md)） |
| `QGraphicsView` | 可縮放、旋轉的圖片用 `canvas.ViewOf`；自己畫圖用 Gio 的 `op` 與 `clip` 套件 |
| Qt Charts | `charts.LineChart`、`BarChart`、`ScatterChart`、`Sparkline`，以及提供儀表、讀值與警報清單的 `controls` 套件 |
| Qt Test | 排版幾幀、點擊、輸入並比對截圖的 Go 測試 |
| `windeployqt`、`macdeployqt`、安裝程式 | `fish package`；Fish 程式是單一執行檔，不需要另外附帶函式庫 |

Fish 目前還沒有的：像 Qt Designer 那樣的視覺化設計工具（版面都寫在程式碼裡），以及視窗內的螢幕閱讀器支援（Gio 的無障礙橋接仍在開發中；見[平台與螢幕閱讀器](support.md)）。

Fish 採用 Apache License 2.0 授權。
