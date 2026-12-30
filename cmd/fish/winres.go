// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Resource types used in Windows programs.
const (
	rtIcon      = 3
	rtGroupIcon = 14
	rtVersion   = 16
	rtManifest  = 24
)

// winResources is what goes into a program's resource section: its icon,
// version information and application manifest.
type winResources struct {
	icons    []iconImage
	version  [4]uint16
	strings  map[string]string // StringFileInfo: ProductName, FileDescription, ...
	manifest string
}

// newWinResources returns the resources for a program described by c.
func newWinResources(c config, icons []iconImage) winResources {
	v := parseVersion4(c.Version)
	vs := fmt.Sprintf("%d.%d.%d.%d", v[0], v[1], v[2], v[3])
	name := cmpOr(c.Name, "Fish program")
	strs := map[string]string{
		"ProductName":      name,
		"FileDescription":  cmpOr(c.Description, name),
		"FileVersion":      vs,
		"ProductVersion":   cmpOr(c.Version, vs),
		"InternalName":     c.binaryName("."),
		"OriginalFilename": c.binaryName(".") + ".exe",
	}
	if c.Publisher != "" {
		strs["CompanyName"] = c.Publisher
		strs["LegalCopyright"] = "© " + c.Publisher
	}
	return winResources{icons: icons, version: v, strings: strs, manifest: appManifest(c)}
}

// parseVersion4 reads "1.2.3" (or "v1.2.3-rc.1") into four numbers.
func parseVersion4(s string) [4]uint16 {
	s = strings.TrimPrefix(s, "v")
	s, _, _ = strings.Cut(s, "-")
	s, _, _ = strings.Cut(s, "+")
	var v [4]uint16
	for i, p := range strings.SplitN(s, ".", 4) {
		n, _ := strconv.ParseUint(p, 10, 16)
		v[i] = uint16(n)
	}
	return v
}

// appManifest declares Windows 10 and 11 support, per-monitor DPI
// awareness, version 6 of the common controls (for themed dialogs),
// long paths and UTF-8 as the process code page.
func appManifest(c config) string {
	id := cmpOr(c.ID, "com.example.app")
	v := parseVersion4(c.Version)
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity type="win32" name="%s" version="%d.%d.%d.%d" processorArchitecture="*"/>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application>
      <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/>
    </application>
  </compatibility>
  <application xmlns="urn:schemas-microsoft-com:asm.v3">
    <windowsSettings>
      <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
      <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2, PerMonitor</dpiAwareness>
      <longPathAware xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">true</longPathAware>
      <activeCodePage xmlns="http://schemas.microsoft.com/SMI/2019/WindowsSettings">UTF-8</activeCodePage>
    </windowsSettings>
  </application>
  <dependency>
    <dependentAssembly>
      <assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/>
    </dependentAssembly>
  </dependency>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security>
      <requestedPrivileges>
        <requestedExecutionLevel level="asInvoker" uiAccess="false"/>
      </requestedPrivileges>
    </security>
  </trustInfo>
</assembly>
`, xmlEscape(id), v[0], v[1], v[2], v[3])
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return r.Replace(s)
}

// resEntry is one resource: type, ID and data, in language 0x0409.
type resEntry struct {
	typ, id uint16
	data    []byte
}

func (r winResources) entries() []resEntry {
	var out []resEntry
	var grp bytes.Buffer
	le := binary.LittleEndian
	binary.Write(&grp, le, [3]uint16{0, 1, uint16(len(r.icons))})
	for i, im := range r.icons {
		id := uint16(i + 1)
		out = append(out, resEntry{rtIcon, id, im.png})
		d := byte(im.size)
		if im.size >= 256 {
			d = 0
		}
		grp.Write([]byte{d, d, 0, 0})
		binary.Write(&grp, le, [2]uint16{1, 32})
		binary.Write(&grp, le, uint32(len(im.png)))
		binary.Write(&grp, le, id)
	}
	if len(r.icons) > 0 {
		// ID 1: the icon Explorer shows for the program.
		out = append(out, resEntry{rtGroupIcon, 1, grp.Bytes()})
	}
	out = append(out, resEntry{rtVersion, 1, r.versionInfo()})
	if r.manifest != "" {
		out = append(out, resEntry{rtManifest, 1, []byte(r.manifest)})
	}
	return out
}

// versionInfo encodes VS_VERSIONINFO.
func (r winResources) versionInfo() []byte {
	v := r.version
	var fixed bytes.Buffer
	ms := uint32(v[0])<<16 | uint32(v[1])
	ls := uint32(v[2])<<16 | uint32(v[3])
	binary.Write(&fixed, binary.LittleEndian, [13]uint32{
		0xFEEF04BD, 0x00010000, ms, ls, ms, ls,
		0x3F, 0, // flags mask, flags
		0x00040004, // VOS_NT_WINDOWS32
		1,          // VFT_APP
		0, 0, 0,
	})
	keys := make([]string, 0, len(r.strings))
	for k := range r.strings {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var strs [][]byte
	for _, k := range keys {
		val := utf16z(r.strings[k])
		strs = append(strs, verNode(k, val, 1, len(val)/2, nil))
	}
	table := verNode("040904B0", nil, 1, 0, strs)
	sfi := verNode("StringFileInfo", nil, 1, 0, [][]byte{table})
	trans := verNode("Translation", []byte{0x09, 0x04, 0xB0, 0x04}, 0, 4, nil)
	vfi := verNode("VarFileInfo", nil, 1, 0, [][]byte{trans})
	return verNode("VS_VERSION_INFO", fixed.Bytes(), 0, fixed.Len(), [][]byte{sfi, vfi})
}

// verNode encodes one node of a version resource: length, value
// length, type, key, padding, value, padding, children. The length
// covers everything but padding after the last child.
func verNode(key string, value []byte, typ uint16, valueLen int, children [][]byte) []byte {
	var b bytes.Buffer
	b.Write([]byte{0, 0}) // length, set below
	binary.Write(&b, binary.LittleEndian, uint16(valueLen))
	binary.Write(&b, binary.LittleEndian, typ)
	b.Write(utf16z(key))
	pad4(&b)
	b.Write(value)
	for _, c := range children {
		pad4(&b)
		b.Write(c)
	}
	out := b.Bytes()
	binary.LittleEndian.PutUint16(out, uint16(len(out)))
	return out
}

func pad4(b *bytes.Buffer) {
	for b.Len()%4 != 0 {
		b.WriteByte(0)
	}
}

// utf16z returns s in UTF-16LE with a terminating zero.
func utf16z(s string) []byte {
	u := utf16.Encode([]rune(s))
	out := make([]byte, 2*len(u)+2)
	for i, c := range u {
		binary.LittleEndian.PutUint16(out[2*i:], c)
	}
	return out
}

// syso returns a COFF object file for goarch holding the resources in
// a .rsrc section. "go build" links a .syso file in the package
// directory into the program, so the executable shows the icon and the
// version in Explorer.
func (r winResources) syso(goarch string) ([]byte, error) {
	var machine, relType uint16
	switch goarch {
	case "amd64":
		machine, relType = 0x8664, 3 // IMAGE_REL_AMD64_ADDR32NB
	case "arm64":
		machine, relType = 0xAA64, 2 // IMAGE_REL_ARM64_ADDR32NB
	case "386":
		machine, relType = 0x14C, 7 // IMAGE_REL_I386_DIR32NB
	default:
		return nil, fmt.Errorf("no Windows resources for %s", goarch)
	}
	sec, relocs := r.section()
	le := binary.LittleEndian
	const (
		fileHeader    = 20
		sectionHeader = 40
	)
	rawOff := fileHeader + sectionHeader
	relOff := rawOff + len(sec)
	symOff := relOff + 10*len(relocs)
	var b bytes.Buffer
	binary.Write(&b, le, machine)
	binary.Write(&b, le, uint16(1))      // sections
	binary.Write(&b, le, uint32(0))      // time stamp
	binary.Write(&b, le, uint32(symOff)) // symbol table
	binary.Write(&b, le, uint32(1))      // symbols
	binary.Write(&b, le, uint16(0))      // optional header
	binary.Write(&b, le, uint16(0))      // characteristics
	b.WriteString(".rsrc\x00\x00\x00")
	binary.Write(&b, le, [6]uint32{0, 0, uint32(len(sec)), uint32(rawOff), uint32(relOff), 0})
	binary.Write(&b, le, uint16(len(relocs)))
	binary.Write(&b, le, uint16(0))
	binary.Write(&b, le, uint32(0x40000040)) // initialized data, readable
	b.Write(sec)
	for _, off := range relocs {
		binary.Write(&b, le, uint32(off))
		binary.Write(&b, le, uint32(0)) // symbol 0: .rsrc
		binary.Write(&b, le, relType)
	}
	b.WriteString(".rsrc\x00\x00\x00")
	binary.Write(&b, le, uint32(0)) // value
	binary.Write(&b, le, uint16(1)) // section number
	binary.Write(&b, le, uint16(0)) // type
	b.WriteByte(3)                  // static
	b.WriteByte(0)                  // aux symbols
	binary.Write(&b, le, uint32(4)) // empty string table
	return b.Bytes(), nil
}

// section lays out the resource directory tree (type, ID, language),
// the data entries and the data, and returns the offsets of the data
// entries' address fields, which need relocations.
func (r winResources) section() ([]byte, []int) {
	es := r.entries()
	sort.Slice(es, func(i, j int) bool {
		if es[i].typ != es[j].typ {
			return es[i].typ < es[j].typ
		}
		return es[i].id < es[j].id
	})
	var types []uint16
	byType := map[uint16][]resEntry{}
	for _, e := range es {
		if byType[e.typ] == nil {
			types = append(types, e.typ)
		}
		byType[e.typ] = append(byType[e.typ], e)
	}
	// Sizes: a directory is 16 bytes plus 8 per entry.
	dirSize := func(n int) int { return 16 + 8*n }
	off := dirSize(len(types))
	typeDir := map[uint16]int{}
	for _, t := range types {
		typeDir[t] = off
		off += dirSize(len(byType[t]))
	}
	langDir := make([]int, len(es))
	idx := 0
	for _, t := range types {
		for range byType[t] {
			langDir[idx] = off
			off += dirSize(1)
			idx++
		}
	}
	dataEntry := make([]int, len(es))
	for i := range es {
		dataEntry[i] = off
		off += 16
	}
	dataOff := make([]int, len(es))
	for i, e := range es {
		off = (off + 7) &^ 7
		dataOff[i] = off
		off += len(e.data)
	}
	sec := make([]byte, (off+7)&^7)
	le := binary.LittleEndian
	putDir := func(at, n int) {
		le.PutUint16(sec[at+14:], uint16(n)) // ID entries
	}
	putEntry := func(at int, id uint32, target int, dir bool) {
		le.PutUint32(sec[at:], id)
		t := uint32(target)
		if dir {
			t |= 0x80000000
		}
		le.PutUint32(sec[at+4:], t)
	}
	putDir(0, len(types))
	idx = 0
	var relocs []int
	for ti, t := range types {
		putEntry(16+8*ti, uint32(t), typeDir[t], true)
		putDir(typeDir[t], len(byType[t]))
		for ei, e := range byType[t] {
			putEntry(typeDir[t]+16+8*ei, uint32(e.id), langDir[idx], true)
			putDir(langDir[idx], 1)
			putEntry(langDir[idx]+16, 0x0409, dataEntry[idx], false)
			de := dataEntry[idx]
			le.PutUint32(sec[de:], uint32(dataOff[idx])) // relocated to an RVA
			le.PutUint32(sec[de+4:], uint32(len(e.data)))
			relocs = append(relocs, de)
			copy(sec[dataOff[idx]:], e.data)
			idx++
		}
	}
	return sec, relocs
}
