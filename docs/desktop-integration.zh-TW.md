# 桌面整合

[English](desktop-integration.md)

`fishapp` 模組（`github.com/Poseidoncode/fish/fishapp`，實驗性）讓 Fish 程式融入桌面：系統匣圖示和選單、通知、只執行一份、登入時啟動、跟隨系統的淺色或深色設定，以及 macOS 的選單列。檔案類型由 `fish package` 依 `fish.json` 註冊（見[打包](packaging.zh-TW.md)）。

`fish new` 的 `monitor` 範本全部都用到了，是看每一項實際運作最快的方法。

```go
inst, first, err := fishapp.SingleInstance("com.example.monitor")
if err == nil && !first {
	os.Exit(0) // 已經在跑的那一份會被叫到前面
}
tray, err := fishapp.NewTray(fishapp.TrayOptions{
	ID: "com.example.monitor", Title: "Monitor", Icon: icon,
	OnActivate: func() { w.Perform(system.ActionRaise) },
	Menu: []fishapp.MenuItem{
		{Label: "顯示", OnClick: func() { w.Perform(system.ActionRaise) }},
		{Label: "結束", OnClick: func() { w.Perform(system.ActionClose) }},
	},
})
go fishapp.WatchAppearance(ctx, func(dark bool) {
	appearance <- dark // 由幀迴圈呼叫 th.SetDark
	w.Invalidate()
})
```

回呼（選單點擊、`OnActivate`、`Messages`、`WatchAppearance`）在各自的 goroutine 上執行。要改視窗，請回到視窗的 goroutine：範本的 `UI.Do` 會把函式排到下一個畫面，然後呼叫 `w.Invalidate`。

## 各平台用的是什麼

| | Linux | Windows | macOS |
| --- | --- | --- | --- |
| 系統匣圖示和選單 | D-Bus 上的 StatusNotifierItem 和 com.canonical.dbusmenu（KDE、Xfce、Cinnamon、MATE、Budgie，GNOME 需裝 AppIndicator 擴充） | 通知區域的 `Shell_NotifyIcon` | 選單列的 `NSStatusItem`（cgo） |
| 通知 | org.freedesktop.Notifications | 系統匣氣球提示，Windows 10、11 會顯示成快顯通知 | `osascript`，不需簽章；通知會掛在「工序指令編寫程式」名下 |
| 只執行一份 | `$XDG_RUNTIME_DIR` 裡的 Unix socket | 本機回送 TCP 連接埠，加上使用者暫存資料夾裡的憑證檔 | Unix socket |
| 登入時啟動 | `~/.config/autostart/<id>.desktop` | `HKCU\…\CurrentVersion\Run` | `~/Library/LaunchAgents/<id>.plist` |
| 淺色或深色 | 桌面 portal 的 `color-scheme`，其次是 `gsettings` | 登錄檔的 `AppsUseLightTheme` | `AppleInterfaceStyle`，每 2 秒檢查一次 |
| 選單列 | 無（`SetMenuBar` 回傳 `ErrUnsupported`） | 無 | 應用程式選單（cgo） |
| 拖進來的檔案 | X11：XDND 第 5 版；Wayland：`wl_data_device`；兩者都用 `text/uri-list`（在 Xvfb 和無畫面的 sway 下檢查過） | `WM_DROPFILES`；只有放下，沒有進入和移動（交叉編譯過，沒有執行過） | `NSDraggingDestination`，有進入、移動、離開和放下（在 M1 上檢查過） |
| 開啟的檔案 | 在 `os.Args`；第二次啟動會透過 `Messages` 交給第一份 | 同左 | Gio `app.Events` 送來的 `app.URLEvent`，網址是 `file://` |

桌面沒有系統匣時（沒裝擴充的 GNOME、沒有工作階段匯流排的伺服器），`NewTray` 會回傳錯誤。程式應該像範本那樣不帶圖示繼續執行，`fishapp.Notify` 在那裡照樣能用。

## 把檔案拖進視窗

Loaves 用 `app.FileDropEvent` 回報從檔案管理員拖進來的檔案（macOS、Windows、X11 和 Wayland）。`fish.DropZone` 保存狀態，`fish.DropArea` 負責畫出來：檔案在上方時外框是主色，沒有一個檔案能接受時是危險色：

```go
case app.FileDropEvent:
	switch e.Kind {
	case app.FileDragEnter:
		zone.Enter(e.Position, e.Paths)
	case app.FileDragMove:
		zone.Move(e.Position)
	case app.FileDragLeave:
		zone.Leave()
	case app.FileDrop:
		zone.Drop(e.Position, e.Paths)
	}
	win.Invalidate() // 事件本身不會畫出新的一幀
```

```go
zone.Accept = func(p string) bool { return strings.HasSuffix(p, ".png") }
fish.DropArea(th, &zone, "Drop images here").Layout(gtx, content)
for _, path := range zone.Files() {
	open(path)
}
```

在 X11 上，檔案清單要到放下時才會送來，所以 `FileDragEnter` 沒有路徑，在那之前無法依檔名拒絕。

元件無從得知自己在視窗的哪個位置，所以區域沒有填滿標題列以下的範圍時，請把 `zone.Origin` 設成它的左上角。`FileDropEvent` 需要比 v0.1.0 新的 Loaves。

## 把檔案拖出視窗

`fish.DragSource` 是一塊區域，使用者可以從裡面把檔案拉到檔案管理員或其他程式。它不匯入視窗套件，只告訴你拉得夠遠了，再由幀迴圈用 `app.Window.DragFiles` 啟動系統的拖曳：

```go
src.Paths = []string{report} // 絕對路徑，檔案要存在
src.Layout(gtx, content)
if src.Started() {
	if err := win.DragFiles(src.Paths); err != nil {
		// 這個平台不支援，或沒有按著滑鼠按鍵
	}
}
```

每拉一次，`Started` 只有一次為 true，而且要按著按鍵移動超過 `Threshold`（預設 6 dp），所以點一下不會變成拖曳。系統接手之後，元件會收到 `pointer.Cancel`，不會收到放開；檔案最後放到哪裡，程式不會知道。

| 平台 | 拖出 |
| --- | --- |
| macOS | 可以（`NSDraggingSource`；檔案的圖示跟著指標） |
| X11 | 可以，XDND 第 5 版；按 Escape 放棄拖曳 |
| Wayland | 可以，以複製的方式；Escape 由合成器處理 |
| Windows、Android、iOS、網頁 | `DragFiles` 回傳 `app.ErrFileDragUnsupported` |

在 Mac 上用合成的滑鼠事件按住再拖，檢查過：`DragFiles` 啟動了拖曳，拖曳用的剪貼簿裡有兩個檔案的 `file://` 網址；沒有按著按鍵時回傳錯誤。在 Xvfb 的 X11 上（用 cgo 和不用 cgo 各一次）和無畫面 sway 的 Wayland 上，用兩個視窗（一個是來源，一個接收 `FileDropEvent`）檢查過：接收的一方收到進入、移動，以及帶兩個路徑的放下，其中一個檔名有空格；在空白處放開不會放下東西；放回來源自己身上，它也收得到；來源之後仍收得到指標事件。在 X11 上按 Escape 會放棄拖曳。沒檢查過：和檔案管理員互相拖放，以及 Wayland 上的 Escape。需要 Loaves v0.3.2 以上。

## 剪貼簿的格式

剪貼簿預設放文字。Loaves 的 `clipboard.WriteCmd` 和 `clipboard.ReadCmd` 也接受 MIME 類型，所以程式可以把同一份選取內容用幾種格式提供，貼上時再要自己看得懂的、最豐富的一種：

```go
// 複製：同一幀裡的幾個命令合成剪貼簿的一筆內容。
gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: text})
gtx.Execute(clipboard.WriteCmd{Type: "text/html", Data: html})

// 貼上：先要 HTML；DataEvent 帶著你要的 Type，剪貼簿沒有這種格式時
// 資料是空的。
gtx.Execute(clipboard.ReadCmd{Tag: e, Type: "text/html"})
```

`richedit` 就是這樣做的：複製和剪下會放入純文字和 HTML（`<p>`、`<h1>` 到 `<h3>`、`<ul>`、`<ol>`、`<blockquote>`、`<b>`、`<i>`、`<u>`、`<s>`、`<code>`），貼上時有 HTML 就用 HTML，所以從瀏覽器或文書處理程式貼來的文字會保留粗體、斜體、標題和清單。沒有 HTML（或 HTML 裡沒有文字）時，和以前一樣貼純文字。`fishtest` 的 `PasteHTML`、`PasteFormats` 和 `ClipboardFormat` 可以測試兩個方向。

| 平台 | 格式 |
| --- | --- |
| macOS | 文字、`text/html`、`image/png`、`image/tiff`、`text/rtf`、`text/uri-list`；其他類型用它自己的名稱 |
| Windows | 文字、`text/html`（`HTML Format`，帶位移值）、`image/png`（`PNG`）；其他類型以它的名稱註冊 |
| X11 | 文字和任何類型，依 target；大量資料分段傳（INCR） |
| Wayland | 文字和任何類型，依 MIME 類型 |
| 網頁 | 文字、`text/html`、`image/png`；其他類型以 `web ` 自訂格式寫出，只有認得的網頁和程式看得到。瀏覽器可能拒絕 |
| Android、iOS | 只有文字：要其他格式會讀到空的 |

在 Mac 上用真的剪貼簿檢查過（`osascript` 讀出程式寫入的文字、HTML 和 PNG；程式讀出 `osascript` 寫入的內容），也在 Xvfb 的 X11 上用 `xclip`、在無畫面 sway 的 Wayland 上用 `wl-clipboard`、在網頁端用無畫面 Chrome 156 檢查過兩個方向。Windows 的程式碼可以為 amd64、arm64 和 386 編譯，`HTML Format` 標頭有單元測試，但還沒有在 Windows 上執行過。需要 Loaves v0.3.0 以上。

## 多個視窗

一個視窗就是一個 goroutine、一個 `Theme`，加上它所顯示內容的狀態。要再開一個，從任何 goroutine 都可以在新的 goroutine 裡用 `new(app.Window)`：

```go
func openWindow(title string, doc *Doc) {
	go func() {
		w := new(app.Window)
		w.Option(app.Title(title))
		th := fish.NewTheme() // 每個視窗一個 Theme：它擁有文字排版器
		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				return
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				th.Root(gtx, func(gtx layout.Context) layout.Dimensions { return doc.Layout(th, gtx) })
				e.Frame(gtx.Ops)
			}
		}
	}()
}
```

- `Theme` 和它的 `text.Shaper` 不能由幾個視窗同時使用。請用同樣的選項為每個視窗各建一個，外觀就會一致。`fish.TestTwoWindowsAtOnce` 在競態偵測器下同時執行兩個視窗。
- 視窗之間共用的資料，請放在你自己的型別裡，用互斥鎖或 channel 保護，改變時對另一個視窗呼叫 `w.Invalidate()`。除了你手上的元件，Fish 不保存任何狀態。
- 自己計算視窗數，歸零時呼叫 `os.Exit(0)`，就像教學對它唯一的視窗所做的；文件沒有保證 `app.Main` 會自己返回。
- 在 macOS 上，選單列屬於程式而不是視窗：用 `fishapp.SetMenuBar` 設定一次，讓選單項目作用在程式自己記錄的最前面那個視窗。

## 已在這裡測過的，以及還要手動測的

自動化測試在 Linux 上對私有 D-Bus 執行，搭配假的系統匣主機、通知服務和 portal；只執行一份的測試在 CI 的每個平台都會跑。Windows 的程式碼也在 Wine 下跑過（系統匣、氣球提示、選單、登入時啟動、外觀、只執行一份）。macOS 的程式碼在 Mac 上編譯並通過測試（Apple M1，macOS 27.3，2026-12-31）；選單列也在那裡讀取執行中程式的 `NSApp.mainMenu` 檢查過：應用程式選單、各選單、快速鍵、停用和打勾的項目，以及 `OnClick`，都和設定的一樣。系統匣圖示、通知、登入時啟動和外觀，還要在 Mac 上手動確認。

發行前請在各平台手動確認：

### Windows 10 和 11

1. 啟動 `monitor` 範本。圖示出現在通知區域（或 ^ 收合區），提示文字是程式名稱。
2. 左鍵點圖示：視窗跑到前面。右鍵：選單有「顯示」、「暫停」（點了會打勾）、分隔線和「結束」。
3. 等到警報：出現帶程式名稱的快顯通知。
4. 再啟動一次：不會開第二個視窗，第一個跑到前面。
5. 在「設定 → 個人化 → 色彩」切換淺色和深色：視窗隨即跟著變。
6. 在有提供開關的程式裡開啟登入時啟動，登出再登入：程式會啟動。關掉後，工作管理員的「啟動」頁不再列出它。
7. 從選單結束：圖示消失（滑鼠移過去不會留下殘影）。

### macOS 12 以上

1. 在 Mac 上用 cgo `go build`，啟動範本：選單列出現圖示和選單。
2. 警報時出現通知（第一次要在「系統設定 → 通知」允許「工序指令編寫程式」）。
3. 從終端機再啟動一次，第一個視窗跑到前面。
4. 在「外觀」切換淺色和深色。
5. `SetMenuBar`：應用程式選單出現各項，鍵盤快速鍵有效。
6. 用打包好的 `.app`，在 Finder 雙擊已註冊類型的檔案：程式收到 `file://` 的 `app.URLEvent`。
7. 登入時啟動：重新登入後 LaunchAgent 會啟動程式。

### Linux

1. KDE Plasma：圖示、選單（勾選、分隔線），左鍵叫出視窗。
2. GNOME 有裝和沒裝 AppIndicator 擴充：有裝同上；沒裝時程式照樣執行、沒有圖示，並在記錄裡說明原因。
3. GNOME 和 KDE 下的通知。
4. 深色樣式：GNOME「設定 → 外觀」和 KDE 的配色。
5. 再啟動一次會叫出第一個視窗；當掉（kill -9）之後重新啟動能正常開。
