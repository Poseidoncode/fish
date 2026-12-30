// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// allTargets are the desktop platforms "fish build -targets all" tries.
var allTargets = []string{
	"windows/amd64", "windows/arm64",
	"linux/amd64", "linux/arm64",
	"darwin/amd64", "darwin/arm64",
}

func init() {
	register(command{name: "build", args: "[flags] [directory]", short: "build the program for one or more platforms into dist/", run: runBuild})
}

func runBuild(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("build", "[flags] [directory]", "Build the program for one or more platforms. Platforms this machine\ncannot build for are skipped with the reason.", stderr)
	targets := fs.String("targets", runtime.GOOS+"/"+runtime.GOARCH, "comma-separated GOOS/GOARCH pairs, or \"all\" for "+strings.Join(allTargets, ", "))
	out := fs.String("o", "dist", "output directory, relative to the project")
	ver := fs.String("version", "", "set main.version; default: the version in fish.json")
	tags := fs.String("tags", "", "build tags")
	dryRun := fs.Bool("n", false, "print what would be built, and why some platforms are skipped, without building")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir := "."
	if fs.NArg() > 0 {
		dir = fs.Arg(0)
	}
	cfg, _ := loadConfig(dir) // a project without fish.json builds too
	name := cfg.binaryName(dir)
	version := cmpOr(*ver, cfg.Version)
	list := strings.Split(*targets, ",")
	if *targets == "all" {
		list = allTargets
	}
	built, failed := 0, 0
	for _, t := range list {
		goos, goarch, ok := strings.Cut(strings.TrimSpace(t), "/")
		if !ok {
			return fmt.Errorf("target %q is not GOOS/GOARCH", t)
		}
		env, why := buildEnv(goos, goarch)
		if why != "" {
			fmt.Fprintf(stdout, "skip  %s/%s: %s\n", goos, goarch, why)
			continue
		}
		file := fmt.Sprintf("%s-%s-%s", name, goos, goarch)
		if goos == "windows" {
			file += ".exe"
		}
		dst := filepath.Join(*out, file)
		ldflags := "-s -w"
		if version != "" {
			ldflags += " -X main.version=" + version
		}
		if goos == "windows" {
			ldflags += " -H windowsgui"
		}
		a := []string{"build", "-trimpath", "-ldflags", ldflags, "-o", dst}
		if *tags != "" {
			a = append(a, "-tags", *tags)
		}
		a = append(a, ".")
		if *dryRun {
			fmt.Fprintf(stdout, "build %s/%s -> %s (%s)\n", goos, goarch, filepath.Join(dir, dst), strings.Join(env, " "))
			continue
		}
		cmd := exec.Command("go", a...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), env...)
		cmd.Stdout, cmd.Stderr = stderr, stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(stdout, "FAIL  %s/%s\n", goos, goarch)
			failed++
			continue
		}
		fmt.Fprintf(stdout, "ok    %s/%s -> %s\n", goos, goarch, filepath.Join(dir, dst))
		built++
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d builds failed", failed, built+failed)
	}
	return nil
}

// buildEnv returns the environment for building for goos/goarch on this
// machine, or why it can't be done here. Loaves builds Linux (X11) and
// Windows without cgo, and needs cgo on macOS.
func buildEnv(goos, goarch string) (env []string, why string) {
	env = []string{"GOOS=" + goos, "GOARCH=" + goarch}
	host := goos == runtime.GOOS && goarch == runtime.GOARCH
	switch goos {
	case "windows":
		return append(env, "CGO_ENABLED=0"), ""
	case "linux", "freebsd", "openbsd":
		if host {
			return env, ""
		}
		if cc := crossCC(goos, goarch); cc != "" {
			return append(env, "CGO_ENABLED=1", "CC="+cc), ""
		}
		if goos == "linux" {
			return append(env, "CGO_ENABLED=0"), ""
		}
		return nil, fmt.Sprintf("Loaves needs cgo on %s; set CC_%s_%s to a C cross compiler or build on such a machine", goos, goos, goarch)
	case "darwin", "ios":
		if runtime.GOOS == "darwin" {
			return append(env, "CGO_ENABLED=1"), ""
		}
		return nil, "Loaves needs cgo and Apple's SDK for macOS; build on a Mac (CI: a macos runner)"
	case "android":
		return nil, "Android packages can't be built yet: Gio's gogio tool doesn't work with Loaves"
	case "js":
		return append(env, "CGO_ENABLED=0"), ""
	}
	return nil, "not a platform Loaves supports"
}

// crossCC returns a C cross compiler for goos/goarch: $CC_goos_goarch,
// or a usual GNU cross compiler found on PATH.
func crossCC(goos, goarch string) string {
	if cc := os.Getenv("CC_" + goos + "_" + goarch); cc != "" {
		return cc
	}
	if goos != "linux" || runtime.GOOS != "linux" {
		return ""
	}
	names := map[string]string{"arm64": "aarch64-linux-gnu-gcc", "amd64": "x86_64-linux-gnu-gcc", "arm": "arm-linux-gnueabihf-gcc", "riscv64": "riscv64-linux-gnu-gcc"}
	if n := names[goarch]; n != "" {
		if _, err := exec.LookPath(n); err == nil {
			return n
		}
	}
	return ""
}
