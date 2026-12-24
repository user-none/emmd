// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "testing"

// setupSpriteSAT writes a sprite entry into the SAT.
// yRaw and xRaw are raw values (screen + 128; Y + 256 in interlace 2).
func setupSpriteSAT(vdp *VDP, satBase uint16, index int, yRaw, hSize, vSize, link int, priority, vFlip, hFlip bool, palette, baseTile, xRaw int) {
	addr := satBase + uint16(index)*8

	// Bytes 0-1: Y position
	vdp.vram[addr] = uint8(yRaw >> 8)
	vdp.vram[(addr+1)&0xFFFF] = uint8(yRaw)

	// Byte 2: size (hSize-1 << 2 | vSize-1)
	vdp.vram[(addr+2)&0xFFFF] = uint8((hSize-1)<<2 | (vSize - 1))

	// Byte 3: link
	vdp.vram[(addr+3)&0xFFFF] = uint8(link)

	// Bytes 4-5: attributes
	// Attribute format: P PAL[1:0] VF HF TILE[10:0]
	var attr uint16
	if priority {
		attr |= 0x8000
	}
	attr |= uint16(palette&0x03) << 13
	if vFlip {
		attr |= 0x1000
	}
	if hFlip {
		attr |= 0x0800
	}
	attr |= uint16(baseTile) & 0x07FF
	vdp.vram[(addr+4)&0xFFFF] = uint8(attr >> 8)
	vdp.vram[(addr+5)&0xFFFF] = uint8(attr)

	// Bytes 6-7: X position
	vdp.vram[(addr+6)&0xFFFF] = uint8(xRaw >> 8)
	vdp.vram[(addr+7)&0xFFFF] = uint8(xRaw)
}

// sprColor returns the color of a sprite line buffer pixel, 0 when it is
// transparent.
func sprColor(vdp *VDP, x int) uint8 {
	return vdp.lineBufSpr[x] & pixelColorMask
}

func TestVDP_RenderSprites_SingleSprite(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81 // H40
	vdp.regs[5] = 0x40  // SAT base = 0x40<<9 = 0x8000

	satBase := uint16(0x8000)

	// Sprite 0: 1x1 cell at screen position (0, 0) -> yRaw=128, xRaw=128
	// Link=0 (end of list), tile 1, palette 0, no flip, no priority
	setupSpriteSAT(vdp, satBase, 0, 128, 1, 1, 0, false, false, false, 0, 1, 128)

	// Tile 1 at VRAM 32: row 0 all color 3
	vdp.vram[32] = 0x33
	vdp.vram[33] = 0x33
	vdp.vram[34] = 0x33
	vdp.vram[35] = 0x33

	// Clear sprite buffer
	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	for x := 0; x < 8; x++ {
		if sprColor(vdp, x) != 3 {
			t.Errorf("pixel %d: expected colorIndex 3, got %d", x, sprColor(vdp, x))
		}
	}
	// Pixel 8 should be transparent (no sprite there)
	if sprColor(vdp, 8) != 0 {
		t.Errorf("pixel 8: expected transparent, got %d", sprColor(vdp, 8))
	}
}

func TestVDP_RenderSprites_LinkOrder(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81
	vdp.regs[5] = 0x40 // SAT at 0x8000
	satBase := uint16(0x8000)

	// Sprite 0: at (0,0), tile 1 (all color 1), link to sprite 1
	setupSpriteSAT(vdp, satBase, 0, 128, 1, 1, 1, false, false, false, 0, 1, 128)
	// Sprite 1: same position, tile 2 (all color 2), link=0 (end)
	setupSpriteSAT(vdp, satBase, 1, 128, 1, 1, 0, false, false, false, 0, 2, 128)

	// Tile 1: all color 1
	vdp.vram[32] = 0x11
	vdp.vram[33] = 0x11
	vdp.vram[34] = 0x11
	vdp.vram[35] = 0x11

	// Tile 2: all color 2
	vdp.vram[64] = 0x22
	vdp.vram[65] = 0x22
	vdp.vram[66] = 0x22
	vdp.vram[67] = 0x22

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	// Sprite 0 should win (first in link order)
	if sprColor(vdp, 0) != 1 {
		t.Errorf("expected colorIndex 1 (sprite 0 wins), got %d", sprColor(vdp, 0))
	}
}

// A link past the last sprite of the mode ends the list.
func TestVDP_RenderSprites_LinkPastLastSprite(t *testing.T) {
	const satBase = 0x8000

	for _, tt := range []struct {
		name  string
		reg12 uint8
		link  int
		drawn bool
	}{
		{"H32 last sprite", 0x00, 63, true},
		{"H32 past the end", 0x00, 64, false},
		{"H40 last sprite", 0x81, 79, true},
		{"H40 past the end", 0x81, 80, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			vdp := makeTestVDP()
			vdp.regs[12] = tt.reg12
			vdp.regs[5] = 0x40 // SAT at 0x8000

			// Tile 1: row 0 all color 3
			for i := 32; i < 36; i++ {
				vdp.vram[i] = 0x33
			}
			setupSpriteSAT(vdp, satBase, 0, 128, 1, 1, tt.link, false, false, false, 0, 1, 128)
			setupSpriteSAT(vdp, satBase, tt.link, 128, 1, 1, 0, false, false, false, 0, 1, 128+16)

			vdp.renderSprites(0)

			if sprColor(vdp, 0) != 3 {
				t.Error("sprite 0 not drawn")
			}
			if drawn := sprColor(vdp, 16) != 0; drawn != tt.drawn {
				t.Errorf("sprite %d drawn = %v, want %v", tt.link, drawn, tt.drawn)
			}
		})
	}
}

func TestVDP_RenderSprites_MultiCell(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// 2x1 cell sprite (2 cells wide, 1 cell tall) at (0,0)
	// Tile base = 1, so tiles 1 and 2 are used (column-major: tile 1 = col 0, tile 2 = col 1)
	setupSpriteSAT(vdp, satBase, 0, 128, 2, 1, 0, false, false, false, 0, 1, 128)

	// Tile 1: all color 5
	vdp.vram[32] = 0x55
	vdp.vram[33] = 0x55
	vdp.vram[34] = 0x55
	vdp.vram[35] = 0x55

	// Tile 2: all color 7
	vdp.vram[64] = 0x77
	vdp.vram[65] = 0x77
	vdp.vram[66] = 0x77
	vdp.vram[67] = 0x77

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	// First 8 pixels from tile 1
	for x := 0; x < 8; x++ {
		if sprColor(vdp, x) != 5 {
			t.Errorf("pixel %d: expected 5, got %d", x, sprColor(vdp, x))
		}
	}
	// Next 8 pixels from tile 2
	for x := 8; x < 16; x++ {
		if sprColor(vdp, x) != 7 {
			t.Errorf("pixel %d: expected 7, got %d", x, sprColor(vdp, x))
		}
	}
}

func TestVDP_RenderSprites_PerLineLimit(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81 // H40: max 20 sprites per line
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// Create 21 sprites all on line 0, each 1x1 at different X positions
	for i := 0; i < 21; i++ {
		link := i + 1
		if i == 20 {
			link = 0
		}
		xPos := 128 + i*8
		setupSpriteSAT(vdp, satBase, i, 128, 1, 1, link, false, false, false, 0, 1, xPos)
	}

	// Tile 1: all color 3
	vdp.vram[32] = 0x33
	vdp.vram[33] = 0x33
	vdp.vram[34] = 0x33
	vdp.vram[35] = 0x33

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	// First 20 sprites should render (pixels 0-159)
	if sprColor(vdp, 0) != 3 {
		t.Errorf("sprite 0 should render, got colorIndex %d", sprColor(vdp, 0))
	}
	if sprColor(vdp, 19*8) != 3 {
		t.Errorf("sprite 19 should render, got colorIndex %d", sprColor(vdp, 19*8))
	}

	// 21st sprite should NOT render
	if sprColor(vdp, 20*8) != 0 {
		t.Errorf("sprite 20 should be masked (per-line limit), got colorIndex %d", sprColor(vdp, 20*8))
	}
}

func TestVDP_RenderSprites_X0Masking(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// Sprite 0: at screen (16,0), tile 1, links to sprite 1
	setupSpriteSAT(vdp, satBase, 0, 128, 1, 1, 1, false, false, false, 0, 1, 128+16)

	// Sprite 1: xRaw=0 (X=0 masking), links to sprite 2
	setupSpriteSAT(vdp, satBase, 1, 128, 1, 1, 2, false, false, false, 0, 1, 0)

	// Sprite 2: at screen (24,0), should be masked by X=0
	setupSpriteSAT(vdp, satBase, 2, 128, 1, 1, 0, false, false, false, 0, 2, 128+24)

	// Tile 1: all color 3
	vdp.vram[32] = 0x33
	vdp.vram[33] = 0x33
	vdp.vram[34] = 0x33
	vdp.vram[35] = 0x33

	// Tile 2: all color 5
	vdp.vram[64] = 0x55
	vdp.vram[65] = 0x55
	vdp.vram[66] = 0x55
	vdp.vram[67] = 0x55

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	// Sprite 0 should render at x=16
	if sprColor(vdp, 16) != 3 {
		t.Errorf("sprite 0 should render at x=16, got %d", sprColor(vdp, 16))
	}

	// Sprite 2 should NOT render (masked by X=0 sprite)
	if sprColor(vdp, 24) != 0 {
		t.Errorf("sprite 2 should be masked by X=0, got %d", sprColor(vdp, 24))
	}
}

// setupDotLimitSprites puts an X=0 sprite first in the list on lines 1-8 and a
// visible one at screen X 16 on lines 2-9, then fills line 1 with sprites off
// the left edge until line 1 uses the given number of cells.
func setupDotLimitSprites(vdp *VDP, cells int) {
	const satBase = 0x8000
	vdp.regs[1] = 0x44 // Display on, mode 5
	vdp.regs[5] = 0x40 // SAT at 0x8000

	// Tile 1: all color 3
	for i := 32; i < 64; i++ {
		vdp.vram[i] = 0x33
	}
	setupSpriteSAT(vdp, satBase, 0, 128+1, 4, 1, 1, false, false, false, 0, 1, 0)
	setupSpriteSAT(vdp, satBase, 1, 128+2, 1, 1, 2, false, false, false, 0, 1, 128+16)
	index := 2
	for left := cells - 4; left > 0; index++ {
		width := min(left, 4)
		left -= width
		link := index + 1
		if left == 0 {
			link = 0
		}
		setupSpriteSAT(vdp, satBase, index, 128+1, width, 1, link, false, false, false, 0, 1, 64)
	}
}

// An X=0 sprite that is first on its line masks when the line before it used
// all of its sprite pixels.
func TestVDP_RenderSprites_X0MaskingAfterDotLimit(t *testing.T) {
	for _, tt := range []struct {
		name   string
		reg12  uint8
		cells  int
		masked bool
	}{
		// The visible sprite adds a cell from line 2 on.
		{"H32 below the limit", 0x00, 30, false},
		{"H32 at the limit", 0x00, 32, true},
		{"H32 over the limit", 0x00, 36, true},
		{"H40 below the limit", 0x81, 38, false},
		{"H40 at the limit", 0x81, 40, true},
		{"H40 over the limit", 0x81, 44, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			vdp := makeTestVDP()
			vdp.regs[12] = tt.reg12
			setupDotLimitSprites(vdp, tt.cells)

			// Masked sprites still use up pixels, so masking carries on
			// from line to line.
			for line := 1; line <= 8; line++ {
				clear(vdp.lineBufSpr[:])
				vdp.renderSprites(line)
				if line < 2 {
					continue
				}
				if masked := sprColor(vdp, 16) == 0; masked != tt.masked {
					t.Errorf("line %d: masked = %v, want %v", line, masked, tt.masked)
				}
			}
		})
	}
}

// Only a displayed line before the current one counts: not a line with the
// display off, and not the last line of the frame before.
func TestVDP_RenderSprites_DotLimitCleared(t *testing.T) {
	t.Run("display off", func(t *testing.T) {
		vdp := makeTestVDP()
		vdp.regs[12] = 0x81
		setupDotLimitSprites(vdp, 40)
		vdp.RenderScanline(1)
		vdp.regs[1] &^= 0x40
		vdp.RenderScanline(2)
		vdp.regs[1] |= 0x40
		clear(vdp.lineBufSpr[:])
		// Line 3 has more cells than the limit but line 2 drew none.
		vdp.renderSprites(3)
		if sprColor(vdp, 16) == 0 {
			t.Error("sprite masked after a line with the display off")
		}
	})

	t.Run("first line", func(t *testing.T) {
		vdp := makeTestVDP()
		vdp.regs[12] = 0x81
		setupDotLimitSprites(vdp, 40)
		vdp.renderSprites(1)
		// Move the X=0 sprite and the visible one to line 0.
		vdp.vram[0x8001] = 128
		vdp.vram[0x8009] = 128
		clear(vdp.lineBufSpr[:])
		vdp.renderSprites(0)
		if sprColor(vdp, 16) == 0 {
			t.Error("sprite on the first line masked by the frame before")
		}
	})
}

// Reaching the pixel limit exactly does not end the line: a sprite after it
// still counts toward the sprite limit and sets the overflow flag.
func TestVDP_SpriteOverflow_AtDotLimit(t *testing.T) {
	const satBase = 0x8000
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81
	vdp.regs[5] = 0x40 // SAT at 0x8000
	for i := 0; i < 21; i++ {
		setupSpriteSAT(vdp, satBase, i, 128, 2, 1, (i+1)%21, false, false, false, 0, 1, 128)
	}
	vdp.renderSprites(0)
	if !vdp.spriteOverflow {
		t.Error("overflow not set by the 21st sprite after 20 sprites used 320 pixels")
	}
}

func TestVDP_RenderSprites_VFlip(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// 1x2 sprite (1 cell wide, 2 cells tall = 16 pixels high) with V-flip at (0,0)
	setupSpriteSAT(vdp, satBase, 0, 128, 1, 2, 0, false, true, false, 0, 1, 128)

	// Tile 1 row 0: all color 1
	vdp.vram[32] = 0x11
	vdp.vram[33] = 0x11
	vdp.vram[34] = 0x11
	vdp.vram[35] = 0x11

	// Tile 2 (index 2): row 0: all color 9
	vdp.vram[64] = 0x99
	vdp.vram[65] = 0x99
	vdp.vram[66] = 0x99
	vdp.vram[67] = 0x99

	clear(vdp.lineBufSpr[:])

	// With V-flip on a 1x2 sprite, line 0 should read from the bottom tile's bottom row
	// Sprite row = 0 -> after V-flip = 15
	// Cell row = 15/8 = 1 -> tile index = baseTile + cellCol*vSize + cellRow = 1 + 0*2 + 1 = 2
	// Pixel row = 15%8 = 7
	// Tile 2 row 7 should be at vram[64 + 7*4 = 92..95]
	vdp.vram[92] = 0xAA
	vdp.vram[93] = 0xAA
	vdp.vram[94] = 0xAA
	vdp.vram[95] = 0xAA

	vdp.renderSprites(0)

	if sprColor(vdp, 0) != 0x0A {
		t.Errorf("V-flip line 0: expected colorIndex 0x0A, got 0x%02X", sprColor(vdp, 0))
	}
}

func TestVDP_RenderSprites_HFlip(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// 2x1 sprite with H-flip at (0,0)
	setupSpriteSAT(vdp, satBase, 0, 128, 2, 1, 0, false, false, true, 0, 1, 128)

	// Tile 1 row 0: all color 1
	vdp.vram[32] = 0x11
	vdp.vram[33] = 0x11
	vdp.vram[34] = 0x11
	vdp.vram[35] = 0x11

	// Tile 2 row 0: all color 2
	vdp.vram[64] = 0x22
	vdp.vram[65] = 0x22
	vdp.vram[66] = 0x22
	vdp.vram[67] = 0x22

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	// Without H-flip: col 0 = tile 1, col 1 = tile 2
	// With H-flip: pixels 0-7 should be from tile 2, pixels 8-15 from tile 1
	if sprColor(vdp, 0) != 2 {
		t.Errorf("H-flip pixel 0: expected 2 (tile 2), got %d", sprColor(vdp, 0))
	}
	if sprColor(vdp, 8) != 1 {
		t.Errorf("H-flip pixel 8: expected 1 (tile 1), got %d", sprColor(vdp, 8))
	}
}

func TestVDP_SpriteCollisionFlag(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// Two sprites at the same position, both non-transparent
	setupSpriteSAT(vdp, satBase, 0, 128, 1, 1, 1, false, false, false, 0, 1, 128)
	setupSpriteSAT(vdp, satBase, 1, 128, 1, 1, 0, false, false, false, 0, 2, 128)

	// Tile 1: all color 1
	for row := 0; row < 8; row++ {
		base := 32 + row*4
		vdp.vram[base] = 0x11
		vdp.vram[base+1] = 0x11
		vdp.vram[base+2] = 0x11
		vdp.vram[base+3] = 0x11
	}
	// Tile 2: all color 2
	for row := 0; row < 8; row++ {
		base := 64 + row*4
		vdp.vram[base] = 0x22
		vdp.vram[base+1] = 0x22
		vdp.vram[base+2] = 0x22
		vdp.vram[base+3] = 0x22
	}

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	if !vdp.spriteCollision {
		t.Error("spriteCollision should be set when two sprites overlap")
	}

	// Status read should report bit 5 and then clear it
	status := vdp.ReadControl(0)
	if status&(1<<5) == 0 {
		t.Error("status bit 5 (collision) should be set")
	}
	status = vdp.ReadControl(0)
	if status&(1<<5) != 0 {
		t.Error("status bit 5 should be cleared after read")
	}
}

func TestVDP_SpriteCollision_NoOverlap(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// Two non-overlapping sprites
	setupSpriteSAT(vdp, satBase, 0, 128, 1, 1, 1, false, false, false, 0, 1, 128)
	setupSpriteSAT(vdp, satBase, 1, 128, 1, 1, 0, false, false, false, 0, 2, 128+16)

	// Tile 1: all color 1
	vdp.vram[32] = 0x11
	vdp.vram[33] = 0x11
	vdp.vram[34] = 0x11
	vdp.vram[35] = 0x11
	// Tile 2: all color 2
	vdp.vram[64] = 0x22
	vdp.vram[65] = 0x22
	vdp.vram[66] = 0x22
	vdp.vram[67] = 0x22

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	if vdp.spriteCollision {
		t.Error("spriteCollision should NOT be set for non-overlapping sprites")
	}
}

func TestVDP_SpriteCollision_TransparentNoCollision(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// Two sprites at same position, but second one is transparent (color 0)
	setupSpriteSAT(vdp, satBase, 0, 128, 1, 1, 1, false, false, false, 0, 1, 128)
	setupSpriteSAT(vdp, satBase, 1, 128, 1, 1, 0, false, false, false, 0, 2, 128)

	// Tile 1: all color 1
	vdp.vram[32] = 0x11
	vdp.vram[33] = 0x11
	vdp.vram[34] = 0x11
	vdp.vram[35] = 0x11
	// Tile 2: all transparent (color 0) - already zeros

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	if vdp.spriteCollision {
		t.Error("spriteCollision should NOT be set when overlapping pixel is transparent")
	}
}

func TestVDP_SpriteCollision_PersistsAcrossFrame(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// Two overlapping sprites
	setupSpriteSAT(vdp, satBase, 0, 128, 1, 1, 1, false, false, false, 0, 1, 128)
	setupSpriteSAT(vdp, satBase, 1, 128, 1, 1, 0, false, false, false, 0, 2, 128)

	// Tile 1: all color 1
	for row := 0; row < 8; row++ {
		base := 32 + row*4
		vdp.vram[base] = 0x11
		vdp.vram[base+1] = 0x11
		vdp.vram[base+2] = 0x11
		vdp.vram[base+3] = 0x11
	}
	// Tile 2: all color 2
	for row := 0; row < 8; row++ {
		base := 64 + row*4
		vdp.vram[base] = 0x22
		vdp.vram[base+1] = 0x22
		vdp.vram[base+2] = 0x22
		vdp.vram[base+3] = 0x22
	}

	clear(vdp.lineBufSpr[:])
	vdp.renderSprites(0)

	if !vdp.spriteCollision {
		t.Fatal("spriteCollision should be set after overlap")
	}

	// Simulate new frame starting (line 0) - collision must persist
	vdp.StartScanline(0)
	if !vdp.spriteCollision {
		t.Error("spriteCollision should persist across frame start; only status read should clear it")
	}

	// Status read clears it
	vdp.ReadControl(0)
	if vdp.spriteCollision {
		t.Error("spriteCollision should be cleared after status read")
	}
}

func TestVDP_SpriteOverflowFlag(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81 // H40: max 20 sprites per line
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// Create 21 sprites all on line 0
	for i := 0; i < 21; i++ {
		link := i + 1
		if i == 20 {
			link = 0
		}
		xPos := 128 + i*8
		setupSpriteSAT(vdp, satBase, i, 128, 1, 1, link, false, false, false, 0, 1, xPos)
	}

	// Tile 1: all color 3
	vdp.vram[32] = 0x33
	vdp.vram[33] = 0x33
	vdp.vram[34] = 0x33
	vdp.vram[35] = 0x33

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	if !vdp.spriteOverflow {
		t.Error("spriteOverflow should be set when more than 20 sprites on line (H40)")
	}

	// Status read should report bit 6 and then clear it
	status := vdp.ReadControl(0)
	if status&(1<<6) == 0 {
		t.Error("status bit 6 (overflow) should be set")
	}
	status = vdp.ReadControl(0)
	if status&(1<<6) != 0 {
		t.Error("status bit 6 should be cleared after read")
	}
}

func TestVDP_SpriteOverflow_AtLimit(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81 // H40: max 20 sprites per line
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// Exactly 20 sprites on line 0 (at the limit, not over)
	for i := 0; i < 20; i++ {
		link := i + 1
		if i == 19 {
			link = 0
		}
		xPos := 128 + i*8
		setupSpriteSAT(vdp, satBase, i, 128, 1, 1, link, false, false, false, 0, 1, xPos)
	}

	vdp.vram[32] = 0x33
	vdp.vram[33] = 0x33
	vdp.vram[34] = 0x33
	vdp.vram[35] = 0x33

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	if vdp.spriteOverflow {
		t.Error("spriteOverflow should NOT be set at exactly 20 sprites (H40 limit)")
	}
}

func TestVDP_SpriteOverflow_H32(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x00 // H32: max 16 sprites per line
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// Create 17 sprites all on line 0
	for i := 0; i < 17; i++ {
		link := i + 1
		if i == 16 {
			link = 0
		}
		xPos := 128 + i*8
		setupSpriteSAT(vdp, satBase, i, 128, 1, 1, link, false, false, false, 0, 1, xPos)
	}

	vdp.vram[32] = 0x33
	vdp.vram[33] = 0x33
	vdp.vram[34] = 0x33
	vdp.vram[35] = 0x33

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	if !vdp.spriteOverflow {
		t.Error("spriteOverflow should be set when more than 16 sprites on line (H32)")
	}
}

func TestVDP_SpriteX0Mask_MultipleZeroX(t *testing.T) {
	// Two sprites with xRaw=0 followed by a visible sprite.
	// Since no previous sprite had non-zero X, masking should NOT trigger
	// and the third sprite should render.
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81 // H40
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// Sprite 0: xRaw=0, on line 0
	setupSpriteSAT(vdp, satBase, 0, 128, 1, 1, 1, false, false, false, 0, 1, 0)
	// Sprite 1: xRaw=0, on line 0
	setupSpriteSAT(vdp, satBase, 1, 128, 1, 1, 2, false, false, false, 0, 1, 0)
	// Sprite 2: xRaw=160 (visible), on line 0
	setupSpriteSAT(vdp, satBase, 2, 128, 1, 1, 0, false, false, false, 0, 2, 160)

	// Tile 2: all color 5
	for row := 0; row < 8; row++ {
		base := 64 + row*4
		vdp.vram[base] = 0x55
		vdp.vram[base+1] = 0x55
		vdp.vram[base+2] = 0x55
		vdp.vram[base+3] = 0x55
	}

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	// Sprite 2 at screen X=32 (160-128) should have rendered
	if sprColor(vdp, 32) == 0 {
		t.Error("sprite at X=160 should render; multiple xRaw=0 sprites should not trigger masking")
	}
}

func TestVDP_SpriteX0Mask_AfterNonZero(t *testing.T) {
	// A sprite with non-zero X, then a sprite with xRaw=0.
	// Masking should trigger and prevent any further sprites.
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81 // H40
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// Sprite 0: xRaw=160 (non-zero), on line 0
	setupSpriteSAT(vdp, satBase, 0, 128, 1, 1, 1, false, false, false, 0, 1, 160)
	// Sprite 1: xRaw=0 (mask trigger), on line 0
	setupSpriteSAT(vdp, satBase, 1, 128, 1, 1, 2, false, false, false, 0, 1, 0)
	// Sprite 2: xRaw=200 (should be masked), on line 0
	setupSpriteSAT(vdp, satBase, 2, 128, 1, 1, 0, false, false, false, 0, 2, 200)

	// Tile 2: all color 3
	for row := 0; row < 8; row++ {
		base := 64 + row*4
		vdp.vram[base] = 0x33
		vdp.vram[base+1] = 0x33
		vdp.vram[base+2] = 0x33
		vdp.vram[base+3] = 0x33
	}

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	// Sprite 2 at screen X=72 (200-128) should NOT have rendered
	if sprColor(vdp, 72) != 0 {
		t.Error("sprite at X=200 should be masked after xRaw=0 following a non-zero-X sprite")
	}
}

func TestVDP_SpriteOffScreenPixelsCountTowardLimit(t *testing.T) {
	// In H32 mode, pixel limit is 256. Place a 4-cell-wide sprite (32px)
	// mostly off the left edge so most pixels are off-screen. Those off-screen
	// pixels should still count toward the per-line pixel limit.
	vdp := makeTestVDP()
	vdp.regs[12] = 0x00 // H32: 256px wide, 256 pixel limit
	vdp.regs[5] = 0x40
	satBase := uint16(0x8000)

	// Create sprites that together exceed 256 pixels only if off-screen pixels count.
	// Sprite 0: xRaw=1 (screenX=-127), 4 cells wide = 32px, only 1 visible pixel
	// But all 32 pixels should count toward the limit.
	// We need 8 such sprites (8*32=256) to exhaust the limit,
	// then sprite 8 should not render.
	for i := 0; i < 8; i++ {
		link := i + 1
		setupSpriteSAT(vdp, satBase, i, 128, 4, 1, link, false, false, false, 0, 1, 1)
	}
	// Sprite 8: fully visible at xRaw=160 (screenX=32)
	setupSpriteSAT(vdp, satBase, 8, 128, 1, 1, 0, false, false, false, 0, 2, 160)

	// Tile 1: all color 1
	for row := 0; row < 8; row++ {
		base := 32 + row*4
		vdp.vram[base] = 0x11
		vdp.vram[base+1] = 0x11
		vdp.vram[base+2] = 0x11
		vdp.vram[base+3] = 0x11
	}
	// Tile 2: all color 2
	for row := 0; row < 8; row++ {
		base := 64 + row*4
		vdp.vram[base] = 0x22
		vdp.vram[base+1] = 0x22
		vdp.vram[base+2] = 0x22
		vdp.vram[base+3] = 0x22
	}

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	// Sprite 8 at screenX=32 should NOT render because the pixel limit
	// was already exhausted by the 8 off-screen sprites (8*32=256).
	if sprColor(vdp, 32) != 0 {
		t.Error("sprite should not render; off-screen pixels should count toward per-line pixel limit")
	}
}

func TestVDP_RenderSprites_H40SATAlignment(t *testing.T) {
	// In H40 mode, SAT base address must be $400 aligned (bit 0 of reg[5] ignored).
	// reg[5]=0x41 should produce the same SAT base as reg[5]=0x40 in H40 mode.
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81 // H40
	vdp.regs[5] = 0x41  // bit 0 set - should be masked in H40

	// Effective SAT base should be (0x41 & 0x7E) << 9 = 0x40 << 9 = 0x8000
	satBase := uint16(0x8000)

	setupSpriteSAT(vdp, satBase, 0, 128, 1, 1, 0, false, false, false, 0, 1, 128)

	// Tile 1: all color 3
	for row := 0; row < 8; row++ {
		base := 32 + row*4
		vdp.vram[base] = 0x33
		vdp.vram[base+1] = 0x33
		vdp.vram[base+2] = 0x33
		vdp.vram[base+3] = 0x33
	}

	clear(vdp.lineBufSpr[:])

	vdp.renderSprites(0)

	// Should find the sprite at $8000, not at $8200 (the misaligned address)
	if sprColor(vdp, 0) != 3 {
		t.Errorf("H40 SAT alignment: expected colorIndex 3, got %d", sprColor(vdp, 0))
	}
}

// TestVDP_RenderSprites_YWidth checks that bit 9 of the sprite Y word is
// ignored except in interlace 2, where Y is 10 bits. Bits 10-15 are always
// ignored.
func TestVDP_RenderSprites_YWidth(t *testing.T) {
	tests := []struct {
		name  string
		reg12 uint8
		yRaw  int
		drawn bool
	}{
		{"non-interlace bit 9 clear", 0x81, 0x080, true},
		{"non-interlace bit 9 set", 0x81, 0x280, true},
		{"non-interlace bits 15-9 set", 0x81, 0xFE80, true},
		{"non-interlace bit 8 set", 0x81, 0x180, false},
		{"interlace 1 bit 9 set", 0x83, 0x280, true},
		{"interlace 2 bit 9 clear", 0x87, 0x100, true},
		{"interlace 2 bit 9 set", 0x87, 0x300, false},
		{"interlace 2 bits 15-10 set", 0x87, 0xFD00, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			vdp := makeTestVDP()
			vdp.regs[12] = tc.reg12
			vdp.regs[5] = 0x40 // SAT at 0x8000
			setupSpriteSAT(vdp, 0x8000, 0, tc.yRaw, 1, 1, 0, false, false, false, 0, 1, 128)

			// Tile 1 is all color 3 for both the 32 and 64 byte tile size.
			for i := 32; i < 128; i++ {
				vdp.vram[i] = 0x33
			}

			vdp.renderSprites(0)

			if drawn := sprColor(vdp, 0) == 3; drawn != tc.drawn {
				t.Errorf("Y word $%04X: drawn = %v, want %v", tc.yRaw, drawn, tc.drawn)
			}
		})
	}
}

// TestVDP_RenderSprites_ScreenEdges checks sprites cut by the left and right
// edges at a position that is not a multiple of 8, in both H modes.
func TestVDP_RenderSprites_ScreenEdges(t *testing.T) {
	for _, tc := range []struct {
		reg12 uint8
		width int
	}{{0x00, 256}, {0x81, 320}} {
		vdp := makeTestVDP()
		vdp.regs[12] = tc.reg12
		vdp.regs[5] = 0x40
		// Two cells wide, starting 11 pixels left of the screen and 5
		// pixels before the right edge.
		setupSpriteSAT(vdp, 0x8000, 0, 128, 2, 1, 1, false, false, false, 0, 1, 128-11)
		setupSpriteSAT(vdp, 0x8000, 1, 128, 2, 1, 0, false, false, true, 0, 1, 128+tc.width-5)
		// Tile 1 row 0 is colors 1-8, tile 2 row 0 is colors 9-15 and 1.
		copy(vdp.vram[32:], []uint8{0x12, 0x34, 0x56, 0x78})
		copy(vdp.vram[64:], []uint8{0x9A, 0xBC, 0xDE, 0xF1})

		vdp.renderSprites(0)

		want := make([]uint8, tc.width)
		copy(want, []uint8{12, 13, 14, 15, 1})
		copy(want[tc.width-5:], []uint8{1, 15, 14, 13, 12}) // H flipped
		for x := range want {
			if got := sprColor(vdp, x); got != want[x] {
				t.Errorf("width %d x=%d: color %d, want %d", tc.width, x, got, want[x])
			}
		}
	}
}

// TestVDP_RenderSprites_PixelLimitCutsSprite checks that the sprite that
// crosses the pixel limit is drawn up to the limit, from its left edge, and
// that no sprite after it is drawn.
func TestVDP_RenderSprites_PixelLimitCutsSprite(t *testing.T) {
	for _, hFlip := range []bool{false, true} {
		vdp := makeTestVDP()
		vdp.regs[12] = 0x81 // 320 pixels
		vdp.regs[5] = 0x40
		for i := uint16(32); i < 64; i++ {
			vdp.vram[i] = 0x11
		}
		// 9 sprites of 32 pixels and one of 24 leave 8 pixels.
		for i := 0; i < 9; i++ {
			setupSpriteSAT(vdp, 0x8000, i, 128, 4, 1, i+1, false, false, false, 0, 0, 128)
		}
		setupSpriteSAT(vdp, 0x8000, 9, 128, 3, 1, 10, false, false, false, 0, 0, 128)
		// Tiles 4-7 are colors 4-7.
		for tile := 4; tile < 8; tile++ {
			setSolidTile(vdp, tile, uint8(tile))
		}
		setupSpriteSAT(vdp, 0x8000, 10, 128, 4, 1, 11, false, false, hFlip, 0, 4, 128+100)
		setupSpriteSAT(vdp, 0x8000, 11, 128, 1, 1, 0, false, false, false, 0, 4, 128+200)

		vdp.renderSprites(0)

		first := uint8(4)
		if hFlip {
			first = 7
		}
		for x := 100; x < 132; x++ {
			want := uint8(0)
			if x < 108 {
				want = first
			}
			if got := sprColor(vdp, x); got != want {
				t.Errorf("hFlip %v x=%d: color %d, want %d", hFlip, x, got, want)
			}
		}
		if got := sprColor(vdp, 200); got != 0 {
			t.Errorf("hFlip %v: sprite after the limit drawn with color %d", hFlip, got)
		}
	}
}
