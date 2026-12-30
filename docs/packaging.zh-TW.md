# 打包、簽章與自動更新

`fish package` 把 Fish 程式做成使用者可以安裝的檔案。
[English](packaging.md) · 設計與測試紀錄：[RFC](rfc/packaging.md)

```sh
fish package                                   # 這台機器的平台
fish package -targets windows/amd64,linux/amd64
fish package -targets all                      # 這台機器能編的所有平台
```

設定來自 `fish.json`（欄位見英文版）：名稱、識別碼、版本、說明、圖示、發行者、網站、分類、
`fileTypes`（要關聯的檔案類型；Windows 和 Linux 上雙擊的檔案出現在 `os.Args`，macOS 則由 Gio 的 `app.Events` 以 `file://` 網址的 `app.URLEvent` 送來，見[桌面整合](desktop-integration.zh-TW.md)）和 `updateURL`（更新清單的網址）。`icon.png` 必須是正方形，最好 1024 × 1024。

## 產出

| 平台 | `dist/` 裡的檔案 | 說明 |
| --- | --- | --- |
| Windows | `name-1.2.0-windows-amd64-setup.exe`、`.zip`、`.exe` | 安裝檔不需要系統管理員權限：裝在 `%LOCALAPPDATA%\Programs`，加上開始功能表捷徑和「設定 → 應用程式」裡的項目。`/S` 靜默安裝、`/D=<資料夾>` 指定位置。`.exe` 是自動更新下載的檔案。每個 `.exe` 都帶圖示、版本資訊和高 DPI 設定。 |
| macOS | `name-1.2.0-macos-universal.zip`、`.dmg` | 需要在 Mac 上編：Gio 在 macOS 要 cgo 和 Apple 的 SDK。兩種架構合成一個通用 app。`.dmg` 需要 `hdiutil`。 |
| Linux | `name_1.2.0_amd64.deb`、`name-1.2.0-linux-amd64.tar.gz`、`name-1.2.0-x86_64.AppImage` | AppImage 需要 `mksquashfs`（squashfs-tools 套件），第一次會下載 AppImage runtime。runtime 靜態連結了 libfuse（LGPL 2.1），每個 AppImage 都會在 `usr/share/doc/<name>/appimage-runtime-licences.txt` 附上它的授權和原始碼位置。 |
| 全部 | `SHA256SUMS`、`update.json` | `update.json` 只在指定 `-update-url`（或 `updateURL`）且有金鑰時產生。 |

這台機器編不了的平台會跳過並說明原因。每個平台用一台 CI 機器：`fish new` 會在專案裡放
`.github/workflows/release.yml`，推上 `v1.2.0` 這類標籤時在 Linux、Windows、macOS 各自打包，並建立 GitHub 草稿版本。

## 不簽章

不簽章也能用，但會有警告：Windows SmartScreen 會顯示「Windows 已保護您的電腦」（其他資訊 → 仍要執行），
macOS 要使用者到「系統設定 → 隱私權與安全性」允許後才能打開。Linux 不會問。適合測試和內部工具。

## 簽章

簽章需要只有發行者能申請的憑證；環境變數裡有這些設定時，`fish package` 就會簽。

**Windows（Authenticode）：** `FISH_WINDOWS_PFX`（憑證與私鑰 .pfx）、`FISH_WINDOWS_PFX_PASSWORD`、
`FISH_TIMESTAMP_URL`（預設 `http://timestamp.digicert.com`，`none` 表示不加時間戳記）。
在 Windows 上用 `signtool`，其他系統用 `osslsigncode`。存在硬體金鑰或雲端服務的憑證（EV 憑證、
Azure Trusted Signing）要在 Windows 上用廠商的 `signtool` 參數手動簽 `dist/` 裡的檔案。

**macOS（Developer ID 與公證），在 Mac 上：** `FISH_MACOS_IDENTITY`（鑰匙圈裡的
`Developer ID Application: 名稱 (TEAMID)`）、`FISH_NOTARY_PROFILE`（用 `xcrun notarytool store-credentials` 建立的設定檔）。
在 Linux 上可用 [rcodesign](https://github.com/indygreg/apple-platform-rs)：`FISH_MACOS_P12`、
`FISH_MACOS_P12_PASSWORD`、`FISH_NOTARY_API_KEY`。程式本身仍要在 Mac 上編譯。

**CI：** 專案的 `release.yml` 讀這些 secrets：`WINDOWS_PFX_BASE64`、`WINDOWS_PFX_PASSWORD`、
`MACOS_P12_BASE64`、`MACOS_P12_PASSWORD`、`MACOS_IDENTITY`、`APPLE_ID`、`APPLE_TEAM_ID`、
`APPLE_APP_PASSWORD`（App 專用密碼）和 `UPDATE_KEY`。

## 自動更新

1. 產生一次金鑰，私鑰不要放進版本控制：`fish keygen -o ~/secrets/plant-monitor-update.key`，它會印出程式要用的公鑰。
2. 在程式裡檢查更新（程式碼見英文版）：`update.Updater` 帶網址、公鑰、程式識別碼和目前版本；
   `Check` 找新版、`Download` 下載並核對、`Apply` 換掉程式、`Relaunch` 重新啟動。
3. 打包時帶上金鑰，把 `dist/` 裡的檔案全部上傳到更新清單網址所在的資料夾：
   `FISH_UPDATE_KEY=~/secrets/plant-monitor-update.key fish package -targets all`。
   檔案來自好幾台機器時，集中到一個資料夾，用 `fish manifest -key <金鑰> <資料夾>` 簽一份共用的清單。

程式會拒絕：簽章不是你的金鑰簽的清單、別的程式的清單、不比現在新的版本、大小或 SHA-256 和清單不符的檔案。
Linux 上 AppImage 會自己更新；`.deb` 交給套件管理員，從 `.tar.gz` 解開的程式交給解開它的人（`update.ErrNotAppImage`）。程式所在的資料夾不能寫入時（例如放在 /opt 的 AppImage），會得到 `update.ErrNotWritable`。

私鑰遺失就再也無法更新已安裝的程式，請備份。私鑰外洩時，用舊金鑰簽一個帶新公鑰的版本，之後停用舊金鑰。
