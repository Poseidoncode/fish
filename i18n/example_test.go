// SPDX-License-Identifier: Apache-2.0

package i18n_test

import (
	"fmt"
	"testing/fstest"

	"github.com/Poseidoncode/fish/i18n"
)

func Example() {
	// Usually an embed.FS with the program's locales folder.
	locales := fstest.MapFS{"locales/de.po": {Data: []byte(`msgid ""
msgstr "Language: de\n"

msgid "Save"
msgstr "Speichern"

msgid "%d file"
msgid_plural "%d files"
msgstr[0] "%d Datei"
msgstr[1] "%d Dateien"
`)}}
	tr := i18n.NewBundle("en")
	if err := tr.LoadFS(locales, "locales"); err != nil {
		panic(err)
	}
	tr.SetLanguage("de-CH")
	fmt.Println(tr.T("Save"))
	fmt.Println(tr.N("%d file", "%d files", 1))
	fmt.Println(tr.N("%d file", "%d files", 3))
	fmt.Println(tr.FishStrings().Done) // Fish's own words follow
	// Output:
	// Speichern
	// 1 Datei
	// 3 Dateien
	// Fertig
}

func ExampleCLDRPlural() {
	r := i18n.CLDRPlural("ar")
	fmt.Println(r.Categories)
	fmt.Println(r.Categories[r.Form(11)])
	// Output:
	// [zero one two few many other]
	// many
}
