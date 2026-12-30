// SPDX-License-Identifier: Apache-2.0

// Package docs holds the programs that the code samples of Fish's
// README, guides and site come from. "go run ./site check" makes sure
// every sample on a page is part of one of these, or of another
// compiled file, so a sample can't drift from the API.
//
// It is a module of its own, so that it can use fishapp as well as fish
// without the fish module depending on fishapp.
package docs
