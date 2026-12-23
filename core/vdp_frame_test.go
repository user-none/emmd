// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "testing"

// Registers 1 and 12 for the frame size tests, display on
const (
	frameV28    = 0x44
	frameV30    = 0x4C
	frameH32    = 0x00
	frameH40    = 0x81
	frameH40IL2 = 0x87
)

// makeFrameVDP returns a VDP whose picture is a white backdrop, with a white
// framebuffer row for every line rendered.
func makeFrameVDP(reg1, reg12 uint8) *VDP {
	vdp := NewVDP(true)
	vdp.regs[1] = reg1
	vdp.regs[5] = 0x58 // SAT at $B000, empty
	vdp.regs[12] = reg12
	setCRAM(vdp, 0, 0x0EEE)
	return vdp
}

// runVDPFrame runs the lines of a frame as the emulator does. before, when
// set, is called ahead of each displayed line's render.
func runVDPFrame(vdp *VDP, before func(line int)) {
	height := vdp.ActiveHeight()
	for line := 0; line < vdp.totalScanlines(); line++ {
		vdp.StartScanline(line)
		vdp.BeginScanline(uint64(line)*3400, 3400)
		if line < height {
			if before != nil {
				before(line)
			}
			vdp.RenderScanline(line)
		}
	}
}

// checkFrame checks the frame size and that every pixel of the frame (the
// rows of one field in interlace 2) has the given level.
func checkFrame(t *testing.T, vdp *VDP, width, height int, level uint8) {
	t.Helper()
	if got := vdp.GetStride(); got != width*4 {
		t.Fatalf("stride = %d, want %d", got, width*4)
	}
	if got := vdp.RenderHeight(); got != height {
		t.Fatalf("height = %d, want %d", got, height)
	}
	fb := vdp.GetFramebuffer()
	step := 1
	if height > 240 {
		step = 2
	}
	first := 0
	if step == 2 && level != 0 && fb[0] == 0 {
		first = 1
	}
	for y := first; y < height; y += step {
		for x := 0; x < width; x++ {
			p := (y*width + x) * 4
			if fb[p] != level || fb[p+1] != level || fb[p+2] != level || fb[p+3] != 0xFF {
				t.Fatalf("pixel (%d,%d) = %v, want level %d", x, y, fb[p:p+4], level)
			}
		}
	}
}

func TestVDP_FrameSize(t *testing.T) {
	tests := []struct {
		name          string
		reg1, reg12   uint8
		width, height int
	}{
		{"H32 V28", frameV28, frameH32, 256, 224},
		{"H40 V28", frameV28, frameH40, 320, 224},
		{"H40 V30", frameV30, frameH40, 320, 240},
		{"H40 interlace 2", frameV28, frameH40IL2, 320, 448},
		{"RS0 alone does not select H40", frameV28, 0x80, 256, 224},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			vdp := makeFrameVDP(tc.reg1, tc.reg12)
			runVDPFrame(vdp, nil)
			checkFrame(t, vdp, tc.width, tc.height, 0xFF)
		})
	}
}

// TestVDP_FrameSizeChangeBetweenFrames checks that a mode change in V-blank
// leaves the finished frame alone and gives a normal frame of the new size.
func TestVDP_FrameSizeChangeBetweenFrames(t *testing.T) {
	vdp := makeFrameVDP(frameV28, frameH40)
	runVDPFrame(vdp, nil)
	vdp.regs[12] = frameH32
	vdp.regs[1] = frameV30
	checkFrame(t, vdp, 320, 224, 0xFF)
	runVDPFrame(vdp, nil)
	checkFrame(t, vdp, 256, 240, 0xFF)
}

// TestVDP_FrameSizeChangeClears checks that rows a frame does not draw hold
// no data of the previous size: an interlace 2 field draws every other row.
func TestVDP_FrameSizeChangeClears(t *testing.T) {
	vdp := makeFrameVDP(frameV28, frameH40)
	runVDPFrame(vdp, nil)
	vdp.regs[12] = frameH40IL2
	field := boolToInt(vdp.oddField)
	runVDPFrame(vdp, nil)
	fb := vdp.GetFramebuffer()
	for y := 0; y < 448; y++ {
		want := uint8(0)
		if y&1 == field {
			want = 0xFF
		}
		if p := y * 320 * 4; fb[p] != want || fb[p+3] != 0xFF {
			t.Fatalf("row %d = %v, want level %d", y, fb[p:p+4], want)
		}
	}
}

// TestVDP_FrameBlankOnMidFrameModeChange checks that a displayed line in
// another mode blanks the frame at the frame's size, and that the next frame
// is normal.
func TestVDP_FrameBlankOnMidFrameModeChange(t *testing.T) {
	tests := []struct {
		name                  string
		reg1, reg12           uint8
		newReg1, newReg12     uint8
		line                  int
		width, height         int
		nextWidth, nextHeight int
	}{
		{"H40 to H32", frameV28, frameH40, frameV28, frameH32, 100, 320, 224, 256, 224},
		{"H32 to H40", frameV28, frameH32, frameV28, frameH40, 100, 256, 224, 320, 224},
		{"H32 to H40 on the last line", frameV28, frameH32, frameV28, frameH40, 223, 256, 224, 320, 224},
		{"V28 to V30", frameV28, frameH40, frameV30, frameH40, 1, 320, 224, 320, 240},
		{"V30 to V28", frameV30, frameH40, frameV28, frameH40, 100, 320, 240, 320, 224},
		{"to interlace 2", frameV28, frameH40, frameV28, frameH40IL2, 100, 320, 224, 320, 448},
		{"from interlace 2", frameV28, frameH40IL2, frameV28, frameH40, 100, 320, 448, 320, 224},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			vdp := makeFrameVDP(tc.reg1, tc.reg12)
			runVDPFrame(vdp, func(line int) {
				if line == tc.line {
					vdp.regs[1], vdp.regs[12] = tc.newReg1, tc.newReg12
				}
			})
			checkFrame(t, vdp, tc.width, tc.height, 0)
			runVDPFrame(vdp, nil)
			checkFrame(t, vdp, tc.nextWidth, tc.nextHeight, 0xFF)
		})
	}
}

// TestVDP_FrameChangedBackStaysBlank checks that a mode change undone later
// in the frame still blanks it.
func TestVDP_FrameChangedBackStaysBlank(t *testing.T) {
	vdp := makeFrameVDP(frameV28, frameH40)
	runVDPFrame(vdp, func(line int) {
		vdp.regs[12] = frameH40
		if line == 50 {
			vdp.regs[12] = frameH32
		}
	})
	checkFrame(t, vdp, 320, 224, 0)
}

// TestVDP_FrameDisplayOffLineInOtherMode checks that a line with the display
// off does not blank the frame and is backdrop over the frame's width.
func TestVDP_FrameDisplayOffLineInOtherMode(t *testing.T) {
	vdp := makeFrameVDP(frameV28, frameH40)
	runVDPFrame(vdp, func(line int) {
		vdp.regs[1], vdp.regs[12] = frameV28, frameH40
		if line >= 50 && line < 60 {
			vdp.regs[1], vdp.regs[12] = 0x04, frameH32
		}
	})
	checkFrame(t, vdp, 320, 224, 0xFF)
}

// TestVDP_FrameBlankKeepsSpriteStatus checks that sprites are still
// evaluated on lines in another mode.
func TestVDP_FrameBlankKeepsSpriteStatus(t *testing.T) {
	vdp := makeFrameVDP(frameV28, frameH32)
	setSolidTile(vdp, 1, 1)
	// Two sprites overlapping on line 100, right of the H32 width
	setupSpriteSAT(vdp, 0xB000, 0, 228, 1, 1, 1, false, false, false, 0, 1, 128+300)
	setupSpriteSAT(vdp, 0xB000, 1, 228, 1, 1, 0, false, false, false, 0, 1, 128+300)
	runVDPFrame(vdp, func(line int) {
		if line == 100 {
			vdp.regs[12] = frameH40
		}
	})
	if !vdp.spriteCollision {
		t.Error("collision flag not set by a line in another mode")
	}
	checkFrame(t, vdp, 256, 224, 0)
}

func TestEmulator_PixelAspectRatio(t *testing.T) {
	tests := []struct {
		name  string
		reg12 uint8
		want  float64
	}{
		{"H40", frameH40, 32.0 / 35.0},
		{"H32", frameH32, 8.0 / 7.0},
		{"H40 interlace 2", frameH40IL2, 64.0 / 35.0},
	}
	for _, tc := range tests {
		e := &Emulator{vdp: makeFrameVDP(frameV28, tc.reg12)}
		runVDPFrame(e.vdp, nil)
		got := e.PixelAspectRatio()
		if diff := got - tc.want; diff > 1e-9 || diff < -1e-9 {
			t.Errorf("%s: PAR = %v, want %v", tc.name, got, tc.want)
		}
		// The displayed shape is the same in every mode.
		shape := float64(e.GetFramebufferStride()/4) * got / float64(e.GetActiveHeight())
		if want := 320 * 32.0 / 35.0 / 224; shape-want > 1e-9 || want-shape > 1e-9 {
			t.Errorf("%s: picture shape %v, want %v", tc.name, shape, want)
		}
	}
}
