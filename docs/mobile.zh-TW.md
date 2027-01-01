# 手機、平板與內嵌式 Linux

Fish 程式在 Android、iOS 和內嵌式 Linux 裝置上，用的是和桌面相同的程式碼。這頁說明那些地方有什麼不同：用手指而不是滑鼠、螢幕小鍵盤、系統的深色模式，以及在沒有桌面環境的裝置上全螢幕執行。哪些裝置測過什麼，列在[平台支援](support.md)。[English](mobile.md)

## 給手指的觸控尺寸

`fish.Touch` 密度會讓按鈕、清單列、分頁、標籤、選單列、文字欄位、月曆日期、顏色樣本、核取方塊、選項按鈕和開關至少 `fish.TouchTarget`（48 dp）高，圖示按鈕也一樣寬，手指才按得準。Android 和 iOS 預設就是這個密度；其他系統上若是觸控螢幕，可以自己設定：

```go
	th.Density = fish.Touch
```

也可以像 `fish.Dense` 一樣，用 `fish.ForTouch` 只套用在視窗的一部分。核取方塊、選項按鈕和開關畫出來的大小不變，是它所在的那一列變高，整列都可以點。

## 文字

在文字欄位、多行文字欄位和富文字編輯器裡，滑動會捲動文字，點一下會放置游標，點兩下選取一個詞，點三下選取一行或一段。
手指按住不動半秒，會選取手指下的詞，並出現兩個控點和一列「剪下、複製、貼上、全選」的工具列；拖動控點就能移動選取範圍的那一端。用 `widget.Selectable` 做成可選取的文字只有「複製」和「全選」，密碼欄位永遠不提供「剪下」和「複製」。用滑鼠操作時不會出現這些。

這項功能有自動測試，但還沒有在手機或觸控螢幕上試過。

## 用手指測試

`fishtest` 照手機回報的方式模擬觸控：`Tap` 和 `TapAt` 點一下，`Swipe` 和 `SwipeFrom` 以不會甩動的速度滑動手指，`KeyboardShown` 回報視窗是否要求顯示小鍵盤。點文字欄位框內任何一處，都會要求小鍵盤：

```go
	w.Find("Name").Tap()
	if !w.KeyboardShown() {
		t.Error("a tap on a text field didn't ask for the soft keyboard")
	}
```

[`fish/touch_test.go`](../fish/touch_test.go) 會點按鈕和開關、拖動滑桿、用滑動捲動清單且不會點到起點那一列，並在點一下之後打字。[`fish/touchtarget_test.go`](../fish/touchtarget_test.go) 會在 Touch 密度下量每個元件的大小。

## 深色模式

`fishapp.WatchAppearance` 在 Linux、Windows 和 macOS 上跟著系統的淺色或深色設定；在瀏覽器裡跟著 `prefers-color-scheme`，所以網頁版也會跟著系統切換。在 Android 和 iOS 上目前會回傳 `fishapp.ErrUnsupported`：Gio 不會傳出這個設定，而讀取它需要的平台程式碼還沒在真機上試過。在那之前，請在程式的設定裡提供選擇，或用 `fish.WithDark` 一開始就用深色。

## 內嵌式 Linux 全螢幕

Gio 在 Linux 上透過 Wayland 或 X11 繪圖，不能經由 DRM/KMS 或 framebuffer 直接畫到螢幕上。所以沒有桌面環境的裝置要在小型的資訊站合成器下執行程式，例如 [cage](https://github.com/cage-kiosk/cage)：它全螢幕顯示一個程式，並把觸控和鍵盤輸入交給它：

```sh
cage -- ./myapp
```

程式用 `app.Decorated(false)` 拿掉標題列，cage 會把整個螢幕給它。要開機就啟動，就以擁有該工作階段的使用者，從 systemd 服務執行 cage，例如服務單元裡有 `ExecStart=/usr/bin/cage -- /usr/local/bin/myapp`、`TTYPath=/dev/tty1` 和 `PAMName=login`，做法照 cage 自己的說明文件。

在 cage 下又用 `app.Fullscreen` 要求全螢幕，原版 Gio v0.10.3 會在第一個畫面就當掉（「zero-sized Draw」），因為 cage 第一次設定視窗時沒有給大小。Gio fork 的 `wayland-fullscreen-size` 分支修好了這個問題；在 cage 下請不要加 `app.Fullscreen`。

[`tools/kioskcheck.sh`](../tools/kioskcheck.sh) 會在無螢幕輸出、軟體繪圖的 cage 下執行[資訊站範例](cookbook/kiosk.md)，截圖並確認程式佔滿整個螢幕且沒有標題列。任何裝了 cage、grim 和 Mesa 的 Linux 機器都能跑；真實裝置的 GPU、觸控螢幕與開機服務則列在[平台支援](support.md)。
