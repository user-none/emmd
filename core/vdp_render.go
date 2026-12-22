// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// cramColor converts a CRAM color index (0-63) to R, G, B values.
// CRAM stores big-endian words. Format: 0000BBB0 GGG0RRR0
// High byte cram[i*2]: Blue in bits 3:1
// Low byte cram[i*2+1]: Green in bits 7:5, Red in bits 3:1
func (v *VDP) cramColor(index uint8) (r, g, b uint8) {
	idx := int(index&0x3F) * 2
	hi := v.cram[idx]
	lo := v.cram[idx+1]

	blue := (hi >> 1) & 0x07
	green := (lo >> 5) & 0x07
	red := (lo >> 1) & 0x07

	r = (red << 5) | (red << 2) | (red >> 1)
	g = (green << 5) | (green << 2) | (green >> 1)
	b = (blue << 5) | (blue << 2) | (blue >> 1)
	return
}

// cramColorShadow returns half-brightness color values.
func (v *VDP) cramColorShadow(index uint8) (r, g, b uint8) {
	nr, ng, nb := v.cramColor(index)
	return nr >> 1, ng >> 1, nb >> 1
}

// cramColorHighlight returns 1.5x brightness color values (clamped to 255).
func (v *VDP) cramColorHighlight(index uint8) (r, g, b uint8) {
	nr, ng, nb := v.cramColor(index)
	ri := uint16(nr) + 128
	gi := uint16(ng) + 128
	bi := uint16(nb) + 128
	if ri > 255 {
		ri = 255
	}
	if gi > 255 {
		gi = 255
	}
	if bi > 255 {
		bi = 255
	}
	return uint8(ri), uint8(gi), uint8(bi)
}

// fillBackdrop fills a scanline in the framebuffer with the backdrop color.
func (v *VDP) fillBackdrop(line int) {
	pal, idx := v.backdropColor()
	r, g, b := v.cramColor(pal*16 + idx)

	pix := v.framebuffer.Pix
	stride := v.framebuffer.Stride
	offset := line * stride

	for x := 0; x < ScreenWidth; x++ {
		p := offset + x*4
		pix[p] = r
		pix[p+1] = g
		pix[p+2] = b
		pix[p+3] = 0xFF
	}
}

// fillH32Backdrop fills remaining pixels beyond the active width with backdrop color.
func (v *VDP) fillH32Backdrop(line int) {
	width := v.activeWidth()
	if width >= ScreenWidth {
		return
	}

	pal, idx := v.backdropColor()
	pix := v.framebuffer.Pix
	stride := v.framebuffer.Stride
	offset := line * stride

	if v.shadowHighlightMode() {
		br, bg, bb := v.cramColorShadow(pal*16 + idx)
		for x := width; x < ScreenWidth; x++ {
			p := offset + x*4
			pix[p] = br
			pix[p+1] = bg
			pix[p+2] = bb
			pix[p+3] = 0xFF
		}
	} else {
		br, bg, bb := v.cramColor(pal*16 + idx)
		for x := width; x < ScreenWidth; x++ {
			p := offset + x*4
			pix[p] = br
			pix[p+1] = bg
			pix[p+2] = bb
			pix[p+3] = 0xFF
		}
	}
}

// stretchScanline stretches srcWidth pixels to fill ScreenWidth in the framebuffer.
// Works right-to-left so source pixels are not overwritten before being read.
func (v *VDP) stretchScanline(line, srcWidth int) {
	pix := v.framebuffer.Pix
	stride := v.framebuffer.Stride
	offset := line * stride

	for dx := ScreenWidth - 1; dx >= 0; dx-- {
		sx := dx * srcWidth / ScreenWidth
		sp := offset + sx*4
		dp := offset + dx*4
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

// writeLineColors converts lineBufOut in [startX, endX) to RGBA with the
// current CRAM and writes it to the framebuffer.
func (v *VDP) writeLineColors(fbLine, startX, endX int) {
	pix := v.framebuffer.Pix[fbLine*v.framebuffer.Stride:]
	for x := startX; x < endX; x++ {
		pixel := v.lineBufOut[x]
		var r, g, b uint8
		switch pixel & levelMask {
		case levelShadow:
			r, g, b = v.cramColorShadow(pixel)
		case levelHighlight:
			r, g, b = v.cramColorHighlight(pixel)
		default:
			r, g, b = v.cramColor(pixel)
		}
		p := x * 4
		pix[p] = r
		pix[p+1] = g
		pix[p+2] = b
		pix[p+3] = 0xFF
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

	if len(v.cramChanges) == 0 {
		v.writeLineColors(fbLine, 0, width)
		v.fillH32Backdrop(fbLine)
	} else {
		savedCRAM := v.cram
		v.cram = v.cramSnapshot
		startX := 0
		for _, c := range v.cramChanges {
			if endX := min(c.pixelX, width); endX > startX {
				v.writeLineColors(fbLine, startX, endX)
				startX = endX
			}
			v.cram[c.addr] = c.hi
			v.cram[c.addr+1] = c.lo
		}
		v.writeLineColors(fbLine, startX, width)
		v.fillH32Backdrop(fbLine)
		v.cram = savedCRAM
	}

	if width < ScreenWidth {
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
