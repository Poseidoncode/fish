# 發佈 Fish 的步驟

這些步驟會把 Fish 和 Fish 版 Gio 公開到網路上，請在決定好之後再做。

套件路徑已經設定成你的帳號：

- Fish：`github.com/Poseidoncode/fish`
- Fish 版 Gio：`github.com/Poseidoncode/gio`

如果你的帳號下已經有名為 `fish` 或 `gio` 的儲存庫，請先告訴我，我會換成別的名稱。

## 1. 發佈 Fish

1. 在 GitHub 建立一個名為 `fish` 的公開儲存庫，不要勾選自動產生 README、授權檔或 .gitignore。
2. 解開 fish-release.zip，在 `fish` 資料夾裡執行：

```sh
git remote add origin https://github.com/Poseidoncode/fish.git
git push -u origin main
```

3. 到儲存庫的 Actions 頁面，確認自動測試通過。
4. 標上版本號：

```sh
git tag v0.1.0
git push origin v0.1.0
```

幾分鐘後，別人就能用 `go get github.com/Poseidoncode/fish/fish@latest` 安裝。
也可以打開 https://pkg.go.dev/github.com/Poseidoncode/fish 讓說明文件頁面立即建立。

## 2. 發佈 Fish 版 Gio（選用的加速版）

Fish 版 Gio 在 fish-gio.zip 的 `gio` 資料夾裡，已經是一個 git 儲存庫：最底下是原版 Gio v0.10.3，上面每組改動一個提交。它的套件名稱保持 `gioui.org`，所以不用改任何程式碼。

1. 在 GitHub 建立一個名為 `gio` 的公開儲存庫，一樣不要勾選自動產生任何檔案。
2. 解開 fish-gio.zip，在 `gio` 資料夾裡執行：

```sh
git remote add origin https://github.com/Poseidoncode/gio.git
git push -u origin main
git tag v0.10.3-fish.1
git push origin v0.10.3-fish.1
```

3. 想用加速版的人，在自己程式的 `go.mod` 加這一行：

```
replace gioui.org => github.com/Poseidoncode/gio v0.10.3-fish.1
```

## 之後發新版

- Fish：更新 CHANGELOG.md，再標上新的版本號，例如 `v0.2.0`。
- Fish 版 Gio 修正：標上 `v0.10.3-fish.2`，並把 Fish README 裡的版本號一起更新。
- Gio 官方出新版時（例如 v0.10.4）：把這些提交搬到新版上，測試通過後標上 `v0.10.4-fish.1`，並把 Fish 的 go.mod 和 README 一起更新。

## 從 v0.4 到 v1.0 的發版順序

計畫的六個里程碑各在一個分支上：`v0.4-measurable`、`v0.5-dashboard`、`v0.6-charts`、`v0.7-platforms`、`v0.8-api-review`、`v1.0-rc`，每個都建在前一個上面。Fish 版 Gio 另有 `ci/github-actions` 和建在它上面的 `v0.7-ime-results`。

每一步都要先過這兩道關卡（ADR-001）：

- Fish 發版：CI 的 stock 和 fork 兩種 Gio 都綠燈，`windows`、`macos`、`ime` job 也綠燈。
- Fish 版 Gio 發版：它的 CI 裡 `fish` job（在分支上跑 Fish 全部測試）綠燈。

### 1. 合併並發 v0.4 到 v0.8

1. 依序把分支合進 main，每合一個就看 CI。可以每個里程碑各標一個版本（`v0.4.0` … `v0.8.0`），也可以合完再一次標 `v0.8.0`。
2. 標版本前，把 CHANGELOG.md 裡對應的「Unreleased (v0.x)」改成版本號和日期。
3. 發版說明附上效能數字：用 `bench/run.sh v0.x` 在同一台機器上量，和上一版的檔案用 benchstat 比；慢了超過 10% 要寫原因。
4. Fish 版 Gio：`v0.10.3-fish.2` 一次包含所有分支（CI、輸入法結果、筆、DynamicImage、CustomImage），步驟在下面「從 v1.0.0 到 v1.1.0」第 0 步。先發的話，把 Fish 的 `.github/workflows/ci.yml` 裡的 `FISH_GIO` 改成新 tag；README 的 replace 行等 v1.1 再改。

### 2. 把 charts 拆成獨立模組（ADR-003）

拆分腳本在 v1.0-rc 分支裡，所以先把 `v1.0-rc` 合進 main，再在 main 上執行：

```sh
tools/split-charts.sh v0.8.0
go work edit -go=1.25.0   # v1.0-rc 版的腳本會寫入本機的 Go 版本；之後的版本已自動處理
```

腳本會建立 `charts/go.mod` 和 `go.work`，並印出接下來的步驟：提交、標 `charts/v0.1.0`、讓根模組 require 它。

### 3. 發 v1.0.0-rc.1

1. 照 `docs/support.md` 的手動步驟，在 Windows、macOS、Android、iOS 和瀏覽器各跑一次，把結果填進表格。
2. 把 CHANGELOG.md 的「v1.0.0-rc.1」標上日期，標 `v1.0.0-rc.1` 並推上去。
3. rc 期間只收不破壞 API 的修正；有修正就標 `v1.0.0-rc.2`。需要破壞 API 的問題，表示還不能進 v1.0。

### 4. 發 v1.0.0

rc 期間沒有需要破壞 API 的修正，而且 stock 與 fork 兩種 Gio 都綠燈、README、主題指南、支援表與 CHANGELOG 都是最新的，就把 CHANGELOG 的「v1.0.0-rc.1」改成「v1.0.0」和日期，標 `v1.0.0`。之後 `fish` 的公開 API 受語意化版本保護，要移除東西只能等 v2。

## 從 v1.0.0 到 v1.1.0

v1.2 到 v1.16 這些分支名稱只是工作階段的編號，不會變成標籤。它們全部對 `fish` 只有新增（docs/api-review-v1.1.md），所以合起來發成一個次版本 v1.1.0。發版準備分支 `release-v1.1` 建在 v1.16 上面，包含全部內容。

### 0. Fish 版 Gio 先發 `v0.10.3-fish.2`

v1.1 的 `-tags fishgio` 功能（筆、DynamicImage、CustomImage）需要 Fish 版 Gio 的新版本。Fish 版 Gio 的 `release-fish.2` 分支已經把 `ci/github-actions`、`v0.7-ime-results` 和 `pen-more`（含 pen-input、dynamic-image、custom-image）合在一起，README-FISH.md 的衝突也解好了。

1. 把 `release-fish.2` 推上去開 PR 合進 main，CI 的 `fish` job 綠燈。
2. 標 `v0.10.3-fish.2` 並推上去。
3. 這一步可以在 v1.0.0 之前做；做了的話，v1.0.0 的 CI 就把 `FISH_GIO` 改成 `v0.10.3-fish.2`（`FISH_GIO_PEN` 先維持 `false`）。

### 1. 合併

1. 開一個 PR，把 `release-v1.1` 合進 main（想逐一審查也可以照順序每個里程碑一個 PR）。
2. Git 會在 `go.work` 回報衝突：charts 拆分時建了一份，v1.14 也建了一份。保留三個模組：

```
go 1.25.0

use (
	.
	./charts
	./raster
)
```

3. 在這個 PR 裡把 `.github/workflows/ci.yml` 的 `FISH_GIO` 設成 `github.com/Poseidoncode/gio@v0.10.3-fish.2`、`FISH_GIO_PEN` 設成 `"true"`，並把 README 和 README.zh-TW 安裝一節 replace 行裡的 `v0.10.3-fish.1` 改成 `v0.10.3-fish.2`（docs/support.md 裡記錄測試版本的 fish.1 不用改）。
4. 等 CI 全部綠燈：stock 和 fork 兩種 Gio、`windows`、`macos`、`ime`、raster 的 `GOEXPERIMENT=simd`。

### 2. 發 v1.1.0-rc.1

1. 照 docs/support.md 在各平台手動檢查。筆、真實 GPU 的 `go run ./cmd/canvasbench`、macOS 和 iOS 的編譯可以在 rc 期間補，不擋發版，因為相關 API 都是實驗性的；查到的結果填進 docs/support.md。
2. CHANGELOG 的「v1.1.0 (not released yet)」先保留，標 `v1.1.0-rc.1` 並推上去。發版說明草稿在 docs/release/v1.1.0-rc.1.md。

### 3. 讓 charts 和 raster 有自己的版本

charts 在 v1.1 用到 `fish` 新增的 `NumberFormat`，所以要 require 一個 v1.1 的標籤：

```sh
cd charts
GOWORK=off go get github.com/Poseidoncode/fish@v1.1.0-rc.1
GOWORK=off go mod tidy
cd ..
git commit -am "charts: require fish v1.1.0-rc.1"
git tag charts/v0.2.0 && git push origin charts/v0.2.0

GOWORK=off go get github.com/Poseidoncode/fish/charts@v0.2.0
GOWORK=off go mod tidy
git commit -am "require charts v0.2.0"

git tag raster/v0.1.0 && git push origin raster/v0.1.0
```

`GOWORK=off go build ./...` 在根目錄通過，表示不靠 go.work 的使用者也能編譯範例。

### 4. 發 v1.1.0

rc 期間沒有需要破壞 `fish` API 的修正，就把 CHANGELOG 的標題改成「v1.1.0」和日期，標 `v1.1.0` 並推上去，再打開 https://pkg.go.dev/github.com/Poseidoncode/fish 讓文件頁面更新。
