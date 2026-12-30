// SPDX-License-Identifier: Apache-2.0

package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// The update manifest's format, as package
// github.com/Poseidoncode/fish/fishapp/update reads it. It is copied here
// so the command depends on no other module; both packages check their
// output against the same signed file (testdata/update-golden.json here,
// update/testdata/golden.json there), so they can't drift apart.

// updateKind is how the updater installs a file.
type updateKind string

const (
	kindExecutable updateKind = "executable"
	kindAppImage   updateKind = "appimage"
	kindAppZip     updateKind = "app-zip"
)

type updateFile struct {
	URL    string     `json:"url"`
	SHA256 string     `json:"sha256"`
	Size   int64      `json:"size"`
	Kind   updateKind `json:"kind"`
}

type updateManifest struct {
	Name     string                `json:"name"`
	ID       string                `json:"id"`
	Version  string                `json:"version"`
	Released time.Time             `json:"released"`
	Notes    string                `json:"notes,omitempty"`
	Files    map[string]updateFile `json:"files"`
}

type signedManifest struct {
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
	KeyID     string `json:"keyId"`
}

func signManifest(m updateManifest, key ed25519.PrivateKey) ([]byte, error) {
	payload, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	s := signedManifest{
		Payload:   base64.StdEncoding.EncodeToString(payload),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, payload)),
		KeyID:     keyID(key.Public().(ed25519.PublicKey)),
	}
	return json.MarshalIndent(s, "", "  ")
}

// verifyManifest checks a signed manifest, for the tests and for
// fish manifest -check.
func verifyManifest(data []byte, key ed25519.PublicKey) (updateManifest, error) {
	var m updateManifest
	var s signedManifest
	if err := json.Unmarshal(data, &s); err != nil {
		return m, err
	}
	payload, err1 := base64.StdEncoding.DecodeString(s.Payload)
	sig, err2 := base64.StdEncoding.DecodeString(s.Signature)
	if err1 != nil || err2 != nil || !ed25519.Verify(key, payload, sig) {
		return m, errors.New("the signature doesn't match the key")
	}
	err := json.Unmarshal(payload, &m)
	return m, err
}

func keyID(pub ed25519.PublicKey) string {
	return fmt.Sprintf("%x", []byte(pub[:8]))
}
