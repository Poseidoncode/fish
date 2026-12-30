// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Instance is the first running copy of a program, which later copies
// hand their command-line arguments to, such as the files a user opened
// by double-clicking.
type Instance struct {
	ln       net.Listener
	path     string
	messages chan []string
	once     sync.Once
}

// SingleInstance makes sure one copy of the program with this id runs
// for the current user. The first copy gets an Instance and first true;
// a later copy hands its arguments (os.Args[1:], with file paths made
// absolute) to the first copy, gets first false, and should exit.
//
//	inst, first, err := fishapp.SingleInstance("com.example.plantmonitor")
//	if err == nil && !first {
//		os.Exit(0) // the running copy opens the files
//	}
//
// The copies talk over a Unix domain socket in a folder only the user
// can use; on Windows over the loopback interface, with a secret token
// kept in the user's own application data folder.
func SingleInstance(id string) (inst *Instance, first bool, err error) {
	return singleInstance(id, os.Args[1:])
}

func singleInstance(id string, args []string) (*Instance, bool, error) {
	path, err := socketPath(id)
	if err != nil {
		return nil, false, err
	}
	abs := absArgs(args)
	for attempt := 0; attempt < 3; attempt++ {
		if err := send(path, abs); err == nil {
			return nil, false, nil
		}
		ln, err := listen(path)
		if err == nil {
			inst := &Instance{ln: ln, path: path, messages: make(chan []string, 16)}
			go inst.serve()
			return inst, true, nil
		}
		// A socket file is there but nobody answers: a copy that
		// crashed. Remove it and try again.
		if _, serr := os.Stat(path); serr == nil {
			os.Remove(path)
		}
		time.Sleep(time.Duration(attempt+1) * 50 * time.Millisecond)
	}
	return nil, false, fmt.Errorf("fishapp: no single instance for %s", id)
}

// socketPath returns the socket's path in a folder that only the
// current user can use.
func socketPath(id string) (string, error) {
	if id == "" || strings.ContainsAny(id, `/\:`) {
		return "", fmt.Errorf("fishapp: bad id %q", id)
	}
	base := os.Getenv("XDG_RUNTIME_DIR") // per user, mode 0700, on Linux
	if base == "" {
		dir, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(dir, "fishapp")
		if err := os.MkdirAll(base, 0o700); err != nil {
			return "", err
		}
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(base, id+".instance"), nil
	}
	p := filepath.Join(base, id+".sock")
	// Unix socket paths are limited to about 100 bytes.
	if len(p) > 100 {
		// The temporary folder is shared with other users, so the socket
		// goes in a folder of the user's own inside it: another user
		// could otherwise take the name first, answer as the running
		// copy and get the files the user opens.
		dir := filepath.Join(os.TempDir(), fmt.Sprintf("fishapp-%d", os.Getuid()))
		if err := privateDir(dir); err != nil {
			return "", err
		}
		p = filepath.Join(dir, shortHash(id)+".sock")
	}
	return p, nil
}

func shortHash(s string) string {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h = (h ^ uint32(s[i])) * 16777619
	}
	return fmt.Sprintf("%08x", h)
}

// absArgs makes arguments that name existing files absolute, since the
// first copy may run in another folder.
func absArgs(args []string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = a
		if strings.HasPrefix(a, "-") {
			continue
		}
		if _, err := os.Stat(a); err == nil {
			if p, err := filepath.Abs(a); err == nil {
				out[i] = p
			}
		}
	}
	return out
}

func send(path string, args []string) error {
	c, err := dial(path)
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(2 * time.Second))
	if err := hello(c, path); err != nil {
		return err
	}
	if err := json.NewEncoder(c).Encode(args); err != nil {
		return err
	}
	// Wait for the first copy to confirm, so a copy that is exiting
	// isn't taken for a running one.
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil || strings.TrimSpace(line) != "ok" {
		return errors.New("fishapp: no answer from the running copy")
	}
	return nil
}

func (i *Instance) serve() {
	for {
		c, err := i.ln.Accept()
		if err != nil {
			return
		}
		go func() {
			defer c.Close()
			c.SetDeadline(time.Now().Add(2 * time.Second))
			r := bufio.NewReader(c)
			if !accept(r, i.path) {
				return
			}
			var args []string
			if err := json.NewDecoder(r).Decode(&args); err != nil {
				return
			}
			c.Write([]byte("ok\n"))
			select {
			case i.messages <- args:
			default: // nobody reads; drop rather than block
			}
		}()
	}
}

// Messages delivers the arguments of each later copy. Read it from a
// goroutine and call the window's Invalidate to show the result.
func (i *Instance) Messages() <-chan []string { return i.messages }

// Close stops listening; later copies then start as first copies.
func (i *Instance) Close() error {
	var err error
	i.once.Do(func() {
		err = i.ln.Close()
		os.Remove(i.path)
	})
	return err
}
