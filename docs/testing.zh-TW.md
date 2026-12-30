# 用 fishtest 測試視窗

[`fishtest`](../fishtest) 套件讓測試直接操作 Fish 視窗：用螢幕閱讀器念的名稱找元件，點擊、輸入、拖曳、捲動、按鍵，等待畫面改變，並和錄好的截圖比對。真人在視窗裡錄下的操作，也能當成測試重播。[English](testing.md)

全部都在一般的 `go test` 裡跑，不需要螢幕，時鐘是模擬的，所以測試很快，在每台機器上結果都一樣。同一份測試也能驅動螢幕上真的視窗。

這個套件在 v1 屬於實驗性（見[支援政策](support-policy.zh-TW.md)），API 在小版本仍可能改變。

## 第一個測試

[`examples/cookbook/ui-tests`](../examples/cookbook/ui-tests) 是一個小小的待辦清單。它的測試在沒有螢幕的情況下開啟視窗，像人一樣操作：

```go
func TestAddWithEnterAndButton(t *testing.T) {
	w, u := open(t)
	w.Find("New task").Type("Buy milk")
	w.Press("Enter")
	w.WaitFor("Buy milk")
	w.Find("New task").Type("Call Ada")
	w.Find("Add").Click()
	w.WaitFor("Call Ada")
```

`open` 建立視窗狀態，把它的 `Layout` 交給 `fishtest.New`：

```go
th := fish.NewTheme()
u := newUI(th)
w := fishtest.New(t, u.Layout, fishtest.Theme(th), fishtest.Size(480, 560))
```

`fishtest.Theme` 讓元件在 `th.Root` 裡排版，和 Fish 程式一樣，所以選單、通知和提示都能運作。`Size` 的單位是 dp。

## 找元件

`Find` 會等待一個名稱完全相同、看得到的元件出現並傳回它；以視窗的時鐘計算五秒內沒出現，就讓測試失敗並印出視窗的語意樹。欄位的名稱是它的標籤，按鈕的名稱是上面的文字，核取方塊的名稱是旁邊的文字。

沒有名稱的元件（例如圖示按鈕）改用描述：

```go
w.FindBy(fishtest.Description("Delete One")).Click()
```

`FindBy` 接受任何 `Matcher`：`Name`、`Contains`、`Description`、`Role`（"button"、"checkbox"、"editor"、"radio"、"switch"）、`Selected`、`Enabled`，以及組合用的 `All`。`FindAll` 依閱讀順序傳回所有符合的元件，`Query` 和 `Has` 不等待，`Element.Find` 只在某個元件裡面找，例如表格的一列。

找不到東西時，`w.Dump()` 會印出測試看到的內容。測試找不到的元件，螢幕閱讀器通常也念不出來，所以 `Find` 失敗常常代表少了標籤。

## 操作

| 方法 | 作用 |
|---|---|
| `Click`、`DoubleClick`、`RightClick` | 點元件中央 |
| `ClickAt(fx, fy)` | 點元件內的相對位置：`(0, .5)` 是左邊緣的中點 |
| `Type(text)` | 點元件的輸入框，像輸入法一樣在游標處輸入文字 |
| `SetText(text)` | 取代輸入框的全部文字 |
| `Press(keys)` | 讓元件取得焦點後按鍵 |
| `DragTo(other)`、`DragBy(dx, dy)` | 用主要按鍵拖曳，每一步一個畫面 |
| `Scroll(dx, dy)`、`Hover()` | 在元件上捲動或移動滑鼠 |

視窗本身也有依位置操作的方法（`ClickAt`、`DragFrom`、`ScrollAt`、`MoveTo`）和鍵盤方法：`Press("Short+S")`，`Short` 在 Apple 系統是 ⌘，其他是 Ctrl；`Type`；`Paste`；用 `Clipboard` 取得視窗複製的內容；`MoveFocus` 等於 Tab 和 Shift+Tab。

清單底部以下的元件還沒排版，所以找不到。`w.ScrollTo("Volume")` 會捲到它出現為止；對只露出一部分的元件操作時，會先把它捲進畫面。

## 等待與時間

沒有螢幕時，視窗時鐘每個畫面前進 16 ms，不會等待真實時間。每次操作後，視窗會跑真視窗會跑的畫面：送出輸入的那一個、再一個，以及視窗要求立刻重畫時的更多畫面。

- `WaitFor(name)`、`WaitGone(name)` 等元件出現或消失。
- `Wait("the alarm", func() bool { … })` 等任何條件成立。
- `Advance(5 * time.Second)` 跑畫面直到經過那麼多時間。
- `Settle()` 跑畫面直到動畫結束。

畫面之間會讓其他 goroutine 有機會執行，所以視窗在等的工作可以完成。

## 截圖

`w.Match("list")` 用 GPU 畫出視窗，並和 `testdata/list.png` 比對。第一次執行會錄下圖片；有意改變外觀後，用 `-fishtest.update`（或測試自己的 `-update`，或 `FISHTEST_UPDATE=1`）重新錄。最多允許 0.4% 的像素不同，足以容納不同 GPU 的反鋸齒，但元件移位就會被抓到。失敗時會把新圖和差異圖存到系統暫存資料夾並印出路徑。

截圖需要不接螢幕的 GPU，Mesa 的軟體算圖就夠：在 Linux 安裝 `libgl1-mesa-dri` 並設定 `EGL_PLATFORM=surfaceless`。沒有 GPU 時，`Match` 和 `Screenshot` 會跳過該測試，其他測試照常執行。

## 錄製操作

`fishtest.Replay` 重播錄好的操作：

```go
w := fishtest.Replay(t, "testdata/session.json", u.Layout, fishtest.Theme(th))
```

要錄製時，用 `-fishtest.record` 執行測試：會開啟真的視窗，關掉視窗時把你的操作寫進檔案。按 F12 會在當下加入一次截圖比對。錄下的步驟用名稱記住你點的元件，所以版面移動後仍然能用。這個 JSON 檔可以直接閱讀和手改，步驟的說明在 `fishtest.Step` 的文件裡。

## 真的視窗

`fishtest.Live` 在螢幕上開啟視窗，用同樣的方法驅動，時鐘是真實時間。任何測試加上 `-fishtest.live` 執行就能看著它跑：`New` 會改開真視窗。真視窗需要顯示器，Linux CI 上用 `xvfb-run` 執行（[`tools/fishtest-live.sh`](../tools/fishtest-live.sh)）。Apple 系統只讓主執行緒開視窗，而測試沒有主執行緒，所以那裡會跳過真視窗測試；不需要螢幕的測試在各平台都能跑。

## 在 CI 裡

Fish 自己的 CI 在 Linux 和 Windows 上跑這些不需螢幕的測試，並在 Linux 上用 Xvfb 跑真視窗測試。用 `fish new` 建立的專案，`internal/ui/behavior_test.go` 一開始就是這樣寫的。
