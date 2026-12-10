// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

// Package gamedata holds per-title data embedded into emmd.
package gamedata

import "embed"

// Metadata holds one JSON file per title under metadata/, named by the
// product number read from the cartridge header (core.ProductNumber), for
// example metadata/MK-1079-00.json.
//
//go:embed metadata/*.json
var Metadata embed.FS

// Cheats holds one JSON file per title under cheats/, named by product
// number like the metadata, with the title's Game Genie and Pro Action
// Replay cheats.
//
//go:embed cheats/*.json
var Cheats embed.FS
