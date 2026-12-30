# 資料基準情境

這些情境量的是資料應用每天在做的事：捲動很大的表格、排序、篩選、分組。Fish 用 [`bench/datagrid`](../../bench/datagrid/main.go) 執行；任何人都能用別的工具組（Qt、網頁表格、其他 Go GUI 函式庫）跑同樣的情境並送出結果，讓數字能在同一台機器上比較。[English](data-scenarios.md)

## 資料

一千萬列的庫存紀錄，各處用同樣的方式產生（`data.Scenario`）：

| 欄 | 型別 | 值 |
|---|---|---|
| ID | 整數 | 1 到 10,000,000 |
| Name | 文字 | 1,024 個名稱之一，形容詞加產品，例如 "Cordless drill" |
| Category | 文字 | Electrical、Hardware、Tools、Garden、Paint、Plumbing、Lighting 或 Safety |
| Value | 數字，兩位小數 | 0.00 到 9,999.99 |
| Time | 日期時間 | 2026-01-01 00:00:00 起每列加一秒 |

Fish 用種子 2026 和 12 的 PCG 產生器（Go 的 `math/rand/v2`）產生；確切的名稱和呼叫順序在 [`data/scenario.go`](../../data/scenario.go)。無法照這個產生器做的工具組可以產生等效的隨機資料，送結果時請註明。

## 量測項目

1. **載入：**產生資料並交給工具組的表格模型。
2. **捲動：**1280×800 dp 的視窗，用有表頭的表格顯示資料，五欄都看得到。每個畫面捲三列（120 px），共 300 個畫面；回報畫面時間的平均、中位數和第 99 百分位。量兩次：只算 CPU 的工作（輸入、排版、記錄繪圖），以及包含 GPU 畫完整個畫面。
3. **捲動已排序的資料：**同上，資料依 Value 由大到小排序。
4. **排序：**依 Value（由大到小）排序全部資料，另外依 Name（由小到大，相同時維持 ID 順序）排序。回報直到排序結果可以顯示的時間，並註明期間視窗是否繼續畫畫面。
5. **篩選：**保留 Name 包含 "drill" 的列，不分大小寫。
6. **分組：**依 Category 分組，每組計算 Value 的總和與平均。

長期計畫裡 Fish 的目標：一千萬列表格的一個畫面低於 8 ms。

## Fish 的結果

4 vCPU 雲端容器（Intel Xeon 2.3 GHz）、Go 1.27.5、原版 Gio、Mesa llvmpipe 軟體算圖，2026 年 12 月 28 日。完整檔案在 [bench/results/v1.2-data.txt](../../bench/results/v1.2-data.txt)。

| 量測 | 結果 |
|---|---|
| 載入一千萬列 | 0.68 秒 |
| 捲動，CPU 工作，中位數（第 99 百分位） | 1.38 ms（1.9 ms） |
| 捲動已排序資料，CPU 工作，中位數（第 99 百分位） | 0.94 ms（1.5 ms） |
| 捲動，由 llvmpipe 在 CPU 上算圖，中位數 | 19.2 ms |
| 依 Value 排序 | 1.6 秒，在背景執行 |
| 依 Name 排序 | 1.0 秒，在背景執行 |
| 篩選 "drill" | 0.11 秒，在背景執行 |
| 依 Category 分組並計算兩種彙總 | 1.3 秒，在背景執行 |

CPU 工作遠低於 8 ms 的目標。由同樣四個核心上的軟體算圖器畫圖時，一個畫面約 20 ms；這個數字幾乎反映不了真 GPU，真 GPU 還沒量過。排序、篩選和分組不會讓視窗停住：新結果完成前，視窗繼續畫上一個結果並顯示進度線。

## 執行方式

```sh
go run ./bench/datagrid                                  # CPU 工作
EGL_PLATFORM=surfaceless go run ./bench/datagrid -gpu    # 每個畫面都由 GPU 畫完
go test -run '^$' -bench . -benchmem ./data              # 套件的基準測試
```

`-rows` 改變列數，`-frames` 改變捲動的畫面數；中位數畫面超過 `-budget`（8 ms）時指令會失敗。在有真 GPU 的機器上用 `bench/run.sh` 存結果時，把 `FISH_GPU` 設成 GPU 名稱，效能頁就會把它算成真 GPU 的數字。

## 送出結果

開一個 issue 或 pull request，在 `bench/results/` 下新增以工具組和機器命名的檔案，例如 `others-qt6-ryzen7.txt`。先用 `#` 開頭的註解行寫明機器、作業系統、工具組與版本、資料怎麼產生、每一步怎麼量，再用 Go 基準測試格式每項一行。網站的效能頁會顯示那裡的每個檔案。
