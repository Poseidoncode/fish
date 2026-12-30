// SPDX-License-Identifier: Apache-2.0

// Package update keeps a program up to date: it fetches a manifest that
// names the newest version and its files, checks the manifest's Ed25519
// signature against a public key built into the program, downloads the
// file for this platform, checks its SHA-256 and replaces the running
// program, or its macOS application bundle, with it.
//
// The fish command makes the key pair (fish keygen) and writes and signs
// the manifest when it packages a release (fish package -update-url).
// A manifest whose signature doesn't match, a file whose hash doesn't
// match, and a version that isn't newer are all refused, so whoever can
// change the files on the download server still can't make the program
// install something else.
package update

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Manifest describes a release.
type Manifest struct {
	// Name is the program's name, as in fish.json.
	Name string `json:"name"`
	// ID is the program's identifier; Check refuses a manifest for
	// another program.
	ID string `json:"id"`
	// Version of the release, such as "1.4.0".
	Version string `json:"version"`
	// Released is when the release was made.
	Released time.Time `json:"released"`
	// Notes are the release notes, in Markdown, to show the user.
	Notes string `json:"notes,omitempty"`
	// Files maps a platform, such as "windows/amd64" or "darwin/universal",
	// to the file that updates it.
	Files map[string]File `json:"files"`
}

// File is a file to download.
type File struct {
	// URL, absolute or relative to the manifest's URL.
	URL    string `json:"url"`
	SHA256 string `json:"sha256"` // in hexadecimal
	Size   int64  `json:"size"`
	// Kind says how to install it.
	Kind Kind `json:"kind"`
}

// Kind is how an update file is installed.
type Kind string

const (
	// Executable replaces the program's executable.
	Executable Kind = "executable"
	// AppImage replaces the AppImage file the program runs from.
	AppImage Kind = "appimage"
	// AppZip is a zip of a macOS application bundle that replaces the
	// bundle the program runs from.
	AppZip Kind = "app-zip"
)

// Signed is the file the server holds: the manifest's JSON, unchanged,
// and its signature. Keeping the exact bytes means there is nothing to
// normalize before checking the signature.
type Signed struct {
	Payload   string `json:"payload"`   // base64 of the manifest's JSON
	Signature string `json:"signature"` // base64 of the Ed25519 signature of the payload's bytes
	KeyID     string `json:"keyId"`     // the first 8 bytes of the public key, in hexadecimal
}

// Errors that Check and Download return.
var (
	ErrSignature = errors.New("update: the manifest's signature doesn't match the program's key")
	ErrChecksum  = errors.New("update: the downloaded file doesn't match the manifest")
	ErrOtherApp  = errors.New("update: the manifest is for another program")
	ErrPlatform  = errors.New("update: the release has no file for this platform")
)

// Sign returns the signed form of m.
func Sign(m Manifest, key ed25519.PrivateKey) ([]byte, error) {
	payload, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	pub := key.Public().(ed25519.PublicKey)
	s := Signed{
		Payload:   base64.StdEncoding.EncodeToString(payload),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, payload)),
		KeyID:     KeyID(pub),
	}
	return json.MarshalIndent(s, "", "  ")
}

// Verify checks the signature of a signed manifest with key and returns
// the manifest.
func Verify(data []byte, key ed25519.PublicKey) (Manifest, error) {
	var m Manifest
	var s Signed
	if err := json.Unmarshal(data, &s); err != nil {
		return m, fmt.Errorf("update: manifest: %w", err)
	}
	payload, err1 := base64.StdEncoding.DecodeString(s.Payload)
	sig, err2 := base64.StdEncoding.DecodeString(s.Signature)
	if err1 != nil || err2 != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, payload, sig) {
		return m, ErrSignature
	}
	if err := json.Unmarshal(payload, &m); err != nil {
		return m, fmt.Errorf("update: manifest: %w", err)
	}
	return m, nil
}

// KeyID returns a short name for a public key, to tell keys apart.
func KeyID(pub ed25519.PublicKey) string {
	if len(pub) < 8 {
		return ""
	}
	return fmt.Sprintf("%x", []byte(pub[:8]))
}

// ParsePublicKey reads a public key in base64, as fish keygen prints it.
func ParsePublicKey(s string) (ed25519.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil, errors.New("update: not an Ed25519 public key in base64")
	}
	return ed25519.PublicKey(b), nil
}

// Newer reports whether version a is newer than b. Versions are
// "1.2.3", with an optional "v" and a pre-release such as "-rc.1",
// which comes before the release itself.
func Newer(a, b string) bool { return compareVersions(a, b) > 0 }

func compareVersions(a, b string) int {
	na, pa := splitVersion(a)
	nb, pb := splitVersion(b)
	for i := 0; i < 3; i++ {
		if na[i] != nb[i] {
			if na[i] < nb[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case pa == pb:
		return 0
	case pa == "":
		return 1
	case pb == "":
		return -1
	}
	return comparePre(pa, pb)
}

func splitVersion(v string) ([3]int, string) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	v, _, _ = strings.Cut(v, "+")
	core, pre, _ := strings.Cut(v, "-")
	var n [3]int
	for i, p := range strings.SplitN(core, ".", 3) {
		n[i], _ = strconv.Atoi(p)
	}
	return n, pre
}

// comparePre compares pre-releases as semantic versioning does:
// dot-separated parts, numbers by value and below words.
func comparePre(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, ex := strconv.Atoi(as[i])
		y, ey := strconv.Atoi(bs[i])
		switch {
		case ex == nil && ey == nil:
			if x != y {
				if x < y {
					return -1
				}
				return 1
			}
		case ex == nil:
			return -1
		case ey == nil:
			return 1
		default:
			if c := strings.Compare(as[i], bs[i]); c != 0 {
				return c
			}
		}
	}
	switch {
	case len(as) < len(bs):
		return -1
	case len(as) > len(bs):
		return 1
	}
	return 0
}
