// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

// On Windows the first copy listens on the loopback interface and
// writes its port and a random token to path, in the user's own local
// application data folder; a later copy must send the token, so other
// users' programs can't pass arguments in. (Unix domain sockets exist
// on Windows 10 1803 and later, but not in every environment, such as
// Wine.)

func readEndpoint(path string) (addr, token string, err error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	f := strings.Fields(string(b))
	if len(f) != 2 {
		return "", "", errors.New("fishapp: bad instance file")
	}
	return f[0], f[1], nil
}

func dial(path string) (net.Conn, error) {
	addr, _, err := readEndpoint(path)
	if err != nil {
		return nil, err
	}
	return net.DialTimeout("tcp", addr, time.Second)
}

func listen(path string) (net.Listener, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	tok := make([]byte, 16)
	rand.Read(tok)
	data := fmt.Sprintf("%s %s\n", ln.Addr(), hex.EncodeToString(tok))
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		ln.Close()
		return nil, err
	}
	return ln, nil
}

func hello(c net.Conn, path string) error {
	_, tok, err := readEndpoint(path)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(c, tok)
	return err
}

func accept(r *bufio.Reader, path string) bool {
	_, tok, err := readEndpoint(path)
	if err != nil {
		return false
	}
	line, err := r.ReadString('\n')
	return err == nil && strings.TrimSpace(line) == tok
}

// privateDir isn't needed on Windows, where the socket isn't a file;
// it is here for the shared code.
func privateDir(dir string) error { return os.MkdirAll(dir, 0o700) }
