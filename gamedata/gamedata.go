// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

// Package gamedata holds per-title data embedded into emmd.
package gamedata

import "embed"

// Metadata holds one JSON file per title under metadata/, named by the
// game key, a slug made from the title, for example
// metadata/sonic-the-hedgehog-3.json. The product numbers read from the
// cartridge header (core.ProductNumber) are in the title's releases.
//
//go:embed metadata/*.json
var Metadata embed.FS

// Cheats holds one JSON file per title under cheats/, named by the same
// game key as the title's metadata file. Each file has the master codes
// and the cheats in sets, each set with the game IDs and CRC-32s of the
// builds it applies to (see content.GameCheats).
//
//go:embed cheats/*.json
var Cheats embed.FS
