# 主題指南

[English](theming.md)

`fish.Theme` 保存所有元件會讀取的設定：顏色、字級、圓角、動畫、密度，以及元件自己顯示的文字。每個視窗建立一個，並傳給每個元件。

## 建立主題

```go
th := fish.NewTheme(
	fish.WithDark(true),           // 深色配色
	fish.WithAccent(fish.Emerald), // 主要動作與焦點使用的強調色
	fish.WithHighContrast(false),
	fish.WithStrings(fish.ChineseStrings),
)
```

選項只在建立主題時套用一次。程式執行中要改外觀，請用下面的方法；元件會在下一幀套用。

## 執行中切換

```go
th.SetDark(!th.Dark())
th.SetAccent(fish.Rose)
th.SetHighContrast(true)
th.Strings = fish.ChineseStrings // Fish 自己顯示的文字的語言
```

請在負責排版視窗的 goroutine 裡呼叫，幀與幀之間或幀內都可以，但不要從其他 goroutine 呼叫：`Theme` 不能同時被多個 goroutine 使用。dashboard 範例（`examples/dashboard`）的設定頁就是這樣切換深色模式、強調色、高對比和語言。

用 `th.Required()`、`th.MinLength(n)`、`th.EmailRule()` 建立的驗證規則，會在檢查時才讀取訊息，所以 `th.Strings` 一改，表單就會顯示新語言。

## 強調色與顏色

`fish.Accents` 列出內建的強調色（Indigo、Blue、Violet、Emerald、Rose、Amber）和名稱，方便做設定頁。每個強調色有淺色和深色兩個值：

```go
brand := fish.Accent{Light: fish.RGB(0x0f766e), Dark: fish.RGB(0x14b8a6)}
th.SetAccent(brand)
```

`th.Scheme` 是元件讀取的顏色：背景面、邊框、文字層級，以及 `Primary`、`Success`、`Warning`、`Danger` 四種語意色，各自附有淡色和易讀的前景色。自己寫的元件也讀這些顏色，就會跟著深色模式和強調色變：

```go
paint.FillShape(gtx.Ops, th.Scheme.Surface, clip.Rect{Max: size}.Op())
```

## 只改視窗的一部分

`th.Override` 會用改過的設定排版一個元件，之後再還原，就像 CSS 的 class 或容器上的變數：

```go
danger := fish.Tweaks(fish.PrimaryColor(fish.RGB(0xdc2626)), fish.Rounded(0))
th.Override(gtx, fish.Button(th, &del, "刪除").Layout, danger)
th.Override(gtx, sidebar, fish.DarkMode(true), fish.Dense())
```

內建的 tweak 有 `Rounded`、`PrimaryColor`、`DangerColor`、`SuccessColor`、`WarningColor`、`AccentTweak`、`DarkMode`、`Colors`、`TextScale`、`Typeface`、`Dense`。任何 `func(*fish.Theme)` 也都是 tweak。`DarkMode` 和 `AccentTweak` 會重建整個配色，所以放在最前面。tweak 請在幀外建立一次，幀內就不會配置記憶體。

## 密度

`th.Density = fish.Compact` 會讓控制項變矮，適合資料密集的畫面；在 `Override` 裡用 `fish.Dense()` 效果相同。

## 字型與中日韓文字

Fish 內建 Inter 處理拉丁字母。中日韓文字需要另外載入字型並加為後備字型。載入要花一點時間，所以先開視窗：

```go
go func() {
	path := fonts.FindCJK() // 在系統裡尋找
	faces, err := fonts.LoadOne(path, "CJK")
	if err == nil {
		cjk <- faces
		w.Invalidate()
	}
}()
// 在幀迴圈裡：
select {
case faces := <-cjk:
	th.AddFallbackFonts(faces...)
default:
}
```

建立主題時也可以用 `fish.WithFallbackFonts(faces...)`。主題的 shaper 也會使用系統安裝的字型，所以同一段文字在別台電腦可能長得不一樣；截圖測試請只用內建字型涵蓋的文字。

## 元件自己顯示的文字

`th.Strings` 是元件自己顯示的文字，例如「請選擇…」、「沒有結果」和驗證訊息。內建 `fish.EnglishStrings` 與 `fish.ChineseStrings`；其他語言可以複製一份再改欄位。你自己的文字由你翻譯；dashboard 範例用一個 struct 存每種語言。

## 排版提醒

Gio 會把容器的最小尺寸傳給子元件。內容填滿視窗的頁面裡，直接放在 `fish.Column` 的按鈕會被拉滿整行。用 `fish.Start`（或 `layout.W`）包起來，按鈕就會維持原本寬度，dashboard 的刪除按鈕就是這樣做。
