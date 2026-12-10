// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !ios

// Command desktop runs the emmd Mega Drive core under the eblitui desktop
// UI.
package main

import (
	_ "embed"
	"log"
	"strings"

	"github.com/user-none/eblitui/desktop"
	"github.com/user-none/emmd"
	"github.com/user-none/emmd/adapter"
	"github.com/user-none/emmd/gamedata"
)

//go:embed icon.webp
var icon []byte

// updateKeys holds the update signing public keys as a comma separated list
// of algorithm:base64 entries. It is empty in the source and only set at link
// time by the release workflow with -ldflags "-X main.updateKeys=...".
var updateKeys string

// splitKeys returns the keys in a comma separated list, or nil when the
// list is empty
func splitKeys(list string) []string {
	if list == "" {
		return nil
	}
	return strings.Split(list, ",")
}

func main() {
	factory := &adapter.Factory{}

	emu := desktop.Emulator{
		Name:                       emmd.Name,
		Version:                    emmd.Version,
		DataDirName:                "emmd",
		Icon:                       icon,
		RetroAchievementsConsoleID: 1,
		CheatFormat:                "mega drive",
		// Release builds have the update signing keys stamped in; other
		// builds have none and the update system stays off
		Update: &desktop.UpdateConfig{
			ManifestURL:    "https://github.com/user-none/emmd/releases/latest/download/manifest.json",
			SignatureURL:   "https://github.com/user-none/emmd/releases/latest/download/manifest.sig",
			ReleasePageURL: "https://github.com/user-none/emmd/releases/tag/v{version}",
			Keys:           splitKeys(updateKeys),
		},
		Metadata: gamedata.MetadataSource{},
		Cheats:   gamedata.CheatsSource{},
	}

	if err := desktop.Run(factory, emu); err != nil {
		log.Fatal(err)
	}
}
