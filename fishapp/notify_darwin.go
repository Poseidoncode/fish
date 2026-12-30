// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"os/exec"
	"strings"
)

func notify(appName, title, body string) error {
	q := func(s string) string {
		return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
	}
	script := "display notification " + q(body) + " with title " + q(title)
	if appName != "" && appName != title {
		script += " subtitle " + q(appName)
	}
	return exec.Command("osascript", "-e", script).Run()
}
