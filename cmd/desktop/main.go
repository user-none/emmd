// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !ios

// Command desktop runs the emmd Mega Drive core under the eblitui desktop
// UI.
package main

import (
	_ "embed"
	"log"

	"github.com/user-none/eblitui/desktop"
	"github.com/user-none/emmd"
	"github.com/user-none/emmd/adapter"
)

//go:embed icon.webp
var icon []byte

func main() {
	factory := &adapter.Factory{}

	emu := desktop.Emulator{
		Name:                       emmd.Name,
		Version:                    emmd.Version,
		DataDirName:                "emmd",
		Icon:                       icon,
		RetroAchievementsConsoleID: 1,
	}

	if err := desktop.Run(factory, emu); err != nil {
		log.Fatal(err)
	}
}
