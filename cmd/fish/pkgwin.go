// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed setup/setup.go.txt
var setupSource []byte

// makeSetup builds the installer for a Windows program: a small Go
// program that embeds the files to install.
func makeSetup(c config, bin, goarch string, files []treeFile, icons []iconImage, out string, log io.Writer) error {
	dir, err := os.MkdirTemp("", "fish-setup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	var zb bytes.Buffer
	if err := writeZip(&zb, files, time.Unix(1, 0)); err != nil {
		return err
	}
	type ft struct {
		Extensions []string `json:"extensions"`
		Name       string   `json:"name"`
	}
	var types []ft
	for _, t := range c.fileTypes() {
		types = append(types, ft{t.Extensions, t.Name})
	}
	meta, _ := json.Marshal(map[string]any{
		"Name": c.Name, "ID": c.ID, "Version": c.Version, "Publisher": c.Publisher,
		"Binary": bin, "Homepage": c.Homepage, "FileTypes": types,
	})
	sc := c
	sc.Description = c.Name + " Setup"
	sc.Binary = bin + "-setup"
	res := newWinResources(sc, icons)
	syso, err := res.syso(goarch)
	if err != nil {
		return err
	}
	for name, data := range map[string][]byte{
		"go.mod":                           []byte("module fishsetup\n\ngo 1.25.0\n"),
		"setup.go":                         setupSource,
		"payload.zip":                      zb.Bytes(),
		"setup.json":                       meta,
		"rsrc_windows_" + goarch + ".syso": syso,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	abs, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w -H windowsgui", "-o", abs, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH="+goarch, "CGO_ENABLED=0", "GOWORK=off", "GOFLAGS=")
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("building the installer: %w", err)
	}
	return nil
}

// signWindows signs an executable with Authenticode when
// $FISH_WINDOWS_PFX names a certificate (.pfx or .p12), with its
// password in $FISH_WINDOWS_PFX_PASSWORD. On Windows it uses signtool,
// elsewhere osslsigncode. The signature is timestamped through
// $FISH_TIMESTAMP_URL (default http://timestamp.digicert.com; "none"
// leaves the timestamp out, which makes the signature expire with the
// certificate). Without a certificate it does nothing and returns
// false.
func signWindows(c config, exe string, log io.Writer) (bool, error) {
	pfx := os.Getenv("FISH_WINDOWS_PFX")
	if pfx == "" {
		return false, nil
	}
	pass := os.Getenv("FISH_WINDOWS_PFX_PASSWORD")
	ts := cmpOr(os.Getenv("FISH_TIMESTAMP_URL"), "http://timestamp.digicert.com")
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		args := []string{"sign", "/f", pfx, "/fd", "SHA256", "/d", c.Name}
		if pass != "" {
			args = append(args, "/p", pass)
		}
		if ts != "none" {
			args = append(args, "/tr", ts, "/td", "SHA256")
		}
		cmd = exec.Command("signtool", append(args, exe)...)
	} else {
		if _, err := exec.LookPath("osslsigncode"); err != nil {
			return false, fmt.Errorf("FISH_WINDOWS_PFX is set but osslsigncode is not installed")
		}
		signed := exe + ".signed"
		args := []string{"sign", "-pkcs12", pfx, "-h", "sha256", "-n", c.Name, "-in", exe, "-out", signed}
		if pass != "" {
			args = append(args, "-pass", pass)
		}
		if c.Homepage != "" {
			args = append(args, "-i", c.Homepage)
		}
		if ts != "none" {
			args = append(args, "-ts", ts)
		}
		cmd = exec.Command("osslsigncode", args...)
		defer func() {
			if _, err := os.Stat(signed); err == nil {
				os.Rename(signed, exe)
			}
		}()
	}
	var errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = log, &errb
	if err := cmd.Run(); err != nil {
		return false, fmt.Errorf("signing %s: %v\n%s", filepath.Base(exe), err, strings.TrimSpace(errb.String()))
	}
	fmt.Fprintf(log, "fish: signed %s\n", filepath.Base(exe))
	return true, nil
}
