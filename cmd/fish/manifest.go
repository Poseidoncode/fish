// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func init() {
	register(command{name: "manifest", args: "[flags] <folder>", short: "write one signed update.json for the installable files in a folder, such as the files of several CI runners", run: runManifest})
}

// artifactsIn finds, among the files fish package wrote into dir, the
// ones the updater installs, for the program bin at version.
func artifactsIn(dir, bin, version string) ([]artifact, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	archOf := map[string]string{}
	for g, a := range appImageArch {
		archOf[a] = g
	}
	prefix := bin + "-" + version + "-"
	var out []artifact
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		rest := strings.TrimPrefix(name, prefix)
		p := filepath.Join(dir, name)
		switch {
		case strings.HasPrefix(rest, "windows-") && strings.HasSuffix(rest, ".exe") && !strings.HasSuffix(rest, "-setup.exe"):
			out = append(out, artifact{path: p, platform: "windows/" + strings.TrimSuffix(strings.TrimPrefix(rest, "windows-"), ".exe"), kind: kindExecutable})
		case strings.HasPrefix(rest, "macos-") && strings.HasSuffix(rest, ".zip"):
			out = append(out, artifact{path: p, platform: "darwin/" + strings.TrimSuffix(strings.TrimPrefix(rest, "macos-"), ".zip"), kind: kindAppZip})
		case strings.HasSuffix(rest, ".AppImage"):
			if g, ok := archOf[strings.TrimSuffix(rest, ".AppImage")]; ok {
				out = append(out, artifact{path: p, platform: "linux/" + g, kind: kindAppImage})
			}
		}
	}
	return out, nil
}

func runManifest(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("manifest", "[flags] <folder>", "Write a signed update manifest for the files fish package made for this\nproject's version, from one or more runs, gathered in folder.", stderr)
	key := fs.String("key", os.Getenv("FISH_UPDATE_KEY"), "the private key from fish keygen (default $FISH_UPDATE_KEY)")
	notes := fs.String("notes", "", "a Markdown file with release notes")
	ver := fs.String("version", "", "the version; default: fish.json's")
	project := fs.String("C", ".", "the project folder, where fish.json is")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 || *key == "" {
		fs.Usage()
		return errUsage
	}
	cfg, err := loadConfig(*project)
	if err != nil {
		return err
	}
	if *ver != "" {
		cfg.Version = strings.TrimPrefix(*ver, "v")
	}
	if err := cfg.check(); err != nil {
		return err
	}
	dir := fs.Arg(0)
	made, err := artifactsIn(dir, cfg.binaryName(*project), cfg.Version)
	if err != nil {
		return err
	}
	if len(made) == 0 {
		return fmt.Errorf("no installable files for version %s in %s", cfg.Version, dir)
	}
	p := &packager{cfg: cfg, dist: dir, made: made, stdout: stdout, log: stderr}
	return p.manifest(*key, *notes)
}
