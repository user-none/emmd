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
	v.colors[index|levelHighlight] = packRGBA(min(r+128, 255), min(g+128, 255), min(b+128, 255))
}

// updateColors recomputes the output colors of all CRAM entries.
func (v *VDP) updateColors() {
	for i := 0; i < len(v.cram); i += 2 {
		v.updateColor(uint8(i/2), v.cram[i], v.cram[i+1])
	}
}

// packRGBA returns an opaque pixel whose little-endian bytes are R, G, B, A.
func packRGBA(r, g, b uint32) uint32 {
	return r | g<<8 | b<<16 | 0xFF<<24
}

// framebufferPixels returns the bytes of the pixels [startX, endX) of a
// framebuffer line.
func (v *VDP) framebufferPixels(fbLine, startX, endX int) []byte {
	offset := fbLine * framebufferStride
	return v.framebuffer[offset+startX*4 : offset+endX*4]
}

// fillLine fills the pixels [startX, endX) of a framebuffer line.
func (v *VDP) fillLine(fbLine, startX, endX int, color uint32) {
	pix := v.framebufferPixels(fbLine, startX, endX)
	for ; len(pix) >= 4; pix = pix[4:] {
		binary.LittleEndian.PutUint32(pix, color)
	}
}

// fillBackdrop fills a framebuffer line with the backdrop color.
func (v *VDP) fillBackdrop(fbLine int) {
	v.fillLine(fbLine, 0, ScreenWidth, v.colors[v.regs[7]&pixelIndexMask])
}

// fillH32Backdrop fills remaining pixels beyond the active width with backdrop color.
func (v *VDP) fillH32Backdrop(fbLine int) {
	level := uint8(levelNormal)
	if v.shadowHighlightMode() {
		level = levelShadow
	}
	v.fillLine(fbLine, v.activeWidth(), ScreenWidth, v.colors[v.regs[7]&pixelIndexMask|level])
}

// stretchScanline stretches srcWidth pixels to fill ScreenWidth in the framebuffer.
// Works right-to-left so source pixels are not overwritten before being read.
func (v *VDP) stretchScanline(line, srcWidth int) {
	pix := v.framebufferPixels(line, 0, ScreenWidth)
	for dx := ScreenWidth - 1; dx >= 0; dx-- {
		sx := dx * srcWidth / ScreenWidth
		sp := sx * 4
		dp := dx * 4
		pix[dp] = pix[sp]
		pix[dp+1] = pix[sp+1]
		pix[dp+2] = pix[sp+2]
		pix[dp+3] = pix[sp+3]
	}
}

// Line buffer pixel format: a CRAM index (palette in bits 5:4, color in bits
// 3:0) and flags. Color 0 is transparent in every palette.
const (
	pixelColorMask   = 0x0F
	pixelPaletteMask = 0x30
	pixelIndexMask   = 0x3F
	pixelPriority    = 0x40 // Priority bit of the cell or sprite
)

// Low-priority sprite pixels of palette 3 with color 14 or 15 are operators in
// shadow/highlight mode.
const (
	spriteHighlight = 0x3E
	spriteShadow    = 0x3F
)

// Composited pixel format: a CRAM index (bits 5:0) and a brightness level.
const (
	levelMask      = 0xC0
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
// In shadow/highlight mode every pixel starts in shadow and high-priority
// layers are normal. Low-priority palette 3 sprite pixels are normal, except
// colors 14 (highlight) and 15 (shadow), which are not displayed and set the
// level of the pixel below them.
func (v *VDP) compositeLine(width int) {
	sh := v.shadowHighlightMode()
	backdrop := v.regs[7] & pixelIndexMask
	base := uint8(levelNormal)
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

		// The highest plane pixel and its level
		if aOpaque && (a&pixelPriority != 0 || !bOpaque || b&pixelPriority == 0) {
			index = a
		} else if bOpaque {
			index = b
		}
		if index&pixelPriority != 0 {
			level = levelNormal
		}

		// A sprite pixel is 0 when transparent. It is below a high-priority
		// plane pixel unless it is high priority itself.
		if spr := sprites[x]; spr != 0 && (spr|^index)&pixelPriority != 0 {
			switch {
			case sh && spr == spriteHighlight:
				level = levelHighlight
			case sh && spr == spriteShadow:
				// The plane pixel stays, already in shadow.
			default:
				index = spr
				if spr&pixelPriority != 0 || spr&pixelPaletteMask == pixelPaletteMask {
					level = levelNormal
				}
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

// writeLineColors writes lineBufOut in [startX, endX) to the framebuffer with
// the current output colors.
func (v *VDP) writeLineColors(fbLine, startX, endX int) {
	pix := v.framebufferPixels(fbLine, startX, endX)
	for _, pixel := range v.lineBufOut[startX:endX] {
		binary.LittleEndian.PutUint32(pix, v.colors[pixel])
		pix = pix[4:]
	}
}

// renderDisplayLine renders a line with the display enabled: planes, window
// and sprites into the line buffers, one composite pass, then the color
// conversion. CRAM writes made during the line split only the color
// conversion.
func (v *VDP) renderDisplayLine(line, fbLine int) {
	width := v.activeWidth()

	clear(v.lineBufSpr[:width])
	v.renderSprites(line)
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
			v.writeLineColors(fbLine, startX, endX)
			startX = endX
		}
		v.updateColor(c.addr>>1, c.hi, c.lo)
	}
	v.writeLineColors(fbLine, startX, width)

	if width < ScreenWidth {
		v.fillH32Backdrop(fbLine)
		v.stretchScanline(fbLine, width)
	}
}

// RenderScanline renders a single scanline into the framebuffer.
func (v *VDP) RenderScanline(line int) {
	// Compute framebuffer row
	fbLine := line
	if v.interlaceDoubleRes() {
		fbLine = line*2 + boolToInt(v.oddField)
	}

	if fbLine < 0 || fbLine >= MaxScreenHeight {
		return
	}

	// If display is disabled, fill with backdrop and return
	if !v.displayEnabled() {
		v.fillBackdrop(fbLine)
		return
	}

	v.renderDisplayLine(line, fbLine)
}
