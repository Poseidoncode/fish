// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSingleInstance(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	first, ok, err := singleInstance("com.example.test", nil)
	if err != nil || !ok {
		t.Fatalf("first copy: %v %v", ok, err)
	}
	defer first.Close()

	doc := filepath.Join(t.TempDir(), "layout.plant")
	os.WriteFile(doc, nil, 0o644)
	// The working folder is reported with its links resolved (macOS keeps
	// /var as a link to /private/var), and so are the arguments.
	if r, err := filepath.EvalSymlinks(doc); err == nil {
		doc = r
	}
	wd, _ := os.Getwd()
	os.Chdir(filepath.Dir(doc))
	_, ok, err = singleInstance("com.example.test", []string{"-v", "layout.plant"})
	os.Chdir(wd)
	if err != nil || ok {
		t.Fatalf("second copy: first=%v err=%v", ok, err)
	}
	select {
	case args := <-first.Messages():
		if len(args) != 2 || args[0] != "-v" || args[1] != doc {
			t.Errorf("args = %q, want [-v %s]", args, doc)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the first copy got nothing")
	}

	// Another program's id is separate.
	other, ok, err := singleInstance("com.example.other", nil)
	if err != nil || !ok {
		t.Fatalf("other program: %v %v", ok, err)
	}
	other.Close()
}

func TestSingleInstanceAfterCrash(t *testing.T) {
	// A short folder: a socket path over about 100 bytes goes elsewhere (see
	// socketPath), and t.TempDir is long enough on macOS to get there.
	dir, err := os.MkdirTemp("", "fa")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	t.Setenv("XDG_RUNTIME_DIR", dir)
	// A socket file left by a copy that crashed.
	os.WriteFile(filepath.Join(dir, "com.example.crash.sock"), nil, 0o600)
	inst, ok, err := singleInstance("com.example.crash", nil)
	if err != nil || !ok {
		t.Fatalf("after a crash: %v %v", ok, err)
	}
	inst.Close()
	if _, err := os.Stat(filepath.Join(dir, "com.example.crash.sock")); err == nil {
		t.Error("Close left the socket file")
	}
	if _, _, err := singleInstance("bad/id", nil); err == nil {
		t.Error("an id with a slash was accepted")
	}
}
