// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// romLayout places the ROM of a cartridge that is not at consecutive addresses
// (genesis_system_reference.md section 2.2). The ROM file holds the parts one
// after the other: the first split bytes are at $000000 and the rest at base.
type romLayout struct {
	split uint32
	base  uint32
}

// romLayoutGames maps a ROM's CRC-32 (IEEE), of the whole ROM as loaded, to its
// layout. The header's ROM end address is past the end of the file for these
// games, but also for some with a normal layout, so it cannot identify them.
// Only exact dumps match; any other ROM is at consecutive addresses.
var romLayoutGames = map[uint32]romLayout{
	0x9E5BE31B: {0x200000, 0x300000}, // Triple Play 96 (USA)
	0x5396796F: {0x200000, 0x300000}, // Triple Play - Gold Edition (USA)
	0x5DD28DD7: {0x40000, 0x100000},  // QuackShot Starring Donald Duck (World) (En,Ja) (Rev A)
}

// layoutROM sets the ROM to an image with the parts at their addresses. The gap
// between them reads as 0, like the addresses after the end of any ROM. A
// file with no second part is used as it is.
func (b *GenesisBus) layoutROM(rom []byte, layout romLayout) {
	b.rom = rom
	b.romLayout = romLayout{}
	if uint32(len(rom)) <= layout.split || layout.base <= layout.split {
		return
	}
	image := make([]byte, layout.base+uint32(len(rom))-layout.split)
	copy(image, rom[:layout.split])
	copy(image[layout.base:], rom[layout.split:])
	b.rom = image
	b.romLayout = layout
}

// inROMGap reports whether the addresses start-end are all between the two
// parts of the ROM.
func (b *GenesisBus) inROMGap(start, end uint32) bool {
	return start >= b.romLayout.split && end < b.romLayout.base
}
