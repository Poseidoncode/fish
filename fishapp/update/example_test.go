// SPDX-License-Identifier: Apache-2.0

package update_test

import (
	"context"
	"crypto/ed25519"
	"log"

	"github.com/Poseidoncode/fish/fishapp/update"
)

// Checking for an update at start, installing it and starting the new
// version. The public key comes from "fish keygen" and is built into the
// program.
func ExampleUpdater_Check() {
	var publicKey ed25519.PublicKey // from fish keygen
	u := &update.Updater{
		URL:       "https://example.com/plant-monitor/update.json",
		PublicKey: publicKey,
		ID:        "com.example.plantmonitor",
		Current:   "1.0.0",
	}
	ctx := context.Background()
	rel, err := u.Check(ctx)
	if err != nil || rel == nil {
		return // no update, or no network: try again later
	}
	p, err := u.Download(ctx, rel, nil)
	if err != nil {
		log.Print(err)
		return
	}
	if err := p.Apply(); err != nil {
		log.Print(err)
		return
	}
	p.Relaunch()
}
