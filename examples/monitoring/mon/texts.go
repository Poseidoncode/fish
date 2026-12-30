// SPDX-License-Identifier: Apache-2.0

package mon

import (
	"github.com/Poseidoncode/fish/controls"
	"github.com/Poseidoncode/fish/fish"
)

// Languages of the example.
const (
	English = iota
	Chinese
	German
	numLanguages
)

type texts struct {
	title, trend, gauges, sensors, alarms string
	faults, warnings, offline, allNormal  string
	normalBand, warnLimit, alarmLimit     string
	noData, highAlarm, highWarn           string
	lowAlarm, lowWarn                     string
	waiting                               string
}

var allTexts = [numLanguages]texts{
	English: {
		title: "Plant monitoring", trend: "Trend", gauges: "Key values", sensors: "Sensors", alarms: "Alarms",
		faults: "Faults", warnings: "Warnings", offline: "Offline", allNormal: "All normal",
		normalBand: "Normal", warnLimit: "Warning", alarmLimit: "Alarm",
		noData: "No data", highAlarm: "High alarm", highWarn: "High warning", lowAlarm: "Low alarm", lowWarn: "Low warning",
		waiting: "Waiting for data…",
	},
	Chinese: {
		title: "工廠監控", trend: "趨勢", gauges: "重點數值", sensors: "感測器", alarms: "警報",
		faults: "故障", warnings: "警告", offline: "離線", allNormal: "全部正常",
		normalBand: "正常", warnLimit: "警告", alarmLimit: "警報",
		noData: "沒有資料", highAlarm: "高警報", highWarn: "高警告", lowAlarm: "低警報", lowWarn: "低警告",
		waiting: "等待資料…",
	},
	German: {
		title: "Anlagenüberwachung", trend: "Verlauf", gauges: "Kennwerte", sensors: "Sensoren", alarms: "Alarme",
		faults: "Störungen", warnings: "Warnungen", offline: "Offline", allNormal: "Alles normal",
		normalBand: "Normal", warnLimit: "Warnung", alarmLimit: "Alarm",
		noData: "Keine Daten", highAlarm: "Hochalarm", highWarn: "Hochwarnung", lowAlarm: "Tiefalarm", lowWarn: "Tiefwarnung",
		waiting: "Warte auf Daten…",
	},
}

var fishStrings = [numLanguages]fish.Strings{English: fish.EnglishStrings, Chinese: fish.ChineseStrings, German: fish.GermanStrings}

var controlWords = [numLanguages]*controls.Words{English: &controls.EnglishWords, Chinese: &controls.ChineseWords, German: &controls.GermanWords}
