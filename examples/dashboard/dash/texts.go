// SPDX-License-Identifier: Apache-2.0

package dash

// texts holds every word the dashboard shows itself. Fish's components
// show their own words from Theme.Strings.
type texts struct {
	App                                        string
	Overview, Customers, NewCustomer, Settings string

	Revenue, ActiveCustomers, AvgSpend, Churn string
	VsLastMonth                               string
	TopCustomers, DailyRevenue, PerDay        string

	SearchCustomers, Export, Matches, Showing  string
	ColID, ColName, ColCity, ColPlan, ColSpent string
	Plans                                      [numPlans]string
	Back, Delete, DeleteTitle, DeleteBody      string
	Cancel, Deleted, DeletedBody               string
	Email, City                                string

	Name, NamePlaceholder, EmailPlaceholder, Plan string
	Notes, NotesHelper, Save, Clear               string
	Saved, SavedBody, Invalid, InvalidBody        string

	Appearance, Dark, Accent, Language, HighContrast string
	ExportDone, ExportDoneBody, ExportFailed         string
	NoFont                                           string
}

var english = texts{
	App:      "Fish Dashboard",
	Overview: "Overview", Customers: "Customers", NewCustomer: "New customer", Settings: "Settings",

	Revenue: "Monthly revenue", ActiveCustomers: "Active customers", AvgSpend: "Average spend", Churn: "Churn rate",
	VsLastMonth:  "vs. last month",
	TopCustomers: "Top customers", DailyRevenue: "Daily revenue, last 90 days", PerDay: "Revenue",

	SearchCustomers: "Search name, email or city", Export: "Export CSV",
	Matches: "%s of %s customers", Showing: "Customer %s",
	ColID: "ID", ColName: "Name", ColCity: "City", ColPlan: "Plan", ColSpent: "Spent",
	Plans: [numPlans]string{"Free", "Team", "Business"},
	Back:  "Back", Delete: "Delete customer",
	DeleteTitle: "Delete %s?",
	DeleteBody:  "Their orders stay in the reports, but the customer can no longer sign in.",
	Cancel:      "Cancel", Deleted: "Customer deleted", DeletedBody: "%s was removed.",
	Email: "Email", City: "City",

	Name: "Name", NamePlaceholder: "Ada Lovelace", EmailPlaceholder: "ada@example.com", Plan: "Plan",
	Notes: "Notes", NotesHelper: "Visible to your team only.", Save: "Save customer", Clear: "Clear",
	Saved: "Customer saved", SavedBody: "%s was added.",
	Invalid: "Check the form", InvalidBody: "Some fields need your attention.",

	Appearance: "Appearance", Dark: "Dark mode", Accent: "Accent color", Language: "Language",
	HighContrast: "High contrast",
	ExportDone:   "Export finished", ExportDoneBody: "%s customers written to %s.", ExportFailed: "Export failed",
	NoFont: "No font for Chinese, Japanese and Korean text was found; start with -cjk to name one.",
}

var chinese = texts{
	App:      "Fish 儀表板",
	Overview: "總覽", Customers: "客戶", NewCustomer: "新增客戶", Settings: "設定",

	Revenue: "本月營收", ActiveCustomers: "活躍客戶", AvgSpend: "平均消費", Churn: "流失率",
	VsLastMonth:  "與上月相比",
	TopCustomers: "消費最高的客戶", DailyRevenue: "近 90 天每日營收", PerDay: "當日營收",

	SearchCustomers: "搜尋姓名、電子郵件或城市", Export: "匯出 CSV",
	Matches: "%s／%s 位客戶", Showing: "客戶 %s",
	ColID: "編號", ColName: "姓名", ColCity: "城市", ColPlan: "方案", ColSpent: "消費",
	Plans: [numPlans]string{"免費", "團隊", "企業"},
	Back:  "返回", Delete: "刪除客戶",
	DeleteTitle: "要刪除 %s 嗎？",
	DeleteBody:  "訂單仍會留在報表裡，但這位客戶將無法再登入。",
	Cancel:      "取消", Deleted: "已刪除客戶", DeletedBody: "已移除 %s。",
	Email: "電子郵件", City: "城市",

	Name: "姓名", NamePlaceholder: "王小明", EmailPlaceholder: "ming@example.com", Plan: "方案",
	Notes: "備註", NotesHelper: "只有你的團隊看得到。", Save: "儲存客戶", Clear: "清除",
	Saved: "已儲存客戶", SavedBody: "已新增 %s。",
	Invalid: "請檢查表單", InvalidBody: "有些欄位需要修正。",

	Appearance: "外觀", Dark: "深色模式", Accent: "強調色", Language: "語言",
	HighContrast: "高對比",
	ExportDone:   "匯出完成", ExportDoneBody: "已將 %s 位客戶寫入 %s。", ExportFailed: "匯出失敗",
	NoFont: "找不到中日韓文字型；啟動時可用 -cjk 指定。",
}
