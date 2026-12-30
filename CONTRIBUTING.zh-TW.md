# 參與 Fish 開發

謝謝你願意幫忙。issue、pull request 和討論都可以用中文或英文。[English](CONTRIBUTING.md)

## 開始之前

- **錯誤與小修正：** 直接開 pull request；不確定是不是錯誤，可以先開 issue。
- **新的公開 API**（穩定套件裡新的匯出名稱，或新的套件）：先照
  [docs/rfc/README.md](docs/rfc/README.md) 開 RFC。實驗性套件的小幅新增不一定要 RFC，可以在 issue 裡問。
- **大幅改變底層行為的修改**放在 Loaves（`github.com/Poseidoncode/loaves`）；見 ADR-001。
- 想找起點，可以看標了 `good first issue` 的項目。

每個 issue 和 pull request 我們的目標是 7 天內第一次回覆。超過一週沒消息，歡迎禮貌地提醒。

## 開發者原創聲明（DCO）

Fish 和 Gio 一樣使用 [Developer Certificate of Origin](https://developercertificate.org/)，
不用簽貢獻者授權協議。每個 commit 都要加簽名：

```sh
git commit -s -m "fish: fix the focus ring of disabled buttons"
```

這會加上 `Signed-off-by: 你的名字 <you@example.com>`，表示修改是你寫的，或你有權以 Fish 的授權
（Apache 2.0）提交。請用真名或大家認得的名字。從 fork 送來的 pull request 若有 commit 沒簽名，檢查會失敗；
用 `git rebase --signoff main` 補上再推一次即可。

## 開發 Fish

需要 Go 1.25 以上；Linux 另需 Loaves（和 Gio 相同）的系統套件（`go run ./cmd/fish doctor` 會列出來）。

```sh
go test ./...                                   # 工作區裡的所有模組
EGL_PLATFORM=surfaceless go test ./...          # 沒有螢幕的 Linux：連截圖一起畫
go test ./gallery -run Golden -update           # 刻意改了外觀之後
go run ./cmd/gallery                            # 看所有元件
```

Fish 建立在 Loaves 上。要搭配本機的 Loaves 測試：

```sh
go work edit -replace github.com/Poseidoncode/loaves=../loaves
go test ./...
go work edit -dropreplace github.com/Poseidoncode/loaves   # 不要提交這行替換
```

測試會檢查這些規則：

- 每個套件的匯入規則（`internal/depcheck`、ADR-001）：函式庫套件不能匯入程式、範例或任何特定平台的東西。
- 承諾零配置的元件在穩定畫面不配置記憶體（`fish/allocs_test.go`）。
- 每個控制項都有無障礙名稱，Tab 順序符合閱讀順序（`gallery`）。
- gallery、cookbook 和樣板的截圖與 `testdata` 一致。

風格：`gofmt`、`go vet`、`staticcheck` 都要乾淨。文件註解用完整句子，說明這個名稱能為呼叫者做什麼。
commit 訊息以套件開頭（`charts: keep the view when data is replaced`），內文說明原因。

## Pull request

- 一個 pull request 一個主題；重構和行為改變分開送。
- 使用者會注意到的改變，在 CHANGELOG.md 的「Unreleased」下加一行。
- 外觀上的改變，在說明裡附截圖會很有幫助。
- 由維護者審查；維護者達到三位以上後需要兩位核准（docs/governance.md）。

## 回報安全問題

絕對不要開公開 issue，請見 [SECURITY.md](SECURITY.md)。

## 行為準則

所有參與者都遵守[行為準則](CODE_OF_CONDUCT.md)。
