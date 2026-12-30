// SPDX-License-Identifier: Apache-2.0

//go:build !windows && !js

package fishapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLongIDSocketIsPrivate checks that a socket path too long for Unix
// goes in a folder of the user's own, not loose in the shared temporary
// folder where another user could take its name first.
func TestLongIDSocketIsPrivate(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	// A short folder: the socket goes in a folder inside it, and macOS
	// allows 104 bytes for the whole path, which t.TempDir's names exceed.
	tmp, err := os.MkdirTemp("", "fa")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmp)
	t.Setenv("TMPDIR", tmp)
	id := "com.example." + strings.Repeat("long", 40)
	p, err := socketPath(id)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(p)
	if dir == tmp || filepath.Dir(dir) != tmp {
		t.Fatalf("socket %s not in a folder of its own inside %s", p, tmp)
	}
	if fi, err := os.Stat(dir); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("folder %s: %v, %v", dir, fi.Mode(), err)
	}
	inst, first, err := singleInstance(id, nil)
	if err != nil || !first {
		t.Fatalf("first copy: %v %v", first, err)
	}
	inst.Close()

	// A folder others can use is refused.
	os.Chmod(dir, 0o777)
	if _, err := socketPath(id); err == nil {
		t.Error("a folder open to others was used")
	}
}
