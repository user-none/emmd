// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// renderSprites renders all sprites that intersect the given scanline into lineBufSpr.
// Sprites are traversed in link-list order from the SAT (Sprite Attribute Table).
func (v *VDP) renderSprites(line int) {
	satMask := uint8(0x7F)
	if v.h40Mode() {
		satMask = 0x7E // H40: $400 aligned, bit 0 ignored
	}
	satBase := uint16(v.regs[5]&satMask) << 9

	h40 := v.h40Mode()
	width := v.activeWidth()
	tileRows := v.tileRows()
	// Power-of-2 mask and shift for tile row divmod
	tileRowMask := tileRows - 1 // 7 or 15
	tileRowShift := uint(3)     // log2(8) = 3
	if tileRows == 16 {
		tileRowShift = 4 // log2(16) = 4
	}

	// Y is 9 bits with the display from $080. In interlace 2 it counts frame
	// rows: 10 bits with the display from $100.
	yMask, yOffset := 0x01FF, 128
	double := v.interlaceDoubleRes()
	if double {
		yMask, yOffset = 0x03FF, 256
	}
	row := v.frameRow(line, double)

	// Per-line limits
	var maxSprites, maxCells, maxTotal int
	if h40 {
		maxSprites = 20
		maxCells = 40 // 320 pixels
		maxTotal = 80
	} else {
		maxSprites = 16
		maxCells = 32 // 256 pixels
		maxTotal = 64
	}

	spritesOnLine := 0
	cellsOnLine := 0
	spriteIndex := 0

	// An X=0 sprite masks the sprites after it when a sprite with another X
	// is before it on the line, or when the line before used all of its
	// sprite pixels. The first line has no line before it.
	canMask := v.spriteDotLimit && line > 0
	masked := false
	v.spriteDotLimit = false

	for i := 0; i < maxTotal; i++ {
		// SAT entry: 8 bytes per sprite
		entryAddr := (satBase + uint16(spriteIndex)*8) & 0xFFFF

		// Byte 0-1: Y position
		yRaw := int(uint16(v.vram[entryAddr])<<8|uint16(v.vram[(entryAddr+1)&0xFFFF])) & yMask
		yPos := yRaw - yOffset

		// Byte 2: size and link
		sizeLink := v.vram[(entryAddr+2)&0xFFFF]
		hSizeCells := int((sizeLink>>2)&0x03) + 1 // 1-4 cells wide
		vSizeCells := int(sizeLink&0x03) + 1      // 1-4 cells tall

		// Byte 3: link to next sprite
		link := v.vram[(entryAddr+3)&0xFFFF] & 0x7F

		spriteHeight := vSizeCells * tileRows

		// Check if this sprite intersects the current scanline
		if row >= yPos && row < yPos+spriteHeight {
			spritesOnLine++
			if spritesOnLine > maxSprites {
				v.spriteOverflow = true
				break
			}

			// Byte 4-5: attributes (priority, palette, flip, tile index)
			attrHi := v.vram[(entryAddr+4)&0xFFFF]
			attrLo := v.vram[(entryAddr+5)&0xFFFF]
			attr := uint16(attrHi)<<8 | uint16(attrLo)

			// Byte 6-7: X position (9 bits)
			xRaw := int(uint16(v.vram[(entryAddr+6)&0xFFFF])<<8|uint16(v.vram[(entryAddr+7)&0xFFFF])) & 0x01FF

			if xRaw != 0 {
				canMask = true
			} else if canMask {
				masked = true
			}

			// Row of the sprite on this line, then its cell row and tile
			// row. V flip mirrors the whole sprite, so it is applied here
			// and removed from the cell's entry.
			spriteRow := row - yPos
			if attr&entryVFlip != 0 {
				spriteRow = spriteHeight - 1 - spriteRow
			}
			cellRow := spriteRow >> tileRowShift
			tileRow := spriteRow & tileRowMask
			cellAttr := attr &^ (entryVFlip | entryTileMask)

			// The pixel limit is a whole number of cells. Cells off screen
			// and masked sprites count toward it.
			visibleCells := min(hSizeCells, maxCells-cellsOnLine)
			if masked {
				visibleCells = 0
			}
			for cell := 0; cell < visibleCells; cell++ {
				// Tiles are in column order; H flip mirrors the columns.
				cellCol := cell
				if attr&entryHFlip != 0 {
					cellCol = hSizeCells - 1 - cell
				}
				tile := attr + uint16(cellCol*vSizeCells+cellRow)
				v.drawSpriteCell(v.cellPixels(cellAttr|tile&entryTileMask, tileRow), xRaw-128+cell*8, width)
			}
			cellsOnLine += hSizeCells
			v.spriteDotLimit = cellsOnLine >= maxCells
			if cellsOnLine > maxCells {
				break
			}
		}

		// Follow the link. 0 or a number past the last sprite ends the list.
		if link == 0 || int(link) >= maxTotal {
			break
		}
		spriteIndex = int(link)
	}
}

// drawSpriteCell draws one row of a sprite cell (see cellPixels) into
// lineBufSpr with its left edge at x. A pixel already drawn by an earlier
// sprite is kept, and the overlap sets the collision flag.
func (v *VDP) drawSpriteCell(pixels uint64, x, width int) {
	if pixels&0x0F0F0F0F0F0F0F0F == 0 {
		return // Transparent
	}
	for ; pixels != 0; pixels <<= 8 {
		pixel := uint8(pixels >> 56)
		if pixel&pixelColorMask != 0 && x >= 0 && x < width {
			if v.lineBufSpr[x] != 0 {
				v.spriteCollision = true
			} else {
				v.lineBufSpr[x] = pixel
			}
		}
		x++
	}
}
