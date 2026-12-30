# 快速入門

從裝好 Go 到看到 Fish 視窗，只要幾分鐘。
[English](quickstart.md)

## 1. 安裝 Go 與系統套件

Fish 需要 Go 1.25 以上：<https://go.dev/dl/>。

- **Windows：** 不用再裝別的。
- **macOS：** Xcode 命令列工具（`xcode-select --install`）。
- **Linux：** C 編譯器和 Gio 用到的函式庫。Debian 與 Ubuntu：

  ```sh
  sudo apt install gcc pkg-config libwayland-dev libx11-dev libx11-xcb-dev \
    libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev libffi-dev \
    libxcursor-dev libvulkan-dev
  ```

## 2. 安裝 fish 指令

```sh
go install github.com/Poseidoncode/fish/cmd/fish@latest
fish doctor
```

`fish doctor` 檢查 Go、C 編譯器和函式庫，缺什麼就印出安裝指令（Debian、Ubuntu、Fedora、Arch）。
如果找不到 `fish`，把 Go 的 bin 資料夾加進 `PATH`，位置是 `$(go env GOPATH)/bin`。
（Fish shell 是另一個同名程式；如果你用它，改用
`go run github.com/Poseidoncode/fish/cmd/fish@latest`，或用 `go build -o fishui` 換個名字安裝。）

## 3. 建立專案

```sh
fish new plant-monitor
cd plant-monitor
fish run
```

`fish new` 有三種樣板，用 `-template` 挑：

| 樣板 | 內容 |
| --- | --- |
| `monitor`（預設） | 監控台：三個帶警戒區的儀表、有警報線的即時折線圖、操作員可確認的警報清單，加上系統匣圖示和每筆警報的通知。 |
| `table` | 資料工具：五萬列可搜尋、排序、依類別篩選的表格，加上明細窗格和用系統存檔對話框匯出 CSV。 |
| `settings` | 設定視窗：側欄分區、會檢查格式的欄位、深色模式與主色，存成使用者設定資料夾裡的 JSON。 |

每個專案的結構都一樣：

```
plant-monitor/
  main.go                      開視窗
  internal/ui/ui.go            視窗本身
  internal/ui/*_test.go        不開視窗就能點擊、輸入、截圖比對
  fish.json                    名稱、識別碼、版本和圖示，給打包用
  icon.png                     換成你自己的圖示
  .github/workflows/ci.yml     在 Linux 跑測試、編譯 Windows 版
```

## 4. 改程式、馬上看到

```sh
fish run -watch
```

`-watch` 會在你存檔（`.go`、`.json` 或圖片）時重新編譯並重啟程式。編譯失敗時保留正在跑的程式並印出錯誤。

## 5. 測試

```sh
go test ./...
```

視窗的測試不會真的開視窗。截圖測試第一次會錄下 `internal/ui/testdata/screen-light.png` 和
`screen-dark.png`，請提交進版本控制，之後每次都和它們比對。在沒有螢幕的 Linux（CI、容器）上，
設定 `EGL_PLATFORM=surfaceless`。刻意改了外觀之後，重新錄製：

```sh
go test ./internal/ui -run Screens -update
```

## 6. 編譯其他平台

```sh
fish build -targets all
```

執行檔放在 `dist/`。Windows 版在哪台機器都能編。Gio 在 Linux 和 macOS 需要 cgo，
所以 `fish build` 會跳過這台機器編不了的平台並說明原因：macOS 要在 Mac 上編；
其他處理器的 Linux 需要 C 交叉編譯器（`CC_linux_arm64=...`），
除非專案改用 Fish 版的 Gio，它編 Linux 不需要 cgo。

## 下一步

- [翻譯](i18n.zh-TW.md)：專案的文字在 `locales/*.po`；改完程式碼後執行 `fish i18n update`，要新增語言就執行 `fish i18n new fr`。
- [cookbook](cookbook/README.md)：八個常見情境的小程式。
- gallery：`go run github.com/Poseidoncode/fish/cmd/gallery@latest`。
- [主題](guide/theming.zh-TW.md)。
