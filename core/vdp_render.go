// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "encoding/binary"

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// updateColor recomputes the output colors of CRAM entry index (0-63) from
// its two bytes, in the format 0000BBB0 GGG0RRR0.
func (v *VDP) updateColor(index, hi, lo uint8) {
	expand := func(level uint8) uint32 {
		level &= 0x07
		return uint32(level<<5 | level<<2 | level>>1)
	}
	r, g, b := expand(lo>>1), expand(lo>>5), expand(hi>>1)
	index &= pixelIndexMask
	v.colors[index|levelNormal] = packRGBA(r, g, b)
	v.colors[index|levelShadow] = packRGBA(r>>1, g>>1, b>>1)
	v.colors[index|levelHighlight] = packRGBA(r>>1+128, g>>1+128, b>>1+128)
}

// updateColors recomputes the output colors of all CRAM entries.
func (v *VDP) updateColors() {
	for i := 0; i < len(v.cram); i += 2 {
		v.updateColor(uint8(i/2), v.cram[i], v.cram[i+1])
	}
}

// colorBlack is opaque black in the packRGBA format.
const colorBlack = 0xFF << 24

// packRGBA returns an opaque pixel whose little-endian bytes are R, G, B, A.
func packRGBA(r, g, b uint32) uint32 {
	return r | g<<8 | b<<16 | colorBlack
}

// framebufferLine returns the bytes of a framebuffer row.
func (v *VDP) framebufferLine(row int) []byte {
	stride := v.GetStride()
	return v.framebuffer[row*stride : (row+1)*stride]
}

// fillPixels fills pix with one color.
func fillPixels(pix []byte, color uint32) {
	for ; len(pix) >= 4; pix = pix[4:] {
		binary.LittleEndian.PutUint32(pix, color)
	}
}

// startFrame takes the frame's size from the registers. The size is fixed for
// the frame, because a frame cannot change size part way; a change during the
// frame applies to the next one. When the size changes the framebuffer is
// cleared: an interlace 2 field draws every other row, so the other rows
// would keep data laid out for the old size.
func (v *VDP) startFrame() {
	width, height, double := v.activeWidth(), v.ActiveHeight(), v.interlaceDoubleRes()
	if width != v.frameWidth || height != v.frameHeight || double != v.frameDouble {
		fillPixels(v.framebuffer, colorBlack)
	}
	v.frameWidth, v.frameHeight, v.frameDouble = width, height, double
	v.frameMixed = false
}

// finishFrame is called when the last displayed line is done. A frame with a
// displayed line in another mode cannot be shown, so it is output black.
func (v *VDP) finishFrame() {
	if v.frameMixed {
		fillPixels(v.framebuffer, colorBlack)
	}
}

// lineMatchesFrame reports whether the registers select the frame's size.
func (v *VDP) lineMatchesFrame() bool {
	return v.activeWidth() == v.frameWidth && v.ActiveHeight() == v.frameHeight &&
		v.interlaceDoubleRes() == v.frameDouble
}

// frameRow returns the row of the full picture that line shows. In interlace
// 2 (double) a field shows every other row, the odd field the odd ones.
func (v *VDP) frameRow(line int, double bool) int {
	if double {
		return line*2 + boolToInt(v.oddField)
	}
	return line
}

// Line buffer pixel format: a CRAM index (palette in bits 5:4, color in bits
// 3:0) and flags. Color 0 is transparent in every palette.
const (
	pixelColorMask = 0x0F
	pixelIndexMask = 0x3F
	pixelPriority  = 0x40 // Priority bit of the cell or sprite
)

// CRAM indexes of the sprite pixels that are operators in shadow/highlight
// mode: palette 3 colors 14 and 15.
const (
	spriteHighlight = 0x3E
	spriteShadow    = 0x3F
)

// Composited pixel format: a CRAM index (bits 5:0) and a brightness level.
const (
	levelNormal    = 0x00
	levelShadow    = 0x40
	levelHighlight = 0x80
)

// Nametable/sprite attribute entry bit fields.
// Format: P PAL[1:0] VF HF TILE[10:0]
const (
	entryPalShift = 13     // bits 15:13: priority, palette line (shift count)
	entryVFlip    = 0x1000 // bit 12: vertical flip
	entryHFlip    = 0x0800 // bit 11: horizontal flip
	entryTileMask = 0x07FF // bits 10:0: tile index
)

// compositeLine resolves priority between the plane, window and sprite line
// buffers and writes the result to lineBufOut. It does not read CRAM.
//
// Priority order, highest first: high-priority sprite, Plane A/Window and
// Plane B, then low-priority sprite, Plane A/Window and Plane B, then the
// backdrop. Transparent pixels are skipped.
//
// In shadow/highlight mode a pixel is in shadow where the cells of both planes
// are low priority, transparent or not, and a high-priority sprite pixel is
// always normal. Sprite pixels of palette 3 colors 14 and 15 are operators:
// they are not displayed and change the level of the pixel below them. Shadow
// puts it in shadow, highlight raises shadow to normal and normal to highlight.
func (v *VDP) compositeLine(width int) {
	sh := v.shadowHighlightMode()
	backdrop := v.regs[7] & pixelIndexMask
	base := uint8(levelNormal) // Level where both planes are low priority
	if sh {
		base = levelShadow
	}

	planeA, planeB := v.lineBufA[:width], v.lineBufB[:width]
	sprites, out := v.lineBufSpr[:width], v.lineBufOut[:width]
	for x := range out {
		a, b := planeA[x], planeB[x]
		aOpaque := a&pixelColorMask != 0
		bOpaque := b&pixelColorMask != 0
		index, level := backdrop, base
		if (a|b)&pixelPriority != 0 {
			level = levelNormal
		}

		// The highest plane pixel
		if aOpaque && (a&pixelPriority != 0 || !bOpaque || b&pixelPriority == 0) {
			index = a
		} else if bOpaque {
			index = b
		}

		// A sprite pixel is 0 when transparent. It is below a high-priority
		// plane pixel unless it is high priority itself.
		if spr := sprites[x]; spr != 0 && (spr|^index)&pixelPriority != 0 {
			op := spr & pixelIndexMask
			switch {
			case !sh || op < spriteHighlight:
				index = spr
				if spr&pixelPriority != 0 {
					level = levelNormal
				}
			case op == spriteShadow:
				level = levelShadow
			case level == levelShadow:
				level = levelNormal
			default:
				level = levelHighlight
			}
		}
		out[x] = index&pixelIndexMask | level
	}

	if v.leftColumnBlank() {
		for x := range out[:8] {
			out[x] = backdrop | base
		}
	}
}

// writeLineColors writes lineBufOut in [startX, endX) to the framebuffer row
// pix with the current output colors.
func (v *VDP) writeLineColors(pix []byte, startX, endX int) {
	pix = pix[startX*4 : endX*4]
	for _, pixel := range v.lineBufOut[startX:endX] {
		binary.LittleEndian.PutUint32(pix, v.colors[pixel])
		pix = pix[4:]
	}
}

// renderDisplayLine renders a line with the display enabled into the
// framebuffer row pix: planes, window and sprites into the line buffers, one
// composite pass, then the color conversion. CRAM writes made during the line
// split only the color conversion.
func (v *VDP) renderDisplayLine(line int, pix []byte) {
	width := v.activeWidth()

	clear(v.lineBufSpr[:width])
	v.renderSprites(line)

	// A line in another mode has a different width or row layout and is never
	// written to the framebuffer. Its sprites still set the status flags.
	if !v.lineMatchesFrame() {
		v.frameMixed = true
		return
	}

	v.renderPlanes(line, width)
	v.compositeLine(width)

	// Put the colors written during the line back to their values at its
	// start, then apply each write at its pixel. Every write since the
	// snapshot is in cramChanges, so the colors match CRAM again at the end.
	for _, c := range v.cramChanges {
		v.updateColor(c.addr>>1, v.cramSnapshot[c.addr], v.cramSnapshot[c.addr+1])
	}
	startX := 0
	for _, c := range v.cramChanges {
		if endX := min(c.pixelX, width); endX > startX {
			v.writeLineColors(pix, startX, endX)
			startX = endX
		}
		v.updateColor(c.addr>>1, c.hi, c.lo)
	}
	v.writeLineColors(pix, startX, width)
}

// RenderScanline renders a displayed line (0 to the frame's height - 1) into
// the framebuffer.
func (v *VDP) RenderScanline(line int) {
	if line < 0 || line >= v.frameHeight {
		return
	}
	pix := v.framebufferLine(v.frameRow(line, v.frameDouble))

	// Without the display the line is backdrop, whatever the mode.
	if !v.displayEnabled() {
		v.spriteDotLimit = false
		fillPixels(pix, v.colors[v.regs[7]&pixelIndexMask])
		return
	}
	v.renderDisplayLine(line, pix)
}
