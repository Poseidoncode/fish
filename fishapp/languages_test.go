// SPDX-License-Identifier: Apache-2.0

package fishapp

import "testing"

func TestEnvLanguages(t *testing.T) {
	env := map[string]string{"LANGUAGE": "ja:en_US", "LANG": "zh_TW.UTF-8"}
	old := getenv
	getenv = func(k string) string { return env[k] }
	defer func() { getenv = old }()
	got := Languages()
	if len(got) != 3 || got[0] != "ja" || got[1] != "en-US" || got[2] != "zh-TW" {
		t.Errorf("Languages() = %v", got)
	}
	env = map[string]string{"LC_ALL": "C"}
	if got := envLanguages(); len(got) != 0 {
		t.Errorf("C gives %v", got)
	}
}
