# 教學：從空資料夾到正式發行

這份教學用 Fish 做一個小小的桌面程式——專注計時器，一路做到可以交給別人安裝的安裝檔。大約需要一小時。你需要會一點 Go，不需要先懂 Gio。[English](tutorial.md)

![英文與中文的專注計時器](screenshots/tutorial-timer.png)

完成的程式放在 [`examples/docs/tutorial`](../examples/docs/tutorial)，連同測試與翻譯。這頁的每段程式碼都是從那裡複製來的，網站的檢查會確認它們仍然能編譯。

## 1. 安裝 Go 與 fish 指令

照著[快速入門](quickstart.zh-TW.md)的第 1、2 步：Go 1.25 以上、Gio 需要的系統套件，以及 `fish` 指令。`fish doctor` 會告訴你還缺什麼。

## 2. 建立模組

```sh
mkdir focus-timer && cd focus-timer
go mod init example.com/focus-timer
go get github.com/Poseidoncode/fish@latest github.com/Poseidoncode/fish/fishapp@latest
```

`fish` 是元件庫：元件、主題、翻譯。`fishapp` 是處理視窗以外桌面功能的小模組，例如通知和使用者的語言。（想要一個什麼都設定好的專案，包括測試和發行流程，可以用 `fish new` 從範本產生；這份教學從零開始，好讓你看到每一部分。）

## 3. 視窗的內容

建立 `ui.go`。Gio 程式每一幀都重畫整個視窗，所以元件的狀態放在幀迴圈之外的結構裡：

```go
// lengths 是計時器可選的長度（分鐘）。
var lengths = []int{15, 25, 50}

// UI 是計時器的視窗。它的狀態放在這裡，在幀迴圈之外。
type UI struct {
	th *fish.Theme
	tr *i18n.Bundle

	length fish.Select
	dark   widget.Bool
	start  widget.Clickable

	running bool
	ends    time.Time

	now  func() time.Time // 時鐘；測試會換成自己的
	done func()           // 時間到時呼叫
}

func newUI(th *fish.Theme, tr *i18n.Bundle) *UI {
	u := &UI{th: th, tr: tr, now: time.Now}
	u.length.Selected = 1 // 25 分鐘
	return u
}
```

`fish.Select` 是下拉選單的狀態，`widget.Bool` 是開關的狀態，`widget.Clickable` 是按鈕的狀態。`tr` 負責翻譯文字，第 5 步會用到。

`Layout` 負責畫出視窗：先處理使用者從上一幀以來做了什麼，再把元件排成一欄：

```go
func (u *UI) Layout(gtx layout.Context) layout.Dimensions {
	u.update(gtx)
	th, tr := u.th, u.tr

	var options []string
	for _, m := range lengths {
		options = append(options, tr.N("%d minute", "%d minutes", m))
	}
	label := tr.T("Start")
	if u.running {
		label = tr.T("Stop")
	}
	return layout.UniformInset(fish.S6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return fish.Column(gtx, fish.S4,
			fish.Text(th, fish.Display, u.clock()).Layout,
			fish.SelectField(th, &u.length, tr.T("Length"), options...).Layout,
			fish.Switch(th, &u.dark, tr.T("Dark mode")).Layout,
			fish.Button(th, &u.start, label).Layout,
		)
	})
}
```

`fish.S6` 與 `fish.S4` 是主題的間距級距（24 與 16 dp）；`fish.Display` 是字級中最大的一級。每個元件的第一個參數都是主題，所以顏色、大小、焦點框和深色配色都來自同一個地方。

`update` 回應點擊並讓時鐘前進。Gio 只在有變化時才重畫，所以計時中會要求一秒後再畫一幀：

```go
func (u *UI) update(gtx layout.Context) {
	if u.dark.Update(gtx) {
		u.th.SetDark(u.dark.Value)
	}
	if u.start.Clicked(gtx) {
		u.running = !u.running
		u.ends = u.now().Add(time.Duration(lengths[u.length.Selected]) * time.Minute)
	}
	if u.running {
		if !u.now().Before(u.ends) {
			u.running = false
			if u.done != nil {
				u.done()
			}
		} else {
			// 一秒後再畫一次，顯示新的時間。
			gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(time.Second)})
		}
	}
}

// clock 是剩下的時間，以分:秒表示。
func (u *UI) clock() string {
	left := time.Duration(lengths[u.length.Selected]) * time.Minute
	if u.running {
		left = u.ends.Sub(u.now()).Round(time.Second)
	}
	return fmt.Sprintf("%02d:%02d", int(left.Minutes()), int(left.Seconds())%60)
}
```

## 4. 視窗

建立 `main.go`。Gio 需要主 goroutine（`app.Main`），所以視窗在自己的 goroutine 裡執行：

```go
//go:embed locales/*.po
var locales embed.FS

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Focus timer"), app.Size(unit.Dp(420), unit.Dp(520)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}
```

`run` 準備好文字和主題，然後回應視窗的事件，直到視窗關閉。`th.Root` 會畫出背景，並提供 Fish 元件共用的東西，例如對話框和焦點：

```go
func run(w *app.Window) error {
	tr := i18n.NewBundle("en")
	tr.LoadFS(locales, "locales")
	lang := tr.SetLanguage(fishapp.Languages()...)
	th := fish.NewTheme()
	th.Strings = tr.FishStrings()
	// 中文、日文、韓文需要使用系統裡的字型。
	if path := fonts.ForLanguage(lang); path != "" {
		if faces, err := fonts.LoadOne(path, "Fallback"); err == nil {
			th.AddFallbackFonts(faces...)
		}
	}

	u := newUI(th, tr)
	u.done = func() {
		fishapp.Notify("Focus timer", tr.T("Focus timer"), tr.T("Time for a break."))
	}

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, u.Layout)
			e.Frame(gtx.Ops)
		}
	}
}
```

`fishapp.Languages` 是系統設定的使用者語言清單（Windows、macOS，或 Linux 上的 `LANGUAGE` 與 `LANG`）；`SetLanguage` 會挑出程式有的第一個語言並回傳。時間到時，`fishapp.Notify` 會顯示桌面通知。

`go:embed` 那一行需要至少一個 PO 檔，所以程式要在下一步之後才能建置。

## 5. 翻譯

`fish i18n` 會找出傳給 `T`、`N` 等翻譯函式的文字，寫進 `locales/messages.pot`；`new` 則從它開始一個新語言：

```sh
fish i18n extract
fish i18n new zh-TW
```

用任何文字編輯器或 Poedit 之類的翻譯工具打開 `locales/zh-TW.po`，填好每個 `msgstr`：

```po
msgid "Start"
msgstr "開始"

msgid "%d minute"
msgid_plural "%d minutes"
msgstr[0] "%d 分鐘"
```

中文只有一種複數形，英文有兩種；PO 檔的 `Plural-Forms` 那一行告訴 Fish 哪個數字用哪個形式。`fish i18n check` 會統計翻譯進度，並找出像是少了 `%d` 之類的錯誤。現在用英文和中文各執行一次：

```sh
fish run
LANGUAGE=zh_TW fish run      # Linux；Windows 與 macOS 則依系統語言
```

之後修改文字時，`fish i18n update` 會把新文字加進每個 PO 檔。詳見[翻譯指南](i18n.zh-TW.md)。

## 6. 不開視窗就能測試

`ui_test.go` 直接驅動視窗內容：設定自己的時鐘、按下「開始」、排版幾幀，不需要視窗也不需要顯示器：

```go
func TestTimer(t *testing.T) {
	u := newUI(fish.NewTheme(), i18n.NewBundle("en"))
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	u.now = func() time.Time { return now }
	finished := 0
	u.done = func() { finished++ }

	// frame 像幀迴圈一樣排版一次視窗，但不開視窗。
	frame := func() {
		gtx := layout.Context{
			Ops:         new(op.Ops),
			Constraints: layout.Exact(image.Pt(420, 520)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Now:         now,
		}
		u.Layout(gtx)
	}

	frame()
	if got := u.clock(); got != "25:00" {
		t.Fatalf("before the start the clock shows %s, want 25:00", got)
	}
	u.start.Click()
	frame()
	now = now.Add(10 * time.Minute)
	frame()
	if got := u.clock(); got != "15:00" {
		t.Errorf("after 10 minutes the clock shows %s, want 15:00", got)
	}
	now = now.Add(15 * time.Minute)
	frame()
	if finished != 1 || u.running {
		t.Errorf("after 25 minutes: finished %d times, running %v", finished, u.running)
	}
}
```

```sh
go test ./...
```

`fish new` 產生的專案還會把不需要顯示器就畫出來的視窗截圖，和你提交的截圖比對；測試裡的打字、焦點與截圖可以參考[範例食譜](cookbook/README.md)。

## 7. 命名與打包

`fish package` 從 `go.mod` 旁邊的 `fish.json` 讀取程式的名稱、識別碼和版本：

```json
{
  "name": "Focus timer",
  "id": "com.example.focustimer",
  "version": "0.1.0",
  "description": "A timer for focused work.",
  "icon": "icon.png",
  "categories": ["Utility"]
}
```

在旁邊放一個至少 256×256 像素的正方形 `icon.png`，然後：

```sh
fish package -targets linux/amd64,windows/amd64
```

`dist/` 裡就會有 Linux 的 `.deb`、`.tar.gz` 與 AppImage，Windows 的安裝程式、zip 和單一 `.exe`，以及 `SHA256SUMS`。macOS 的 `.app` 與 `.dmg` 要在 Mac 上做（`-targets darwin/arm64`）。在設定憑證之前，這些檔案都沒有簽章；[打包指南](packaging.zh-TW.md)說明了簽章、公證，以及未簽章檔案會遇到的警告。

## 8. 發行

一次發行就是各平台的安裝檔，附在一個標籤上。最簡單的做法是 GitHub Actions，在各平台自己的機器上建置。`fish new` 產生的專案附有做這件事的 `.github/workflows/release.yml`；從一個暫時的專案把它複製過來：

```sh
fish new /tmp/scratch && cp -r /tmp/scratch/.github .
git tag v0.1.0 && git push origin v0.1.0
```

這個流程會打包 Windows、macOS 和 Linux，把檔案整理進同一個 `SHA256SUMS`，並開一個包含所有檔案的發行草稿，讓你檢查後再發布。儲存庫的 secrets 裡有憑證時它會簽章；有更新金鑰時，它也會簽署讓已安裝的程式自動更新用的清單（見[打包](packaging.zh-TW.md)）。

## 接下來

- [主題](guide/theming.zh-TW.md)：自己的顏色、密度和字型。
- [範例食譜](cookbook/README.md)：導覽、表單、大型表格、即時圖表。
- [桌面整合](desktop-integration.zh-TW.md)：系統匣圖示、只執行一份、登入時啟動。
- [元件展示](https://github.com/Poseidoncode/fish/tree/main/cmd/gallery)：每個元件都能試用。
