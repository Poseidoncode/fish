// SPDX-License-Identifier: Apache-2.0

//go:build unix

package raster

import (
	"os"
	"syscall"
)

// mapping is one mapped part of the file.
type mapping struct{ mem []byte }

func mapFile(f *os.File, off int64, n int) (mapping, error) {
	mem, err := syscall.Mmap(int(f.Fd()), off, n, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		return mapping{}, err
	}
	return mapping{mem: mem}, nil
}

func unmap(m mapping) error { return syscall.Munmap(m.mem) }

// removeEarly removes the file now: the mapping keeps it alive, and
// nothing is left behind after a crash.
func removeEarly(f *os.File) { os.Remove(f.Name()) }
