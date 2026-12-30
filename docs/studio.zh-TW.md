# Fish Studio

Fish Studio 用來排版 Fish 畫面。從元件面板挑元件，一邊排一邊看到畫面，
在檢視器裡設定每個元件的文字、名稱、樣式和間距。Studio 把畫面存成一般的
Go 程式碼，放在你的專案裡，可以直接手改；Studio 再次開啟檔案時，會保留你
手寫的內容。[English](studio.md)

Studio 是第一版，屬於 Experimental（見[支援政策](support-policy.zh-TW.md)）：
它寫出的程式碼在之後的版本可能改變。

## 執行

在 Fish 的 clone 裡：

```sh
go run ./studio path/to/settings.go
```

檔案還不存在時，Studio 會開一個空畫面，存檔時存到那裡。沒有指定檔案時，
它從設定畫面開始，存檔時再問存到哪裡。Windows、macOS、Linux 的安裝檔由
`fish package studio` 產生；CI 會在各平台建置。

## 視窗

- **Add**：元件面板。點一下，元件會放在選取的元件後面；如果選取的是空的
  欄、列、卡片或內距，就放進去。
- **Outline**：畫面的樹狀結構。Up、Down、Copy、Card（把元件放上卡片）和
  Delete 作用在選取的元件上。
- **Preview**：用和程式碼相同的 Fish 呼叫畫出的畫面。Select 模式下點一下
  會選取游標下的元件；Try it 模式下元件可以操作。
- **Inspector**：選取元件的文字、標籤、提示字、樣式、選項、欄位、間距、
  分配剩餘空間的比例，以及存放狀態的欄位名稱。沒有選取時，顯示畫面的型別
  名稱、套件和主題。
- **Code**：Studio 會存下的 Go 檔。

New 可以從空畫面開始，或從 `fish new` 的 settings、monitor、table 範本的
主畫面開始。Undo 和 Redo 保留 200 步；Ctrl+Z、Ctrl+Shift+Z 或 Ctrl+Y、
Ctrl+S、Ctrl+O 都能用（macOS 是 Cmd），Delete 刪除選取的元件。

## Studio 寫出的程式碼

檔案裡有一個存放畫面狀態的 struct、一個建構函式，和一個由一般 Fish 呼叫
組成的 Layout 方法。下面是
[`examples/cookbook/studio-screen`](../examples/cookbook/studio-screen)
的設定畫面，由 Studio 寫出，再由人手改過：

```go
type Settings struct {
	th                *fish.Theme
	displayName       fish.Field
	email             fish.Field
	language          fish.Select
	darkMode          widget.Bool
	tellNewVersions   widget.Bool
	sendWeeklySummary widget.Bool
	textSize          widget.Float
	save              widget.Clickable
	revert            widget.Clickable
	status            string // shown next to the buttons; written by hand
}
```

畫面以外的程式放在其他檔案，Studio 不會打開它們。按鈕在那裡處理：

```go
func (s *Settings) update(gtx layout.Context) layout.Dimensions {
	if s.save.Clicked(gtx) {
		s.status = "Saved " + s.displayName.Editor.Text()
	}
```

## 手改

Studio 會把檔案讀回來，認不得的部分照原樣保留：

- struct 裡你自己的欄位和註解；
- 建構函式裡你自己的敘述，例如上面的 `s.status = "All changes saved"`；
- 檔案裡任何地方你自己的函式、方法和註解；
- Layout 裡你自己的程式碼。Studio 在大綱和預覽裡把它顯示成「Go code」
  方塊，存檔時原樣寫回。上面顯示 `s.status` 的說明文字就是這種方塊。

你手改 Studio 認得的部分，例如標籤、樣式或元件順序，Studio 裡也會看到。

Studio 會檢查讀進來的每個部分：重新寫出後必須和檔案裡一模一樣。不一樣的
部分（例如 return 前面有 if 的 Layout 方法）會照原樣保留，Studio 會提示。
Layout 被照原樣保留時，Studio 不能改排版，但其他部分照樣會寫。

兩點要知道：

- Studio 用 gofmt 排版檔案，並整理它需要的 import。
- 元件的欄位依標籤命名（`Send a weekly summary` 變成 `sendWeeklySummary`）。
  在檢視器裡改名會改到程式碼；只在其他檔案裡改名會編譯失敗，和一般 Go
  程式一樣。

## 資料與圖表

儀表會有一個 `controls.Gauge` 和一個 `float64` 數值欄位。折線圖會有一個
`charts.Chart` 和一個在建構函式裡建立的 `*data.Stream`，可以從任何
goroutine 推數值進去（見 [data](data.zh-TW.md)）。表格會有一個 `data.Grid`
和一個 `*data.View`，底下是檢視器裡設定欄位的 `data.Frame`，例如
`Customer, Total:float, Placed:time`；把資料列加進 frame 即可。預覽會用範例
資料填滿圖表和表格。

## 這一版的限制

- 一個檔案一個畫面，形式是有 Layout 方法的 struct。導覽、對話框和選單要
  手寫。
- 大綱還不能拖放，請用 Up 和 Down。
- 關閉視窗時不會詢問未存檔的變更。
- 預覽不能執行 Studio 不認得的程式碼，只會顯示方塊。

為什麼 Studio 不用自己的檔案格式，見 [ADR-009](adr/009-studio.md)。
