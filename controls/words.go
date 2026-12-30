// SPDX-License-Identifier: Apache-2.0

package controls

import (
	"image"
	"reflect"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"

	"github.com/Poseidoncode/fish/fish"
)

// Status is the state of a piece of equipment or a measurement.
type Status uint8

const (
	// Normal is running as expected.
	Normal Status = iota
	// Warning needs attention soon.
	Warning
	// Fault needs attention now.
	Fault
	// Offline sends no data.
	Offline
)

// Intent returns the fish.Intent that colors s: Positive, Caution,
// Critical or Neutral.
func (s Status) Intent() fish.Intent {
	switch s {
	case Warning:
		return fish.Caution
	case Fault:
		return fish.Critical
	case Offline:
		return fish.Neutral
	}
	return fish.Positive
}

// Words holds the words that controls show and read out.
type Words struct {
	Normal, Warning, Fault, Offline     string
	Critical, High, Medium, Low         string
	All, Unacknowledged, Active         string
	Cleared, Acknowledged               string
	Acknowledge, AcknowledgeAll         string
	Priority, Time, Source, Message     string
	State, NoAlarms                     string
	Rising, Falling, Steady, OutOfRange string
}

// Built-in Words.
var (
	EnglishWords = Words{
		Normal: "Normal", Warning: "Warning", Fault: "Fault", Offline: "Offline",
		Critical: "Critical", High: "High", Medium: "Medium", Low: "Low",
		All: "All", Unacknowledged: "Unacknowledged", Active: "Active",
		Cleared: "Cleared", Acknowledged: "Acknowledged",
		Acknowledge: "Acknowledge", AcknowledgeAll: "Acknowledge all",
		Priority: "Priority", Time: "Time", Source: "Source", Message: "Message",
		State: "State", NoAlarms: "No alarms",
		Rising: "rising", Falling: "falling", Steady: "steady", OutOfRange: "out of range",
	}
	ChineseWords = Words{
		Normal: "正常", Warning: "警告", Fault: "故障", Offline: "離線",
		Critical: "緊急", High: "高", Medium: "中", Low: "低",
		All: "全部", Unacknowledged: "未確認", Active: "作用中",
		Cleared: "已解除", Acknowledged: "已確認",
		Acknowledge: "確認", AcknowledgeAll: "全部確認",
		Priority: "優先度", Time: "時間", Source: "來源", Message: "訊息",
		State: "狀態", NoAlarms: "沒有警報",
		Rising: "上升", Falling: "下降", Steady: "持平", OutOfRange: "超出範圍",
	}
	GermanWords = Words{
		Normal: "Normal", Warning: "Warnung", Fault: "Störung", Offline: "Offline",
		Critical: "Kritisch", High: "Hoch", Medium: "Mittel", Low: "Niedrig",
		All: "Alle", Unacknowledged: "Unquittiert", Active: "Aktiv",
		Cleared: "Gegangen", Acknowledged: "Quittiert",
		Acknowledge: "Quittieren", AcknowledgeAll: "Alle quittieren",
		Priority: "Priorität", Time: "Zeit", Source: "Quelle", Message: "Meldung",
		State: "Zustand", NoAlarms: "Keine Alarme",
		Rising: "steigend", Falling: "fallend", Steady: "gleichbleibend", OutOfRange: "außerhalb des Bereichs",
	}
)

// WordsFor returns the built-in Words in the language of th.Strings:
// Chinese or German when th uses fish.ChineseStrings or
// fish.GermanStrings, and English otherwise. Set a style's Words field for
// other languages.
func WordsFor(th *fish.Theme) *Words {
	switch th.Strings.Done {
	case fish.ChineseStrings.Done:
		return &ChineseWords
	case fish.GermanStrings.Done:
		return &GermanWords
	}
	return &EnglishWords
}

// Status returns the word for s.
func (w *Words) Status(s Status) string {
	switch s {
	case Warning:
		return w.Warning
	case Fault:
		return w.Fault
	case Offline:
		return w.Offline
	}
	return w.Normal
}

func pickWords(th *fish.Theme, w *Words) *Words {
	if w != nil {
		return w
	}
	return WordsFor(th)
}

// recorded lays w out into a macro and returns it with its size, so a
// caller can put a clip area with semantics around it.
func recorded(gtx layout.Context, w layout.Widget) (op.CallOp, layout.Dimensions) {
	m := op.Record(gtx.Ops)
	d := w(gtx)
	return m.Stop(), d
}

// area pushes a clip area of size, the node that semantics describe.
func area(gtx layout.Context, size image.Point) clip.Stack {
	return clip.Rect{Max: size}.Push(gtx.Ops)
}

func funcPtr(f func(time.Time) string) uintptr { return reflect.ValueOf(f).Pointer() }
