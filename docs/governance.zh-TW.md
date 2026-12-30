# 治理

Fish 怎麼做決定，以及專案成長後會怎麼改變。[English](governance.md)

## 現在：一位主要維護者

Fish 由作者主導，做最後決定。為了讓這件事可被檢視：

- 每一項重大決定都寫成 [docs/adr](adr) 裡的 ADR，記下選項和理由。
- 新的公開 API 走 RFC（[docs/rfc/README.md](rfc/README.md)），任何人都能留言，至少開放 7 天。
- 發版照 [RELEASING.zh-TW.md](../RELEASING.zh-TW.md) 與[支援政策](support-policy.zh-TW.md)；安全問題照 [SECURITY.md](../SECURITY.md)。

## 階段

| 階段 | 時機 | 怎麼決定 |
| --- | --- | --- |
| 主要維護者 | 現在 | 主要維護者決定；ADR 和 RFC 記錄理由。 |
| 維護者小組 | 有三位常態貢獻者 | 有審查過的修改紀錄的貢獻者受邀成為維護者，取得提交權，列在 MAINTAINERS.md 和 CODEOWNERS。pull request 需要兩位核准。爭議和新模組由維護者多數決，平手時由主要維護者決定。 |
| 財務託管 | 有定期贊助收入 | 專案加入財務託管單位（例如 Open Source Collective），讓金錢的收支公開。支出由維護者決定，每月公布錢用在哪裡。 |

常態貢獻者指三個月內至少有五個有份量的 pull request 被合併，並且會審查別人的修改。

## 成為維護者

任何維護者都可以提名；其他維護者有 7 天可以反對。六個月沒有活動的維護者改列為榮譽維護者，想回來時提出即可。

## 金錢

贊助（GitHub Sponsors、OpenCollective）、補助和付費支援都是可能的來源，見長期計畫。收入一律公開，
其中一部分撥給 Fish 賴以為基礎的上游 Gio。贊助者不能因此對路線圖或程式審查有發言權。

## 修改這份文件

和其他重大決定一樣，走 RFC。
