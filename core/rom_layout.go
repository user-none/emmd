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

// romOverlaps reports whether any of the addresses start-end hold ROM: they do
// not when they start after the end of the ROM or are all between its two parts.
func (b *GenesisBus) romOverlaps(start, end uint32) bool {
	inGap := start >= b.romLayout.split && end < b.romLayout.base
	return start < uint32(len(b.rom)) && !inGap
}
