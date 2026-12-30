// SPDX-License-Identifier: Apache-2.0

package controls_test

import (
	"time"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/controls"
	"github.com/Poseidoncode/fish/fish"
)

// An alarm list that an operator acknowledges. The program owns the
// alarms: give the list a copy when they change, and take back the IDs
// the operator acknowledged, every frame.
func ExampleAlarmListOf() {
	th := fish.NewTheme()
	var list controls.AlarmList
	alarms := []controls.Alarm{
		{ID: 1, Time: time.Now(), Source: "TT-101", Message: "Oven temperature above 84 °C", Priority: controls.High, Active: true},
	}
	list.Set(alarms)
	_ = func(gtx layout.Context) layout.Dimensions {
		for _, id := range list.Acknowledged() {
			for i := range alarms {
				if alarms[i].ID == id {
					alarms[i].Acked = true
				}
			}
			list.Set(alarms)
		}
		return controls.AlarmListOf(th, &list).Layout(gtx)
	}
}
