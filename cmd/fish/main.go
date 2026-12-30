// SPDX-License-Identifier: Apache-2.0

// Command fish creates, runs and builds Fish programs.
//
//	go install github.com/Poseidoncode/fish/cmd/fish@latest
//
//	fish new myapp                 # a monitoring console (the default template)
//	fish new -template table tool  # a data table tool
//	fish new -template settings s  # a settings window
//	fish run                       # build and start; -watch restarts on changes
//	fish build -targets all        # binaries for every platform this machine can build
//	fish doctor                    # check Go, the C compiler and Gio's system packages
//
// The command lives in its own module, so Fish programs don't depend on
// it. It needs only the go command and, for Linux and macOS builds, a C
// compiler.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// version is the command's version; release builds set it with
// -ldflags "-X main.version=...".
var version = "v0.1.0-dev"

// fishVersion and fishappVersion are the releases that new projects
// require.
const (
	fishVersion    = "v1.2.0"
	fishappVersion = "v0.1.0"
)

// command is one subcommand.
type command struct {
	name, args, short string
	run               func(args []string, stdout, stderr io.Writer) error
}

var commands []command

func register(c command) { commands = append(commands, c) }

// errUsage reports a wrong command line; the usage text has been
// printed already.
var errUsage = errors.New("usage")

func main() {
	err := runMain(os.Args[1:], os.Stdout, os.Stderr)
	switch {
	case err == nil:
	case errors.Is(err, errUsage), errors.Is(err, flag.ErrHelp):
		os.Exit(2)
	default:
		fmt.Fprintln(os.Stderr, "fish:", err)
		os.Exit(1)
	}
}

func runMain(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		if len(args) > 1 {
			if c := find(args[1]); c != nil {
				return c.run([]string{"-h"}, stdout, stderr)
			}
		}
		usage(stdout)
		if len(args) == 0 {
			return errUsage
		}
		return nil
	}
	c := find(args[0])
	if c == nil {
		fmt.Fprintf(stderr, "fish: unknown command %q\n\n", args[0])
		usage(stderr)
		return errUsage
	}
	return c.run(args[1:], stdout, stderr)
}

func find(name string) *command {
	for i := range commands {
		if commands[i].name == name {
			return &commands[i]
		}
	}
	return nil
}

func usage(w io.Writer) {
	fmt.Fprintf(w, "fish %s creates, runs and builds Fish programs.\n\nUsage:\n\n", version)
	cs := append([]command(nil), commands...)
	sort.Slice(cs, func(i, j int) bool { return cs[i].name < cs[j].name })
	for _, c := range cs {
		fmt.Fprintf(w, "  fish %-28s %s\n", strings.TrimSpace(c.name+" "+c.args), c.short)
	}
	fmt.Fprintf(w, "\nRun \"fish help <command>\" for a command's flags.\n")
}

// newFlags returns a flag set whose usage lists the command's flags.
func newFlags(name, args, short string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage: fish %s %s\n\n%s\n\n", name, args, short)
		fs.PrintDefaults()
	}
	return fs
}

func init() {
	register(command{name: "version", short: "print the versions of the command and of the Fish it uses for new projects", run: func(args []string, stdout, stderr io.Writer) error {
		fmt.Fprintf(stdout, "fish %s (new projects use github.com/Poseidoncode/fish %s)\n", version, fishVersion)
		return nil
	}})
}
