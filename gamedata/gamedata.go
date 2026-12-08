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
