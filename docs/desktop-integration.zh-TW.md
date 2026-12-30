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
| 開啟的檔案 | 在 `os.Args`；第二次啟動會透過 `Messages` 交給第一份 | 同左 | Gio `app.Events` 送來的 `app.URLEvent`，網址是 `file://` |

桌面沒有系統匣時（沒裝擴充的 GNOME、沒有工作階段匯流排的伺服器），`NewTray` 會回傳錯誤。程式應該像範本那樣不帶圖示繼續執行，`fishapp.Notify` 在那裡照樣能用。

## 已在這裡測過的，以及還要手動測的

自動化測試在 Linux 上對私有 D-Bus 執行，搭配假的系統匣主機、通知服務和 portal；只執行一份的測試在 CI 的每個平台都會跑。Windows 的程式碼也在 Wine 下跑過（系統匣、氣球提示、選單、登入時啟動、外觀、只執行一份）。準備這個版本的環境無法編譯 macOS 的程式碼，所以要在 Mac 上測過才算完成。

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
