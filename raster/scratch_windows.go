// SPDX-License-Identifier: Apache-2.0

//go:build windows

package raster

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// mapping is one mapped part of the file and its file mapping.
type mapping struct {
	mem    []byte
	handle windows.Handle
}

func mapFile(f *os.File, off int64, n int) (mapping, error) {
	end := uint64(off) + uint64(n)
	h, err := windows.CreateFileMapping(windows.Handle(f.Fd()), nil, windows.PAGE_READWRITE, uint32(end>>32), uint32(end), nil)
	if err != nil {
		return mapping{}, err
	}
	addr, err := windows.MapViewOfFile(h, windows.FILE_MAP_WRITE, uint32(uint64(off)>>32), uint32(off), uintptr(n))
	if err != nil {
		windows.CloseHandle(h)
		return mapping{}, err
	}
	mem := unsafe.Slice((*byte)(unsafe.Add(nil, addr)), n)
	return mapping{mem: mem, handle: h}, nil
}

func unmap(m mapping) error {
	err := windows.UnmapViewOfFile(uintptr(unsafe.Pointer(&m.mem[0])))
	if cerr := windows.CloseHandle(m.handle); err == nil {
		err = cerr
	}
	return err
}

// removeEarly does nothing: Windows can't remove an open file; Close
// removes it.
func removeEarly(*os.File) {}
