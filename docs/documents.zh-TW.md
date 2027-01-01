# 富文字、列印與樹狀表格

給處理文件的程式用的三個元件：富文字編輯器、列印，以及有欄位的樹狀表格。三者都屬於實驗性（見[支援政策](support-policy.zh-TW.md)），設計說明在 [RFC](rfc/widgets.md)。[English](documents.md)

[`notes`](cookbook/notes.md) 範例三個都用到，下面的程式片段都取自它。

## 樹狀表格

`fish.TreeTable` 是多了標題列和欄位的 `TreeView`。第一欄是樹，其餘每個節點的儲存格由一個函式畫出：

```go
	return fish.TreeTable(th, &u.tree, columns, func(gtx layout.Context, n *fish.TreeNode, col int) layout.Dimensions {
		nt, ok := n.Value.(*note)
		if !ok {
			return layout.Dimensions{}
		}
```

按鍵和樹狀清單相同：上下移動，右鍵展開或進入子節點，左鍵收合或回到上一層，Enter 和空白鍵展開或收合。每個展開按鈕對螢幕閱讀器的名稱是「Expand」或「Collapse」。欄位不能排序。

## 富文字編輯器

`richedit` 套件可以編輯段落、標題、清單、引言和表格，以及粗體、斜體、底線、刪除線和程式碼文字，還有連結和圖片。內容以 Markdown 讀寫，可以當純文字存進檔案或資料庫：

```go
	u.editor.SetMarkdown(n.Value.(*note).Markdown)
```

```go
	if md := u.editor.Markdown(); md != nt.Markdown {
```

工具列和編輯器是兩個元件：

```go
					layout.Flexed(1, richedit.ToolbarOf(th, &u.toolbar, &u.editor).Layout),
```

```go
				return richedit.RichEditor(th, &u.editor, "Note").Layout(gtx)
```

Ctrl 或 Cmd 加 B、I、U 會套用到選取的文字；沒有選取時套用到接下來輸入的文字。在空的清單項目按 Enter 會結束清單。中文、日文、韓文輸入法都能用，換行也會在這些字之間斷開。Ctrl 或 Cmd 加點擊會開啟連結。編輯器不會自己載入圖片：`Editor.Pictures` 列出文字裡的圖片名稱，`Editor.SetPicture` 把影像交給它。第一個有方向的字母由右到左的段落（例如希伯來文、阿拉伯文）會靠右排版，在其中按左鍵是往後走。

表格的第一列是表頭，各欄一樣寬，每一格是一個段落。Tab 和 Shift Tab 在格子間移動，在最後一格按 Tab 會加一列。`Editor.InsertTable`、`InsertRow`、`InsertColumn`、`DeleteRow`、`DeleteColumn` 和 `DeleteTable` 用來改變表格；工具列有前五項的按鈕。

編輯器只排版看得見和附近的部分，所以長文件開啟和捲動都和短文件一樣順：在 Apple M1 上，十萬個段落開啟約 10 毫秒，輸入一個字約 1 毫秒。

## 列印

`printing` 套件把 Fish 畫出的內容印出來。`Document` 是版面設定加上一個畫出單頁的函式；`Paginate` 把一串元件分成多頁，`richedit.Blocks` 會把文字的段落變成這樣的一串元件：

```go
	return printing.Document{
		Page:  printing.Page{Paper: printing.A4, Margins: printing.UniformMargins(54)},
		Pages: printing.Paginate(0, richedit.Blocks(u.th, &pr)...),
	}
```

`PreviewOf` 在視窗裡顯示頁面。`Printers` 列出系統的印表機，`Print` 把文件送到其中一台：

```go
			err := printing.Print(context.Background(), doc, job)
```

`WritePDF` 把頁面存成 PDF。頁面由 GPU 在沒有視窗的情況下畫成每英寸 200 點的圖片，所以 PDF 裡的文字目前不能搜尋。Linux、macOS 和 BSD 用 CUPS（`lp`）列印，Windows 用 Windows PowerShell 搭配 .NET 的列印功能；其他平台 `Print` 會回傳 `ErrUnsupported`。
