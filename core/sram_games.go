// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// sramRange is the address range of a cartridge's SRAM, as the header's
// start and end addresses at $1B4-$1BB would give it.
type sramRange struct {
	start uint32
	end   uint32
}

// sramGames maps a ROM's CRC-32 (IEEE), of the whole ROM as loaded, to the
// SRAM of a cartridge whose header at $1B0 does not declare it. Only exact
// dumps match; any other ROM keeps the SRAM its header declares.
//
// The Sonic & Knuckles + Sonic The Hedgehog 3 lock-on combinations start
// with the Sonic & Knuckles header, which declares no SRAM. The SRAM is on
// the Sonic The Hedgehog 3 cartridge, and its header, at $2001B0 in these
// ROMs, gives $200001-$2003FF. The game maps it with $A130F1 and accesses it
// at odd addresses in that range.
var sramGames = map[uint32]sramRange{
	0x92F0929E: {0x200001, 0x2003FF}, // Sonic & Knuckles + Sonic The Hedgehog 3 (Europe) (Lock-on Combination)
	0x0C06AA82: {0x200001, 0x2003FF}, // Sonic & Knuckles + Sonic The Hedgehog 3 (Japan) (En) (Lock-on Combination)
	0x63522553: {0x200001, 0x2003FF}, // Sonic & Knuckles + Sonic The Hedgehog 3 (USA) (Lock-on Combination)
}
