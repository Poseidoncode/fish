// SPDX-License-Identifier: Apache-2.0

//go:build !unix && !windows

package raster

import "os"

// mapFile keeps the memory on the heap where files can't be mapped.
// mapping is one part of the scratch memory.
type mapping struct{ mem []byte }

func mapFile(f *os.File, off int64, n int) (mapping, error) {
	return mapping{mem: make([]byte, n)}, nil
}

func unmap(mapping) error { return nil }

func removeEarly(*os.File) {}
