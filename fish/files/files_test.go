// SPDX-License-Identifier: Apache-2.0

package files

import (
	"path/filepath"
	"testing"
)

func TestFolderResult(t *testing.T) {
	r := folderResult("", ErrCanceled)
	if r.Name != "" || !r.Canceled() {
		t.Errorf("canceled: name %q, canceled %v", r.Name, r.Canceled())
	}
	r = folderResult(filepath.Join("home", "photos"), nil)
	if r.Name != "photos" || r.Canceled() || r.Kind != OpenFolder {
		t.Errorf("chosen: %+v", r)
	}
}

type named string

func (n named) Name() string { return string(n) }

func TestNameOf(t *testing.T) {
	if got := nameOf(named(filepath.Join("a", "b.txt"))); got != "b.txt" {
		t.Errorf("got %q", got)
	}
	if got := nameOf(nil); got != "" {
		t.Errorf("nil: got %q", got)
	}
}
