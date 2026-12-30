// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package fishapp

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"syscall"
	"time"
)

// On Unix the socket's folder is the user's own, so the socket needs no
// token.
func dial(path string) (net.Conn, error)       { return net.DialTimeout("unix", path, time.Second) }
func listen(path string) (net.Listener, error) { return net.Listen("unix", path) }
func hello(c net.Conn, path string) error      { return nil }
func accept(r *bufio.Reader, path string) bool { return true }

// privateDir makes dir, or checks the one there: a folder, not a link,
// of the current user's and closed to others.
func privateDir(dir string) error {
	if err := os.Mkdir(dir, 0o700); err != nil && !os.IsExist(err) {
		return err
	}
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !fi.IsDir() || !ok || int(st.Uid) != os.Getuid() || fi.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("fishapp: %s isn't a folder of the user's own", dir)
	}
	return nil
}
