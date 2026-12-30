// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

func init() {
	register(command{name: "doctor", short: "check Go, the C compiler and Gio's system packages, and say how to install what is missing", run: runDoctor})
}

// linuxLibs are the pkg-config names Loaves needs on Linux, and the
// package names that provide them on the common distributions.
var linuxLibs = []struct {
	pc               string
	apt, dnf, pacman string
}{
	{pc: "wayland-client", apt: "libwayland-dev", dnf: "wayland-devel", pacman: "wayland"},
	{pc: "x11", apt: "libx11-dev", dnf: "libX11-devel", pacman: "libx11"},
	{pc: "x11-xcb", apt: "libx11-xcb-dev", dnf: "libX11-devel", pacman: "libx11"},
	{pc: "xkbcommon-x11", apt: "libxkbcommon-x11-dev", dnf: "libxkbcommon-x11-devel", pacman: "libxkbcommon-x11"},
	{pc: "xcursor", apt: "libxcursor-dev", dnf: "libXcursor-devel", pacman: "libxcursor"},
	{pc: "egl", apt: "libegl1-mesa-dev", dnf: "mesa-libEGL-devel", pacman: "mesa"},
	{pc: "glesv2", apt: "libgles2-mesa-dev", dnf: "mesa-libGLES-devel", pacman: "mesa"},
	{pc: "vulkan", apt: "libvulkan-dev", dnf: "vulkan-loader-devel", pacman: "vulkan-icd-loader"},
	{pc: "xi", apt: "libxi-dev", dnf: "libXi-devel", pacman: "libxi"},
}

// minGo is the oldest Go that Fish supports.
const minGo = 25

func runDoctor(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("doctor", "", "Check that this machine can build Fish programs.", stderr)
	if err := fs.Parse(args); err != nil {
		return err
	}
	problems := 0
	ok := func(format string, a ...any) { fmt.Fprintf(stdout, "  ok   "+format+"\n", a...) }
	bad := func(format string, a ...any) { problems++; fmt.Fprintf(stdout, "  MISSING "+format+"\n", a...) }
	note := func(format string, a ...any) { fmt.Fprintf(stdout, "       "+format+"\n", a...) }

	fmt.Fprintf(stdout, "fish doctor on %s/%s\n\n", runtime.GOOS, runtime.GOARCH)
	out, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil {
		bad("the go command: install Go from https://go.dev/dl/")
	} else {
		v := strings.TrimSpace(string(out))
		if minor, ok2 := goMinor(v); ok2 && minor < minGo {
			bad("Go 1.%d or newer (found %s): update from https://go.dev/dl/", minGo, v)
		} else {
			ok("Go: %s", v)
		}
	}
	switch runtime.GOOS {
	case "windows":
		ok("Windows needs no C compiler or system packages for Gio")
	case "darwin":
		if err := exec.Command("xcode-select", "-p").Run(); err != nil {
			bad("Xcode command line tools: run xcode-select --install")
		} else {
			ok("Xcode command line tools")
		}
	case "linux", "freebsd", "openbsd":
		cc := cmpOr(os.Getenv("CC"), "gcc")
		if _, err := exec.LookPath(cc); err != nil {
			if _, err2 := exec.LookPath("clang"); err2 != nil {
				bad("a C compiler (gcc or clang)")
			} else {
				ok("C compiler: clang")
			}
		} else {
			ok("C compiler: %s", cc)
		}
		if _, err := exec.LookPath("pkg-config"); err != nil {
			bad("pkg-config")
			note("install: sudo apt install pkg-config (Debian, Ubuntu), sudo dnf install pkgconf-pkg-config (Fedora)")
			break
		}
		var apt, dnf, pacman []string
		for _, l := range linuxLibs {
			if err := exec.Command("pkg-config", "--exists", l.pc).Run(); err == nil {
				ok("%s", l.pc)
				continue
			}
			bad("%s", l.pc)
			apt, dnf, pacman = appendNew(apt, l.apt), appendNew(dnf, l.dnf), appendNew(pacman, l.pacman)
		}
		if len(apt) > 0 {
			fmt.Fprintln(stdout)
			note("Debian, Ubuntu: sudo apt install gcc pkg-config %s", strings.Join(apt, " "))
			note("Fedora:         sudo dnf install gcc pkgconf-pkg-config %s", strings.Join(dnf, " "))
			note("Arch:           sudo pacman -S gcc pkgconf %s", strings.Join(pacman, " "))
		}
	}
	fmt.Fprintln(stdout)
	if problems > 0 {
		return fmt.Errorf("%d problem(s) found", problems)
	}
	fmt.Fprintln(stdout, "Everything Fish needs is here. Next: fish new myapp && cd myapp && fish run")
	return nil
}

// goMinor returns 25 for "go1.25.3".
func goMinor(v string) (int, bool) {
	v = strings.TrimPrefix(v, "go")
	parts := strings.Split(v, ".")
	if len(parts) < 2 || parts[0] != "1" {
		return 0, false
	}
	n, err := strconv.Atoi(string(bytes.TrimRight([]byte(parts[1]), "abcdefghijklmnopqrstuvwxyz")))
	return n, err == nil
}

func appendNew(s []string, v string) []string {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}
