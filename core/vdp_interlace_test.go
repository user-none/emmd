// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "testing"

// interlace2Color is the color of tile n at pixel row (0-15) in the tests
// below: each row differs from the ones next to it, and each tile from the
// others.
func interlace2Color(tile, row int) uint8 {
	return uint8((tile*4+row)%15 + 1)
}

// makeInterlace2VDP returns an H40 interlace 2 VDP with tiles 1 to 15 drawn
// with interlace2Color and an empty sprite list. Plane A is at $C000, Plane B
// at $E000, the window at $8000, the H scroll table at $A000 and the sprite
// table at $B000. Tables hold tile 1 + cell row % 15 in every cell, for 32
// cells of width and 128 rows in the planes, 64 and 32 in the window.
func makeInterlace2VDP() *VDP {
	vdp := makeTestVDP()
	vdp.regs[1] = 0x44
	vdp.regs[2] = 0x30
	vdp.regs[3] = 0x20
	vdp.regs[4] = 0x07
	vdp.regs[5] = 0x58
	vdp.regs[12] = 0x87
	vdp.regs[13] = 0x28
	vdp.regs[16] = 0x30 // 32x128
	for tile := 1; tile <= 15; tile++ {
		for i := 0; i < 64; i++ {
			vdp.vram[tile*64+i] = interlace2Color(tile, i/4) * 0x11
		}
	}
	for i := 0; i < 128*32; i++ {
		tile := uint8(1 + i/32%15)
		vdp.vram[0xC000+i*2+1] = tile
		vdp.vram[0xE000+i*2+1] = tile
	}
	for i := 0; i < 32*64; i++ {
		vdp.vram[0x8000+i*2+1] = uint8(1 + i/64%15)
	}
	return vdp
}

// interlace2PlaneColor is the color of plane or window row y.
func interlace2PlaneColor(y int) uint8 {
	return interlace2Color(1+y/16%15, y%16)
}

// TestVDP_Interlace2_PlaneRows checks that each field draws its own rows of
// 8x16 cells, with the V scroll counted in frame rows and 11 bits wide.
func TestVDP_Interlace2_PlaneRows(t *testing.T) {
	for _, scroll := range []int{0, 1, 5, 16, 0x3FF, 0x400, 0x7FF} {
		for field := 0; field < 2; field++ {
			vdp := makeInterlace2VDP()
			vdp.oddField = field == 1
			for _, planeB := range []bool{false, true} {
				vdp.vsram[boolToInt(planeB)*2] = uint8(scroll >> 8)
				vdp.vsram[boolToInt(planeB)*2+1] = uint8(scroll)
			}
			for _, line := range []int{0, 1, 7, 8, 100, 223} {
				vdp.renderPlanes(line, 320)
				want := interlace2PlaneColor((line*2 + field + scroll) % 2048)
				if a, b := vdp.lineBufA[100], vdp.lineBufB[100]; a != want || b != want {
					t.Errorf("scroll $%03X field %d line %d: planes A, B = %d, %d, want %d", scroll, field, line, a, b, want)
				}
			}
		}
	}
}

// TestVDP_Interlace2_ColumnScroll checks the V scroll of each 16 pixel column.
func TestVDP_Interlace2_ColumnScroll(t *testing.T) {
	vdp := makeInterlace2VDP()
	vdp.oddField = true
	vdp.regs[11] = 0x04
	for col := 0; col < 20; col++ {
		vdp.vsram[col*4+1] = uint8(col * 3)
	}
	vdp.renderPlanes(20, 320)
	for col := 0; col < 20; col++ {
		if got, want := vdp.lineBufA[col*16+8], interlace2PlaneColor(41+col*3); got != want {
			t.Errorf("column %d: %d, want %d", col, got, want)
		}
	}
}

// TestVDP_Interlace2_Window checks that the window draws its own rows in each
// field, while its V position stays in cells of 8 field lines.
func TestVDP_Interlace2_Window(t *testing.T) {
	for field := 0; field < 2; field++ {
		vdp := makeInterlace2VDP()
		vdp.oddField = field == 1
		vdp.regs[18] = 0x82 // From cell 2 down
		vdp.vsram[1] = 7    // Tells Plane A from the window
		for _, line := range []int{0, 15, 16, 17, 24, 223} {
			vdp.renderPlanes(line, 320)
			y := line*2 + field
			want := interlace2PlaneColor(y)
			if line < 16 {
				want = interlace2PlaneColor(y + 7)
			}
			if got := vdp.lineBufA[100]; got != want {
				t.Errorf("field %d line %d: %d, want %d", field, line, got, want)
			}
		}
	}
}

// TestVDP_Interlace2_HScrollPerLine checks that both fields of a line use the
// same H scroll table entry.
func TestVDP_Interlace2_HScrollPerLine(t *testing.T) {
	for field := 0; field < 2; field++ {
		vdp := makeInterlace2VDP()
		vdp.oddField = field == 1
		vdp.regs[11] = 0x03
		// Column 0 of the plane is transparent, so it shows the scroll.
		for row := 0; row < 128; row++ {
			vdp.vram[0xC000+row*64+1] = 0
		}
		const line = 50
		vdp.vram[0xA000+line*4+1] = 24
		vdp.renderPlanes(line, 320)
		for x := 0; x < 256; x += 8 {
			if got := vdp.lineBufA[x] == 0; got != (x == 24) {
				t.Errorf("field %d x %d: transparent %v", field, x, got)
			}
		}
	}
}

// TestVDP_Interlace2_SpriteRows checks sprite rows in each field: Y is in
// frame rows with the display from $100, and a cell is 16 rows high.
func TestVDP_Interlace2_SpriteRows(t *testing.T) {
	for _, yRaw := range []int{0x0F9, 0x100, 0x101, 0x12F, 0x2BE, 0x2BF} {
		for _, vFlip := range []bool{false, true} {
			for field := 0; field < 2; field++ {
				vdp := makeInterlace2VDP()
				vdp.oddField = field == 1
				// 1x2 cells, tiles 1 and 2
				setupSpriteSAT(vdp, 0xB000, 0, yRaw, 1, 2, 0, false, vFlip, false, 0, 1, 128)
				for line := 0; line < 224; line++ {
					clear(vdp.lineBufSpr[:])
					vdp.renderSprites(line)
					var want uint8
					if row := line*2 + field - (yRaw - 0x100); row >= 0 && row < 32 {
						if vFlip {
							row = 31 - row
						}
						want = interlace2Color(1+row/16, row%16)
					}
					if got := sprColor(vdp, 0); got != want {
						t.Errorf("Y $%03X flip %v field %d line %d: %d, want %d", yRaw, vFlip, field, line, got, want)
					}
				}
			}
		}
	}
}

// TestVDP_Interlace2_Frame checks that two fields make up a whole picture in
// the framebuffer: every frame row shows its own row of the plane.
func TestVDP_Interlace2_Frame(t *testing.T) {
	vdp := makeInterlace2VDP()
	for i := uint8(0); i < 16; i++ {
		setCRAM(vdp, i, uint16(i&7)<<1|uint16(i>>3)<<5)
	}
	for field := 0; field < 2; field++ {
		vdp.oddField = field == 1
		vdp.StartScanline(0)
		for line := 0; line < 224; line++ {
			vdp.RenderScanline(line)
		}
	}
	for y := 0; y < 448; y++ {
		p := y*vdp.GetStride() + 100*4
		r, g, b := outputColor(vdp, interlace2PlaneColor(y))
		if pix := vdp.framebuffer[p:]; pix[0] != r || pix[1] != g || pix[2] != b {
			t.Errorf("row %d: (%d,%d,%d), want (%d,%d,%d)", y, pix[0], pix[1], pix[2], r, g, b)
		}
	}
}
