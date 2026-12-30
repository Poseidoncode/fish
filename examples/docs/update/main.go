// SPDX-License-Identifier: Apache-2.0

// Command update runs the sample of the packaging guide's "Updating
// itself": at start it checks a signed manifest for a newer release,
// installs it and starts the new version. The key and the address here
// are placeholders, so the check fails and the program says so.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Poseidoncode/fish/fishapp/update"
)

const updateKey = "2mSonS/lw..." // from fish keygen

// version is set by fish package (-X main.version=...).
var version = "0.0.0"

func main() {
	ctx := context.Background()
	update.Cleanup() // removes what the last update left
	key, _ := update.ParsePublicKey(updateKey)
	u := update.Updater{
		URL:       "https://example.com/plant-monitor/update.json",
		PublicKey: key,
		ID:        "com.example.plantmonitor",
		Current:   version, // set by fish package
	}
	if r, err := u.Check(ctx); err == nil && r != nil {
		// Ask the user; r.Manifest.Notes has the release notes.
		p, err := u.Download(ctx, r, func(done, total int64) { /* progress */ })
		if err == nil && p.Apply() == nil {
			p.Relaunch()
			os.Exit(0)
		}
	} else {
		fmt.Println("no update:", err)
	}
}
