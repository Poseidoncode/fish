// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

func init() {
	register(command{name: "run", args: "[flags] [directory] [-- program flags]", short: "build the program and start it; with -watch, rebuild and restart it when files change", run: runRun})
}

func runRun(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("run", "[flags] [directory] [-- program flags]", "Build the program in directory (default \".\") and start it.", stderr)
	watch := fs.Bool("watch", false, "rebuild and restart the program when a .go, .json, .po or image file changes")
	tags := fs.String("tags", "", "build tags")
	race := fs.Bool("race", false, "build with the race detector")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir := "."
	rest := fs.Args()
	if len(rest) > 0 && rest[0] != "--" {
		dir, rest = rest[0], rest[1:]
	}
	if len(rest) > 0 && rest[0] == "--" {
		rest = rest[1:]
	}
	tmp, err := os.MkdirTemp("", "fish-run-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, "app")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := func() error {
		a := []string{"build", "-o", bin}
		if *tags != "" {
			a = append(a, "-tags", *tags)
		}
		if *race {
			a = append(a, "-race")
		}
		cmd := exec.Command("go", append(a, ".")...)
		cmd.Dir = dir
		cmd.Stdout, cmd.Stderr = stderr, stderr
		return cmd.Run()
	}
	start := func() (*exec.Cmd, <-chan error, error) {
		cmd := exec.Command(bin, rest...)
		cmd.Dir = dir
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, stdout, stderr
		if err := cmd.Start(); err != nil {
			return nil, nil, err
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		return cmd, done, nil
	}
	if err := build(); err != nil {
		return fmt.Errorf("build failed")
	}
	cmd, done, err := start()
	if err != nil {
		return err
	}
	if !*watch {
		return <-done
	}
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(interrupt)
	fmt.Fprintf(stderr, "fish: watching %s; the program restarts when you save a change. Ctrl+C stops.\n", dir)
	last := snapshot(dir)
	tick := time.NewTicker(400 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-interrupt:
			stop(cmd, done)
			return nil
		case err := <-done:
			// The program ended by itself; wait for a change to start
			// it again.
			if err != nil {
				fmt.Fprintf(stderr, "fish: the program stopped: %v\n", err)
			}
			done = nil
		case <-tick.C:
			now := snapshot(dir)
			if now == last {
				continue
			}
			last = now
			fmt.Fprintln(stderr, "fish: change seen, rebuilding")
			if err := build(); err != nil {
				fmt.Fprintln(stderr, "fish: build failed; the running program stays")
				continue
			}
			if done != nil {
				stop(cmd, done)
			}
			cmd, done, err = start()
			if err != nil {
				return err
			}
		}
	}
}

// stop ends the program and waits for it.
func stop(cmd *exec.Cmd, done <-chan error) {
	if done == nil {
		return
	}
	if runtime.GOOS == "windows" {
		cmd.Process.Kill()
	} else {
		cmd.Process.Signal(os.Interrupt)
		select {
		case <-done:
			return
		case <-time.After(2 * time.Second):
			cmd.Process.Kill()
		}
	}
	<-done
}

// snapshot sums up the names, sizes and times of the files that a
// rebuild depends on, so a change of any of them changes the result.
func snapshot(dir string) string {
	var b strings.Builder
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if p != dir && (strings.HasPrefix(name, ".") || name == "dist" || name == "testdata" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(name)) {
		case ".go", ".json", ".po", ".png", ".svg", ".mod", ".sum", ".ttf", ".otf":
		default:
			return nil
		}
		if info, err := d.Info(); err == nil {
			fmt.Fprintf(&b, "%s %d %d\n", p, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return b.String()
}
