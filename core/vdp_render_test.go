// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"strings"
	"testing"
)

// --- CRAM color conversion tests ---

// setCRAM sets a CRAM entry and its output colors.
func setCRAM(vdp *VDP, index uint8, val uint16) {
	vdp.cram[index*2] = uint8(val >> 8)
	vdp.cram[index*2+1] = uint8(val)
	vdp.updateColor(index, uint8(val>>8), uint8(val))
}

// outputColor returns the output color of a composited pixel.
func outputColor(vdp *VDP, pixel uint8) (r, g, b uint8) {
	c := vdp.colors[pixel]
	return uint8(c), uint8(c >> 8), uint8(c >> 16)
}

func TestVDP_CRAMColor_White(t *testing.T) {
	vdp := makeTestVDP()
	// White: BBB=7 (0x0E), GGG=7, RRR=7
	// High byte: 0000_1110 = 0x0E (blue=7 in bits 3:1)
	// Low byte: 1110_1110 = 0xEE (green=7 in bits 7:5, red=7 in bits 3:1)
	setCRAM(vdp, 0, 0x0EEE)
	r, g, b := outputColor(vdp, 0)
	// Each 3-bit component 7 -> (7<<5)|(7<<2)|(7>>1) = 224+28+3 = 255
	if r != 255 || g != 255 || b != 255 {
		t.Errorf("expected white (255,255,255), got (%d,%d,%d)", r, g, b)
	}
}

func TestVDP_CRAMColor_Black(t *testing.T) {
	vdp := makeTestVDP()
	setCRAM(vdp, 0, 0x0000)
	r, g, b := outputColor(vdp, 0)
	if r != 0 || g != 0 || b != 0 {
		t.Errorf("expected black (0,0,0), got (%d,%d,%d)", r, g, b)
	}
}

func TestVDP_CRAMColor_PureRed(t *testing.T) {
	vdp := makeTestVDP()
	// Red only: RRR=7 -> low byte bits 3:1 = 0x0E
	setCRAM(vdp, 0, 0x000E)
	r, g, b := outputColor(vdp, 0)
	if r != 255 || g != 0 || b != 0 {
		t.Errorf("expected pure red (255,0,0), got (%d,%d,%d)", r, g, b)
	}
}

func TestVDP_CRAMColor_PureGreen(t *testing.T) {
	vdp := makeTestVDP()
	// Green only: GGG=7 -> low byte bits 7:5 = 0xE0
	setCRAM(vdp, 0, 0x00E0)
	r, g, b := outputColor(vdp, 0)
	if r != 0 || g != 255 || b != 0 {
		t.Errorf("expected pure green (0,255,0), got (%d,%d,%d)", r, g, b)
	}
}

func TestVDP_CRAMColor_PureBlue(t *testing.T) {
	vdp := makeTestVDP()
	// Blue only: BBB=7 -> high byte bits 3:1 = 0x0E
	setCRAM(vdp, 0, 0x0E00)
	r, g, b := outputColor(vdp, 0)
	if r != 0 || g != 0 || b != 255 {
		t.Errorf("expected pure blue (0,0,255), got (%d,%d,%d)", r, g, b)
	}
}

func TestVDP_CRAMColor_SecondEntry(t *testing.T) {
	vdp := makeTestVDP()
	// Color index 1 -> cram[2], cram[3]
	setCRAM(vdp, 1, 0x0444) // Blue=2 Green=2, Red=2
	r, g, b := outputColor(vdp, 1)
	// 2 -> (2<<5)|(2<<2)|(2>>1) = 64+8+1 = 73
	if r != 73 || g != 73 || b != 73 {
		t.Errorf("expected (73,73,73), got (%d,%d,%d)", r, g, b)
	}
}

func TestVDP_RenderScanline_Backdrop(t *testing.T) {
	vdp := makeTestVDP()
	// Set backdrop to palette 0, color 1
	vdp.regs[7] = 0x01
	// Set CRAM color 1 to pure red
	setCRAM(vdp, 1, 0x000E)

	// H40 mode for full 320px width
	vdp.regs[12] = 0x81

	vdp.RenderScanline(0) // Display off

	pix := vdp.framebuffer
	// Check first pixel
	if pix[0] != 255 || pix[1] != 0 || pix[2] != 0 || pix[3] != 0xFF {
		t.Errorf("expected red pixel at (0,0), got (%d,%d,%d,%d)", pix[0], pix[1], pix[2], pix[3])
	}
	// Check last active pixel (319)
	p := 319 * 4
	if pix[p] != 255 || pix[p+1] != 0 || pix[p+2] != 0 {
		t.Errorf("expected red at pixel 319, got (%d,%d,%d)", pix[p], pix[p+1], pix[p+2])
	}
}

func TestVDP_RenderScanline_DisplayDisabled(t *testing.T) {
	vdp := makeTestVDP()
	// Display disabled (reg 1 bit 6 = 0)
	vdp.regs[1] = 0x00
	// Set backdrop to palette 1, color 2 -> CRAM index 18
	vdp.regs[7] = 0x12
	// Set CRAM color 18: pure green
	setCRAM(vdp, 18, 0x00E0)

	vdp.regs[12] = 0x81 // H40

	vdp.RenderScanline(0)

	pix := vdp.framebuffer
	if pix[0] != 0 || pix[1] != 255 || pix[2] != 0 || pix[3] != 0xFF {
		t.Errorf("expected green backdrop, got (%d,%d,%d,%d)", pix[0], pix[1], pix[2], pix[3])
	}
}

func TestVDP_RenderScanline_OutOfBounds(t *testing.T) {
	vdp := makeTestVDP()
	// Should not panic for out-of-bounds lines
	vdp.RenderScanline(-1)
	vdp.RenderScanline(240)
	vdp.RenderScanline(300)
}

// TestVDP_RenderScanline_FullPipeline simulates realistic game VDP initialization
// and verifies the full rendering pipeline produces non-black visible output.
func TestVDP_RenderScanline_FullPipeline(t *testing.T) {
	vdp := makeTestVDP()

	// --- Simulate typical game VDP initialization ---

	// Enable display + DMA + V-int (reg 1 = 0x64)
	vdp.regs[1] = 0x64
	// H40 mode (reg 12 = 0x81)
	vdp.regs[12] = 0x81
	// Nametable size: 64x32 (reg 16 = 0x01)
	vdp.regs[16] = 0x01
	// Plane A nametable at 0xC000 (reg 2 = 0x30)
	vdp.regs[2] = 0x30
	// Plane B nametable at 0xE000 (reg 4 = 0x07)
	vdp.regs[4] = 0x07
	// H-scroll table at 0xFC00 (reg 13 = 0x3F)
	vdp.regs[13] = 0x3F
	// Sprite table at 0xD800 (reg 5 = 0x6C)
	vdp.regs[5] = 0x6C
	// Backdrop = palette 0, color 2 (reg 7 = 0x02)
	vdp.regs[7] = 0x02

	// --- Load palette to CRAM ---
	// Color 0 = black (transparent)
	setCRAM(vdp, 0, 0x0000)
	// Color 1 = white (0x0EEE)
	setCRAM(vdp, 1, 0x0EEE)
	// Color 2 = blue (0x0E00) - this is the backdrop
	setCRAM(vdp, 2, 0x0E00)
	// Color 3 = red (0x000E)
	setCRAM(vdp, 3, 0x000E)

	// --- Load tile data to VRAM ---
	// Tile 1 at VRAM address 32: all pixels = color 1 (white) for all 8 rows
	for row := 0; row < 8; row++ {
		base := 32 + row*4
		vdp.vram[base] = 0x11
		vdp.vram[base+1] = 0x11
		vdp.vram[base+2] = 0x11
		vdp.vram[base+3] = 0x11
	}

	// Tile 2 at VRAM address 64: all pixels = color 3 (red) for all 8 rows
	for row := 0; row < 8; row++ {
		base := 64 + row*4
		vdp.vram[base] = 0x33
		vdp.vram[base+1] = 0x33
		vdp.vram[base+2] = 0x33
		vdp.vram[base+3] = 0x33
	}

	// --- Set up Plane A nametable at 0xC000 ---
	// Cell (0,0): tile 1, palette 0, no flip, no priority
	vdp.vram[0xC000] = 0x00
	vdp.vram[0xC001] = 0x01
	// Cell (1,0): tile 2, palette 0, no flip, no priority
	vdp.vram[0xC002] = 0x00
	vdp.vram[0xC003] = 0x02

	// --- H-scroll = 0 (no scroll) ---
	// H-scroll table at 0xFC00 is already all zeros

	// --- V-scroll = 0 ---
	// VSRAM is already all zeros

	// --- Render scanline 0 ---
	vdp.RenderScanline(0)

	pix := vdp.framebuffer

	// Pixels 0-7 should be white (tile 1, color 1)
	for x := 0; x < 8; x++ {
		p := x * 4
		if pix[p] != 255 || pix[p+1] != 255 || pix[p+2] != 255 {
			t.Errorf("pixel %d: expected white (255,255,255), got (%d,%d,%d)", x, pix[p], pix[p+1], pix[p+2])
		}
		if pix[p+3] != 0xFF {
			t.Errorf("pixel %d: expected alpha 255, got %d", x, pix[p+3])
		}
	}

	// Pixels 8-15 should be red (tile 2, color 3)
	for x := 8; x < 16; x++ {
		p := x * 4
		if pix[p] != 255 || pix[p+1] != 0 || pix[p+2] != 0 {
			t.Errorf("pixel %d: expected red (255,0,0), got (%d,%d,%d)", x, pix[p], pix[p+1], pix[p+2])
		}
	}

	// Pixels 16+ where nametable is all zeros -> tile 0 (all transparent) -> backdrop (blue)
	p := 16 * 4
	if pix[p] != 0 || pix[p+1] != 0 || pix[p+2] != 255 {
		t.Errorf("pixel 16: expected blue backdrop (0,0,255), got (%d,%d,%d)", pix[p], pix[p+1], pix[p+2])
	}
}

// --- Shadow/Highlight tests ---

func TestVDP_ShadowHighlight_ModeDetection(t *testing.T) {
	vdp := makeTestVDP()
	if vdp.shadowHighlightMode() {
		t.Error("SH mode should be off by default")
	}
	vdp.regs[12] = 0x08 // set bit 3
	if !vdp.shadowHighlightMode() {
		t.Error("SH mode should be on when reg 12 bit 3 is set")
	}
}

func TestVDP_CRAMColor_Shadow(t *testing.T) {
	vdp := makeTestVDP()
	// White: all 255
	setCRAM(vdp, 0, 0x0EEE)
	r, g, b := outputColor(vdp, 0|levelShadow)
	// 255 >> 1 = 127
	if r != 127 || g != 127 || b != 127 {
		t.Errorf("expected shadow white (127,127,127), got (%d,%d,%d)", r, g, b)
	}
}

func TestVDP_CRAMColor_Highlight(t *testing.T) {
	vdp := makeTestVDP()
	// Black: 0 >> 1 + 128 = 128
	setCRAM(vdp, 0, 0x0000)
	r, g, b := outputColor(vdp, 0|levelHighlight)
	if r != 128 || g != 128 || b != 128 {
		t.Errorf("expected highlight black (128,128,128), got (%d,%d,%d)", r, g, b)
	}

	// White: 255 >> 1 + 128 = 255
	setCRAM(vdp, 1, 0x0EEE)
	r, g, b = outputColor(vdp, 1|levelHighlight)
	if r != 255 || g != 255 || b != 255 {
		t.Errorf("expected highlight white (255,255,255), got (%d,%d,%d)", r, g, b)
	}

	// The 8 levels stay distinct: red n is red(n) >> 1 + 128.
	for n := uint8(0); n < 8; n++ {
		setCRAM(vdp, 2, uint16(n)<<1)
		want := red(n)>>1 + 128
		if r, _, _ := outputColor(vdp, 2|levelHighlight); r != want {
			t.Errorf("highlight red %d: got %d, want %d", n, r, want)
		}
	}
}

// --- Merged path integration tests ---

// TestVDP_RenderScanline_WindowRendering verifies window rendering through the
// full RenderScanline merged path. Sets up a window region covering the left
// half of the screen and verifies window tile content appears correctly while
// plane A content appears outside the window.
func TestVDP_RenderScanline_WindowRendering(t *testing.T) {
	vdp := makeTestVDP()

	vdp.regs[1] = 0x64  // Enable display + DMA + V-int
	vdp.regs[12] = 0x81 // H40
	vdp.regs[16] = 0x01 // 64x32 nametable

	// Plane A nametable at 0xC000
	vdp.regs[2] = 0x30
	// Plane B nametable at 0xE000
	vdp.regs[4] = 0x07
	// H-scroll table at 0xFC00
	vdp.regs[13] = 0x3F
	// Sprite table at 0xD800
	vdp.regs[5] = 0x6C
	// Backdrop = palette 0, color 2 (blue)
	vdp.regs[7] = 0x02

	// Window nametable at 0x6000 (H40: reg 3 = 0x18)
	vdp.regs[3] = 0x18

	// Window covers left 10 cells (160 pixels): hRight=0, boundary=10
	vdp.regs[17] = 0x0A // left side, boundary at 10*16 = 160px
	vdp.regs[18] = 0x00 // no V boundary

	// CRAM setup
	setCRAM(vdp, 0, 0x0000) // color 0 = black (transparent)
	setCRAM(vdp, 1, 0x0EEE) // color 1 = white
	setCRAM(vdp, 2, 0x0E00) // color 2 = blue (backdrop)
	setCRAM(vdp, 3, 0x000E) // color 3 = red

	// Tile 1 at VRAM 32: all color 1 (white) - for window
	for row := 0; row < 8; row++ {
		base := 32 + row*4
		vdp.vram[base] = 0x11
		vdp.vram[base+1] = 0x11
		vdp.vram[base+2] = 0x11
		vdp.vram[base+3] = 0x11
	}

	// Tile 2 at VRAM 64: all color 3 (red) - for plane A
	for row := 0; row < 8; row++ {
		base := 64 + row*4
		vdp.vram[base] = 0x33
		vdp.vram[base+1] = 0x33
		vdp.vram[base+2] = 0x33
		vdp.vram[base+3] = 0x33
	}

	// Window nametable at 0x6000: cell (0,0) = tile 1 (white)
	// Window nametable width in H40 is 64 cells
	vdp.vram[0x6000] = 0x00
	vdp.vram[0x6001] = 0x01

	// Plane A nametable at 0xC000: cell (20,0) = tile 2 (red)
	// Cell 20 is at offset 20*2 = 40 bytes from base
	vdp.vram[0xC000+40] = 0x00
	vdp.vram[0xC000+41] = 0x02

	vdp.RenderScanline(0)

	pix := vdp.framebuffer

	// Pixels 0-7 should be white (window tile 1)
	for x := 0; x < 8; x++ {
		p := x * 4
		if pix[p] != 255 || pix[p+1] != 255 || pix[p+2] != 255 {
			t.Errorf("pixel %d: expected white (window), got (%d,%d,%d)", x, pix[p], pix[p+1], pix[p+2])
		}
	}

	// Pixels 160-167 should be red (plane A tile 2, outside window)
	for x := 160; x < 168; x++ {
		p := x * 4
		if pix[p] != 255 || pix[p+1] != 0 || pix[p+2] != 0 {
			t.Errorf("pixel %d: expected red (plane A), got (%d,%d,%d)", x, pix[p], pix[p+1], pix[p+2])
		}
	}

	// Pixel 170 (outside window, no plane A tile) should be backdrop (blue)
	p := 170 * 4
	if pix[p] != 0 || pix[p+1] != 0 || pix[p+2] != 255 {
		t.Errorf("pixel 170: expected blue (backdrop), got (%d,%d,%d)", pix[p], pix[p+1], pix[p+2])
	}
}

// TestVDP_RenderScanline_ShadowHighlight verifies shadow/highlight rendering
// through the full RenderScanline merged path.
func TestVDP_RenderScanline_ShadowHighlight(t *testing.T) {
	vdp := makeTestVDP()

	vdp.regs[1] = 0x64  // Enable display
	vdp.regs[12] = 0x89 // H40 + shadow/highlight mode
	vdp.regs[16] = 0x01 // 64x32 nametable

	// Plane A nametable at 0xC000
	vdp.regs[2] = 0x30
	// Plane B nametable at 0xE000
	vdp.regs[4] = 0x07
	// H-scroll table at 0xFC00
	vdp.regs[13] = 0x3F
	// Sprite table at 0xD800
	vdp.regs[5] = 0x6C
	// Backdrop = palette 0, color 2
	vdp.regs[7] = 0x02

	// CRAM setup
	setCRAM(vdp, 0, 0x0000) // color 0 = black (transparent)
	setCRAM(vdp, 1, 0x0EEE) // color 1 = white
	setCRAM(vdp, 2, 0x0E00) // color 2 = blue (backdrop)

	// Tile 1 at VRAM 32: all color 1 (white)
	for row := 0; row < 8; row++ {
		base := 32 + row*4
		vdp.vram[base] = 0x11
		vdp.vram[base+1] = 0x11
		vdp.vram[base+2] = 0x11
		vdp.vram[base+3] = 0x11
	}

	// Plane A: cell (0,0) = tile 1, high priority
	// Entry = 1_00_0_0_00000000001 = 0x8001
	vdp.vram[0xC000] = 0x80
	vdp.vram[0xC001] = 0x01

	// Plane A: cell (1,0) = tile 1, low priority
	// Entry = 0_00_0_0_00000000001 = 0x0001
	vdp.vram[0xC002] = 0x00
	vdp.vram[0xC003] = 0x01

	vdp.RenderScanline(0)

	pix := vdp.framebuffer

	// Pixels 0-7: high-priority plane A -> normal brightness white (255,255,255)
	for x := 0; x < 8; x++ {
		p := x * 4
		if pix[p] != 255 || pix[p+1] != 255 || pix[p+2] != 255 {
			t.Errorf("pixel %d: expected normal white (255,255,255), got (%d,%d,%d)", x, pix[p], pix[p+1], pix[p+2])
		}
	}

	// Pixels 8-15: low-priority plane A -> shadow brightness white (127,127,127)
	for x := 8; x < 16; x++ {
		p := x * 4
		if pix[p] != 127 || pix[p+1] != 127 || pix[p+2] != 127 {
			t.Errorf("pixel %d: expected shadow white (127,127,127), got (%d,%d,%d)", x, pix[p], pix[p+1], pix[p+2])
		}
	}

	// Pixel 16+: backdrop at shadow brightness
	// Blue = (0,0,255), shadow = (0,0,127)
	p := 16 * 4
	if pix[p] != 0 || pix[p+1] != 0 || pix[p+2] != 127 {
		t.Errorf("pixel 16: expected shadow blue (0,0,127), got (%d,%d,%d)", pix[p], pix[p+1], pix[p+2])
	}
}

// TestVDP_CompositeLine_Priority checks the priority order outside
// shadow/highlight mode. Each layer has its own color, 0 for transparent.
func TestVDP_CompositeLine_Priority(t *testing.T) {
	const (
		backdrop = 0x3A
		planeA   = 0x11
		planeB   = 0x22
		sprite   = 0x33
		hi       = pixelPriority
	)
	tests := []struct {
		name string
		a, b uint8
		spr  uint8
		want uint8
	}{
		{"high sprite over all high", planeA | hi, planeB | hi, sprite | hi, sprite},
		{"high A over high B and low sprite", planeA | hi, planeB | hi, sprite, planeA},
		{"high B over low sprite and low A", planeA, planeB | hi, sprite, planeB},
		{"low sprite over low planes", planeA, planeB, sprite, sprite},
		{"low A over low B", planeA, planeB, 0, planeA},
		{"low B over backdrop", 0, planeB, 0, planeB},
		{"backdrop", 0, 0, 0, backdrop},
		{"transparent high cells are skipped", hi | 0x10, hi | 0x20, 0, backdrop},
		{"transparent high A does not hide low B", hi | 0x10, planeB, 0, planeB},
		{"palette 3 color 14 is a color", planeA, planeB, spriteHighlight, spriteHighlight},
		{"palette 3 color 15 is a color", planeA, planeB, spriteShadow, spriteShadow},
	}
	for _, tc := range tests {
		vdp := makeTestVDP()
		vdp.regs[7] = backdrop
		vdp.regs[12] = 0x81
		vdp.lineBufA[100], vdp.lineBufB[100] = tc.a, tc.b
		vdp.lineBufSpr[100] = tc.spr
		vdp.compositeLine(320)
		if got := vdp.lineBufOut[100]; got != tc.want {
			t.Errorf("%s: $%02X, want $%02X", tc.name, got, tc.want)
		}
	}
}

// TestVDP_CompositeLine_ShadowHighlight checks the figures of the Genesis
// Software Manual, pages 63 to 66. A figure gives the layers from front to
// back for one combination of priority bits, and the level each one is shown
// at: '-' normal, 's' shadow, 'h' highlight. An operator sprite is not shown
// ('.'). Every layer is checked by making the ones in front of it transparent.
func TestVDP_CompositeLine_ShadowHighlight(t *testing.T) {
	const (
		backdrop = 0x3A
		planeA   = 0x11
		planeB   = 0x22
		noSprite = 0
	)
	levels := map[byte]uint8{'-': levelNormal, 's': levelShadow, 'h': levelHighlight}

	// Figures in the order of the priority bits A, B, S: 000, 001, 010,
	// 011, 100, 101, 110, 111.
	tests := []struct {
		name    string
		sprites []uint8
		figures [8]string
	}{
		{"color", []uint8{0x05, 0x1F, 0x2E, 0x31, 0x3D}, [8]string{
			"Ss As Bs Gs", "S- As Bs Gs", "B- S- A- G-", "S- B- A- G-",
			"A- S- B- G-", "S- A- B- G-", "A- B- S- G-", "S- A- B- G-",
		}},
		{"shadow operator", []uint8{0x3F}, [8]string{
			"S. As Bs Gs", "S. As Bs Gs", "B- S. As Gs", "S. Bs As Gs",
			"A- S. Bs Gs", "S. As Bs Gs", "A- B- S. Gs", "S. As Bs Gs",
		}},
		{"highlight operator", []uint8{0x3E}, [8]string{
			"S. A- B- G-", "S. A- B- G-", "B- S. Ah Gh", "S. Bh Ah Gh",
			"A- S. Bh Gh", "S. Ah Bh Gh", "A- B- S. Gh", "S. Ah Bh Gh",
		}},
		{"no sprite", []uint8{noSprite}, [8]string{
			"As Bs Gs", "As Bs Gs", "B- A- G-", "B- A- G-",
			"A- B- G-", "A- B- G-", "A- B- G-", "A- B- G-",
		}},
	}
	for _, tc := range tests {
		for _, sprite := range tc.sprites {
			for bits, figure := range tc.figures {
				a, b, s := uint8(planeA), uint8(planeB), sprite
				if bits&4 != 0 {
					a |= pixelPriority
				}
				if bits&2 != 0 {
					b |= pixelPriority
				}
				if bits&1 != 0 && sprite != noSprite {
					s |= pixelPriority
				}
				for _, layer := range strings.Fields(figure) {
					if layer[1] == '.' {
						continue
					}
					vdp := makeTestVDP()
					vdp.regs[7] = backdrop
					vdp.regs[12] = 0x89
					vdp.lineBufA[100], vdp.lineBufB[100], vdp.lineBufSpr[100] = a, b, s
					vdp.compositeLine(320)

					var want uint8
					switch layer[0] {
					case 'S':
						want = sprite
						s = noSprite
					case 'A':
						want = planeA
						a &^= pixelColorMask
					case 'B':
						want = planeB
						b &^= pixelColorMask
					case 'G':
						want = backdrop
					}
					want |= levels[layer[1]]
					if got := vdp.lineBufOut[100]; got != want {
						t.Errorf("%s $%02X, priority ABS %03b, layer %c: $%02X, want $%02X",
							tc.name, sprite, bits, layer[0], got, want)
					}
				}
			}
		}
	}
}

func TestVDP_CompositeLine_LeftColumnBlank(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[0] = 0x20
	vdp.regs[7] = 0x15
	vdp.regs[12] = 0x81
	for x := range vdp.lineBufA {
		vdp.lineBufA[x] = 0x02
	}
	vdp.compositeLine(320)
	if l, r := vdp.lineBufOut[7], vdp.lineBufOut[8]; l != 0x15 || r != 0x02 {
		t.Errorf("pixels 7 and 8 = $%02X, $%02X, want $15 (backdrop), $02", l, r)
	}
}

// TestVDP_CRAMWriteDuringLine checks that a CRAM write during the display
// changes the color from its pixel on, that a later write to the same entry
// replaces it, and that the next line starts with the last value.
func TestVDP_CRAMWriteDuringLine(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[1] = 0x44
	vdp.regs[5] = 0x58 // SAT at $B000, empty
	vdp.regs[12] = 0x81
	vdp.regs[15] = 0
	// CRAM entry 0 is the backdrop, and every plane pixel is transparent.
	writeBackdrop := func(cycle uint64, color uint16) {
		vdp.WriteControl(cycle, 0xC000)
		vdp.WriteControl(cycle, 0x0000)
		vdp.WriteData(cycle, color)
	}
	writeBackdrop(0, 0x0002)
	vdp.BeginScanline(0, 3416)
	const first, second, late = 700, 1500, 3000
	writeBackdrop(first, 0x0004)
	writeBackdrop(second, 0x0006)
	x1, x2 := vdp.cycleToPixel(first), vdp.cycleToPixel(second)
	vdp.RenderScanline(0)
	writeBackdrop(late, 0x0008)
	vdp.BeginScanline(3416, 3416)
	vdp.RenderScanline(1)

	for x := 0; x < 320; x++ {
		want := red(1)
		if x >= x2 {
			want = red(3)
		} else if x >= x1 {
			want = red(2)
		}
		if got := redLevel(vdp, x, 0); got != want {
			t.Fatalf("line 0 x=%d: red %d, want %d", x, got, want)
		}
		if got := redLevel(vdp, x, 1); got != red(4) {
			t.Fatalf("line 1 x=%d: red %d, want %d", x, got, red(4))
		}
	}
}

// TestVDP_WriteAfterDisplayEnd checks that CRAM and VSRAM writes from the
// display end on change no pixel of the line and show on the next one.
func TestVDP_WriteAfterDisplayEnd(t *testing.T) {
	for _, tt := range []struct {
		name  string
		cycle uint64
		last  uint8 // Red level of the last pixel of line 0
	}{
		{"last pixel", displayEndSystemCycles - 1, 2},
		{"display end", displayEndSystemCycles, 1},
	} {
		t.Run("CRAM "+tt.name, func(t *testing.T) {
			vdp := makeTestVDP()
			vdp.regs[1] = 0x44
			vdp.regs[5] = 0x58 // SAT at $B000, empty
			vdp.regs[12] = 0x81
			vdp.address = 0
			vdp.writeCRAM(0x0002, 0)
			vdp.BeginScanline(0, 3416)
			vdp.writeCRAM(0x0004, tt.cycle)
			vdp.RenderScanline(0)
			vdp.BeginScanline(3416, 3416)
			vdp.RenderScanline(1)
			if got := redLevel(vdp, 318, 0); got != red(1) {
				t.Errorf("line 0 x=318: red %d, want %d", got, red(1))
			}
			if got := redLevel(vdp, 319, 0); got != red(tt.last) {
				t.Errorf("line 0 x=319: red %d, want %d", got, red(tt.last))
			}
			if got := redLevel(vdp, 0, 1); got != red(2) {
				t.Errorf("line 1 x=0: red %d, want %d", got, red(2))
			}
		})
	}

	t.Run("VSRAM", func(t *testing.T) {
		vdp := makeTestVDP()
		vdp.regs[1] = 0x44
		vdp.regs[11] = 0x04 // V scroll per 2 cells
		vdp.regs[12] = 0x81
		vdp.regs[15] = 2
		vdp.BeginScanline(0, 3416)
		vdp.WriteControl(0, 0x404C) // VSRAM entry 38: column 19, plane A
		vdp.WriteControl(0, 0x0010)
		vdp.WriteData(displayEndSystemCycles, 5)
		if got := vdp.vScrollValue(304, false); got != 0 {
			t.Errorf("same line: V scroll %d, want 0", got)
		}
		vdp.BeginScanline(3416, 3416)
		if got := vdp.vScrollValue(304, false); got != 5 {
			t.Errorf("next line: V scroll %d, want 5", got)
		}
	})
}

// TestVDP_OutputColorsMatchCRAM checks that the output colors follow CRAM
// writes from the data port and from DMA, also when a line is rendered after
// them, and that they start valid.
func TestVDP_OutputColorsMatchCRAM(t *testing.T) {
	check := func(when string, vdp *VDP) {
		t.Helper()
		got := vdp.colors
		vdp.updateColors()
		if got != vdp.colors {
			t.Errorf("%s: output colors do not match CRAM", when)
		}
	}

	check("new VDP", NewVDP(false))

	vdp := makeTestVDP()
	vdp.SetBus(&mockBusReader{data: map[uint32]uint16{0: 0x0EEE, 2: 0xFFFF, 4: 0x0246}})
	vdp.BeginScanline(0, 3416)
	for _, w := range []uint16{0x8154, 0x8C81, 0x8F02, 0xC006, 0x0000} {
		vdp.WriteControl(0, w)
	}
	vdp.WriteData(500, 0x0E42)
	vdp.WriteData(900, 0xFFFF)
	check("data port", vdp)

	// DMA of 3 words to entry 3, over the two entries just written.
	for _, w := range []uint16{0x9303, 0x9400, 0x9500, 0x9600, 0x9700, 0xC006, 0x0080} {
		vdp.WriteControl(1000, w)
	}
	check("DMA", vdp)
	if len(vdp.cramChanges) != 5 {
		t.Fatalf("CRAM writes logged: %d, want 5", len(vdp.cramChanges))
	}

	vdp.RenderScanline(0)
	check("rendered line", vdp)
}
