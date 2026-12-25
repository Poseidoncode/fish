// SPDX-License-Identifier: Apache-2.0

//go:build race

package fish

// The race detector adds allocations, so allocation counts are not checked.
const raceEnabled = true
