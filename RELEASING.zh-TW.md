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
