// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/paint"

	"github.com/Poseidoncode/fish/fish"
)

func paintBackground(gtx layout.Context, th *fish.Theme) {
	paint.Fill(gtx.Ops, th.Scheme.Background)
}
