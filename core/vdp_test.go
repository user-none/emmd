// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"encoding/binary"
	"testing"
)

// makeTestVDP creates a VDP configured for NTSC (isPAL=false).
// makeTestVDP returns an NTSC VDP in Mega Drive mode (register 1 bit 2), so
// registers 11-23 can be written.
func makeTestVDP() *VDP {
	vdp := NewVDP(false)
	vdp.regs[1] = 0x04
	return vdp
}

// mockBusReader provides word-level reads from a map for DMA testing.
type mockBusReader struct {
	data map[uint32]uint16
}

func (m *mockBusReader) ReadWord(addr uint32) uint16 {
	return m.data[addr]
}

// --- Register tests ---

func TestVDP_RegisterWrite(t *testing.T) {
	vdp := makeTestVDP()
	// Register write: bit 15=1, bit 14=0, reg 1, value 0x14
	// Word = 0x8114 (0x80 | reg<<8 | data)
	vdp.WriteControl(0, 0x8114)
	if vdp.regs[1] != 0x14 {
		t.Errorf("expected reg[1]=0x14, got 0x%02X", vdp.regs[1])
	}
}

func TestVDP_RegisterWriteMultiple(t *testing.T) {
	vdp := makeTestVDP()
	// Write reg 0 = 0x04
	vdp.WriteControl(0, 0x8004)
	// Write reg 15 = 0x02 (auto-increment)
	vdp.WriteControl(0, 0x8F02)
	if vdp.regs[0] != 0x04 {
		t.Errorf("expected reg[0]=0x04, got 0x%02X", vdp.regs[0])
	}
	if vdp.regs[15] != 0x02 {
		t.Errorf("expected reg[15]=0x02, got 0x%02X", vdp.regs[15])
	}
}

func TestVDP_RegisterBoundsCheck(t *testing.T) {
	vdp := makeTestVDP()
	// Register 24+ should be ignored (reg = 0x1F = 31)
	vdp.WriteControl(0, 0x9F00) // reg 31
	// Should not panic; regs array is only 24 entries
}

func TestVDP_ActiveHeight224(t *testing.T) {
	vdp := makeTestVDP()
	if vdp.ActiveHeight() != 224 {
		t.Errorf("expected 224, got %d", vdp.ActiveHeight())
	}
}

func TestVDP_ActiveHeight240(t *testing.T) {
	vdp := makeTestVDP()
	// Set V30 mode: reg 1 bit 3
	vdp.WriteControl(0, 0x8108)
	if vdp.ActiveHeight() != 240 {
		t.Errorf("expected 240, got %d", vdp.ActiveHeight())
	}
}

func TestVDP_ActiveWidthH32(t *testing.T) {
	vdp := makeTestVDP()
	// Default is H32 mode (reg 12 bit 0 = 0)
	if vdp.activeWidth() != 256 {
		t.Errorf("expected 256, got %d", vdp.activeWidth())
	}
}

func TestVDP_ActiveWidthH40(t *testing.T) {
	vdp := makeTestVDP()
	// Set H40 mode: reg 12 bit 0
	vdp.WriteControl(0, 0x8C81)
	if vdp.activeWidth() != 320 {
		t.Errorf("expected 320, got %d", vdp.activeWidth())
	}
}

// --- Control port tests ---

func TestVDP_RegisterWriteDetection(t *testing.T) {
	vdp := makeTestVDP()
	// Register write (bit 15=1, bit 14=0) should NOT set writePending
	vdp.WriteControl(0, 0x8000)
	if vdp.writePending {
		t.Error("register write should not set writePending")
	}
}

func TestVDP_TwoWordCommand(t *testing.T) {
	vdp := makeTestVDP()
	// Set up VRAM write to address 0x1234
	// First word: 0x4000 | (0x1234 & 0x3FFF) = 0x5234
	vdp.WriteControl(0, 0x5234)
	if !vdp.writePending {
		t.Error("first word should set writePending")
	}
	// Second word: 0x0000 (VRAM write, upper address bits = 0)
	vdp.WriteControl(0, 0x0000)
	if vdp.writePending {
		t.Error("second word should clear writePending")
	}
	if vdp.address != 0x1234 {
		t.Errorf("expected address 0x1234, got 0x%04X", vdp.address)
	}
}

// TestVDP_StatusUnusedBits checks that the VDP does not drive bits 15-10.
func TestVDP_StatusUnusedBits(t *testing.T) {
	vdp := makeTestVDP()
	if upper := vdp.ReadControl(0) & 0xFC00; upper != 0 {
		t.Errorf("status bits 15-10: expected 0, got 0x%04X", upper)
	}
}

func TestVDP_StatusReadClearsPending(t *testing.T) {
	vdp := makeTestVDP()
	// Set writePending via first word of two-word command
	vdp.WriteControl(0, 0x4000)
	if !vdp.writePending {
		t.Error("expected writePending=true")
	}
	// Reading status should clear it
	vdp.ReadControl(0)
	if vdp.writePending {
		t.Error("status read should clear writePending")
	}
}

func TestVDP_VRAMWriteSetup(t *testing.T) {
	vdp := makeTestVDP()
	// VRAM write: code = 0x01
	// First word: CD1:CD0 = 01 -> top bits = 01 -> 0x4000 | addr_lo
	vdp.WriteControl(0, 0x4000)
	// Second word: CD5:CD4:CD3:CD2 = 0000, upper addr = 0
	vdp.WriteControl(0, 0x0000)
	if vdp.code&0x0F != 0x01 {
		t.Errorf("expected code low nibble = 0x01, got 0x%02X", vdp.code&0x0F)
	}
}

// --- Data port tests ---

func TestVDP_VRAMWriteRead(t *testing.T) {
	vdp := makeTestVDP()
	// Set auto-increment to 2
	vdp.WriteControl(0, 0x8F02)

	// Set up VRAM write at address 0x0000
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0000)

	// Write data
	vdp.WriteData(0, 0xABCD)

	// Set up VRAM read at address 0x0000
	vdp.WriteControl(0, 0x0000)
	vdp.WriteControl(0, 0x0000)

	// ReadData returns the pre-fetched value
	val := vdp.ReadData()
	if val != 0xABCD {
		t.Errorf("expected 0xABCD, got 0x%04X", val)
	}
}

// TestVDP_VRAMRead_OddAddress checks that a VRAM read returns the word that
// holds the address, without a byte swap, and that address bit 0 still counts
// in the auto-increment.
func TestVDP_VRAMRead_OddAddress(t *testing.T) {
	words := map[uint16]uint16{0x0000: 0x1122, 0x0002: 0x3344, 0xFFFE: 0x5566}
	tests := []struct {
		name string
		addr uint16
		inc  uint16
		want []uint16
	}{
		{"increment 2", 0x0001, 2, []uint16{0x1122, 0x3344}},
		{"increment 1", 0x0001, 1, []uint16{0x1122, 0x3344, 0x3344}},
		{"end of VRAM", 0xFFFF, 1, []uint16{0x5566, 0x1122}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vdp := makeTestVDP()
			for addr, w := range words {
				vdp.vram[addr] = uint8(w >> 8)
				vdp.vram[addr+1] = uint8(w)
			}
			vdp.WriteControl(0, 0x8F00|tt.inc)
			vdp.WriteControl(0, tt.addr&0x3FFF)
			vdp.WriteControl(0, tt.addr>>14)
			for i, want := range tt.want {
				if got := vdp.ReadData(); got != want {
					t.Errorf("read %d: got 0x%04X, want 0x%04X", i, got, want)
				}
			}
		})
	}
}

func TestVDP_AutoIncrement(t *testing.T) {
	vdp := makeTestVDP()
	// Set auto-increment to 2
	vdp.WriteControl(0, 0x8F02)

	// Write to VRAM at address 0x0000
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0000)

	vdp.WriteData(0, 0x1111)
	vdp.WriteData(0, 0x2222)

	// Read back: set up VRAM read at 0x0000
	vdp.WriteControl(0, 0x0000)
	vdp.WriteControl(0, 0x0000)

	val1 := vdp.ReadData()
	val2 := vdp.ReadData()
	if val1 != 0x1111 {
		t.Errorf("expected first word 0x1111, got 0x%04X", val1)
	}
	if val2 != 0x2222 {
		t.Errorf("expected second word 0x2222, got 0x%04X", val2)
	}
}

func TestVDP_CRAMWriteRead(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8F02)

	// CRAM write: code = 0x03
	// First word: CD1:CD0=11 -> 0xC000 | addr
	vdp.WriteControl(0, 0xC000)
	// Second word: CD5:CD4:CD3:CD2 = 0000
	vdp.WriteControl(0, 0x0000)

	vdp.WriteData(0, 0x0EEE)

	// CRAM read: code = 0x08
	// First word: CD1:CD0=00 -> 0x0000 | addr
	vdp.WriteControl(0, 0x0000)
	// Second word: CD5:CD4:CD3:CD2 = 0010 -> val = (0x08 >> 2) << 2 = bits 4:2 -> 0x0020
	vdp.WriteControl(0, 0x0020)

	val := vdp.ReadData()
	if val != 0x0EEE {
		t.Errorf("expected 0x0EEE, got 0x%04X", val)
	}
}

func TestVDP_CRAMWriteRead_UnusedBitsMasked(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8F02)

	// CRAM write at address 0
	vdp.WriteControl(0, 0xC000)
	vdp.WriteControl(0, 0x0000)

	// Write 0xFFFF - all bits set, including unused ones.
	// CRAM format: high byte 0000_BBB0, low byte GGG0_RRR0
	// Only 9 color bits should be stored: hi & 0x0E, lo & 0xEE
	vdp.WriteData(0, 0xFFFF)

	// Read back via CRAM read
	vdp.WriteControl(0, 0x0000)
	vdp.WriteControl(0, 0x0020) // CRAM read (CD=0x08)

	val := vdp.ReadData()
	// Expected: 0x0EEE (unused bits stripped)
	if val != 0x0EEE {
		t.Errorf("CRAM unused bits should read as 0: expected 0x0EEE, got 0x%04X", val)
	}
}

func TestVDP_VSRAMWriteRead(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8F02)

	// VSRAM write: code = 0x05
	// First word: CD1:CD0=01 -> 0x4000 | addr
	vdp.WriteControl(0, 0x4000)
	// Second word: CD2=1 at bit 4 -> 0x0010
	vdp.WriteControl(0, 0x0010)

	vdp.WriteData(0, 0x0100)

	// VSRAM read: code = 0x04
	// First word: CD1:CD0=00 -> 0x0000
	vdp.WriteControl(0, 0x0000)
	// Second word: CD2=1 at bit 4 -> 0x0010
	vdp.WriteControl(0, 0x0010)

	val := vdp.ReadData()
	if val != 0x0100 {
		t.Errorf("expected 0x0100, got 0x%04X", val)
	}
}

func TestVDP_VSRAMWriteRead_MaskedTo11Bits(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8F02)

	// VSRAM write: code = 0x05 (CD1:CD0=01 in first word, CD2=1 in second word bit 4)
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0010)

	// Write 0xFFFF - only 11 bits should be retained (0x07FF)
	vdp.WriteData(0, 0xFFFF)

	// VSRAM read: code = 0x04 (CD1:CD0=00 in first word, CD2=1 in second word bit 4)
	vdp.WriteControl(0, 0x0000)
	vdp.WriteControl(0, 0x0010)

	val := vdp.ReadData()
	if val != 0x07FF {
		t.Errorf("VSRAM should mask to 11 bits: expected 0x07FF, got 0x%04X", val)
	}
}

// TestVDP_ReadUnusedBits checks that the bits a read target does not have come
// from the oldest of the last four words written, by the 68K or by DMA, to any
// target.
func TestVDP_ReadUnusedBits(t *testing.T) {
	write := func(words ...uint16) func(*VDP) {
		return func(vdp *VDP) {
			for _, w := range words {
				vdp.WriteData(0, w)
			}
		}
	}
	tests := []struct {
		name  string
		write func(*VDP)
		read  uint16 // second command word
		want  uint16
	}{
		{"CRAM", write(0x1111, 0x2222, 0xFFFF, 0x4444, 0x5555, 0x6666), 0x0020, 0xF357},
		{"VSRAM", write(0x1111, 0x2222, 0xFFFF, 0x4444, 0x5555, 0x6666), 0x0010, 0xF923},
		{"VRAM 8 bit", write(0x1111, 0x2222, 0xFFFF, 0x4444, 0x5555, 0x6666), 0x0030, 0xFFCD},
		{"VRAM", write(0x1111, 0x2222, 0xFFFF, 0x4444, 0x5555, 0x6666), 0x0000, 0xABCD},
		{"three writes", write(0xFFFF, 0xFFFF, 0xFFFF), 0x0020, 0x0246},
		{"read target", func(vdp *VDP) {
			vdp.WriteControl(0, 0x0100)
			vdp.WriteControl(0, 0x0000)
			write(0xF000, 0x2222, 0x3333, 0x4444)(vdp)
		}, 0x0020, 0xF246},
		{"DMA", func(vdp *VDP) {
			vdp.SetBus(&mockBusReader{data: map[uint32]uint16{0: 0x1111, 2: 0xFFFF, 4: 0x2222, 6: 0x3333, 8: 0x4444}})
			vdp.WriteControl(0, 0x8114)
			vdp.WriteControl(0, 0x9305)
			vdp.WriteControl(0, 0x9400)
			vdp.WriteControl(0, 0x9500)
			vdp.WriteControl(0, 0x9600)
			vdp.WriteControl(0, 0x9700)
			vdp.WriteControl(0, 0x4100)
			vdp.WriteControl(0, 0x0080)
		}, 0x0020, 0xF357},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vdp := makeTestVDP()
			vdp.WriteControl(0, 0x8F02)
			vdp.WriteControl(0, 0x4100) // The words go to VRAM $0100
			vdp.WriteControl(0, 0x0000)
			tt.write(vdp)
			vdp.vram[0], vdp.vram[1] = 0xAB, 0xCD
			vdp.cram[0], vdp.cram[1] = 0x02, 0x46
			vdp.vsram[0], vdp.vsram[1] = 0x01, 0x23
			vdp.WriteControl(0, 0x0000)
			vdp.WriteControl(0, tt.read)
			if got := vdp.ReadData(); got != tt.want {
				t.Errorf("got 0x%04X, want 0x%04X", got, tt.want)
			}
		})
	}
}

func TestVDP_PrefetchOnReadSetup(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8F02)

	// Write known data to VRAM
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0000)
	vdp.WriteData(0, 0xDEAD)

	// Set up VRAM read at 0x0000 - should pre-fetch into readBuffer
	vdp.WriteControl(0, 0x0000)
	vdp.WriteControl(0, 0x0000)

	// The readBuffer should contain the pre-fetched value
	if vdp.readBuffer != 0xDEAD {
		t.Errorf("expected readBuffer=0xDEAD, got 0x%04X", vdp.readBuffer)
	}
}

// --- Status register tests ---

func TestVDP_FIFOEmptyFlag(t *testing.T) {
	vdp := makeTestVDP()
	status := vdp.ReadControl(0)
	if status&(1<<9) == 0 {
		t.Error("FIFO empty flag (bit 9) should be set")
	}
}

func TestVDP_PALBit(t *testing.T) {
	vdpNTSC := NewVDP(false)
	vdpPAL := NewVDP(true)

	statusNTSC := vdpNTSC.ReadControl(0)
	if statusNTSC&1 != 0 {
		t.Error("NTSC VDP should have PAL bit clear")
	}

	statusPAL := vdpPAL.ReadControl(0)
	if statusPAL&1 != 1 {
		t.Error("PAL VDP should have PAL bit set")
	}
}

func TestVDP_VBlankFlag(t *testing.T) {
	vdp := makeTestVDP()
	// Initially vBlank is false
	status := vdp.ReadControl(0)
	if status&(1<<3) != 0 {
		t.Error("VBlank should be clear initially")
	}

	// VB and VIP are set at the display end of line 224, not at its start.
	const flags = 1<<3 | 1<<7
	vdp.StartScanline(0) // clear vBlank
	vdp.StartScanline(223)
	vdp.EndDisplay()
	if status = vdp.ReadControl(0); status&flags != 0 {
		t.Errorf("status = $%04X after the display end of line 223, want VB and VIP clear", status)
	}
	vdp.StartScanline(224)
	if status = vdp.ReadControl(0); status&flags != 0 {
		t.Errorf("status = $%04X at the start of line 224, want VB and VIP clear", status)
	}
	vdp.EndDisplay()
	if status = vdp.ReadControl(0); status&flags != flags {
		t.Errorf("status = $%04X at the display end of line 224, want VB and VIP set", status)
	}
}

// A status read is placed by its own time: an instruction that runs past the
// display end of line 224 sees VB and VIP before EndDisplay runs, and VIP
// cleared by that read stays clear.
func TestVDP_VBlankFlagAtReadTime(t *testing.T) {
	vdp := makeTestVDP()
	const flags = 1<<3 | 1<<7
	const start = 10000
	field := vdp.oddField
	vdp.StartScanline(0)
	for _, line := range []int{223, 224} {
		vdp.StartScanline(line)
		vdp.BeginScanline(start, 3420)
		if status := vdp.ReadControl(start + displayEndSystemCycles - 1); status&flags != 0 {
			t.Errorf("line %d: status = $%04X before the display end, want VB and VIP clear", line, status)
		}
		want := uint16(0)
		if line == 224 {
			want = flags
		}
		if status := vdp.ReadControl(start + displayEndSystemCycles); status&flags != want {
			t.Errorf("line %d: status = $%04X at the display end, want VB and VIP $%02X", line, status, want)
		}
		vdp.EndDisplay()
	}
	if status := vdp.ReadControl(start + displayEndSystemCycles + 1); status&flags != 1<<3 {
		t.Errorf("status = $%04X after EndDisplay, want VB set and VIP clear", status)
	}
	if vdp.oddField == field {
		t.Error("the field flag did not change once")
	}
}

// The first line below the picture is not displayed, so a DMA on it runs at
// the blanking rate before V-blank starts too.
func TestVDP_DMARateOnFirstVBlankLine(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8154)
	vdp.StartScanline(0)
	vdp.StartScanline(224)
	vdp.BeginScanline(0, 3420)
	before := vdp.dmaCalcEndCycle(0, 100, 0)
	vdp.EndDisplay()
	if after := vdp.dmaCalcEndCycle(0, 100, 0); before != after {
		t.Errorf("DMA of 100 bytes takes %d before V-blank starts, %d after", before, after)
	}
}

func TestVDP_VIntClearedOnStatusRead(t *testing.T) {
	vdp := makeTestVDP()
	// Enable V-int
	vdp.WriteControl(0, 0x8120)

	vdp.StartScanline(0)
	vdp.StartScanline(224)
	vdp.EndDisplay() // sets status bit 7

	// First read should have V-int pending
	status := vdp.ReadControl(0)
	if status&(1<<7) == 0 {
		t.Error("V-int pending should be set")
	}

	// Second read should have it cleared
	status = vdp.ReadControl(0)
	if status&(1<<7) != 0 {
		t.Error("V-int pending should be cleared after status read")
	}
}

// --- HV counter tests ---

func TestVDP_HVCounter_BasicVCounter(t *testing.T) {
	vdp := makeTestVDP()
	vdp.StartScanline(10)
	hv := vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	vCount := hv >> 8
	if vCount != 10 {
		t.Errorf("expected V counter = 10, got %d", vCount)
	}
}

func TestVDP_HVCounter_NTSCJump(t *testing.T) {
	vdp := makeTestVDP()
	// Line 234 should be V counter 234
	vdp.StartScanline(234)
	hv := vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	if hv>>8 != 234 {
		t.Errorf("expected V counter 234 at line 234, got %d", hv>>8)
	}

	// Line 235 should jump to 0xE5
	vdp.StartScanline(235)
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	if hv>>8 != 0xE5 {
		t.Errorf("expected V counter 0xE5 at line 235, got 0x%02X", hv>>8)
	}

	// Line 261 should be 0xFF
	vdp.StartScanline(261)
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	if hv>>8 != 0xFF {
		t.Errorf("expected V counter 0xFF at line 261, got 0x%02X", hv>>8)
	}
}

// --- DMA tests ---

func TestVDP_DMA68KToVRAM(t *testing.T) {
	vdp := makeTestVDP()
	bus := &mockBusReader{data: map[uint32]uint16{
		0x000000: 0x1234,
		0x000002: 0x5678,
		0x000004: 0x9ABC,
	}}
	vdp.SetBus(bus)

	// Enable DMA (reg 1 bit 4)
	vdp.WriteControl(0, 0x8114)
	// Auto-increment = 2
	vdp.WriteControl(0, 0x8F02)
	// DMA length = 3 (reg 19 = 3, reg 20 = 0)
	vdp.WriteControl(0, 0x9303)
	vdp.WriteControl(0, 0x9400)
	// DMA source = 0x000000 >> 1 = 0x000000 (reg 21=0, reg 22=0, reg 23=0)
	vdp.WriteControl(0, 0x9500)
	vdp.WriteControl(0, 0x9600)
	vdp.WriteControl(0, 0x9700)

	// Trigger DMA: VRAM write at address 0x0000 with CD5=1
	// First word: CD1:CD0=01, addr=0x0000 -> 0x4000
	vdp.WriteControl(0, 0x4000)
	// Second word: CD5=1, upper addr=0 -> 0x0080
	vdp.WriteControl(0, 0x0080)

	// Verify VRAM contents
	if vdp.vram[0] != 0x12 || vdp.vram[1] != 0x34 {
		t.Errorf("VRAM[0:2] expected 0x1234, got 0x%02X%02X", vdp.vram[0], vdp.vram[1])
	}
	if vdp.vram[2] != 0x56 || vdp.vram[3] != 0x78 {
		t.Errorf("VRAM[2:4] expected 0x5678, got 0x%02X%02X", vdp.vram[2], vdp.vram[3])
	}
	if vdp.vram[4] != 0x9A || vdp.vram[5] != 0xBC {
		t.Errorf("VRAM[4:6] expected 0x9ABC, got 0x%02X%02X", vdp.vram[4], vdp.vram[5])
	}
}

func TestVDP_DMA68KToVRAM_OddAddress(t *testing.T) {
	vdp := makeTestVDP()
	bus := &mockBusReader{data: map[uint32]uint16{
		0x000000: 0xAABB,
		0x000002: 0xCCDD,
	}}
	vdp.SetBus(bus)

	// Enable DMA (reg 1 bit 4)
	vdp.WriteControl(0, 0x8114)
	// Auto-increment = 2
	vdp.WriteControl(0, 0x8F02)
	// DMA length = 2
	vdp.WriteControl(0, 0x9302)
	vdp.WriteControl(0, 0x9400)
	// DMA source = 0
	vdp.WriteControl(0, 0x9500)
	vdp.WriteControl(0, 0x9600)
	vdp.WriteControl(0, 0x9700)

	// Trigger DMA: VRAM write at address 0x0001 (odd) with CD5=1
	// addr=0x0001: CD1:CD0=01 -> low word = 0x4001, high word = 0x0080
	vdp.WriteControl(0, 0x4001)
	vdp.WriteControl(0, 0x0080)

	// At odd address 0x0001: bytes swap, writing to word-aligned addr 0x0000
	// Word 0xAABB -> vram[0]=0xBB (low byte), vram[1]=0xAA (high byte)
	if vdp.vram[0] != 0xBB || vdp.vram[1] != 0xAA {
		t.Errorf("VRAM[0:2] at odd addr expected 0xBBAA, got 0x%02X%02X", vdp.vram[0], vdp.vram[1])
	}
	// After auto-inc of 2, address = 0x0003 (still odd)
	// Word 0xCCDD -> vram[2]=0xDD, vram[3]=0xCC
	if vdp.vram[2] != 0xDD || vdp.vram[3] != 0xCC {
		t.Errorf("VRAM[2:4] at odd addr expected 0xDDCC, got 0x%02X%02X", vdp.vram[2], vdp.vram[3])
	}
}

func TestVDP_DMA68K_SourceWraps128KB(t *testing.T) {
	vdp := makeTestVDP()
	// Place data at the end of bank 1 (0x020000-0x03FFFF) and verify wrap
	bus := &mockBusReader{data: map[uint32]uint16{
		0x03FFFE: 0x1111, // last word in bank 1
		0x020000: 0x2222, // first word in bank 1 (wrapped)
		0x040000: 0x9999, // first word in bank 2 (should NOT be read)
	}}
	vdp.SetBus(bus)

	// Enable DMA
	vdp.WriteControl(0, 0x8114)
	// Auto-increment = 2
	vdp.WriteControl(0, 0x8F02)
	// DMA length = 2
	vdp.WriteControl(0, 0x9302)
	vdp.WriteControl(0, 0x9400)
	// DMA source = 0x03FFFE >> 1 = 0x01FFFF
	// reg 21 = bits 8:1 = 0xFF, reg 22 = bits 16:9 = 0xFF, reg 23 = bits 22:17 = 0x01
	vdp.WriteControl(0, 0x95FF)
	vdp.WriteControl(0, 0x96FF)
	vdp.WriteControl(0, 0x9701)

	// Trigger DMA: VRAM write at address 0x0000
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0080)

	// First word from 0x03FFFE = 0x1111
	if vdp.vram[0] != 0x11 || vdp.vram[1] != 0x11 {
		t.Errorf("VRAM[0:2] expected 0x1111, got 0x%02X%02X", vdp.vram[0], vdp.vram[1])
	}
	// Second word should wrap to 0x020000 = 0x2222, NOT 0x040000 = 0x9999
	if vdp.vram[2] != 0x22 || vdp.vram[3] != 0x22 {
		t.Errorf("VRAM[2:4] expected 0x2222 (wrapped), got 0x%02X%02X", vdp.vram[2], vdp.vram[3])
	}
}

func TestVDP_DMA68KToCRAM(t *testing.T) {
	vdp := makeTestVDP()
	bus := &mockBusReader{data: map[uint32]uint16{
		0x000000: 0x0EEE,
		0x000002: 0x000E,
	}}
	vdp.SetBus(bus)

	// Enable DMA
	vdp.WriteControl(0, 0x8114)
	vdp.WriteControl(0, 0x8F02)
	// DMA length = 2
	vdp.WriteControl(0, 0x9302)
	vdp.WriteControl(0, 0x9400)
	// DMA source = 0
	vdp.WriteControl(0, 0x9500)
	vdp.WriteControl(0, 0x9600)
	vdp.WriteControl(0, 0x9700)

	// CRAM write with DMA: code = 0x03 | CD5
	// First word: CD1:CD0=11, addr=0 -> 0xC000
	vdp.WriteControl(0, 0xC000)
	// Second word: CD5=1, CD3:CD2=00 -> 0x0080
	vdp.WriteControl(0, 0x0080)

	if vdp.cram[0] != 0x0E || vdp.cram[1] != 0xEE {
		t.Errorf("CRAM[0:2] expected 0x0EEE, got 0x%02X%02X", vdp.cram[0], vdp.cram[1])
	}
	if vdp.cram[2] != 0x00 || vdp.cram[3] != 0x0E {
		t.Errorf("CRAM[2:4] expected 0x000E, got 0x%02X%02X", vdp.cram[2], vdp.cram[3])
	}
}

func TestVDP_DMA68KToCRAM_LogsChanges(t *testing.T) {
	vdp := makeTestVDP()
	bus := &mockBusReader{data: map[uint32]uint16{
		0x000000: 0x0EEE,
		0x000002: 0x000E,
	}}
	vdp.SetBus(bus)

	// Begin scanline so change tracking is initialized
	vdp.BeginScanline(0, 488)

	// Enable DMA
	vdp.WriteControl(0, 0x8114)
	vdp.WriteControl(0, 0x8F02)
	// DMA length = 2
	vdp.WriteControl(0, 0x9302)
	vdp.WriteControl(0, 0x9400)
	// DMA source = 0
	vdp.WriteControl(0, 0x9500)
	vdp.WriteControl(0, 0x9600)
	vdp.WriteControl(0, 0x9700)

	// CRAM write with DMA
	vdp.WriteControl(0, 0xC000)
	vdp.WriteControl(0, 0x0080)

	if len(vdp.cramChanges) != 2 {
		t.Fatalf("expected 2 cramChanges, got %d", len(vdp.cramChanges))
	}
	// First word: 0x0EEE -> hi=0x0E, lo=0xEE at addr 0
	if vdp.cramChanges[0].addr != 0 || vdp.cramChanges[0].hi != 0x0E || vdp.cramChanges[0].lo != 0xEE {
		t.Errorf("cramChanges[0] = {addr:%d hi:0x%02X lo:0x%02X}, want {addr:0 hi:0x0E lo:0xEE}",
			vdp.cramChanges[0].addr, vdp.cramChanges[0].hi, vdp.cramChanges[0].lo)
	}
	// Second word: 0x000E -> hi=0x00, lo=0x0E at addr 2
	if vdp.cramChanges[1].addr != 2 || vdp.cramChanges[1].hi != 0x00 || vdp.cramChanges[1].lo != 0x0E {
		t.Errorf("cramChanges[1] = {addr:%d hi:0x%02X lo:0x%02X}, want {addr:2 hi:0x00 lo:0x0E}",
			vdp.cramChanges[1].addr, vdp.cramChanges[1].hi, vdp.cramChanges[1].lo)
	}
}

// TestVDP_RegisterLock checks that registers 11-23 ignore writes while
// register 1 bit 2 is 0, and that registers 0-10 are always writable.
func TestVDP_RegisterLock(t *testing.T) {
	vdp := NewVDP(false)
	write := func(reg int, val uint8) {
		vdp.WriteControl(0, 0x8000|uint16(reg)<<8|uint16(val))
	}
	check := func(when string, reg int, want uint8) {
		t.Helper()
		if got := vdp.regs[reg]; got != want {
			t.Errorf("%s: reg %d = $%02X, want $%02X", when, reg, got, want)
		}
	}

	// Power on: register 1 is 0. Register 1 is written without bit 2.
	for reg := 0; reg < 24; reg++ {
		write(reg, 0x51)
	}
	for reg := 0; reg < 24; reg++ {
		want := uint8(0x51)
		if reg >= 11 {
			want = 0
		}
		check("locked", reg, want)
	}

	write(1, 0x04)
	for reg := 11; reg < 24; reg++ {
		write(reg, 0x62)
		check("unlocked", reg, 0x62)
	}

	// Clearing bit 2 locks the registers again and keeps their values.
	write(1, 0x00)
	for reg := 11; reg < 24; reg++ {
		write(reg, 0x73)
		check("locked again", reg, 0x62)
	}
}

func TestVDP_DMA68KToVSRAM_LogsChanges(t *testing.T) {
	vdp := makeTestVDP()
	bus := &mockBusReader{data: map[uint32]uint16{
		0x000000: 0x0130, // scroll value 0x0130 (hi=0x01, lo=0x30)
		0x000002: 0x0260, // scroll value 0x0260 (hi=0x02, lo=0x60)
	}}
	vdp.SetBus(bus)

	// Begin scanline so change tracking is initialized
	vdp.BeginScanline(0, 488)

	// Enable DMA
	vdp.WriteControl(0, 0x8114)
	vdp.WriteControl(0, 0x8F02)
	// DMA length = 2
	vdp.WriteControl(0, 0x9302)
	vdp.WriteControl(0, 0x9400)
	// DMA source = 0
	vdp.WriteControl(0, 0x9500)
	vdp.WriteControl(0, 0x9600)
	vdp.WriteControl(0, 0x9700)

	// VSRAM write with DMA: code = 0x05 | CD5
	// First word: CD1:CD0=01, addr=0 -> 0x4000
	vdp.WriteControl(0, 0x4000)
	// Second word: CD5=1, CD3:CD2=01 -> 0x0090
	vdp.WriteControl(0, 0x0090)

	if len(vdp.vsramChanges) != 2 {
		t.Fatalf("expected 2 vsramChanges, got %d", len(vdp.vsramChanges))
	}
	// First word: 0x0130 -> hi=0x01, lo=0x30 at addr 0
	if vdp.vsramChanges[0].addr != 0 || vdp.vsramChanges[0].hi != 0x01 || vdp.vsramChanges[0].lo != 0x30 {
		t.Errorf("vsramChanges[0] = {addr:%d hi:0x%02X lo:0x%02X}, want {addr:0 hi:0x01 lo:0x30}",
			vdp.vsramChanges[0].addr, vdp.vsramChanges[0].hi, vdp.vsramChanges[0].lo)
	}
	// Second word: 0x0260 -> hi=0x02, lo=0x60 at addr 2
	if vdp.vsramChanges[1].addr != 2 || vdp.vsramChanges[1].hi != 0x02 || vdp.vsramChanges[1].lo != 0x60 {
		t.Errorf("vsramChanges[1] = {addr:%d hi:0x%02X lo:0x%02X}, want {addr:2 hi:0x02 lo:0x60}",
			vdp.vsramChanges[1].addr, vdp.vsramChanges[1].hi, vdp.vsramChanges[1].lo)
	}
}

func TestVDP_DMA68KToVSRAM_MaskedTo11Bits(t *testing.T) {
	vdp := makeTestVDP()
	vdp.SetBus(&mockBusReader{data: map[uint32]uint16{0x000000: 0xFFFF}})
	vdp.BeginScanline(0, 488)

	// DMA enabled, length 1, source 0
	for _, w := range []uint16{0x8114, 0x8F02, 0x9301, 0x9400, 0x9500, 0x9600, 0x9700} {
		vdp.WriteControl(0, w)
	}
	// VSRAM write with DMA to address 0
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0090)

	if vdp.vsram[0] != 0x07 || vdp.vsram[1] != 0xFF {
		t.Errorf("VSRAM entry 0 = $%02X%02X, want $07FF", vdp.vsram[0], vdp.vsram[1])
	}
	if len(vdp.vsramChanges) != 1 || vdp.vsramChanges[0].hi != 0x07 {
		t.Errorf("vsramChanges = %+v, want one change with hi $07", vdp.vsramChanges)
	}
}

func TestVDP_DMAFill(t *testing.T) {
	vdp := makeTestVDP()
	// Enable DMA
	vdp.WriteControl(0, 0x8114)
	// Auto-increment = 1
	vdp.WriteControl(0, 0x8F01)
	// DMA length = 4
	vdp.WriteControl(0, 0x9304)
	vdp.WriteControl(0, 0x9400)
	// DMA fill mode: reg 23 bits 7:6 = 10 -> 0x80
	vdp.WriteControl(0, 0x9780)

	// Set up VRAM write at address 0x0000 with CD5=1
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0080)

	// Now write data to trigger the fill
	vdp.WriteData(0, 0xFF00)

	// First word written normally: vram[0]=0xFF, vram[1]=0x00
	if vdp.vram[0] != 0xFF {
		t.Errorf("VRAM[0] expected 0xFF, got 0x%02X", vdp.vram[0])
	}
	if vdp.vram[1] != 0x00 {
		t.Errorf("VRAM[1] expected 0x00, got 0x%02X", vdp.vram[1])
	}

	// Fill uses ^1 byte-swap: addr^1 gets the fill byte (0xFF)
	// With auto-inc=1, addresses after initial write are 1,2,3,4
	// addr=1 -> vram[1^1=0] = 0xFF (overwrites)
	// addr=2 -> vram[2^1=3] = 0xFF
	// addr=3 -> vram[3^1=2] = 0xFF
	// addr=4 -> vram[4^1=5] = 0xFF
	if vdp.vram[0] != 0xFF {
		t.Errorf("VRAM[0] after fill expected 0xFF, got 0x%02X", vdp.vram[0])
	}
	if vdp.vram[3] != 0xFF {
		t.Errorf("VRAM[3] after fill expected 0xFF, got 0x%02X", vdp.vram[3])
	}
	if vdp.vram[2] != 0xFF {
		t.Errorf("VRAM[2] after fill expected 0xFF, got 0x%02X", vdp.vram[2])
	}
	if vdp.vram[5] != 0xFF {
		t.Errorf("VRAM[5] after fill expected 0xFF, got 0x%02X", vdp.vram[5])
	}
}

func TestVDP_DMAFill_InitialWriteToCRAM(t *testing.T) {
	vdp := makeTestVDP()
	// Enable DMA
	vdp.WriteControl(0, 0x8114)
	// Auto-increment = 2
	vdp.WriteControl(0, 0x8F02)
	// DMA length = 2
	vdp.WriteControl(0, 0x9302)
	vdp.WriteControl(0, 0x9400)
	// DMA fill mode: reg 23 bits 7:6 = 10
	vdp.WriteControl(0, 0x9780)

	// Set up CRAM write at address 0x0000 with CD5=1
	// CRAM write: CD3:0 = 0011, CD5=1
	// First word: CD1:CD0=11 -> 0xC000
	vdp.WriteControl(0, 0xC000)
	// Second word: CD5=1, CD3:CD2=00 -> 0x0080
	vdp.WriteControl(0, 0x0080)

	// Trigger fill with value 0x0E00 - initial word should go to CRAM
	vdp.WriteData(0, 0x0E00)

	// CRAM[0:2] should have the initial word (0x0E, 0x00)
	if vdp.cram[0] != 0x0E || vdp.cram[1] != 0x00 {
		t.Errorf("CRAM[0:2] expected 0x0E00, got 0x%02X%02X", vdp.cram[0], vdp.cram[1])
	}

	// The fill loop still writes to VRAM (fill byte 0x0E via vram[addr^1])
	// Address after initial write + auto-inc = 2, then fill writes at addr 2 and 4
	// addr=2 -> vram[2^1=3] = 0x0E
	// addr=4 -> vram[4^1=5] = 0x0E
	if vdp.vram[3] != 0x0E {
		t.Errorf("VRAM[3] fill expected 0x0E, got 0x%02X", vdp.vram[3])
	}
	if vdp.vram[5] != 0x0E {
		t.Errorf("VRAM[5] fill expected 0x0E, got 0x%02X", vdp.vram[5])
	}
}

// TestVDP_DMACopy checks the words left by a VRAM copy. Source and destination
// both address the other byte of the word (vdp_reference.md section 13).
func TestVDP_DMACopy(t *testing.T) {
	source := []uint16{0x1122, 0x3344, 0x5566, 0x7788, 0x99AA, 0xBBCC}
	tests := []struct {
		name          string
		src, dst      uint16
		inc, length   uint16
		want          []uint16
		wantSourceReg uint16
	}{
		{"even length", 0x1000, 0x2000, 1, 4, []uint16{0x1122, 0x3344, 0xF00D}, 0x1004},
		{"odd length", 0x1000, 0x2000, 1, 3, []uint16{0x1122, 0xF044, 0xF00D}, 0x1003},
		{"increment 2", 0x1000, 0x2000, 2, 3, []uint16{0xF022, 0xF011, 0xF044, 0xF00D}, 0x1003},
		{"odd destination", 0x1000, 0x2001, 1, 9, []uint16{0x220D, 0x4411, 0x6633, 0x8855, 0xAA77, 0xF00D}, 0x1009},
		{"odd source", 0x1001, 0x2000, 1, 9, []uint16{0x4411, 0x6633, 0x8855, 0xAA77, 0xF099, 0xF00D}, 0x100A},
		{"odd source and destination", 0x1001, 0x2001, 1, 9, []uint16{0x110D, 0x3344, 0x5566, 0x7788, 0x99AA, 0xF00D}, 0x100A},
		{"overlap", 0x1000, 0x1001, 1, 10, []uint16{0x2222, 0x2222, 0x2222, 0x2222, 0x2222, 0xBB22}, 0x100A},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vdp := makeTestVDP()
			for i := range 8 {
				binary.BigEndian.PutUint16(vdp.vram[0x2000+i*2:], 0xF00D)
			}
			for i, w := range source {
				binary.BigEndian.PutUint16(vdp.vram[0x1000+i*2:], w)
			}

			vdp.WriteControl(0, 0x8114) // DMA enable
			vdp.WriteControl(0, 0x8F00|tt.inc)
			vdp.WriteControl(0, 0x9300|tt.length)
			vdp.WriteControl(0, 0x9400)
			vdp.WriteControl(0, 0x9500|tt.src&0xFF)
			vdp.WriteControl(0, 0x9600|tt.src>>8)
			vdp.WriteControl(0, 0x97C0) // VRAM copy
			vdp.WriteControl(0, tt.dst&0x3FFF)
			vdp.WriteControl(0, 0x00C0|tt.dst>>14)

			for i, want := range tt.want {
				addr := int(tt.dst&^1) + i*2
				if got := binary.BigEndian.Uint16(vdp.vram[addr:]); got != want {
					t.Errorf("VRAM[0x%04X] = 0x%04X, want 0x%04X", addr, got, want)
				}
			}
			if got := uint16(vdp.regs[22])<<8 | uint16(vdp.regs[21]); got != tt.wantSourceReg {
				t.Errorf("source registers = 0x%04X, want 0x%04X", got, tt.wantSourceReg)
			}
		})
	}
}

func TestVDP_DMALength0Means65536(t *testing.T) {
	vdp := makeTestVDP()
	bus := &mockBusReader{data: make(map[uint32]uint16)}
	// Fill source data for a large transfer
	for i := uint32(0); i < 0x20000; i += 2 {
		bus.data[i] = 0x00FF
	}
	vdp.SetBus(bus)

	// Enable DMA
	vdp.WriteControl(0, 0x8114)
	vdp.WriteControl(0, 0x8F02)
	// DMA length = 0 (means 0x10000)
	vdp.WriteControl(0, 0x9300)
	vdp.WriteControl(0, 0x9400)
	// Source = 0
	vdp.WriteControl(0, 0x9500)
	vdp.WriteControl(0, 0x9600)
	vdp.WriteControl(0, 0x9700)

	// VRAM write with DMA
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0080)

	// Check that the full 64KB was filled (length 0 = 0x10000 words = full VRAM)
	// Spot check a few locations
	if vdp.vram[0] != 0x00 || vdp.vram[1] != 0xFF {
		t.Errorf("VRAM[0:2] expected 0x00FF, got 0x%02X%02X", vdp.vram[0], vdp.vram[1])
	}
	if vdp.vram[0xFFFE] != 0x00 || vdp.vram[0xFFFF] != 0xFF {
		t.Errorf("VRAM[0xFFFE:0x10000] expected 0x00FF, got 0x%02X%02X", vdp.vram[0xFFFE], vdp.vram[0xFFFF])
	}
}

func TestVDP_DMARequiresEnable(t *testing.T) {
	vdp := makeTestVDP()
	bus := &mockBusReader{data: map[uint32]uint16{
		0x000000: 0x1234,
	}}
	vdp.SetBus(bus)

	// DMA NOT enabled (reg 1 bit 4 = 0)
	vdp.WriteControl(0, 0x8104)
	vdp.WriteControl(0, 0x8F02)
	vdp.WriteControl(0, 0x9301)
	vdp.WriteControl(0, 0x9400)
	vdp.WriteControl(0, 0x9500)
	vdp.WriteControl(0, 0x9600)
	vdp.WriteControl(0, 0x9700)

	// Try to trigger DMA
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0080)

	// VRAM should be unchanged since DMA was not enabled
	if vdp.vram[0] != 0 || vdp.vram[1] != 0 {
		t.Errorf("VRAM should be unchanged when DMA disabled, got 0x%02X%02X", vdp.vram[0], vdp.vram[1])
	}
}

// --- Scanline/interrupt tests ---

func TestVDP_VBlankEntry(t *testing.T) {
	vdp := makeTestVDP()
	// Enable V-int
	vdp.WriteControl(0, 0x8120)

	vdp.StartScanline(0)
	if vdp.vBlank {
		t.Error("vBlank should be false at line 0")
	}

	vInt := vdp.StartScanline(224)
	vdp.EndDisplay()
	if !vdp.vBlank {
		t.Error("vBlank should be true from the display end of line 224")
	}
	if !vInt {
		t.Error("vInt should fire at line 224 when enabled")
	}
}

// enterVBlankVInt runs line 224 up to its V-int point.
func enterVBlankVInt(vdp *VDP) {
	vdp.StartScanline(0)
	vInt := vdp.StartScanline(224)
	vdp.EndDisplay()
	if vInt {
		vdp.RaiseVInt()
	}
}

// The tests below follow the V-int request table in vdp_reference.md
// register $01, "V-int enable and pending interaction".

func TestVDP_VIntPointReportedOnVBlankLine(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8100) // IE0 = 0
	vdp.StartScanline(0)
	if vInt := vdp.StartScanline(223); vInt {
		t.Error("vInt reported on line 223")
	}
	if vInt := vdp.StartScanline(224); !vInt {
		t.Error("vInt point not reported on line 224 with IE0 = 0")
	}
}

func TestVDP_VIntRequestOnlyWhenEnabled(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8100) // IE0 = 0
	enterVBlankVInt(vdp)
	if vdp.vIntPending {
		t.Error("V-int request set with IE0 = 0")
	}
	if ipl := vdp.IPL(); ipl != 0 {
		t.Errorf("IPL = %d, want 0", ipl)
	}
	// The status bit is set regardless of IE0
	if status := vdp.ReadControl(0); status&(1<<7) == 0 {
		t.Error("status bit 7 not set at VBlank with IE0 = 0")
	}
}

func TestVDP_VIntNotRaisedByLaterEnable(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8100) // IE0 = 0 at the V-int point
	enterVBlankVInt(vdp)
	vdp.StartScanline(259)
	vdp.WriteControl(0, 0x8120) // IE0 = 1 later in the same V-blank
	if ipl := vdp.IPL(); ipl != 0 {
		t.Errorf("IPL = %d after enabling IE0 past the V-int point, want 0", ipl)
	}
}

func TestVDP_VIntRequestFollowsEnable(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8120)
	enterVBlankVInt(vdp)
	if ipl := vdp.IPL(); ipl != 6 {
		t.Fatalf("IPL = %d, want 6", ipl)
	}
	vdp.WriteControl(0, 0x8100)
	if ipl := vdp.IPL(); ipl != 0 {
		t.Errorf("IPL = %d with IE0 = 0, want 0", ipl)
	}
	vdp.WriteControl(0, 0x8120)
	if ipl := vdp.IPL(); ipl != 6 {
		t.Errorf("IPL = %d after setting IE0 again in the same V-blank, want 6", ipl)
	}
}

func TestVDP_VIntAcknowledgeClearsRequestNotStatus(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8120)
	enterVBlankVInt(vdp)
	vdp.AcknowledgeInterrupt(6)
	if ipl := vdp.IPL(); ipl != 0 {
		t.Errorf("IPL = %d after acknowledge, want 0", ipl)
	}
	vdp.WriteControl(0, 0x8100)
	vdp.WriteControl(0, 0x8120)
	if ipl := vdp.IPL(); ipl != 0 {
		t.Errorf("IPL = %d after re-enable following acknowledge, want 0", ipl)
	}
	// vdp_reference.md section 4: the acknowledge leaves status bit 7 set
	if status := vdp.ReadControl(0); status&(1<<7) == 0 {
		t.Error("status bit 7 cleared by the acknowledge")
	}
}

func TestVDP_VIntStatusReadKeepsRequest(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8120)
	enterVBlankVInt(vdp)
	if status := vdp.ReadControl(0); status&(1<<7) == 0 {
		t.Error("status bit 7 not set at the V-int")
	}
	if status := vdp.ReadControl(0); status&(1<<7) != 0 {
		t.Error("status bit 7 still set after a status read")
	}
	if ipl := vdp.IPL(); ipl != 6 {
		t.Errorf("IPL = %d after status read, want 6", ipl)
	}
}

func TestVDP_VIntRequestDroppedAtLine0(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8120)
	enterVBlankVInt(vdp)
	vdp.WriteControl(0, 0x8100) // not taken, IE0 cleared
	vdp.StartScanline(0)
	vdp.StartScanline(12)
	vdp.WriteControl(0, 0x8120)
	if ipl := vdp.IPL(); ipl != 0 {
		t.Errorf("IPL = %d in active display after an untaken V-int, want 0", ipl)
	}
}

func TestVDP_HIntRequestAndPriority(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8010) // IE1 = 1
	vdp.WriteControl(0, 0x8120) // IE0 = 1
	vdp.StartScanline(0)
	vdp.StepHIntCounter() // Register $0A is 0
	if ipl := vdp.IPL(); ipl != 4 {
		t.Errorf("IPL = %d with H-int requested, want 4", ipl)
	}
	vdp.WriteControl(0, 0x8000) // IE1 = 0
	if ipl := vdp.IPL(); ipl != 0 {
		t.Errorf("IPL = %d with IE1 = 0, want 0", ipl)
	}
	vdp.WriteControl(0, 0x8010)
	enterVBlankVInt(vdp)
	if ipl := vdp.IPL(); ipl != 6 {
		t.Errorf("IPL = %d with V-int and H-int requested, want 6", ipl)
	}
	vdp.AcknowledgeInterrupt(6)
	if ipl := vdp.IPL(); ipl != 4 {
		t.Errorf("IPL = %d after V-int acknowledge, want 4", ipl)
	}
	vdp.AcknowledgeInterrupt(4)
	if ipl := vdp.IPL(); ipl != 0 {
		t.Errorf("IPL = %d after H-int acknowledge, want 0", ipl)
	}
}

// hIntRaised starts line, runs the H-int counter at its display end and
// reports whether that made an H-int request.
func hIntRaised(vdp *VDP, line int) bool {
	vdp.StartScanline(line)
	vdp.hIntPending = false
	vdp.StepHIntCounter()
	return vdp.hIntPending
}

// TestVDP_HIntLines checks the lines of a frame with an H-int request: every
// register $0A + 1 lines, up to the first V-blank line.
func TestVDP_HIntLines(t *testing.T) {
	for _, interval := range []int{0, 1, 2, 31, 223, 224, 225, 255} {
		vdp := makeTestVDP()
		vdp.regs[0] = 0x10
		vdp.regs[10] = uint8(interval)
		for frame := 0; frame < 2; frame++ {
			for line := 0; line < vdp.totalScanlines(); line++ {
				want := line <= 224 && (line+1)%(interval+1) == 0
				if got := hIntRaised(vdp, line); got != want {
					t.Errorf("$0A = %d frame %d line %d: H-int %v, want %v", interval, frame, line, got, want)
				}
			}
		}
	}
}

// TestVDP_HIntCounterReloadAtDisplayEnd checks that a register $0A write
// during a line is used by the reload at that line's display end.
func TestVDP_HIntCounterReloadAtDisplayEnd(t *testing.T) {
	vdp := makeTestVDP()
	for line := 0; line < 223; line++ {
		hIntRaised(vdp, line)
	}
	vdp.StartScanline(223)
	vdp.regs[10] = 0xFF
	vdp.StepHIntCounter()
	if !vdp.hIntPending {
		t.Error("line 223: no H-int request")
	}
	if hIntRaised(vdp, 224) {
		t.Error("line 224: H-int request after $FF was written on line 223")
	}
}

// TestVDP_HIntRequestWithoutIE1 checks that a request is made with IE1 = 0,
// stays until its acknowledge and reaches the 68K when IE1 is set.
func TestVDP_HIntRequestWithoutIE1(t *testing.T) {
	for _, line := range []int{0, 100, 224} {
		vdp := makeTestVDP()
		vdp.StartScanline(0)
		vdp.StartScanline(line)
		vdp.StepHIntCounter()
		if ipl := vdp.IPL(); ipl != 0 {
			t.Errorf("line %d: IPL %d with IE1 = 0, want 0", line, ipl)
		}
		vdp.StartScanline(line + 1)
		vdp.WriteControl(0, 0x8010)
		if ipl := vdp.IPL(); ipl != 4 {
			t.Errorf("line %d: IPL %d after IE1 is set, want 4", line, ipl)
		}
		vdp.AcknowledgeInterrupt(4)
		if ipl := vdp.IPL(); ipl != 0 {
			t.Errorf("line %d: IPL %d after the acknowledge, want 0", line, ipl)
		}
	}
}

func TestVDP_VBlankClearsAtLine0(t *testing.T) {
	vdp := makeTestVDP()
	// Trigger vBlank
	vdp.StartScanline(0)
	vdp.StartScanline(224)
	vdp.EndDisplay()
	if !vdp.vBlank {
		t.Error("vBlank should be set")
	}
	// Start new frame
	vdp.StartScanline(0)
	if vdp.vBlank {
		t.Error("vBlank should be cleared at line 0")
	}
}

// --- NewVDP tests ---

func TestVDP_NewVDPNTSC(t *testing.T) {
	vdp := NewVDP(false)
	if vdp.isPAL {
		t.Error("expected NTSC")
	}
	if vdp.framebuffer == nil {
		t.Error("expected framebuffer to be allocated")
	}
}

func TestVDP_NewVDPPAL(t *testing.T) {
	vdp := NewVDP(true)
	if !vdp.isPAL {
		t.Error("expected PAL")
	}
}

func TestVDP_GetFramebuffer(t *testing.T) {
	vdp := makeTestVDP()
	fb := vdp.GetFramebuffer()
	expected := ScreenWidth * MaxScreenHeight * 4
	if len(fb) != expected {
		t.Errorf("expected framebuffer size %d, got %d", expected, len(fb))
	}
}

func TestVDP_GetStride(t *testing.T) {
	vdp := makeTestVDP()
	stride := vdp.GetStride()
	if stride != ScreenWidth*4 {
		t.Errorf("expected stride %d, got %d", ScreenWidth*4, stride)
	}
}

func TestVDP_RenderScanlineNoOp(t *testing.T) {
	vdp := makeTestVDP()
	// Should not panic
	vdp.RenderScanline(0)
	vdp.RenderScanline(223)
}

// --- H counter and HV counter latch tests ---

// testLineSystemCycles is a scanline width in system cycles (488 68K cycles).
const testLineSystemCycles = 488 * systemCyclesPerM68KCycle

// TestVDP_HCounter checks the H counter across a line: one count per 2 pixels
// from the line start, the jump in the blanking, and the line end, which cuts
// the last counts short in H32 and holds $FF in H40. A read past the line end
// is in the next line.
func TestVDP_HCounter(t *testing.T) {
	const ntsc, pal = 3416, 3399
	tests := []struct {
		name  string
		reg12 uint8
		width int
		pos   uint64
		want  uint8
	}{
		{"H32 line start", 0x00, ntsc, 0, 0x00},
		{"H32 first count end", 0x00, ntsc, 19, 0x00},
		{"H32 second count", 0x00, ntsc, 20, 0x01},
		{"H32 last displayed", 0x00, ntsc, 2559, 0x7F},
		{"H32 display end", 0x00, ntsc, 2560, 0x80},
		{"H32 before the jump", 0x00, ntsc, 0x94*20 - 1, 0x93},
		{"H32 after the jump", 0x00, ntsc, 0x94 * 20, 0xE9},
		{"H32 NTSC line end", 0x00, ntsc, ntsc - 1, 0xFF},
		{"H32 PAL line end", 0x00, pal, pal - 1, 0xFE},
		{"H32 next line", 0x00, ntsc, ntsc + 40, 0x02},
		{"H40 line start", 0x81, ntsc, 0, 0x00},
		{"H40 second count", 0x81, ntsc, 16, 0x01},
		{"H40 last displayed", 0x81, ntsc, 2559, 0x9F},
		{"H40 display end", 0x81, ntsc, 2560, 0xA0},
		{"H40 before the jump", 0x81, ntsc, 0xB7*16 - 1, 0xB6},
		{"H40 after the jump", 0x81, ntsc, 0xB7 * 16, 0xE4},
		{"H40 last count", 0x81, ntsc, 3360, 0xFF},
		{"H40 NTSC line end", 0x81, ntsc, ntsc - 1, 0xFF},
		{"H40 PAL line end", 0x81, pal, pal - 1, 0xFF},
		{"H40 next line", 0x81, pal, pal + 32, 0x02},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vdp := makeTestVDP()
			vdp.regs[12] = tt.reg12
			vdp.BeginScanline(1000, tt.width)
			if h := uint8(vdp.ReadHVCounterAtCycle(1000 + tt.pos)); h != tt.want {
				t.Errorf("H counter at %d = $%02X, want $%02X", tt.pos, h, tt.want)
			}
		})
	}
}

// TestVDP_HBlankFlag checks that HB is set from the display end to the line
// end.
func TestVDP_HBlankFlag(t *testing.T) {
	const width = 3416
	vdp := makeTestVDP()
	if vdp.ReadControl(3000)&(1<<2) != 0 {
		t.Error("HB set before the first line")
	}
	vdp.BeginScanline(1000, width)
	for _, tt := range []struct {
		pos  uint64
		want bool
	}{
		{0, false}, {2559, false}, {2560, true}, {width - 1, true}, {width, false},
	} {
		if got := vdp.ReadControl(1000+tt.pos)&(1<<2) != 0; got != tt.want {
			t.Errorf("HB at %d = %v, want %v", tt.pos, got, tt.want)
		}
	}
}

// TestVDP_CycleToPixel checks the pixel of a write during the line. From the
// display end on it is the width, past the last pixel.
func TestVDP_CycleToPixel(t *testing.T) {
	tests := []struct {
		reg12 uint8
		pos   uint64
		want  int
	}{
		{0x00, 0, 0}, {0x00, 9, 0}, {0x00, 10, 1}, {0x00, 2559, 255},
		{0x00, 2560, 256}, {0x00, 3500, 256},
		{0x81, 0, 0}, {0x81, 7, 0}, {0x81, 8, 1}, {0x81, 2559, 319},
		{0x81, 2560, 320}, {0x81, 3500, 320},
	}
	vdp := makeTestVDP()
	vdp.BeginScanline(1000, 3416)
	for _, tt := range tests {
		vdp.regs[12] = tt.reg12
		if got := vdp.cycleToPixel(1000 + tt.pos); got != tt.want {
			t.Errorf("reg 12 $%02X position %d: pixel %d, want %d", tt.reg12, tt.pos, got, tt.want)
		}
	}
	if got := vdp.cycleToPixel(900); got != 0 {
		t.Errorf("before the line: pixel %d, want 0", got)
	}
}

func TestVDP_HVCounter_BothComponents(t *testing.T) {
	vdp := makeTestVDP()
	vdp.StartScanline(42)
	vdp.BeginScanline(0, testLineSystemCycles)
	at := uint64(400 * systemCyclesPerM68KCycle)

	hv := vdp.ReadHVCounterAtCycle(at)
	if vCount := hv >> 8; vCount != 42 {
		t.Errorf("expected V counter=42, got %d", vCount)
	}
	if hCount, want := hv&0xFF, uint16(vdp.hCounterFromCycle(at)); hCount != want {
		t.Errorf("expected H counter=0x%02X, got 0x%02X", want, hCount)
	}
}

func TestVDP_HVCounterLatch_Enabled(t *testing.T) {
	vdp := makeTestVDP()

	// Enable HV counter latch (reg 0 bit 1)
	vdp.WriteControl(0, 0x8002)

	// Set up state and latch it
	vdp.StartScanline(10)
	vdp.BeginScanline(0, testLineSystemCycles)
	vdp.LatchHVCounter(100 * systemCyclesPerM68KCycle)

	latchedHV := vdp.ReadHVCounterAtCycle(100 * systemCyclesPerM68KCycle)

	// Change counters
	vdp.StartScanline(50)

	// Should still return latched value
	if readHV := vdp.ReadHVCounterAtCycle(400 * systemCyclesPerM68KCycle); readHV != latchedHV {
		t.Errorf("expected latched value 0x%04X, got 0x%04X", latchedHV, readHV)
	}
}

func TestVDP_HVCounterLatch_Disabled(t *testing.T) {
	vdp := makeTestVDP()

	// Latch NOT enabled (reg 0 bit 1 = 0)
	vdp.WriteControl(0, 0x8000)

	vdp.StartScanline(10)
	vdp.BeginScanline(0, testLineSystemCycles)
	vdp.LatchHVCounter(100 * systemCyclesPerM68KCycle) // should not latch

	firstHV := vdp.ReadHVCounterAtCycle(100 * systemCyclesPerM68KCycle)

	// Change counters
	vdp.StartScanline(50)

	// Should return live value, not latched
	if readHV := vdp.ReadHVCounterAtCycle(400 * systemCyclesPerM68KCycle); readHV == firstHV {
		t.Error("without latch, the HV counter read should return the live value")
	}
}

func TestVDP_HVCounterLatch_ReleaseOnRegWrite(t *testing.T) {
	vdp := makeTestVDP()

	// Enable latch
	vdp.WriteControl(0, 0x8002)
	vdp.StartScanline(10)
	vdp.BeginScanline(0, testLineSystemCycles)
	vdp.LatchHVCounter(100 * systemCyclesPerM68KCycle)

	latchedHV := vdp.ReadHVCounterAtCycle(100 * systemCyclesPerM68KCycle)

	// Change counters
	vdp.StartScanline(50)

	// Release latch: write reg 0 with bit 1 clear
	vdp.WriteControl(0, 0x8000)

	// Should now return live value
	if readHV := vdp.ReadHVCounterAtCycle(400 * systemCyclesPerM68KCycle); readHV == latchedHV {
		t.Error("after latch release, should return live HV value")
	}
}

// --- Interlace mode tests ---

func TestVDP_InterlaceMode_Detection(t *testing.T) {
	vdp := makeTestVDP()

	// Default: no interlace (bits 2:1 = 00)
	if vdp.interlaceMode() != 0 {
		t.Errorf("expected interlace mode 0, got %d", vdp.interlaceMode())
	}

	// Interlace normal: bits 2:1 = 01 -> reg12 bit 1
	vdp.regs[12] = 0x02
	if vdp.interlaceMode() != 1 {
		t.Errorf("expected interlace mode 1, got %d", vdp.interlaceMode())
	}

	// Interlace double-res: bits 2:1 = 11 -> reg12 bits 2 and 1
	vdp.regs[12] = 0x06
	if vdp.interlaceMode() != 3 {
		t.Errorf("expected interlace mode 3, got %d", vdp.interlaceMode())
	}
	if !vdp.interlaceDoubleRes() {
		t.Error("expected interlaceDoubleRes() == true")
	}
}

func TestVDP_InterlaceMode_OddFieldStatusBit(t *testing.T) {
	vdp := makeTestVDP()

	// No interlace: bit 4 should always be 0 regardless of oddField
	vdp.StartScanline(0)
	status := vdp.ReadControl(0)
	if status&(1<<4) != 0 {
		t.Error("ODD bit should be 0 when interlace is off")
	}

	// Enable interlace mode 1
	vdp.regs[12] = 0x02
	vdp.oddField = true
	status = vdp.ReadControl(0)
	if status&(1<<4) == 0 {
		t.Error("ODD bit should be set when interlace is on and oddField is true")
	}

	vdp.oddField = false
	status = vdp.ReadControl(0)
	if status&(1<<4) != 0 {
		t.Error("ODD bit should be clear when oddField is false")
	}

	// Interlace double-res mode
	vdp.regs[12] = 0x06
	vdp.oddField = true
	status = vdp.ReadControl(0)
	if status&(1<<4) == 0 {
		t.Error("ODD bit should be set in double-res interlace with oddField true")
	}
}

func TestVDP_InterlaceMode2_FieldToggle(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x06 // interlace double-res

	initial := vdp.oddField

	// oddField should NOT toggle at line 0 (start of active display)
	vdp.StartScanline(0)
	if vdp.oddField != initial {
		t.Error("oddField should not toggle at line 0")
	}

	// oddField toggles at VBlank start (line == activeHeight)
	activeHeight := vdp.ActiveHeight()
	vdp.StartScanline(activeHeight)
	vdp.EndDisplay()
	if vdp.oddField == initial {
		t.Error("oddField should toggle at VBlank start")
	}

	// The VBlank start of the next frame toggles back
	vdp.StartScanline(0)
	vdp.StartScanline(activeHeight)
	vdp.EndDisplay()
	if vdp.oddField != initial {
		t.Error("oddField should toggle again on next VBlank start")
	}
}

func TestVDP_InterlaceMode2_FramebufferHeight(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x06

	// Framebuffer should support 480 rows
	fb := vdp.GetFramebuffer()
	expected := ScreenWidth * MaxScreenHeight * 4
	if len(fb) != expected {
		t.Errorf("expected framebuffer size %d, got %d", expected, len(fb))
	}
}

func TestVDP_InterlaceMode2_RenderHeight(t *testing.T) {
	vdp := makeTestVDP()

	// Normal: 224
	if vdp.RenderHeight() != 224 {
		t.Errorf("expected render height 224, got %d", vdp.RenderHeight())
	}

	// Interlace double-res: 448, from the next frame on
	vdp.regs[12] = 0x06
	if vdp.RenderHeight() != 224 {
		t.Errorf("render height changed during the frame: %d", vdp.RenderHeight())
	}
	vdp.StartScanline(0)
	if vdp.RenderHeight() != 448 {
		t.Errorf("expected render height 448, got %d", vdp.RenderHeight())
	}

	// V30 + interlace double-res: 480
	vdp.regs[1] = 0x08
	vdp.StartScanline(0)
	if vdp.RenderHeight() != 480 {
		t.Errorf("expected render height 480, got %d", vdp.RenderHeight())
	}
}

func TestVDP_InterlaceMode2_TileAddressing(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x06 // interlace double-res: 64-byte tiles, 16 rows

	if vdp.tileSize() != 64 {
		t.Errorf("expected tile size 64, got %d", vdp.tileSize())
	}
	if vdp.tileRows() != 16 {
		t.Errorf("expected 16 tile rows, got %d", vdp.tileRows())
	}

	// Write a 16-row tile at tile index 0 (address 0)
	// Row 0: all color 1
	vdp.vram[0] = 0x11
	vdp.vram[1] = 0x11
	vdp.vram[2] = 0x11
	vdp.vram[3] = 0x11
	// Row 15: all color 2 (at byte offset 15*4=60)
	vdp.vram[60] = 0x22
	vdp.vram[61] = 0x22
	vdp.vram[62] = 0x22
	vdp.vram[63] = 0x22

	// Read row 0 pixel
	c := tilePixel(vdp, 0, 0, false, false)
	if c != 1 {
		t.Errorf("expected color 1 at row 0, got %d", c)
	}

	// Read row 15 pixel
	c = tilePixel(vdp, 0, 15, false, false)
	if c != 2 {
		t.Errorf("expected color 2 at row 15, got %d", c)
	}

	// VFlip: row 0 should read row 15 (16-row flip)
	c = tilePixel(vdp, 0, 0, false, true)
	if c != 2 {
		t.Errorf("expected color 2 at row 0 with VFlip, got %d", c)
	}
}

func TestVDP_InterlaceMode2_RenderScanline(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x87 // H40 + interlace double-res
	vdp.regs[1] = 0x40  // display enabled

	// Set backdrop to color 1 = pure red
	vdp.regs[7] = 0x01
	setCRAM(vdp, 1, 0x000E)

	pix := vdp.framebuffer
	stride := ScreenWidth * 4

	// Even field: scanline 0 -> fb row 0 or 1 depending on oddField
	vdp.StartScanline(0) // toggles oddField
	field := vdp.oddField
	vdp.RenderScanline(0)

	expectedRow := 0
	if field {
		expectedRow = 1
	}

	p := expectedRow * stride
	if pix[p] != 255 || pix[p+1] != 0 || pix[p+2] != 0 {
		t.Errorf("expected red at fb row %d, got (%d,%d,%d)", expectedRow, pix[p], pix[p+1], pix[p+2])
	}
}

func TestVDP_HVCounter_InterlaceMode1(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x02 // interlace mode 1

	// Line 10, even field: V=10, V8=0
	// Output V byte = (10 & 0xFE) | 0 = 0x0A
	vdp.StartScanline(10)
	vdp.oddField = false
	hv := vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	vByte := hv >> 8
	if vByte != 0x0A {
		t.Errorf("mode 1, line 10, even: expected V=0x0A, got 0x%02X", vByte)
	}

	// Line 10, odd field: V=10, V8=1
	// Output V byte = (10 & 0xFE) | 1 = 0x0B
	vdp.oddField = true
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	vByte = hv >> 8
	if vByte != 0x0B {
		t.Errorf("mode 1, line 10, odd: expected V=0x0B, got 0x%02X", vByte)
	}

	// Line 11, even field: V=11, V8=0
	// Output V byte = (11 & 0xFE) | 0 = 0x0A (bit 0 of V dropped, replaced by V8=0)
	vdp.StartScanline(11)
	vdp.oddField = false
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	vByte = hv >> 8
	if vByte != 0x0A {
		t.Errorf("mode 1, line 11, even: expected V=0x0A, got 0x%02X", vByte)
	}

	// Line 11, odd field: V=11, V8=1
	// Output V byte = (11 & 0xFE) | 1 = 0x0B
	vdp.oddField = true
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	vByte = hv >> 8
	if vByte != 0x0B {
		t.Errorf("mode 1, line 11, odd: expected V=0x0B, got 0x%02X", vByte)
	}
}

func TestVDP_HVCounter_InterlaceMode3(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x06 // interlace mode 3 (double-res)

	// Line 0, even field: doubled V = 0*2+0 = 0
	// Output = (0 & 0xFE) | (0>>8) = 0x00
	vdp.StartScanline(0)
	vdp.oddField = false
	hv := vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	vByte := hv >> 8
	if vByte != 0x00 {
		t.Errorf("mode 3, line 0, even: expected V=0x00, got 0x%02X", vByte)
	}

	// Line 1, even field: doubled V = 1*2+0 = 2
	// Output = (2 & 0xFE) | (2>>8) = 0x02
	vdp.StartScanline(1)
	vdp.oddField = false
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	vByte = hv >> 8
	if vByte != 0x02 {
		t.Errorf("mode 3, line 1, even: expected V=0x02, got 0x%02X", vByte)
	}

	// Line 128, even field: doubled V = 128*2+0 = 256 = 0x100
	// Output = (0x100 & 0xFE) | (0x100>>8) = 0x00 | 0x01 = 0x01
	vdp.StartScanline(128)
	vdp.oddField = false
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	vByte = hv >> 8
	if vByte != 0x01 {
		t.Errorf("mode 3, line 128, even: expected V=0x01, got 0x%02X", vByte)
	}

	// Line 128, odd field: doubled V = 128*2+1 = 257 = 0x101
	// Output = (0x101 & 0xFE) | (0x101>>8) = 0x00 | 0x01 = 0x01
	vdp.oddField = true
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	vByte = hv >> 8
	if vByte != 0x01 {
		t.Errorf("mode 3, line 128, odd: expected V=0x01, got 0x%02X", vByte)
	}
}

func TestVDP_HVCounter_NonInterlaceUnchanged(t *testing.T) {
	vdp := makeTestVDP()
	// No interlace (default)

	vdp.StartScanline(42)
	hv := vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	vByte := hv >> 8
	if vByte != 42 {
		t.Errorf("non-interlace, line 42: expected V=42, got %d", vByte)
	}

	// oddField should have no effect on readout
	vdp.oddField = true
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	vByte = hv >> 8
	if vByte != 42 {
		t.Errorf("non-interlace, line 42, oddField=true: expected V=42, got %d", vByte)
	}
}

func TestVDP_HVCounter_InterlaceLatch(t *testing.T) {
	vdp := makeTestVDP()
	vdp.regs[12] = 0x02         // interlace mode 1
	vdp.WriteControl(0, 0x8002) // enable HV latch

	vdp.StartScanline(10)
	vdp.oddField = true
	vdp.LatchHVCounter(displayEndSystemCycles)

	// Latched value should use interlace formatting
	// V=10, V8=1: output = (10 & 0xFE) | 1 = 0x0B
	hv := vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	vByte := hv >> 8
	if vByte != 0x0B {
		t.Errorf("latched interlace mode 1: expected V=0x0B, got 0x%02X", vByte)
	}

	// Changing state shouldn't affect the latched value
	vdp.StartScanline(50)
	vdp.oddField = false
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	if hv>>8 != 0x0B {
		t.Errorf("latched value should persist, expected V=0x0B, got 0x%02X", hv>>8)
	}
}

func TestVDP_NormalMode_Unchanged(t *testing.T) {
	vdp := makeTestVDP()
	// Normal mode (no interlace)
	vdp.regs[12] = 0x81 // H40 only
	vdp.regs[1] = 0x40  // display enabled

	// Set backdrop to color 1 = pure red
	vdp.regs[7] = 0x01
	setCRAM(vdp, 1, 0x000E)

	vdp.RenderScanline(0)

	pix := vdp.framebuffer
	// In normal mode, scanline 0 writes to fb row 0
	if pix[0] != 255 || pix[1] != 0 || pix[2] != 0 {
		t.Errorf("expected red at fb row 0, got (%d,%d,%d)", pix[0], pix[1], pix[2])
	}
}

// --- VRAM odd-address byte-swap tests ---

func TestVDP_VRAMWrite_OddAddress_ByteSwap(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8F02) // auto-increment 2

	// Set up VRAM write at odd address 0x0001
	vdp.WriteControl(0, 0x4001) // addr low = 0x0001
	vdp.WriteControl(0, 0x0000) // VRAM write

	vdp.WriteData(0, 0xABCD)

	// Odd address write: word-aligned address = 0x0000
	// Bytes are swapped: vram[0] = low byte (0xCD), vram[1] = high byte (0xAB)
	if vdp.vram[0] != 0xCD {
		t.Errorf("expected vram[0]=0xCD, got 0x%02X", vdp.vram[0])
	}
	if vdp.vram[1] != 0xAB {
		t.Errorf("expected vram[1]=0xAB, got 0x%02X", vdp.vram[1])
	}
}

func TestVDP_VRAMWrite_EvenAddress_Normal(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8F02)

	// VRAM write at even address 0x0000
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0000)

	vdp.WriteData(0, 0xABCD)

	// Even address: normal byte order
	if vdp.vram[0] != 0xAB {
		t.Errorf("expected vram[0]=0xAB, got 0x%02X", vdp.vram[0])
	}
	if vdp.vram[1] != 0xCD {
		t.Errorf("expected vram[1]=0xCD, got 0x%02X", vdp.vram[1])
	}
}

// --- Active height tests ---

// TestVDP_ActiveHeightFixedForFrame checks that a V30 change during a frame
// does not add or skip a V-blank entry in that frame, and that the next
// frame uses the new height.
func TestVDP_ActiveHeightFixedForFrame(t *testing.T) {
	const v28, v30 = 0x04, 0x0C
	tests := []struct {
		name        string
		start, next uint8
		changeLine  int
		wantLine    int
		wantNext    int
	}{
		{"set in display", v28, v30, 100, 224, 240},
		{"set on the V-blank line", v28, v30, 225, 224, 240},
		{"set before line 240", v28, v30, 239, 224, 240},
		{"cleared in display", v30, v28, 100, 240, 224},
		{"cleared after line 224", v30, v28, 230, 240, 224},
		{"cleared before line 240", v30, v28, 239, 240, 224},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			vdp := NewVDP(true)
			vdp.regs[1] = tc.start

			// runFrame returns the lines that entered V-blank.
			runFrame := func(changeLine int) []int {
				var entries []int
				for line := 0; line < vdp.totalScanlines(); line++ {
					if line == changeLine {
						vdp.regs[1] = tc.next
					}
					field := vdp.oddField
					vInt := vdp.StartScanline(line)
					vdp.EndDisplay()
					if vInt != (vdp.oddField != field) {
						t.Errorf("line %d: V-int %v but field toggle %v", line, vInt, vdp.oddField != field)
					}
					if vInt {
						entries = append(entries, line)
					}
				}
				return entries
			}

			if got := runFrame(tc.changeLine); len(got) != 1 || got[0] != tc.wantLine {
				t.Errorf("frame with the change: V-blank entered on lines %v, want [%d]", got, tc.wantLine)
			}
			if got := runFrame(-1); len(got) != 1 || got[0] != tc.wantNext {
				t.Errorf("next frame: V-blank entered on lines %v, want [%d]", got, tc.wantNext)
			}
		})
	}
}

// TestVDP_DMAEndUsesFrameHeight checks that a V30 change during a frame
// does not move the V-blank start used to time a DMA in that frame.
func TestVDP_DMAEndUsesFrameHeight(t *testing.T) {
	// A DMA long enough to run from line 220 into V-blank.
	dmaEnd := func(changed bool) uint64 {
		vdp := NewVDP(true)
		vdp.regs[1] = 0x44 // display on, V28
		vdp.StartScanline(0)
		vdp.StartScanline(220)
		vdp.BeginScanline(0, 3400)
		if changed {
			vdp.regs[1] |= 0x08
		}
		return vdp.dmaCalcEndCycle(0, 2000, 0)
	}
	if got, want := dmaEnd(true), dmaEnd(false); got != want {
		t.Errorf("DMA end after a V30 change = %d, want %d", got, want)
	}
}

// --- PAL V30 V-counter tests ---

func TestVDP_PAL_V30_VCounter_ActiveLines(t *testing.T) {
	vdp := NewVDP(true) // PAL
	vdp.regs[1] = 0x08  // V30 mode

	// Lines 0-239 should map directly
	for _, line := range []int{0, 100, 239} {
		vdp.StartScanline(line)
		hv := vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
		v := hv >> 8
		if v != uint16(line) {
			t.Errorf("PAL V30 line %d: expected V=%d, got %d", line, line, v)
		}
	}
}

func TestVDP_PAL_V30_VCounter_Jump(t *testing.T) {
	vdp := NewVDP(true)
	vdp.regs[1] = 0x08

	// Line 266 should be 0x0A (266 & 0xFF = 10 = 0x0A)
	vdp.StartScanline(266)
	hv := vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	v := hv >> 8
	if v != 0x0A {
		t.Errorf("PAL V30 line 266: expected V=0x0A, got 0x%02X", v)
	}

	// Line 267 should jump to 0xD2
	vdp.StartScanline(267)
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	v = hv >> 8
	if v != 0xD2 {
		t.Errorf("PAL V30 line 267: expected V=0xD2, got 0x%02X", v)
	}

	// Line 312 should be 0xFF (0xD2 + (312-267) = 0xD2 + 45 = 0xFF)
	vdp.StartScanline(312)
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	v = hv >> 8
	if v != 0xFF {
		t.Errorf("PAL V30 line 312: expected V=0xFF, got 0x%02X", v)
	}
}

func TestVDP_PAL_V28_VCounter_Unchanged(t *testing.T) {
	vdp := NewVDP(true)
	// V28 mode (V30 bit not set)

	// Line 258: should be 0x02 (258 & 0xFF)
	vdp.StartScanline(258)
	hv := vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	v := hv >> 8
	if v != 0x02 {
		t.Errorf("PAL V28 line 258: expected V=0x02, got 0x%02X", v)
	}

	// Line 259: should jump to 0xCA
	vdp.StartScanline(259)
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	v = hv >> 8
	if v != 0xCA {
		t.Errorf("PAL V28 line 259: expected V=0xCA, got 0x%02X", v)
	}
}

func TestVDP_NTSC_VCounter_Unchanged(t *testing.T) {
	vdp := NewVDP(false) // NTSC

	// Line 234: should be 234
	vdp.StartScanline(234)
	hv := vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	v := hv >> 8
	if v != 234 {
		t.Errorf("NTSC line 234: expected V=234, got %d", v)
	}

	// Line 235: should jump to 0xE5
	vdp.StartScanline(235)
	hv = vdp.ReadHVCounterAtCycle(displayEndSystemCycles)
	v = hv >> 8
	if v != 0xE5 {
		t.Errorf("NTSC line 235: expected V=0xE5, got 0x%02X", v)
	}
}

// --- Cycle-accurate HV counter tests ---

// TestVDP_VCounterAdvance checks that the V counter advances at the display
// end: a read before it returns the previous line's value, also for a read
// past the line end, which is in the next line.
func TestVDP_VCounterAdvance(t *testing.T) {
	const width = 3416
	vdp := makeTestVDP()
	runTo := func(last int) {
		for line := 0; line <= last; line++ {
			vdp.StartScanline(line)
			vdp.BeginScanline(uint64(line)*width, width)
		}
	}
	check := func(line int, before, after uint16) {
		t.Helper()
		start := uint64(line) * width
		for _, tt := range []struct {
			pos  uint64
			want uint16
		}{
			{0, before}, {displayEndSystemCycles - 1, before},
			{displayEndSystemCycles, after}, {width - 1, after}, {width + 10, after},
		} {
			if got := vdp.ReadHVCounterAtCycle(start+tt.pos) >> 8; got != tt.want {
				t.Errorf("line %d position %d: V counter $%02X, want $%02X", line, tt.pos, got, tt.want)
			}
		}
	}

	runTo(100)
	check(100, 99, 100)
	runTo(224)
	check(224, 0xDF, 0xE0)
	runTo(235)
	check(235, 0xEA, 0xE5)
	runTo(261)
	check(261, 0xFE, 0xFF)
	runTo(0)
	check(0, 0xFF, 0x00)

	// The latch takes the same value.
	runTo(50)
	vdp.regs[0] = 0x02
	vdp.LatchHVCounter(50*width + 100)
	if got := vdp.ReadHVCounterAtCycle(50*width+3000) >> 8; got != 49 {
		t.Errorf("latched before the display end: V counter %d, want 49", got)
	}
}

func TestVDP_ReadHVCounterAtCycle_Latched(t *testing.T) {
	vdp := makeTestVDP()
	// Enable HV counter latch
	vdp.WriteControl(0, 0x8002)

	vdp.StartScanline(10)
	vdp.BeginScanline(1000, 488)
	vdp.LatchHVCounter(1100)

	latchedHV := vdp.ReadHVCounterAtCycle(1000)

	// Move to different position
	vdp.StartScanline(50)
	vdp.BeginScanline(2000, 488)

	// Should still return latched value
	readHV := vdp.ReadHVCounterAtCycle(2200)
	if readHV != latchedHV {
		t.Errorf("expected latched value 0x%04X, got 0x%04X", latchedHV, readHV)
	}
}

func TestVDP_ReadHVCounterAtCycle_NoTracking(t *testing.T) {
	vdp := makeTestVDP()
	vdp.StartScanline(10)
	// Don't call BeginScanline - scanlineTotalCycles remains 0

	// No line timing yet: H reads 0
	if h := vdp.ReadHVCounterAtCycle(500) & 0xFF; h != 0 {
		t.Errorf("with no line timing, expected H=0, got 0x%02X", h)
	}
}

func TestVDP_ReadHVCounterAtCycle_BeforeLineStart(t *testing.T) {
	vdp := makeTestVDP()
	vdp.StartScanline(10)
	vdp.BeginScanline(1000, testLineSystemCycles)

	// A time before the line start reads H=0 and no HBlank
	if h := vdp.ReadHVCounterAtCycle(900) & 0xFF; h != 0 {
		t.Errorf("before line start, expected H=0, got 0x%02X", h)
	}
	if vdp.isHBlankAtCycle(900) {
		t.Error("before line start, HBlank should be clear")
	}
}

// --- VRAM 8-bit read tests ---

func TestVDP_VRAM8BitRead(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8F02) // auto-increment 2

	// Write known data to VRAM at address 0
	vdp.vram[0] = 0xAB
	vdp.vram[1] = 0xCD

	// Set up VRAM 8-bit read (code = 0x0C)
	// CD1:CD0 = 00 -> first word = 0x0000
	vdp.WriteControl(0, 0x0000)
	// CD5:CD4:CD3:CD2 = 0011 -> second word bits 5:2 = 0x0C -> (0x0C >> 2) << 2 = 0x000C in position -> 0x0030
	vdp.WriteControl(0, 0x0030)

	val := vdp.ReadData()
	// VRAM 8-bit read: byte at address^1 in low byte
	// Address 0: reads vram[0^1] = vram[1] = 0xCD
	if val != 0x00CD {
		t.Errorf("expected 0x00CD, got 0x%04X", val)
	}
}

func TestVDP_VRAM8BitRead_AutoIncrement(t *testing.T) {
	vdp := makeTestVDP()
	vdp.WriteControl(0, 0x8F02) // auto-increment 2

	vdp.vram[0] = 0x11
	vdp.vram[1] = 0x22
	vdp.vram[2] = 0x33
	vdp.vram[3] = 0x44

	// VRAM 8-bit read at address 0
	vdp.WriteControl(0, 0x0000)
	vdp.WriteControl(0, 0x0030)

	val1 := vdp.ReadData() // reads from addr 0, then increments by 2
	val2 := vdp.ReadData() // reads from addr 2

	// First read: vram[0^1] = vram[1] = 0x22
	if val1 != 0x0022 {
		t.Errorf("first read: expected 0x0022, got 0x%04X", val1)
	}
	// Second read: vram[2^1] = vram[3] = 0x44
	if val2 != 0x0044 {
		t.Errorf("second read: expected 0x0044, got 0x%04X", val2)
	}
}

func TestVDP_H40Mode(t *testing.T) {
	tests := []struct {
		name string
		reg  uint8
		want bool
	}{
		{"both bits set (0x81) = H40", 0x81, true},
		{"no bits set = H32", 0x00, false},
		{"only bit 7 set = H32", 0x80, false},
		{"only bit 0 set = H40", 0x01, true},
		{"both bits plus others = H40", 0xFF, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vdp := makeTestVDP()
			vdp.regs[12] = tt.reg
			if got := vdp.h40Mode(); got != tt.want {
				t.Errorf("h40Mode() with reg[12]=0x%02X: got %v, want %v", tt.reg, got, tt.want)
			}
		})
	}
}

func TestVDP_ReadControl_HBlankCycleAware(t *testing.T) {
	vdp := makeTestVDP()
	vdp.BeginScanline(1000, testLineSystemCycles)

	// Mid-scanline (active): bit 2 should be clear
	status := vdp.ReadControl(1100)
	if status&(1<<2) != 0 {
		t.Error("HBlank bit should be clear during active display")
	}

	// Late scanline (HBlank): bit 2 should be set
	// ReadControl clears writePending/vIntPending, but not hBlank-related state
	status = vdp.ReadControl(1000 + displayEndSystemCycles)
	if status&(1<<2) == 0 {
		t.Error("HBlank bit should be set during HBlank portion of scanline")
	}

	// Verify the upper bits are unaffected (FIFO empty)
	if status&0xFE00 != 0x0200 {
		t.Errorf("expected upper bits 0x0200, got 0x%04X", status&0xFE00)
	}
}

// --- DMA busy duration tests ---

func TestVDP_dmaBytesPerLine(t *testing.T) {
	// Throughput table: mode x H-mode x blank
	tests := []struct {
		name  string
		mode  int
		h40   bool
		blank bool
		want  int
	}{
		{"68K H32 active", 0, false, false, 16},
		{"68K H32 blank", 0, false, true, 167},
		{"68K H40 active", 0, true, false, 18},
		{"68K H40 blank", 0, true, true, 205},
		{"Fill H32 active", 1, false, false, 15},
		{"Fill H32 blank", 1, false, true, 166},
		{"Fill H40 active", 1, true, false, 17},
		{"Fill H40 blank", 1, true, true, 204},
		{"Copy H32 active", 2, false, false, 8},
		{"Copy H32 blank", 2, false, true, 83},
		{"Copy H40 active", 2, true, false, 9},
		{"Copy H40 blank", 2, true, true, 102},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vdp := makeTestVDP()
			if tt.h40 {
				vdp.regs[12] = 0x81
			}
			got := vdp.dmaBytesPerLine(tt.mode, tt.blank)
			if got != tt.want {
				t.Errorf("dmaBytesPerLine(%d, %v) = %d, want %d", tt.mode, tt.blank, got, tt.want)
			}
		})
	}
}

func TestVDP_DMA68K_BusyDuration(t *testing.T) {
	vdp := makeTestVDP()
	bus := &mockBusReader{data: make(map[uint32]uint16)}
	for i := uint32(0); i < 20; i += 2 {
		bus.data[i] = 0x1234
	}
	vdp.SetBus(bus)

	// H40 active display
	vdp.regs[12] = 0x81
	vdp.vBlank = false

	// Set up scanline timing: 488 cycles/line
	triggerCycle := uint64(1000)
	vdp.BeginScanline(triggerCycle, 488)

	// Enable DMA + display
	vdp.WriteControl(triggerCycle, 0x8154)
	vdp.WriteControl(triggerCycle, 0x8F02)
	// DMA length = 9 words -> 18 bytes; H40 active = 18 bytes/line = 488 cycles
	vdp.WriteControl(triggerCycle, 0x9309)
	vdp.WriteControl(triggerCycle, 0x9400)
	vdp.WriteControl(triggerCycle, 0x9500)
	vdp.WriteControl(triggerCycle, 0x9600)
	vdp.WriteControl(triggerCycle, 0x9700)

	// Trigger DMA: VRAM write at address 0x0000 with CD5=1
	vdp.WriteControl(triggerCycle, 0x4000)
	vdp.WriteControl(triggerCycle, 0x0080)

	// DMA should be busy at triggerCycle (1000 < 1000+488=1488)
	status := vdp.ReadControl(triggerCycle)
	if status&(1<<1) == 0 {
		t.Error("DMA should be busy at trigger cycle")
	}

	// DMA should be busy at triggerCycle+487 (1487 < 1488)
	status = vdp.ReadControl(triggerCycle + 487)
	if status&(1<<1) == 0 {
		t.Error("DMA should be busy at trigger+487")
	}

	// DMA should be done at triggerCycle+488 (1488 >= 1488)
	status = vdp.ReadControl(triggerCycle + 488)
	if status&(1<<1) != 0 {
		t.Error("DMA should not be busy at trigger+488")
	}
}

// TestVDP_DMAFill_BusyBeforeData checks that a fill reads as busy from its
// command on, before the data write that starts it.
func TestVDP_DMAFill_BusyBeforeData(t *testing.T) {
	vdp := makeTestVDP()
	cycle := uint64(1000)
	vdp.BeginScanline(cycle, 3420)
	busy := func() bool { return vdp.ReadControl(cycle)&(1<<1) != 0 }

	vdp.WriteControl(cycle, 0x8154)
	vdp.WriteControl(cycle, 0x8F01)
	vdp.WriteControl(cycle, 0x9304)
	vdp.WriteControl(cycle, 0x9400)
	vdp.WriteControl(cycle, 0x9780)
	if busy() {
		t.Error("busy before the fill command")
	}

	vdp.WriteControl(cycle, 0x4000)
	vdp.WriteControl(cycle, 0x0080)
	if !busy() {
		t.Error("not busy after the fill command")
	}
	cycle += 3000
	if !busy() {
		t.Error("not busy while waiting for the data write")
	}

	vdp.WriteData(cycle, 0xFF00)
	cycle = vdp.dmaEndCycle
	if busy() {
		t.Error("busy after the end of the fill")
	}
}

func TestVDP_DMAFill_BusyDuration(t *testing.T) {
	vdp := makeTestVDP()

	// H40 active display
	vdp.regs[12] = 0x81
	vdp.vBlank = false

	triggerCycle := uint64(1000)
	vdp.BeginScanline(triggerCycle, 488)

	// Enable DMA + display
	vdp.WriteControl(triggerCycle, 0x8154)
	vdp.WriteControl(triggerCycle, 0x8F01)
	// DMA length = 17 bytes; H40 active fill = 17 bytes/line = 488 cycles
	vdp.WriteControl(triggerCycle, 0x9311)
	vdp.WriteControl(triggerCycle, 0x9400)
	// DMA fill mode: reg 23 bits 7:6 = 10
	vdp.WriteControl(triggerCycle, 0x9780)

	// Set up VRAM write at address 0x0000 with CD5=1
	vdp.WriteControl(triggerCycle, 0x4000)
	vdp.WriteControl(triggerCycle, 0x0080)

	// Trigger fill
	vdp.WriteData(triggerCycle, 0xFF00)

	// DMA should be busy at triggerCycle
	status := vdp.ReadControl(triggerCycle)
	if status&(1<<1) == 0 {
		t.Error("DMA fill should be busy at trigger cycle")
	}

	// DMA should be busy at triggerCycle+487
	status = vdp.ReadControl(triggerCycle + 487)
	if status&(1<<1) == 0 {
		t.Error("DMA fill should be busy at trigger+487")
	}

	// DMA should be done at triggerCycle+488
	status = vdp.ReadControl(triggerCycle + 488)
	if status&(1<<1) != 0 {
		t.Error("DMA fill should not be busy at trigger+488")
	}
}

func TestVDP_DMACopy_BusyDuration(t *testing.T) {
	vdp := makeTestVDP()

	// H40 active display
	vdp.regs[12] = 0x81
	vdp.vBlank = false

	// Pre-populate VRAM source data
	for i := 0; i < 16; i++ {
		vdp.vram[0x100+i] = uint8(i)
	}

	triggerCycle := uint64(1000)
	vdp.BeginScanline(triggerCycle, 488)

	// Enable DMA + display
	vdp.WriteControl(triggerCycle, 0x8154)
	vdp.WriteControl(triggerCycle, 0x8F01)
	// DMA length = 9 bytes; H40 active copy = 9 bytes/line = 488 cycles
	vdp.WriteControl(triggerCycle, 0x9309)
	vdp.WriteControl(triggerCycle, 0x9400)
	// DMA source (within VRAM): reg 21=0x00, reg 22=0x01 -> source=0x0100
	vdp.WriteControl(triggerCycle, 0x9500)
	vdp.WriteControl(triggerCycle, 0x9601)
	// DMA copy mode: reg 23 bits 7:6 = 11
	vdp.WriteControl(triggerCycle, 0x97C0)

	// Trigger copy: VRAM write at address 0x0200 with CD5=1
	vdp.WriteControl(triggerCycle, 0x4200)
	vdp.WriteControl(triggerCycle, 0x00C0)

	// DMA should be busy at triggerCycle
	status := vdp.ReadControl(triggerCycle)
	if status&(1<<1) == 0 {
		t.Error("DMA copy should be busy at trigger cycle")
	}

	// DMA should be busy at triggerCycle+487
	status = vdp.ReadControl(triggerCycle + 487)
	if status&(1<<1) == 0 {
		t.Error("DMA copy should be busy at trigger+487")
	}

	// DMA should be done at triggerCycle+488
	status = vdp.ReadControl(triggerCycle + 488)
	if status&(1<<1) != 0 {
		t.Error("DMA copy should not be busy at trigger+488")
	}
}

func TestVDP_DMA_NotBusyWithoutScanlineCycles(t *testing.T) {
	vdp := makeTestVDP()
	bus := &mockBusReader{data: map[uint32]uint16{
		0x000000: 0x1234,
	}}
	vdp.SetBus(bus)

	// Do NOT call BeginScanline - scanlineTotalCycles stays 0
	vdp.regs[12] = 0x81

	// Enable DMA
	vdp.WriteControl(0, 0x8114)
	vdp.WriteControl(0, 0x8F02)
	vdp.WriteControl(0, 0x9301)
	vdp.WriteControl(0, 0x9400)
	vdp.WriteControl(0, 0x9500)
	vdp.WriteControl(0, 0x9600)
	vdp.WriteControl(0, 0x9700)

	// Trigger DMA with cycle=0 (before BeginScanline)
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0080)

	// With scanlineTotalCycles=0, dmaEndCycle=triggerCycle=0, so the DMA
	// is never busy
	status := vdp.ReadControl(0)
	if status&(1<<1) != 0 {
		t.Error("DMA should not appear busy without scanline timing")
	}

	// Even with a non-zero cycle, dmaEndCycle == cycle, so not busy
	status = vdp.ReadControl(100)
	if status&(1<<1) != 0 {
		t.Error("DMA should not appear busy when dmaEndCycle equals triggerCycle")
	}
}

func TestVDP_DMA68K_StallCycles(t *testing.T) {
	vdp := makeTestVDP()
	bus := &mockBusReader{data: make(map[uint32]uint16)}
	for i := uint32(0); i < 20; i += 2 {
		bus.data[i] = 0x1234
	}
	vdp.SetBus(bus)

	// H40 active display
	vdp.regs[12] = 0x81
	vdp.vBlank = false

	triggerCycle := uint64(1000)
	vdp.BeginScanline(triggerCycle, 488)

	// Enable DMA + display
	vdp.WriteControl(triggerCycle, 0x8154)
	vdp.WriteControl(triggerCycle, 0x8F02)
	// DMA length = 9 words -> 18 bytes; H40 active = 18 bytes/line = 488 cycles
	vdp.WriteControl(triggerCycle, 0x9309)
	vdp.WriteControl(triggerCycle, 0x9400)
	vdp.WriteControl(triggerCycle, 0x9500)
	vdp.WriteControl(triggerCycle, 0x9600)
	vdp.WriteControl(triggerCycle, 0x9700)

	// Trigger DMA: VRAM write at address 0x0000 with CD5=1
	vdp.WriteControl(triggerCycle, 0x4000)
	vdp.WriteControl(triggerCycle, 0x0080)

	// First call should return 488 stall cycles
	stall := vdp.DMAStallSystemCycles()
	if stall != 488 {
		t.Errorf("DMAStallSystemCycles() = %d, want 488", stall)
	}

	// Second call should return 0 (read-and-clear)
	stall = vdp.DMAStallSystemCycles()
	if stall != 0 {
		t.Errorf("DMAStallSystemCycles() second call = %d, want 0", stall)
	}
}

// TestVDP_DMA68K_TargetWidth checks the 68K DMA time for each target. The
// accesses per line are the same; a VRAM access is a byte, a CRAM or VSRAM
// access is a word.
func TestVDP_DMA68K_TargetWidth(t *testing.T) {
	const lineCycles = 3416
	modes := []struct {
		name            string
		h40             bool
		vBlank          bool
		displayOff      bool
		accessesPerLine int
	}{
		{"H32 display", false, false, false, 16},
		{"H40 display", true, false, false, 18},
		{"H32 blank", false, true, false, 167},
		{"H40 blank", true, true, false, 205},
		{"H40 display off", true, false, true, 205},
	}
	targets := []struct {
		name            string
		first, second   uint16
		accessesPerWord int
	}{
		{"VRAM", 0x4000, 0x0080, 2},
		{"CRAM", 0xC000, 0x0080, 1},
		{"VSRAM", 0x4000, 0x0090, 1},
	}
	for _, m := range modes {
		for _, tgt := range targets {
			for _, words := range []int{1, 8, 40} {
				vdp := makeTestVDP()
				vdp.SetBus(&mockBusReader{data: map[uint32]uint16{}})
				if m.h40 {
					vdp.regs[12] = 0x81
				}
				vdp.vBlank = m.vBlank
				if m.vBlank {
					vdp.currentLine = vdp.frameHeight
				}
				vdp.BeginScanline(0, lineCycles)
				mode2 := uint16(0x8154) // display and DMA on
				if m.displayOff {
					mode2 = 0x8114
				}
				for _, val := range []uint16{
					mode2, 0x8F02, 0x9300 | uint16(words), 0x9400,
					0x9500, 0x9600, 0x9700, tgt.first, tgt.second,
				} {
					vdp.WriteControl(0, val)
				}

				// Whole lines, then the rest of a line.
				n := words * tgt.accessesPerWord
				want := n/m.accessesPerLine*lineCycles +
					n%m.accessesPerLine*lineCycles/m.accessesPerLine
				if got := vdp.DMAStallSystemCycles(); got != want {
					t.Errorf("%s, %s, %d words: stall = %d, want %d", m.name, tgt.name, words, got, want)
				}
				if got := vdp.DMA68KEnd(); got != uint64(want) {
					t.Errorf("%s, %s, %d words: 68K end = %d, want %d", m.name, tgt.name, words, got, want)
				}
			}
		}
	}
}

func TestVDP_DMAFill_NoStall(t *testing.T) {
	vdp := makeTestVDP()

	// H40 active display
	vdp.regs[12] = 0x81
	vdp.vBlank = false

	triggerCycle := uint64(1000)
	vdp.BeginScanline(triggerCycle, 488)

	// Enable DMA + display
	vdp.WriteControl(triggerCycle, 0x8154)
	vdp.WriteControl(triggerCycle, 0x8F01)
	// DMA length = 17 bytes
	vdp.WriteControl(triggerCycle, 0x9311)
	vdp.WriteControl(triggerCycle, 0x9400)
	// DMA fill mode: reg 23 bits 7:6 = 10
	vdp.WriteControl(triggerCycle, 0x9780)

	// Set up VRAM write at address 0x0000 with CD5=1
	vdp.WriteControl(triggerCycle, 0x4000)
	vdp.WriteControl(triggerCycle, 0x0080)

	// Trigger fill
	vdp.WriteData(triggerCycle, 0xFF00)

	stall := vdp.DMAStallSystemCycles()
	if stall != 0 {
		t.Errorf("DMAStallSystemCycles() after fill = %d, want 0", stall)
	}
}

func TestVDP_DMACopy_NoStall(t *testing.T) {
	vdp := makeTestVDP()

	// H40 active display
	vdp.regs[12] = 0x81
	vdp.vBlank = false

	// Pre-populate VRAM source data
	for i := 0; i < 16; i++ {
		vdp.vram[0x100+i] = uint8(i)
	}

	triggerCycle := uint64(1000)
	vdp.BeginScanline(triggerCycle, 488)

	// Enable DMA + display
	vdp.WriteControl(triggerCycle, 0x8154)
	vdp.WriteControl(triggerCycle, 0x8F01)
	// DMA length = 9 bytes
	vdp.WriteControl(triggerCycle, 0x9309)
	vdp.WriteControl(triggerCycle, 0x9400)
	// DMA source (within VRAM): reg 21=0x00, reg 22=0x01 -> source=0x0100
	vdp.WriteControl(triggerCycle, 0x9500)
	vdp.WriteControl(triggerCycle, 0x9601)
	// DMA copy mode: reg 23 bits 7:6 = 11
	vdp.WriteControl(triggerCycle, 0x97C0)

	// Trigger copy: VRAM write at address 0x0200 with CD5=1
	vdp.WriteControl(triggerCycle, 0x4200)
	vdp.WriteControl(triggerCycle, 0x00C0)

	stall := vdp.DMAStallSystemCycles()
	if stall != 0 {
		t.Errorf("DMAStallSystemCycles() after copy = %d, want 0", stall)
	}
}

func TestVDP_DMA68K_NoStallWithoutScanlineCycles(t *testing.T) {
	vdp := makeTestVDP()
	bus := &mockBusReader{data: map[uint32]uint16{
		0x000000: 0x1234,
	}}
	vdp.SetBus(bus)

	// Do NOT call BeginScanline - scanlineTotalCycles stays 0
	vdp.regs[12] = 0x81

	// Enable DMA
	vdp.WriteControl(0, 0x8114)
	vdp.WriteControl(0, 0x8F02)
	vdp.WriteControl(0, 0x9301)
	vdp.WriteControl(0, 0x9400)
	vdp.WriteControl(0, 0x9500)
	vdp.WriteControl(0, 0x9600)
	vdp.WriteControl(0, 0x9700)

	// Trigger DMA with cycle=0
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0080)

	// Without BeginScanline, dmaEndCycle == triggerCycle, so no stall
	stall := vdp.DMAStallSystemCycles()
	if stall != 0 {
		t.Errorf("DMAStallSystemCycles() without scanline timing = %d, want 0", stall)
	}
}

func TestVDP_DMA_BoundarySpanning_ActiveToVBlank(t *testing.T) {
	// DMA starts near end of active display (line 222 of 224) and spans into VBlank.
	// H40 68K->VDP: active rate = 18 bytes/line, VBlank rate = 205 bytes/line.
	// 2 active lines = 36 bytes at active rate, then remaining at VBlank rate.
	vdp := makeTestVDP()
	bus := &mockBusReader{data: make(map[uint32]uint16)}
	for i := uint32(0); i < 600; i += 2 {
		bus.data[i] = 0x1234
	}
	vdp.SetBus(bus)

	// H40 active display (display enabled for active-rate DMA)
	vdp.regs[12] = 0x81
	vdp.regs[1] = 0x54     // DMA + display enabled
	vdp.StartScanline(222) // line 222, activeHeight=224, so 2 lines left
	vdp.vBlank = false

	triggerCycle := uint64(1000)
	vdp.BeginScanline(triggerCycle, 488)

	// DMA length: 100 words = 200 bytes
	// 2 active lines x 18 bytes/line = 36 bytes at active rate
	// Remaining: 200 - 36 = 164 bytes at VBlank rate (205 bytes/line)
	totalBytes := 200
	endCycle := vdp.dmaCalcEndCycle(triggerCycle, totalBytes, 0)

	// First segment: 2 lines x 488 cycles = 976 cycles
	firstDuration := 2 * 488
	// Second segment: 164 bytes at 205 bytes/line
	// fullLines = 164 / 205 = 0, remainder = 164
	// duration = (164 * 488) / 205 = 80024 / 205 = 390
	secondDuration := (164 * 488) / 205
	expectedEnd := triggerCycle + uint64(firstDuration+secondDuration)

	if endCycle != expectedEnd {
		t.Errorf("dmaCalcEndCycle active->VBlank = %d, want %d (first=%d, second=%d)",
			endCycle, expectedEnd, firstDuration, secondDuration)
	}

	// Now trigger a real 68K DMA and verify stall cycles match
	vdp.StartScanline(222)
	vdp.vBlank = false
	vdp.BeginScanline(triggerCycle, 488)

	vdp.WriteControl(triggerCycle, 0x8154) // enable DMA + display
	vdp.WriteControl(triggerCycle, 0x8F02) // auto-increment 2
	// DMA length = 100 words
	vdp.WriteControl(triggerCycle, 0x9364) // reg 19 = 100
	vdp.WriteControl(triggerCycle, 0x9400) // reg 20 = 0
	vdp.WriteControl(triggerCycle, 0x9500) // source low
	vdp.WriteControl(triggerCycle, 0x9600) // source mid
	vdp.WriteControl(triggerCycle, 0x9700) // source high (mode 0)

	vdp.WriteControl(triggerCycle, 0x4000)
	vdp.WriteControl(triggerCycle, 0x0080)

	stall := vdp.DMAStallSystemCycles()
	expectedStall := int(expectedEnd - triggerCycle)
	if stall != expectedStall {
		t.Errorf("DMAStallSystemCycles() active->VBlank = %d, want %d", stall, expectedStall)
	}
}

func TestVDP_DMA_BoundarySpanning_VBlankToActive(t *testing.T) {
	// DMA starts near end of VBlank (line 260, NTSC 262 total) and spans into active.
	// H40 68K->VDP: VBlank rate = 205 bytes/line, active rate = 18 bytes/line.
	// 2 VBlank lines = 410 bytes at VBlank rate, then remaining at active rate.
	vdp := makeTestVDP()
	bus := &mockBusReader{data: make(map[uint32]uint16)}
	for i := uint32(0); i < 2000; i += 2 {
		bus.data[i] = 0x1234
	}
	vdp.SetBus(bus)

	// H40 VBlank (display enabled so active region uses active rate)
	vdp.regs[12] = 0x81
	vdp.regs[1] = 0x54     // DMA + display enabled
	vdp.StartScanline(260) // 262 total, 2 lines left in VBlank
	vdp.vBlank = true

	triggerCycle := uint64(5000)
	vdp.BeginScanline(triggerCycle, 488)

	// DMA: 500 bytes total
	// 2 VBlank lines x 205 bytes/line = 410 bytes at VBlank rate
	// Remaining: 500 - 410 = 90 bytes at active rate (18 bytes/line)
	totalBytes := 500
	endCycle := vdp.dmaCalcEndCycle(triggerCycle, totalBytes, 0)

	// First segment: 2 lines x 488 cycles = 976 cycles
	firstDuration := 2 * 488
	// Second segment: 90 bytes at 18 bytes/line
	// fullLines = 90 / 18 = 5, remainder = 0
	// duration = 5 * 488 = 2440
	secondDuration := 5 * 488
	expectedEnd := triggerCycle + uint64(firstDuration+secondDuration)

	if endCycle != expectedEnd {
		t.Errorf("dmaCalcEndCycle VBlank->active = %d, want %d (first=%d, second=%d)",
			endCycle, expectedEnd, firstDuration, secondDuration)
	}
}

func TestVDP_DMA_BoundarySpanning_ThreeRegions(t *testing.T) {
	// A long DMA started near the end of VBlank runs through the whole
	// active display and into the next VBlank, each region at its own
	// rate. H40 68K->VDP: VBlank 205 bytes/line, active 18 bytes/line.
	vdp := makeTestVDP()
	vdp.regs[12] = 0x81
	vdp.regs[1] = 0x54     // DMA + display enabled
	vdp.StartScanline(260) // 262 total, 2 lines left in VBlank
	vdp.vBlank = true

	triggerCycle := uint64(5000)
	vdp.BeginScanline(triggerCycle, 488)

	// 2 VBlank lines (410 bytes) + 224 active lines (4032 bytes) + 100
	// bytes in the next VBlank.
	totalBytes := 410 + 4032 + 100
	endCycle := vdp.dmaCalcEndCycle(triggerCycle, totalBytes, 0)

	expectedEnd := triggerCycle + uint64(2*488+224*488+(100*488)/205)
	if endCycle != expectedEnd {
		t.Errorf("dmaCalcEndCycle VBlank->active->VBlank = %d, want %d", endCycle, expectedEnd)
	}
}

func TestVDP_DMA_NoBoundarySpan_SmallTransfer(t *testing.T) {
	// Small DMA that fits entirely within the current region.
	// Should match single-rate calculation (regression test).
	vdp := makeTestVDP()
	bus := &mockBusReader{data: make(map[uint32]uint16)}
	for i := uint32(0); i < 20; i += 2 {
		bus.data[i] = 0x1234
	}
	vdp.SetBus(bus)

	// H40, line 100 of 224 active - plenty of room
	vdp.regs[12] = 0x81
	vdp.regs[1] = 0x54 // DMA + display enabled
	vdp.StartScanline(100)
	vdp.vBlank = false

	triggerCycle := uint64(1000)
	vdp.BeginScanline(triggerCycle, 488)

	// 18 bytes = exactly 1 line at H40 active rate (18 bytes/line)
	totalBytes := 18
	endCycle := vdp.dmaCalcEndCycle(triggerCycle, totalBytes, 0)

	// Single-rate: 1 line x 488 cycles = 488
	expectedEnd := triggerCycle + 488
	if endCycle != expectedEnd {
		t.Errorf("dmaCalcEndCycle small transfer = %d, want %d", endCycle, expectedEnd)
	}

	// Also test partial line
	totalBytes = 9
	endCycle = vdp.dmaCalcEndCycle(triggerCycle, totalBytes, 0)
	// 9/18 * 488 = 244
	expectedEnd = triggerCycle + 244
	if endCycle != expectedEnd {
		t.Errorf("dmaCalcEndCycle partial line = %d, want %d", endCycle, expectedEnd)
	}
}

func TestVDP_DMA_BoundarySpanning_Fill(t *testing.T) {
	// Fill DMA spanning active->VBlank.
	// H40 Fill: active rate = 17 bytes/line, VBlank rate = 204 bytes/line.
	vdp := makeTestVDP()

	// H40 active display, line 222 of 224 -> 2 lines left
	vdp.regs[12] = 0x81
	vdp.regs[1] = 0x54 // DMA + display enabled
	vdp.StartScanline(222)
	vdp.vBlank = false

	triggerCycle := uint64(2000)
	vdp.BeginScanline(triggerCycle, 488)

	// Fill: 100 bytes total
	// 2 active lines x 17 bytes/line = 34 bytes at active rate
	// Remaining: 100 - 34 = 66 bytes at VBlank rate (204 bytes/line)
	totalBytes := 100
	endCycle := vdp.dmaCalcEndCycle(triggerCycle, totalBytes, 1)

	// First segment: 2 lines x 488 cycles = 976
	firstDuration := 2 * 488
	// Second segment: 66 bytes at 204 bytes/line
	// fullLines = 66 / 204 = 0, remainder = 66
	// duration = (66 * 488) / 204 = 32208 / 204 = 157
	secondDuration := (66 * 488) / 204
	expectedEnd := triggerCycle + uint64(firstDuration+secondDuration)

	if endCycle != expectedEnd {
		t.Errorf("dmaCalcEndCycle fill active->VBlank = %d, want %d (first=%d, second=%d)",
			endCycle, expectedEnd, firstDuration, secondDuration)
	}

	// Fill should NOT stall the 68K - trigger an actual fill DMA
	vdp.StartScanline(222)
	vdp.vBlank = false
	vdp.BeginScanline(triggerCycle, 488)

	vdp.WriteControl(triggerCycle, 0x8154) // enable DMA + display
	vdp.WriteControl(triggerCycle, 0x8F01) // auto-increment 1
	// DMA length = 100 bytes
	vdp.WriteControl(triggerCycle, 0x9364) // reg 19 = 100
	vdp.WriteControl(triggerCycle, 0x9400) // reg 20 = 0
	vdp.WriteControl(triggerCycle, 0x9780) // fill mode

	vdp.WriteControl(triggerCycle, 0x4000)
	vdp.WriteControl(triggerCycle, 0x0080)
	vdp.WriteData(triggerCycle, 0xFF00)

	stall := vdp.DMAStallSystemCycles()
	if stall != 0 {
		t.Errorf("DMAStallSystemCycles() after fill = %d, want 0 (fill doesn't stall 68K)", stall)
	}
}

func TestVDP_DMA_DisplayDisabled_UsesBlankRate(t *testing.T) {
	// When display is disabled (reg 1 bit 6 = 0), DMA should use blanking
	// rates even during the active display period.
	vdp := makeTestVDP()
	bus := &mockBusReader{data: make(map[uint32]uint16)}
	for i := uint32(0); i < 40; i += 2 {
		bus.data[i] = 0x1234
	}
	vdp.SetBus(bus)

	// H40, active display region, but display disabled
	vdp.regs[12] = 0x81
	vdp.regs[1] = vdp.regs[1] & ^uint8(0x40) // clear bit 6 = display disabled
	vdp.StartScanline(100)
	vdp.vBlank = false

	triggerCycle := uint64(1000)
	vdp.BeginScanline(triggerCycle, 488)

	// 205 bytes = 1 line at H40 blank rate
	totalBytes := 205
	endCycle := vdp.dmaCalcEndCycle(triggerCycle, totalBytes, 0)

	// Should use blank rate (205 bytes/line), not active rate (18 bytes/line)
	expectedEnd := triggerCycle + 488
	if endCycle != expectedEnd {
		t.Errorf("dmaCalcEndCycle display disabled = %d, want %d (should use blank rate)", endCycle, expectedEnd)
	}

	// Verify with display enabled it would be different (active rate)
	vdp.regs[1] = vdp.regs[1] | 0x40 // enable display
	endCycleEnabled := vdp.dmaCalcEndCycle(triggerCycle, totalBytes, 0)

	// At active rate 18 bytes/line: 205/18 = 11 full lines + 7 remainder
	// Should be much longer than 488
	if endCycleEnabled <= endCycle {
		t.Errorf("display enabled end cycle %d should be > display disabled end cycle %d",
			endCycleEnabled, endCycle)
	}
}

func TestVDP_DMA68KToCRAM_PerWordPixelOffset(t *testing.T) {
	vdp := makeTestVDP()

	// Set up bus with 7 words of CRAM data
	busData := make(map[uint32]uint16)
	for i := uint32(0); i < 7; i++ {
		busData[i*2] = 0x0EEE
	}
	bus := &mockBusReader{data: busData}
	vdp.SetBus(bus)

	// H40 mode, active display
	vdp.regs[12] = 0x81
	vdp.BeginScanline(0, testLineSystemCycles)

	// Enable DMA + display
	vdp.WriteControl(0, 0x8154)
	vdp.WriteControl(0, 0x8F02)
	// DMA length = 7
	vdp.WriteControl(0, 0x9307)
	vdp.WriteControl(0, 0x9400)
	// DMA source = 0
	vdp.WriteControl(0, 0x9500)
	vdp.WriteControl(0, 0x9600)
	vdp.WriteControl(0, 0x9700)

	// CRAM write with DMA at cycle 0
	vdp.WriteControl(0, 0xC000)
	vdp.WriteControl(0, 0x0080)

	if len(vdp.cramChanges) != 7 {
		t.Fatalf("expected 7 cramChanges, got %d", len(vdp.cramChanges))
	}

	// H40 active: 18 words/line, cyclesPerWord = 3416/18 = 189,
	// 8 system cycles per pixel
	wantPixels := []int{0, 23, 47, 70, 94, 118, 141}
	for i, want := range wantPixels {
		got := vdp.cramChanges[i].pixelX
		if got != want {
			t.Errorf("cramChanges[%d].pixelX = %d, want %d", i, got, want)
		}
	}

	// Verify strictly increasing
	for i := 1; i < len(vdp.cramChanges); i++ {
		if vdp.cramChanges[i].pixelX <= vdp.cramChanges[i-1].pixelX {
			t.Errorf("pixelX not strictly increasing: [%d]=%d <= [%d]=%d",
				i, vdp.cramChanges[i].pixelX, i-1, vdp.cramChanges[i-1].pixelX)
		}
	}
}

func TestVDP_DMA68KToVSRAM_PerWordPixelOffset(t *testing.T) {
	vdp := makeTestVDP()

	// Set up bus with 4 words of VSRAM data
	bus := &mockBusReader{data: map[uint32]uint16{
		0x000000: 0x0130,
		0x000002: 0x0260,
		0x000004: 0x0130,
		0x000006: 0x0260,
	}}
	vdp.SetBus(bus)

	// H40 mode, active display
	vdp.regs[12] = 0x81
	vdp.BeginScanline(0, testLineSystemCycles)

	// Enable DMA + display
	vdp.WriteControl(0, 0x8154)
	vdp.WriteControl(0, 0x8F02)
	// DMA length = 4
	vdp.WriteControl(0, 0x9304)
	vdp.WriteControl(0, 0x9400)
	// DMA source = 0
	vdp.WriteControl(0, 0x9500)
	vdp.WriteControl(0, 0x9600)
	vdp.WriteControl(0, 0x9700)

	// VSRAM write with DMA
	vdp.WriteControl(0, 0x4000)
	vdp.WriteControl(0, 0x0090)

	if len(vdp.vsramChanges) != 4 {
		t.Fatalf("expected 4 vsramChanges, got %d", len(vdp.vsramChanges))
	}

	// Same timing as CRAM: cyclesPerWord = 189
	wantPixels := []int{0, 23, 47, 70}
	for i, want := range wantPixels {
		got := vdp.vsramChanges[i].pixelX
		if got != want {
			t.Errorf("vsramChanges[%d].pixelX = %d, want %d", i, got, want)
		}
	}

	// Verify strictly increasing
	for i := 1; i < len(vdp.vsramChanges); i++ {
		if vdp.vsramChanges[i].pixelX <= vdp.vsramChanges[i-1].pixelX {
			t.Errorf("pixelX not strictly increasing: [%d]=%d <= [%d]=%d",
				i, vdp.vsramChanges[i].pixelX, i-1, vdp.vsramChanges[i-1].pixelX)
		}
	}
}

func TestVDP_DMA68KToCRAM_PerWordFallback(t *testing.T) {
	vdp := makeTestVDP()

	busData := make(map[uint32]uint16)
	for i := uint32(0); i < 4; i++ {
		busData[i*2] = 0x0EEE
	}
	bus := &mockBusReader{data: busData}
	vdp.SetBus(bus)

	// H40 mode but do NOT call BeginScanline - scanlineTotalCycles stays 0
	vdp.regs[12] = 0x81

	// Enable DMA
	vdp.WriteControl(0, 0x8114)
	vdp.WriteControl(0, 0x8F02)
	// DMA length = 4
	vdp.WriteControl(0, 0x9304)
	vdp.WriteControl(0, 0x9400)
	// DMA source = 0
	vdp.WriteControl(0, 0x9500)
	vdp.WriteControl(0, 0x9600)
	vdp.WriteControl(0, 0x9700)

	// CRAM write with DMA at cycle 100
	vdp.WriteControl(100, 0xC000)
	vdp.WriteControl(100, 0x0080)

	if len(vdp.cramChanges) != 4 {
		t.Fatalf("expected 4 cramChanges, got %d", len(vdp.cramChanges))
	}

	// Without BeginScanline, cyclesPerWord=0 so all words use the same cycle
	firstPixel := vdp.cramChanges[0].pixelX
	for i := 1; i < len(vdp.cramChanges); i++ {
		if vdp.cramChanges[i].pixelX != firstPixel {
			t.Errorf("cramChanges[%d].pixelX = %d, want %d (same as first - fallback behavior)",
				i, vdp.cramChanges[i].pixelX, firstPixel)
		}
	}
}
