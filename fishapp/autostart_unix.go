// SPDX-License-Identifier: Apache-2.0

//go:build linux || freebsd || openbsd || netbsd

package fishapp

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// autostartFile returns the XDG autostart entry's path.
func (l LaunchAtLogin) autostartFile() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "autostart", l.ID+".desktop"), nil
}

func (l LaunchAtLogin) set(on bool) error {
	p, err := l.autostartFile()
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
	cmd := []string{desktopQuote(exe)}
	for _, a := range l.Args {
		cmd = append(cmd, desktopQuote(a))
	}
	entry := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=%s\nExec=%s\nX-GNOME-Autostart-enabled=true\n", l.Name, strings.Join(cmd, " "))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(entry), 0o644)
}

func (l LaunchAtLogin) enabled() (bool, error) {
	p, err := l.autostartFile()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(p)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// desktopQuote quotes an argument for a desktop entry's Exec line.
func desktopQuote(s string) string {
	if !strings.ContainsAny(s, " \t\"'\\$`") {
		return strings.ReplaceAll(s, "%", "%%")
	}
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", "$", `\$`, "%", "%%")
	return `"` + r.Replace(s) + `"`
}
