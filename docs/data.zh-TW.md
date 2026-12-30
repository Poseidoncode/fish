# 用 data 套件做資料應用

[`data`](../data) 套件是給以大量資料為主的視窗用的：庫存、日誌、量測值、查詢結果。它以欄為單位存放資料列，在其他 goroutine 上排序、篩選和分組，用只畫畫面內資料列的表格顯示，讓任何 goroutine 都能餵即時圖表，並匯出 CSV、PNG 和 PDF。[English](data.md)

在 4 核心的雲端機器上，一千萬列資料捲動時每個畫面約花 1 到 1.5 毫秒的 CPU，排序過也一樣；排序一千萬列約一到兩秒，期間視窗不會停住（數字和量法見[基準情境](bench/data-scenarios.md)）。

這個套件在 v1 屬於實驗性（見[支援政策](support-policy.zh-TW.md)）。

## Frame：資料列

`Frame` 以欄為單位存放資料列。每欄有名稱、型別（`Int`、`Float`、`String` 或 `Time`），預設文字不合用時可以指定格式：

```go
f := data.NewFrame(
	data.Col("SKU", data.String).Sized(120),
	data.Col("Name", data.String).Weighted(2),
	data.Col("Category", data.String).Format(func(dst []byte, v data.Value) []byte {
		return append(dst, Tr.T(v.Str)...)
	}),
	data.Col("Stock", data.Int).Sized(90),
	data.Col("Price", data.Int).Sized(100).Format(func(dst []byte, v data.Value) []byte {
		return fmt.Appendf(dst, "$%d.%02d", v.Int/100, v.Int%100)
	}),
)
```

`AppendColumns` 一次加入多列（每欄一個 slice），`Append` 加一列。不同值不超過 65,536 個的文字欄（例如分類或名稱）以字典加小編碼存放，資料列上百萬時記憶體回收仍然很快。視窗讀取時任何 goroutine 都可以加資料：讀取的一方取得當下已完成資料列的 `Snapshot`，不需要鎖。資料列加入後不會修改或刪除，所以讀取很便宜；要改資料就建一個新的 frame。

## View：排序、篩選與分組

`View` 以某種順序、篩選和分組顯示一個 frame：

```go
u.view = data.NewView(Frame(items))
```

```go
fs = append(fs, data.Contains(q, colSKU, colName, colCategory))
```

`SetSort`、`SetFilter` 和 `SetGroup` 會立刻返回，工作在背景用所有核心執行；新結果完成前，表格繼續顯示上一個結果，並在表頭下顯示進度線。把 `View.OnChange` 設成視窗的 `Invalidate`，結果一完成就會顯示。篩選有 `Contains`（不分大小寫）、`Equals`、`Between`、`And`、`Or`，其他需求用 `Func`。分組的標題列顯示共同的值、列數和彙總（`Sum`、`Mean`、`Min`、`Max`），用點擊、Enter 或空白鍵展開或收合。

加進 frame 的資料列會自動加入 view：照 frame 順序時立刻出現，有排序或篩選時稍後出現，只合併新加的列。

同一個 frame 可以有好幾個 view，例如每個開著的視窗一個。程式不再用的 view 會連同它的資料列一起被回收；`Close` 會立刻停下一個 view，包括進行中的工作。

## Grid：資料表

```go
g := data.GridView(u.th, &u.grid, u.view)
g.Titles = u.trTitles
g.Striped = true
return g.Layout(gtx)
```

表格的狀態不隨列數成長：選取的是一列的鍵，不保存所有列的清單，所以一千萬列和一百列的成本一樣。點表頭排序、點一列選取；方向鍵、Page Up、Page Down、Home、End 移動選取，Enter 啟用該列。`Selection`、`SelectionChanged` 和 `Activated` 告訴程式發生了什麼。數字欄靠尾端對齊，從右到左時整個表格會鏡像。螢幕閱讀器和 fishtest 用文字找到表頭和儲存格，分組標題則用文字加上「expanded」或「collapsed」。

表格可以顯示任何 `Model`，`View` 和 `Paged` 是其中兩種。選用的介面可以加入點表頭排序（`Sorter`）、分組（`Expander`）、預先載入（`Prefetcher`）和進度線（`Busy`）。

## Paged：從慢速來源分頁載入

`Paged` 是 `Source`（例如資料庫表格或網路 API）的 model：在背景載入畫面內的頁和前後各一頁，並保留最近用過的頁。尚未載入的列顯示成灰色條。`SortedSource` 由來源自己排序（`ORDER BY`），表頭排序就會透過它進行。

## Stream：即時序列

`Stream` 從任何 goroutine 接收樣本，交給圖表：

```go
temp, pres, flow *data.Stream
```

```go
for _, s := range []*data.Stream{u.temp, u.pres, u.flow} {
	s.Sync()
}
```

`Push` 和 `PushAt` 只用很短的鎖存放樣本；在視窗 goroutine 的畫面開始時呼叫 `Sync`，把樣本移進 `Series` 回傳給 `charts.Line` 的序列，所以畫圖不必等待。序列保留最新的點，最多到容量為止。`Stats` 提供某個時間之後的最小值、最大值和平均。

## 匯出

- `WriteCSV` 依順序寫出 view 的資料列（包括收合的分組）、分頁 model 從來源讀出的所有列，或任何 model 畫面上的列。
- `Picture` 和 `WritePNG` 不開視窗畫出一個元件，例如圖表。
- `GridPages` 把 model 畫成一頁頁的圖，`WritePDF` 把圖片寫成 PDF，每頁一張。PDF 裡是圖片，所以文字無法搜尋。

畫圖需要不接螢幕的 GPU；在 Linux 上，Mesa 加上 `EGL_PLATFORM=surfaceless` 就夠。

## 樣板

`fish new -template table` 的視窗建立在 `View` 和 `Grid` 上，`-template monitor` 的圖表由 `Stream` 供應資料。
