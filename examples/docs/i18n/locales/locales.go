// SPDX-License-Identifier: Apache-2.0

// Package locales holds the translations of the i18n sample.
package locales

import "embed"

// FS holds the PO files.
//
//go:embed *.po
var FS embed.FS
