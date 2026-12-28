// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "testing"

// --- Tile decoding tests ---

// tilePixel returns the color of pixel (x, y) of tile 0 with the given flips.
func tilePixel(vdp *VDP, x, y int, hFlip, vFlip bool) uint8 {
	var entry uint16
	if hFlip {
		entry |= entryHFlip
	}
	if vFlip {
		entry |= entryVFlip
	}
	return uint8(vdp.cellPixels(entry, y)>>(56-8*x)) & pixelColorMask
}

func TestVDP_TilePixel_Basic(t *testing.T) {
	vdp := makeTestVDP()

	// Tile at address 0: 8x8 pixels, 4bpp
	// Row 0: bytes [0..3] -> 8 pixels
	// Byte 0: high nibble = pixel 0, low nibble = pixel 1
	vdp.vram[0] = 0x12 // pixel(0,0)=1, pixel(1,0)=2
	vdp.vram[1] = 0x34 // pixel(2,0)=3, pixel(3,0)=4
	vdp.vram[2] = 0x56 // pixel(4,0)=5, pixel(5,0)=6
	vdp.vram[3] = 0x78 // pixel(6,0)=7, pixel(7,0)=8

	for px := 0; px < 8; px++ {
		got := tilePixel(vdp, px, 0, false, false)
		want := uint8(px + 1)
		if got != want {
			t.Errorf("pixel(%d,0): expected %d, got %d", px, want, got)
		}
	}
}

func TestVDP_TilePixel_Row1(t *testing.T) {
	vdp := makeTestVDP()
	// Row 1 starts at byte 4
	vdp.vram[4] = 0xAB // pixel(0,1)=0xA, pixel(1,1)=0xB
	got0 := tilePixel(vdp, 0, 1, false, false)
	got1 := tilePixel(vdp, 1, 1, false, false)
	if got0 != 0x0A {
		t.Errorf("pixel(0,1): expected 0x0A, got 0x%02X", got0)
	}
	if got1 != 0x0B {
		t.Errorf("pixel(1,1): expected 0x0B, got 0x%02X", got1)
	}
}

func TestVDP_TilePixel_HFlip(t *testing.T) {
	vdp := makeTestVDP()
	vdp.vram[0] = 0x12
	vdp.vram[1] = 0x34
	vdp.vram[2] = 0x56
	vdp.vram[3] = 0x78

	// With H-flip, pixel 0 should read from the last pixel position (7->8)
	got := tilePixel(vdp, 0, 0, true, false)
	if got != 8 {
		t.Errorf("H-flip pixel(0,0): expected 8, got %d", got)
	}
	got = tilePixel(vdp, 7, 0, true, false)
	if got != 1 {
		t.Errorf("H-flip pixel(7,0): expected 1, got %d", got)
	}
}

func TestVDP_TilePixel_VFlip(t *testing.T) {
	vdp := makeTestVDP()
	// Row 0 data
	vdp.vram[0] = 0x10 // pixel(0,0) = 1
	// Row 7 data (byte offset 7*4 = 28)
	vdp.vram[28] = 0xF0 // pixel(0,7) = 0xF

	// V-flip: pixel(0,0) should read from row 7
	got := tilePixel(vdp, 0, 0, false, true)
	if got != 0x0F {
		t.Errorf("V-flip pixel(0,0): expected 0x0F, got 0x%02X", got)
	}
}

func TestVDP_TilePixel_HVFlip(t *testing.T) {
	vdp := makeTestVDP()
	// Put a known value at pixel(7,7) = row 7, pixel 7
	// Row 7 = bytes 28-31, pixel 7 = low nibble of byte 31
	vdp.vram[31] = 0x0F // pixel(6,7)=0, pixel(7,7)=0xF

	// With both H and V flip, pixel(0,0) should read pixel(7,7)
	got := tilePixel(vdp, 0, 0, true, true)
	if got != 0x0F {
		t.Errorf("HV-flip pixel(0,0): expected 0x0F, got 0x%02X", got)
	}
}

// TestVDP_CellPixels checks the pixels of a cell row for each flip, tile size
// and tile row against the VRAM nibbles, and that priority and palette are in
// every pixel.
func TestVDP_CellPixels(t *testing.T) {
	const attr = 0xC000 // Priority, palette 2
	for _, reg12 := range []uint8{0x81, 0x87} {
		vdp := makeTestVDP()
		vdp.regs[12] = reg12
		size := vdp.tileSize()
		for _, tile := range []uint16{1, 0x7FF} {
			base := tile * size
			for i := uint16(0); i < size; i++ {
				vdp.vram[base+i] = uint8(i*37 + 11)
			}
			for _, flip := range []uint16{0, entryHFlip, entryVFlip, entryHFlip | entryVFlip} {
				for row := 0; row < vdp.tileRows(); row++ {
					got := vdp.cellPixels(attr|flip|tile, row)
					for x := 0; x < 8; x++ {
						px, py := x, row
						if flip&entryHFlip != 0 {
							px = 7 - x
						}
						if flip&entryVFlip != 0 {
							py = vdp.tileRows() - 1 - row
						}
						color := vdp.vram[int(base)+py*4+px/2] >> (4 * (1 - px%2)) & 0x0F
						want := pixelPriority | 2<<4 | color
						if pixel := uint8(got >> (56 - 8*x)); pixel != want {
							t.Fatalf("reg12 $%02X tile $%03X flip $%04X row %d x %d: $%02X, want $%02X", reg12, tile, flip, row, x, pixel, want)
						}
					}
				}
			}
		}
	}
}

// --- Nametable size tests ---

func TestVDP_NametableSize_32x32(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[16] = 0x00 // H=0, V=0
	h, v := vdp.nametableSize()
	if h != 32 || v != 32 {
		t.Errorf("expected 32x32, got %dx%d", h, v)
	}
}

func TestVDP_NametableSize_64x32(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[16] = 0x01 // H=1, V=0
	h, v := vdp.nametableSize()
	if h != 64 || v != 32 {
		t.Errorf("expected 64x32, got %dx%d", h, v)
	}
}

func TestVDP_NametableSize_128x64(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[16] = 0x13 // H=3, V=1
	h, v := vdp.nametableSize()
	if h != 128 || v != 64 {
		t.Errorf("expected 128x64, got %dx%d", h, v)
	}
}

// --- H-scroll test ---

func TestVDP_HScrollValues_FullScreen(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[11] = 0x00 // full screen scroll
	vdp.regs[13] = 0x00 // hscroll table at 0x0000

	// Write hscroll: Plane A = 8, Plane B = -4 (0xFFFC as signed 10-bit)
	vdp.vram[0] = 0x00
	vdp.vram[1] = 0x08 // Plane A = 8
	vdp.vram[2] = 0xFF
	vdp.vram[3] = 0xFC // Plane B = -4

	hA, hB := vdp.hScrollValues(0)
	if hA != 8 {
		t.Errorf("expected hScrollA=8, got %d", hA)
	}
	if hB != -4 {
		t.Errorf("expected hScrollB=-4, got %d", hB)
	}

	// Same values for any line in full-screen mode
	hA2, hB2 := vdp.hScrollValues(100)
	if hA2 != hA || hB2 != hB {
		t.Errorf("full-screen scroll should be same for all lines, got (%d,%d)", hA2, hB2)
	}
}

func TestVDP_HScrollValues_PerLine(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[11] = 0x03 // per-line
	vdp.regs[13] = 0x00

	// Line 5: offset = 5 * 4 = 20
	vdp.vram[20] = 0x00
	vdp.vram[21] = 0x10 // Plane A = 16
	vdp.vram[22] = 0x00
	vdp.vram[23] = 0x20 // Plane B = 32

	hA, hB := vdp.hScrollValues(5)
	if hA != 16 {
		t.Errorf("expected hScrollA=16, got %d", hA)
	}
	if hB != 32 {
		t.Errorf("expected hScrollB=32, got %d", hB)
	}
}

// Mode 01 repeats the first 8 table entries every 8 lines, and mode 10 uses
// the entry of the first line of each 8 (vdp_reference.md register $0B).
func TestVDP_HScrollValues_LineBits(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[13] = 0x01 // hscroll table at 0x0400

	// The entry of each line holds the line for Plane A, line + 256 for Plane B
	for line := 0; line < 240; line++ {
		addr := 0x0400 + line*4
		vdp.vram[addr+1] = uint8(line)
		vdp.vram[addr+2] = 0x01
		vdp.vram[addr+3] = uint8(line)
	}

	for _, tc := range []struct {
		mode uint8
		mask int
	}{
		{0x01, 0x07},
		{0x02, 0xF8},
	} {
		vdp.regs[11] = tc.mode
		for line := 0; line < 240; line++ {
			want := line & tc.mask
			hA, hB := vdp.hScrollValues(line)
			if hA != want || hB != want+256 {
				t.Errorf("mode %d line %d: got (%d,%d), want (%d,%d)",
					tc.mode, line, hA, hB, want, want+256)
			}
		}
	}
}

func TestVDP_HScrollValues_10BitSignExtension(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[11] = 0x00 // full screen scroll
	vdp.regs[13] = 0x00 // hscroll table at 0x0000

	// 0x0200 = bit 9 set, positive in 16-bit but negative in 10-bit (-512)
	vdp.vram[0] = 0x02
	vdp.vram[1] = 0x00 // Plane A = 0x0200 -> should be -512
	// 0x03FF = all 10 bits set, positive in 16-bit but -1 in 10-bit
	vdp.vram[2] = 0x03
	vdp.vram[3] = 0xFF // Plane B = 0x03FF -> should be -1

	hA, hB := vdp.hScrollValues(0)
	if hA != -512 {
		t.Errorf("expected hScrollA=-512, got %d", hA)
	}
	if hB != -1 {
		t.Errorf("expected hScrollB=-1, got %d", hB)
	}
}

// --- V-scroll test ---

func TestVDP_VScrollValue_FullScreen(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[11] = 0x00 // V-scroll full screen (bit 2=0)

	// VSRAM[0:2] = Plane A, VSRAM[2:4] = Plane B
	vdp.vsram[0] = 0x00
	vdp.vsram[1] = 0x0A // Plane A = 10
	vdp.vsram[2] = 0x00
	vdp.vsram[3] = 0x14 // Plane B = 20

	va := vdp.vScrollValue(0, false)
	vb := vdp.vScrollValue(0, true)
	if va != 10 {
		t.Errorf("expected Plane A vscroll=10, got %d", va)
	}
	if vb != 20 {
		t.Errorf("expected Plane B vscroll=20, got %d", vb)
	}
}

func TestVDP_VScrollValue_Per2Cell(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[11] = 0x04 // V-scroll per-2-cell (bit 2=1)

	// Column 0 (x=0-15): VSRAM[0] for A, VSRAM[2] for B
	vdp.vsram[0] = 0x00
	vdp.vsram[1] = 0x05
	vdp.vsram[2] = 0x00
	vdp.vsram[3] = 0x0A

	// Column 1 (x=16-31): VSRAM[4] for A, VSRAM[6] for B
	vdp.vsram[4] = 0x00
	vdp.vsram[5] = 0x0F
	vdp.vsram[6] = 0x00
	vdp.vsram[7] = 0x14

	vaCol0 := vdp.vScrollValue(0, false)
	vbCol0 := vdp.vScrollValue(0, true)
	if vaCol0 != 5 || vbCol0 != 10 {
		t.Errorf("column 0: expected (5,10), got (%d,%d)", vaCol0, vbCol0)
	}

	vaCol1 := vdp.vScrollValue(16, false)
	vbCol1 := vdp.vScrollValue(16, true)
	if vaCol1 != 15 || vbCol1 != 20 {
		t.Errorf("column 1: expected (15,20), got (%d,%d)", vaCol1, vbCol1)
	}
}

// --- VSRAM mid-scanline change tracking tests ---

func TestVDP_VSRAMChangeTracking_NoChanges(t *testing.T) {
	vdp := makeTestVDP()

	// Full-screen mode
	vdp.regs[11] = 0x00
	vdp.vsram[0] = 0x00
	vdp.vsram[1] = 0x0A // Plane A = 10
	vdp.vsram[2] = 0x00
	vdp.vsram[3] = 0x14 // Plane B = 20

	vdp.BeginScanline(0, 488)

	va := vdp.vScrollValue(0, false)
	vb := vdp.vScrollValue(0, true)
	if va != 10 {
		t.Errorf("full-screen Plane A: expected 10, got %d", va)
	}
	if vb != 20 {
		t.Errorf("full-screen Plane B: expected 20, got %d", vb)
	}

	// Per-2-cell mode
	vdp.regs[11] = 0x04
	vdp.vsram[4] = 0x00
	vdp.vsram[5] = 0x0F

	vdp.BeginScanline(0, 488)

	va2 := vdp.vScrollValue(16, false)
	if va2 != 15 {
		t.Errorf("per-2-cell column 1 Plane A: expected 15, got %d", va2)
	}
}

func TestVDP_VSRAMChangeTracking_FullScreen(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[11] = 0x00 // full-screen V-scroll

	vdp.vsram[0] = 0x00
	vdp.vsram[1] = 0x0A // Plane A = 10

	vdp.BeginScanline(0, 3420)

	check := func(when string, planeB bool, want int) {
		t.Helper()
		for _, x := range []int{0, 200} {
			if got := vdp.vScrollValue(x, planeB); got != want {
				t.Errorf("%s, x=%d, plane B %v: V scroll %d, want %d", when, x, planeB, got, want)
			}
		}
	}

	vdp.WriteControl(0, 0x4000) // VSRAM address 0
	vdp.WriteControl(0, 0x0010)

	// A write during the display applies to the whole line.
	vdp.WriteData(displayEndSystemCycles/2, 30)
	check("write during the display", false, 30)

	// The last write before the display end is the one used.
	vdp.WriteControl(displayEndSystemCycles/2, 0x4000)
	vdp.WriteControl(displayEndSystemCycles/2, 0x0010)
	vdp.WriteData(displayEndSystemCycles-1, 40)
	check("write just before the display end", false, 40)

	// A write from the display end on applies to the next line.
	vdp.WriteControl(displayEndSystemCycles, 0x4000)
	vdp.WriteControl(displayEndSystemCycles, 0x0010)
	vdp.WriteData(displayEndSystemCycles, 50)
	check("write at the display end", false, 40)
	check("write to the other plane", true, 0)

	vdp.BeginScanline(3420, 3420)
	check("next line", false, 50)
}

func TestVDP_VSRAMChangeTracking_Per2Cell(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[11] = 0x04 // per-2-cell V-scroll

	// Column 5 (x=80-95): Plane A at VSRAM addr 20, initial = 10
	vdp.vsram[20] = 0x00
	vdp.vsram[21] = 0x0A

	// Column 10 (x=160-175): Plane A at VSRAM addr 40, initial = 20
	vdp.vsram[40] = 0x00
	vdp.vsram[41] = 0x14

	vdp.BeginScanline(0, 488)

	// Write at pixel 48: change column 5 (addr 20) to 50.
	// This write happens BEFORE column 5 starts rendering (pixel 80).
	vdp.vsram[20] = 0x00
	vdp.vsram[21] = 0x32
	vdp.vsramChanges = append(vdp.vsramChanges, vsramChange{
		pixelX: 48,
		addr:   20,
		hi:     0x00,
		lo:     0x32,
	})

	// Write at pixel 200: change column 10 (addr 40) to 256.
	// This write happens AFTER column 10 starts rendering (pixel 160).
	vdp.vsram[40] = 0x01
	vdp.vsram[41] = 0x00
	vdp.vsramChanges = append(vdp.vsramChanges, vsramChange{
		pixelX: 200,
		addr:   40,
		hi:     0x01,
		lo:     0x00,
	})

	// Column 5: write at pixel 48 <= column start 80 -> change applied -> 50
	va5 := vdp.vScrollValue(80, false)
	if va5 != 50 {
		t.Errorf("column 5 (write before column): expected 50, got %d", va5)
	}

	// Column 10: write at pixel 200 > column start 160 -> not applied -> snapshot 20
	va10 := vdp.vScrollValue(160, false)
	if va10 != 20 {
		t.Errorf("column 10 (write after column): expected 20, got %d", va10)
	}

	// Column 3 (x=48-63, addr 12): unaffected by writes to addrs 20 and 40
	vdp.vsramSnapshot[12] = 0x00
	vdp.vsramSnapshot[13] = 0x07
	va3 := vdp.vScrollValue(48, false)
	if va3 != 7 {
		t.Errorf("column 3 (different addr): expected 7, got %d", va3)
	}
}

// --- Plane line tests ---

// setSolidTile fills tile index with one color.
func setSolidTile(vdp *VDP, tile int, color uint8) {
	size := int(vdp.tileSize())
	for i := tile * size; i < (tile+1)*size; i++ {
		vdp.vram[i] = color<<4 | color
	}
}

// redLevel returns the red channel of a framebuffer pixel. The plane line
// tests use a palette where color n has red level n, so it identifies the
// color shown.
func redLevel(vdp *VDP, x, line int) uint8 {
	return vdp.framebuffer[line*vdp.GetStride()+x*4]
}

func setRedPalette(vdp *VDP) {
	for i := uint8(0); i < 8; i++ {
		setCRAM(vdp, i, uint16(i)<<1)
	}
}

// red returns the framebuffer value of red level n.
func red(n uint8) uint8 {
	return n<<5 | n<<2 | n>>1
}

// TestVDP_PlaneCellAcrossVScrollColumn checks per-2-cell V scroll with an H
// scroll that is not a multiple of 8: a cell that crosses a 16 pixel column
// takes each part from the row of its own column.
func TestVDP_PlaneCellAcrossVScrollColumn(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[1] = 0x44
	vdp.regs[2] = 0x30  // Plane A at $C000
	vdp.regs[4] = 0x07  // Plane B at $E000, all tile 0
	vdp.regs[5] = 0x58  // SAT at $B000, empty
	vdp.regs[11] = 0x04 // per-2-cell V scroll
	vdp.regs[12] = 0x81
	vdp.regs[13] = 0x28 // H scroll table at $A000
	vdp.regs[16] = 0x01 // 64x32
	setRedPalette(vdp)

	// Cell row n of Plane A uses solid tile n+1 (color n+1).
	for row := 0; row < 4; row++ {
		setSolidTile(vdp, row+1, uint8(row+1))
		for c := 0; c < 64; c++ {
			vdp.vram[0xC000+(row*64+c)*2+1] = uint8(row + 1)
		}
	}
	vdp.vram[0xA001] = 3 // Plane A H scroll 3
	// Columns use cell rows 0, 1, 2, 3, 0, ...
	for col := 0; col < 20; col++ {
		vdp.vsram[col*4+1] = uint8(col%4) * 8
	}

	vdp.BeginScanline(0, 3416)
	vdp.RenderScanline(0)

	for x := 0; x < 320; x++ {
		want := red(uint8((x/16)%4 + 1))
		if got := redLevel(vdp, x, 0); got != want {
			t.Fatalf("x=%d: red %d, want %d", x, got, want)
		}
	}
}

// TestVDP_PlaneAWindowBoundary checks that Plane A with a fine H scroll does
// not reach into the window and the window does not reach into Plane A.
func TestVDP_PlaneAWindowBoundary(t *testing.T) {
	tests := []struct {
		name       string
		reg17      uint8
		start, end int // window range
	}{
		{"window on the left", 0x02, 0, 32},
		{"window on the right", 0x82, 32, 320},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			vdp := makeTestVDP()
			vdp.regs[1] = 0x44
			vdp.regs[2] = 0x30 // Plane A at $C000
			vdp.regs[3] = 0x34 // Window at $D000
			vdp.regs[4] = 0x07
			vdp.regs[5] = 0x58
			vdp.regs[12] = 0x81
			vdp.regs[13] = 0x28
			vdp.regs[16] = 0x01
			vdp.regs[17] = tc.reg17
			setRedPalette(vdp)
			setSolidTile(vdp, 1, 1)
			setSolidTile(vdp, 2, 2)
			for c := 0; c < 64; c++ {
				vdp.vram[0xC000+c*2+1] = 1
				vdp.vram[0xD000+c*2+1] = 2
			}
			vdp.vram[0xA001] = 5

			vdp.BeginScanline(0, 3416)
			vdp.RenderScanline(0)

			for x := 0; x < 320; x++ {
				want := red(1)
				if x >= tc.start && x < tc.end {
					want = red(2)
				}
				if got := redLevel(vdp, x, 0); got != want {
					t.Fatalf("x=%d: red %d, want %d", x, got, want)
				}
			}
		})
	}
}
