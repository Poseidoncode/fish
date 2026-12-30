// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// config is a project's fish.json: what packaging and builds need to
// know about the program.
type config struct {
	Name        string   `json:"name"`        // shown to users, such as "Plant Monitor"
	ID          string   `json:"id"`          // reverse-domain identifier
	Version     string   `json:"version"`     // such as "1.2.0"
	Description string   `json:"description"` // one sentence
	Icon        string   `json:"icon"`        // a PNG, relative to fish.json
	Publisher   string   `json:"publisher"`
	Homepage    string   `json:"homepage"`
	Categories  []string `json:"categories"` // freedesktop.org main categories
	Binary      string   `json:"binary"`     // the executable's name; default: the directory's
	// Maintainer is "Name <email>", for Linux packages; default: the
	// publisher.
	Maintainer string `json:"maintainer"`
	// Copyright is shown in the macOS About box and Windows file
	// properties; default: "© <publisher>".
	Copyright string `json:"copyright"`
	// DebDepends replaces the Debian package's list of dependencies.
	DebDepends []string `json:"debDepends"`
	// UpdateURL is where the signed update manifest is published; see
	// fish package -update-url.
	UpdateURL string `json:"updateURL"`
	// FileTypes are the kinds of document the program opens.
	FileTypes []FileType `json:"fileTypes"`
}

// check reports what packaging needs and fish.json lacks.
func (c config) check() error {
	var missing []string
	if c.Name == "" {
		missing = append(missing, "name")
	}
	if c.ID == "" || !strings.Contains(c.ID, ".") {
		missing = append(missing, "id (in reverse-domain form, such as com.example.app)")
	}
	if c.Version == "" {
		missing = append(missing, "version")
	}
	if len(missing) > 0 {
		return fmt.Errorf("fish.json lacks %s", strings.Join(missing, ", "))
	}
	return nil
}

// copyright returns the copyright line.
func (c config) copyright() string {
	if c.Copyright != "" {
		return c.Copyright
	}
	if c.Publisher != "" {
		return "© " + c.Publisher
	}
	return ""
}

// loadConfig reads dir/fish.json.
func loadConfig(dir string) (config, error) {
	var c config
	b, err := os.ReadFile(filepath.Join(dir, "fish.json"))
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, fmt.Errorf("fish.json: %w", err)
	}
	return c, nil
}

// binaryName returns the executable's base name.
func (c config) binaryName(dir string) string {
	if c.Binary != "" {
		return c.Binary
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "app"
	}
	return strings.ToLower(filepath.Base(abs))
}

// FileType is a kind of document the program opens, which the system
// then opens with it.
type FileType struct {
	// Extensions, with the dot, such as ".plant".
	Extensions []string `json:"extensions"`
	// Name of the kind, such as "Plant layout".
	Name string `json:"name"`
	// MIME type, such as "application/x-plant-layout"; default:
	// application/x-<id>-<first extension>.
	MIME string `json:"mime"`
	// Role is "Editor" (the default) or "Viewer".
	Role string `json:"role"`
}

func (c config) fileTypes() []FileType {
	out := make([]FileType, 0, len(c.FileTypes))
	for _, t := range c.FileTypes {
		if len(t.Extensions) == 0 {
			continue
		}
		if t.MIME == "" {
			t.MIME = "application/x-" + idPart(c.ID) + "-" + strings.TrimPrefix(t.Extensions[0], ".")
		}
		if t.Role == "" {
			t.Role = "Editor"
		}
		out = append(out, t)
	}
	return out
}

// mimeTypes lists the MIME types of the program's file types.
func (c config) mimeTypes() []string {
	var out []string
	for _, t := range c.fileTypes() {
		out = append(out, t.MIME)
	}
	return out
}

// mimeInfo returns a shared-mime-info package defining the program's
// file types, or nil if it has none.
func (c config) mimeInfo() []byte {
	types := c.fileTypes()
	if len(types) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<mime-info xmlns=\"http://www.freedesktop.org/standards/shared-mime-info\">\n")
	for _, t := range types {
		fmt.Fprintf(&b, "  <mime-type type=\"%s\">\n    <comment>%s</comment>\n", xmlEscape(t.MIME), xmlEscape(t.Name))
		for _, e := range t.Extensions {
			fmt.Fprintf(&b, "    <glob pattern=\"*%s\"/>\n", xmlEscape(e))
		}
		b.WriteString("  </mime-type>\n")
	}
	b.WriteString("</mime-info>\n")
	return []byte(b.String())
}
