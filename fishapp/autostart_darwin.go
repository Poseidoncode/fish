// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// launchAgent returns the launch agent's path.
func (l LaunchAtLogin) launchAgent() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", l.ID+".plist"), nil
}

func (l LaunchAtLogin) set(on bool) error {
	p, err := l.launchAgent()
	if err != nil {
		return err
	}
	if !on {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	exe, err := l.exe()
	if err != nil {
		return err
	}
	esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	var args strings.Builder
	for _, a := range append([]string{exe}, l.Args...) {
		fmt.Fprintf(&args, "\t\t<string>%s</string>\n", esc.Replace(a))
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
%s	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>ProcessType</key>
	<string>Interactive</string>
</dict>
</plist>
`, esc.Replace(l.ID), args.String())
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(plist), 0o644)
}

func (l LaunchAtLogin) enabled() (bool, error) {
	p, err := l.launchAgent()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(p)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
