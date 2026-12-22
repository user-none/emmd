// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// windowBounds returns the X range [startX, endX) that is window for a given scanline.
// Returns an empty range for no window, (0, width) for all window.
// reg 17: H position (bit 7 RIGT, bits 4:0 = position in 16px units)
// reg 18: V position (bit 7 DOWN, bits 4:0 = position in 8px units)
//
// The window runs from the left/top edge to the position, or with RIGT/DOWN
// set from the position to the right/bottom edge, so position 0 is an empty
// area without RIGT/DOWN and the full area with it. The window is the union
// of the H and V areas.
func (v *VDP) windowBounds(line, width int) (startX, endX int) {
	vPos := int(v.regs[18]&0x1F) * 8
	down := v.regs[18]&0x80 != 0
	if (line >= vPos) == down {
		return 0, width
	}

	hPos := min(int(v.regs[17]&0x1F)*16, width)
	if v.regs[17]&0x80 != 0 {
		return hPos, width
	}
	return 0, hPos
}

// windowNametableBase returns the VRAM base address for the Window nametable.
func (v *VDP) windowNametableBase() uint16 {
	if v.h40Mode() {
		// H40: bit 1 is masked out (must be 0 for valid addresses)
		return uint16(v.regs[3]&0x3C) << 10
	}
	return uint16(v.regs[3]&0x3E) << 10
}

// windowNametableWidth returns the width of the window nametable in cells.
func (v *VDP) windowNametableWidth() int {
	if v.h40Mode() {
		return 64
	}
	return 32
}
