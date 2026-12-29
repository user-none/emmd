// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"encoding/binary"
	"testing"

	"github.com/user-none/go-chip-m68k"
	"github.com/user-none/go-chip-sn76489"
)

// makeTestBus creates a GenesisBus with a minimal ROM containing
// reset vectors: SSP at address 0, PC at address 4.
func makeTestBus() *GenesisBus {
	rom := make([]byte, 1024)
	// SSP = 0x00FF0000 (big-endian at address 0)
	rom[0] = 0x00
	rom[1] = 0xFF
	rom[2] = 0x00
	rom[3] = 0x00
	// PC = 0x00000200 (big-endian at address 4)
	rom[4] = 0x00
	rom[5] = 0x00
	rom[6] = 0x02
	rom[7] = 0x00
	// Write a NOP (0x4E71) at address 0x200
	rom[0x200] = 0x4E
	rom[0x201] = 0x71

	vdp := NewVDP(false)
	psg := sn76489.New(3579545, 48000, psgBufferSize, sn76489.Sega)
	ym := NewYM2612()
	io := NewIO(vdp, psg, ym, ConsoleUSA)
	bus := NewGenesisBus(rom, vdp, io, psg, ym)
	cpu := m68k.New(bus)
	bus.SetCPU(cpu)
	return bus
}

func TestGenesisBus_ReadROMByte(t *testing.T) {
	bus := makeTestBus()
	val := bus.Read8(0)
	if val != 0x00 {
		t.Errorf("expected 0x00, got 0x%02X", val)
	}

	val = bus.Read8(1)
	if val != 0xFF {
		t.Errorf("expected 0xFF, got 0x%02X", val)
	}
}

func TestGenesisBus_ReadROMWord(t *testing.T) {
	bus := makeTestBus()
	val := bus.Read16(0)
	if val != 0x00FF {
		t.Errorf("expected 0x00FF, got 0x%04X", val)
	}
}

func TestGenesisBus_ReadROMLong(t *testing.T) {
	bus := makeTestBus()
	// SSP at address 0 = 0x00FF0000
	val := bus.Read32(0)
	if val != 0x00FF0000 {
		t.Errorf("expected 0x00FF0000, got 0x%08X", val)
	}

	// PC at address 4 = 0x00000200
	val = bus.Read32(4)
	if val != 0x00000200 {
		t.Errorf("expected 0x00000200, got 0x%08X", val)
	}
}

func TestGenesisBus_ReadROMPastEnd(t *testing.T) {
	bus := makeTestBus()
	val := bus.Read8(0x1000)
	if val != 0 {
		t.Errorf("expected 0, got 0x%02X", val)
	}
}

func TestGenesisBus_ROMReadOnly(t *testing.T) {
	bus := makeTestBus()
	// Writing to ROM should not change ROM
	bus.Write8(0, 0xAA)
	val := bus.Read8(0)
	if val != 0x00 {
		t.Errorf("ROM should be read-only, expected 0x00, got 0x%02X", val)
	}
}

func TestGenesisBus_RAMByteReadWrite(t *testing.T) {
	bus := makeTestBus()
	bus.Write8(0xFF0000, 0x42)
	val := bus.Read8(0xFF0000)
	if val != 0x42 {
		t.Errorf("expected 0x42, got 0x%02X", val)
	}
}

func TestGenesisBus_RAMWordReadWrite(t *testing.T) {
	bus := makeTestBus()
	bus.Write16(0xFF0000, 0xBEEF)
	val := bus.Read16(0xFF0000)
	if val != 0xBEEF {
		t.Errorf("expected 0xBEEF, got 0x%04X", val)
	}

	// Verify individual bytes (big-endian)
	hi := bus.Read8(0xFF0000)
	lo := bus.Read8(0xFF0001)
	if hi != 0xBE {
		t.Errorf("expected high byte 0xBE, got 0x%02X", hi)
	}
	if lo != 0xEF {
		t.Errorf("expected low byte 0xEF, got 0x%02X", lo)
	}
}

func TestGenesisBus_RAMLongReadWrite(t *testing.T) {
	bus := makeTestBus()
	bus.Write32(0xFF0000, 0xDEADBEEF)
	val := bus.Read32(0xFF0000)
	if val != 0xDEADBEEF {
		t.Errorf("expected 0xDEADBEEF, got 0x%08X", val)
	}
}

func TestGenesisBus_RAMMirroring(t *testing.T) {
	bus := makeTestBus()
	// Write at base RAM address
	bus.Write8(0xFF0000, 0x55)
	// Read from mirrored address (64KB mirror wraps around the lower 16 bits)
	val := bus.Read8(0xFF0000)
	if val != 0x55 {
		t.Errorf("expected 0x55, got 0x%02X", val)
	}

	// Address 0xFFFFFF should mirror to RAM offset 0xFFFF
	bus.Write8(0xFFFFFF, 0xAA)
	val = bus.Read8(0xFFFFFF)
	if val != 0xAA {
		t.Errorf("expected 0xAA, got 0x%02X", val)
	}
}

func TestGenesisBus_RAMMirrorE00000(t *testing.T) {
	bus := makeTestBus()

	// RAM is mirrored through $E00000-$FFFFFF (64KB physical, mirrored every $10000).
	// Write via $FF0000, read back via $E00000 mirror.
	bus.Write16(0xFF0042, 0x1234)
	val := bus.Read16(0xE00042)
	if val != 0x1234 {
		t.Errorf("$E00000 mirror read: expected 0x1234, got 0x%04X", val)
	}

	// Write via $E10000 mirror, read back via $FF0000.
	bus.Write8(0xE10080, 0xAB)
	val8 := bus.Read8(0xFF0080)
	if val8 != 0xAB {
		t.Errorf("$E10000 mirror write: expected 0xAB, got 0x%02X", val8)
	}

	// $FE0000 mirror should also work.
	bus.Write8(0xFE0010, 0xCD)
	val8 = bus.Read8(0xFF0010)
	if val8 != 0xCD {
		t.Errorf("$FE0000 mirror write: expected 0xCD, got 0x%02X", val8)
	}
}

func TestGenesisBus_IOVersionRegister(t *testing.T) {
	bus := makeTestBus()
	val := bus.Read8(0xA10001)
	// NTSC overseas, no expansion: 0xA0
	if val != 0xA0 {
		t.Errorf("expected 0xA0, got 0x%02X", val)
	}
}

func TestGenesisBus_IOControllerPorts(t *testing.T) {
	bus := makeTestBus()
	// Controller data port 1
	val := bus.Read8(0xA10003)
	if val != 0xFF {
		t.Errorf("expected 0xFF (no buttons), got 0x%02X", val)
	}
	// Controller data port 2
	val = bus.Read8(0xA10005)
	if val != 0xFF {
		t.Errorf("expected 0xFF (no buttons), got 0x%02X", val)
	}
}

func TestGenesisBus_VDPControlRead(t *testing.T) {
	bus := makeTestBus()
	val := bus.Read16(0xC00004)
	// The prefetched NOP ($4E71) in bits 15-10, and FIFO empty
	if val != 0x4E00 {
		t.Errorf("expected VDP status 0x4E00, got 0x%04X", val)
	}
}

// TestGenesisBus_VDPByteWriteBothHalves checks that a 68K byte write to the
// VDP control port puts the byte on both halves of the word, so $8F is a
// register write of $8F to register $0F, as on the Z80 path.
func TestGenesisBus_VDPByteWriteBothHalves(t *testing.T) {
	bus := makeTestBus()
	bus.vdp.regs[1] = 0x04 // Mega Drive mode, unlocks registers 11-23
	bus.Write8(0xC00004, 0x8F)
	if bus.vdp.regs[0x0F] != 0x8F {
		t.Errorf("register $0F: expected 0x8F, got 0x%02X", bus.vdp.regs[0x0F])
	}
	if bus.vdp.writePending {
		t.Error("byte register write left a command pending")
	}
}

// TestGenesisBus_HVCounterLongRead checks that a long read of the HV counter
// returns it in both words (two word reads).
func TestGenesisBus_HVCounterLongRead(t *testing.T) {
	bus := makeTestBus()
	bus.vdp.StartScanline(100)
	bus.vdp.StartScanline(101) // The reads are before the V counter advances
	val := bus.Read32(0xC00008)
	if val>>16 != val&0xFFFF {
		t.Errorf("expected HV in both words, got 0x%08X", val)
	}
	if val>>24 != 100 {
		t.Errorf("expected V counter 100 in the high byte, got 0x%08X", val)
	}
}

func TestGenesisBus_VDPDataRead(t *testing.T) {
	bus := makeTestBus()
	val := bus.Read16(0xC00000)
	if val != 0x0000 {
		t.Errorf("expected VDP data 0x0000, got 0x%04X", val)
	}
}

// TestGenesisBus_Z80BusRequest checks the bus grant bit (bit 8 of the word,
// bit 0 of $A11100) and that the undriven bits return the instruction word
// after the current instruction (genesis_system_reference.md 4.1). After
// reset PC is $200, which holds NOP ($4E71).
func TestGenesisBus_Z80BusRequest(t *testing.T) {
	bus := makeTestBus()
	if val := bus.Read16(0xA11100); val != 0x4F71 {
		t.Errorf("bus not requested: expected 0x4F71, got 0x%04X", val)
	}
	if val := bus.Read8(0xA11100); val != 0x4F {
		t.Errorf("bus not requested: expected byte 0x4F, got 0x%02X", val)
	}
	if val := bus.Read8(0xA11101); val != 0x71 {
		t.Errorf("expected odd byte 0x71, got 0x%02X", val)
	}

	bus.Write16(0xA11100, 0x0100)
	if val := bus.Read16(0xA11100); val != 0x4E71 {
		t.Errorf("bus granted: expected 0x4E71, got 0x%04X", val)
	}
	if val := bus.Read8(0xA11100); val != 0x4E {
		t.Errorf("bus granted: expected byte 0x4E, got 0x%02X", val)
	}
}

// TestGenesisBus_Z80BusRequestOpenBusRAM checks the undriven bits when the
// 68K runs from work RAM.
func TestGenesisBus_Z80BusRequestOpenBusRAM(t *testing.T) {
	bus := makeTestBus()
	bus.Write16(0xFF1002, 0x6612)
	regs := bus.cpu.Registers()
	regs.PC = 0xFF1002
	bus.cpu.SetState(regs)
	if val := bus.Read16(0xA11100); val != 0x6712 {
		t.Errorf("expected 0x6712, got 0x%04X", val)
	}
}

// TestGenesisBus_VDPStatusUnusedBits checks that bits 15-10 of a status read
// come from the instruction word the 68K prefetched, and bits 9-0 from the VDP
// (vdp_reference.md section 4).
func TestGenesisBus_VDPStatusUnusedBits(t *testing.T) {
	bus := makeTestBus()
	bus.Write16(0xFF1002, 0x65FF)
	regs := bus.cpu.Registers()
	regs.PC = 0xFF1002
	bus.cpu.SetState(regs)

	const want = 0x6400 | 0x0200 // Prefetched bits, FIFO empty
	if val := bus.Read16(0xC00004); val != want {
		t.Errorf("word read: expected 0x%04X, got 0x%04X", want, val)
	}
	if val := bus.Read32(0xC00004); val != want<<16|want {
		t.Errorf("long read: expected 0x%08X, got 0x%08X", want<<16|want, val)
	}
	if val := bus.Read8(0xC00004); val != want>>8 {
		t.Errorf("even byte read: expected 0x%02X, got 0x%02X", want>>8, val)
	}
	if val := bus.Read8(0xC00005); val != want&0xFF {
		t.Errorf("odd byte read: expected 0x%02X, got 0x%02X", want&0xFF, val)
	}
}

func TestGenesisBus_Z80RAMReadWrite(t *testing.T) {
	bus := makeTestBus()
	bus.Write8(0xA00000, 0x76)
	val := bus.Read8(0xA00000)
	if val != 0x76 {
		t.Errorf("expected 0x76, got 0x%02X", val)
	}
}

func TestGenesisBus_UnmappedReturnsZero(t *testing.T) {
	bus := makeTestBus()
	val := bus.Read8(0x800000)
	if val != 0 {
		t.Errorf("expected 0 for unmapped region, got 0x%02X", val)
	}
}

// TestGenesisBus_Reset checks that the RESET instruction's bus reset leaves
// work RAM and Z80 RAM unchanged.
func TestGenesisBus_Reset(t *testing.T) {
	bus := makeTestBus()
	bus.Write8(0xFF0000, 0x42)
	bus.Write8(0xA00010, 0x24)
	bus.Reset()
	if val := bus.Read8(0xFF0000); val != 0x42 {
		t.Errorf("work RAM: expected 0x42 after reset, got 0x%02X", val)
	}
	if val := bus.Read8(0xA00010); val != 0x24 {
		t.Errorf("Z80 RAM: expected 0x24 after reset, got 0x%02X", val)
	}
}

// makeTestBusWithSRAM creates a bus with a 1 KB ROM that has a valid SRAM
// header. SRAM range: $200000-$203FFF (16KB). The ROM is under 2 MB, so the
// SRAM is always mapped.
func makeTestBusWithSRAM() *GenesisBus {
	return makeTestBusWithSRAMSize(0x400)
}

// largeSRAMROMSize is a ROM size over 2 MB, where $A130F1 maps the SRAM.
const largeSRAMROMSize = 0x300000

// makeTestBusWithSRAMSize creates a bus with a ROM of romSize bytes that has
// a valid SRAM header. SRAM range: $200000-$203FFF (16KB).
func makeTestBusWithSRAMSize(romSize int) *GenesisBus {
	rom := make([]byte, romSize) // Need at least $1BC bytes
	// Reset vectors (same as makeTestBus)
	rom[0] = 0x00
	rom[1] = 0xFF
	rom[2] = 0x00
	rom[3] = 0x00
	rom[4] = 0x00
	rom[5] = 0x00
	rom[6] = 0x02
	rom[7] = 0x00
	rom[0x200] = 0x4E
	rom[0x201] = 0x71

	// SRAM header
	rom[0x1B0] = 'R'
	rom[0x1B1] = 'A'
	rom[0x1B2] = 0xF8 // 16-bit
	rom[0x1B3] = 0x20
	// Start address: 0x00200000
	rom[0x1B4] = 0x00
	rom[0x1B5] = 0x20
	rom[0x1B6] = 0x00
	rom[0x1B7] = 0x00
	// End address: 0x00203FFF
	rom[0x1B8] = 0x00
	rom[0x1B9] = 0x20
	rom[0x1BA] = 0x3F
	rom[0x1BB] = 0xFF

	vdp := NewVDP(false)
	psg := sn76489.New(3579545, 48000, psgBufferSize, sn76489.Sega)
	ym := NewYM2612()
	io := NewIO(vdp, psg, ym, ConsoleUSA)
	bus := NewGenesisBus(rom, vdp, io, psg, ym)
	cpu := m68k.New(bus)
	bus.SetCPU(cpu)
	return bus
}

func TestGenesisBus_SRAMHeaderParsing(t *testing.T) {
	bus := makeTestBusWithSRAM()
	if !bus.HasSRAM() {
		t.Fatal("expected HasSRAM() to return true")
	}
	// SRAM size should be $4000 (end - start + 1 = 0x203FFF - 0x200000 + 1)
	if len(bus.sram) != 0x4000 {
		t.Errorf("expected SRAM size 0x4000, got 0x%X", len(bus.sram))
	}
}

func TestGenesisBus_SRAMNoHeader(t *testing.T) {
	bus := makeTestBus()
	if bus.HasSRAM() {
		t.Error("expected HasSRAM() to return false for ROM without SRAM header")
	}
}

// TestGenesisBus_SRAMMappedUpTo2MB checks that a cartridge with up to 2 MB
// of ROM has its SRAM mapped and writable without $A130F1, and that the
// register does not unmap or protect it (genesis_system_reference.md 8.1).
func TestGenesisBus_SRAMMappedUpTo2MB(t *testing.T) {
	bus := makeTestBusWithSRAM()
	bus.Write8(0x200000, 0x42)
	if val := bus.Read8(0x200000); val != 0x42 {
		t.Errorf("expected 0x42 without $A130F1, got 0x%02X", val)
	}
	bus.Write8(0xA130F1, 0x00)
	if val := bus.Read8(0x200000); val != 0x42 {
		t.Errorf("expected 0x42 after $A130F1 = 0, got 0x%02X", val)
	}
	bus.Write8(0xA130F1, 0x03)
	bus.Write8(0x200000, 0x43)
	if val := bus.Read8(0x200000); val != 0x43 {
		t.Errorf("expected 0x43 after $A130F1 = 3, got 0x%02X", val)
	}
}

// TestGenesisBus_SRAMPastROM checks that SRAM starting after the end of a ROM
// over 2 MB is mapped and writable whatever $A130F1 holds, and that SRAM
// starting inside the ROM is not, even when it ends after it.
func TestGenesisBus_SRAMPastROM(t *testing.T) {
	for _, c := range []struct {
		name    string
		romSize int
		start   uint32
		mapped  bool
	}{
		{"at the ROM end", 0x300000, 0x300000, true},
		{"after the ROM end", 0x220000, 0x3C0001, true},
		{"on the last ROM byte", 0x300000, 0x2FFFFF, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			rom := make([]byte, c.romSize)
			copy(rom[0x1B0:], "RA\xF8\x20")
			binary.BigEndian.PutUint32(rom[0x1B4:], c.start)
			binary.BigEndian.PutUint32(rom[0x1B8:], c.start+0x3FFE)
			bus := newBusFromROM(rom)
			for i, reg := range []uint8{0x00, 0x03, 0x00} {
				if i > 0 {
					bus.Write8(0xA130F1, reg)
				}
				val := uint8(0x41 + i)
				bus.Write8(c.start, val)
				if got := bus.GetSRAM()[0] == val; got != c.mapped {
					t.Errorf("write %d with $A130F1 = %d reached SRAM: %v, want %v", i, reg, got, c.mapped)
				}
				if got := bus.Read8(c.start) == val; got != c.mapped {
					t.Errorf("read %d with $A130F1 = %d from SRAM: %v, want %v", i, reg, got, c.mapped)
				}
			}
		})
	}
}

// TestGenesisBus_SRAMDisabledByDefault checks that on a cartridge over 2 MB
// the ROM is visible at the SRAM range until $A130F1 maps the SRAM.
func TestGenesisBus_SRAMDisabledByDefault(t *testing.T) {
	bus := makeTestBusWithSRAMSize(largeSRAMROMSize)
	bus.rom[0x200000] = 0x99
	if val := bus.Read8(0x200000); val != 0x99 {
		t.Errorf("expected ROM byte 0x99, got 0x%02X", val)
	}
	bus.Write8(0x200000, 0x42)
	bus.Write8(0xA130F1, 0x01)
	if val := bus.Read8(0x200000); val != 0x00 {
		t.Errorf("write while unmapped reached SRAM: got 0x%02X", val)
	}
}

// TestGenesisBus_A130F1Enable checks that $01 maps the SRAM writable
// (bit 1 = 0: write allowed).
func TestGenesisBus_A130F1Enable(t *testing.T) {
	bus := makeTestBusWithSRAMSize(largeSRAMROMSize)
	bus.Write8(0xA130F1, 0x01)
	if !bus.sramEnabled {
		t.Error("expected sramEnabled to be true")
	}
	if !bus.sramWritable {
		t.Error("expected sramWritable to be true")
	}
	if val := bus.Read8(0xA130F1); val != 0x01 {
		t.Errorf("expected $A130F1 read 0x01, got 0x%02X", val)
	}
}

// TestGenesisBus_A130F1EnableProtected checks that $03 maps the SRAM
// write-protected (bit 1 = 1: protect).
func TestGenesisBus_A130F1EnableProtected(t *testing.T) {
	bus := makeTestBusWithSRAMSize(largeSRAMROMSize)
	bus.Write8(0xA130F1, 0x03)
	if !bus.sramEnabled {
		t.Error("expected sramEnabled to be true")
	}
	if bus.sramWritable {
		t.Error("expected sramWritable to be false")
	}
	if val := bus.Read8(0xA130F1); val != 0x03 {
		t.Errorf("expected $A130F1 read 0x03, got 0x%02X", val)
	}
}

func TestGenesisBus_SRAMReadWrite(t *testing.T) {
	bus := makeTestBusWithSRAMSize(largeSRAMROMSize)
	bus.Write8(0xA130F1, 0x01)
	bus.Write8(0x200000, 0x42)
	if val := bus.Read8(0x200000); val != 0x42 {
		t.Errorf("expected 0x42, got 0x%02X", val)
	}
}

func TestGenesisBus_SRAMWriteProtected(t *testing.T) {
	bus := makeTestBusWithSRAMSize(largeSRAMROMSize)
	bus.Write8(0xA130F1, 0x03)
	bus.Write8(0x200000, 0x42)
	bus.Write16(0x200002, 0x4243)
	bus.Write32(0x200004, 0x42434445)
	for addr := uint32(0x200000); addr < 0x200008; addr++ {
		if val := bus.Read8(addr); val != 0x00 {
			t.Errorf("$%06X: expected 0x00 (write protected), got 0x%02X", addr, val)
		}
	}
}

func TestGenesisBus_SRAMWordReadWrite(t *testing.T) {
	bus := makeTestBusWithSRAM()
	bus.Write16(0x200000, 0xBEEF)
	val := bus.Read16(0x200000)
	if val != 0xBEEF {
		t.Errorf("expected 0xBEEF, got 0x%04X", val)
	}
	// Verify individual bytes
	hi := bus.Read8(0x200000)
	lo := bus.Read8(0x200001)
	if hi != 0xBE {
		t.Errorf("expected high byte 0xBE, got 0x%02X", hi)
	}
	if lo != 0xEF {
		t.Errorf("expected low byte 0xEF, got 0x%02X", lo)
	}
}

// makeTestBusWithOddSRAM returns a bus with SRAM at $200001-$203FFF and a ROM
// of romSize bytes whose words hold the low 16 bits of their number + $1000.
func makeTestBusWithOddSRAM(romSize int) *GenesisBus {
	rom := make([]byte, romSize)
	for i := 0; i < romSize; i += 2 {
		binary.BigEndian.PutUint16(rom[i:], uint16(i/2+0x1000))
	}
	copy(rom[0x1B0:], "RA\xF8\x20")
	binary.BigEndian.PutUint32(rom[0x1B4:], 0x200001)
	binary.BigEndian.PutUint32(rom[0x1B8:], 0x203FFF)
	return newBusFromROM(rom)
}

// TestGenesisBus_SRAMEdges checks word and long word accesses at the edges of
// SRAM that starts on an odd address: the bytes in the range reach the SRAM
// and the others do not (genesis_system_reference.md 8.2).
func TestGenesisBus_SRAMEdges(t *testing.T) {
	for _, c := range []struct {
		name string
		addr uint32
		long bool
		val  uint32
		sram map[int]byte // SRAM offsets changed by the write
		read uint32
	}{
		{"word before the range", 0x1FFFFE, false, 0xA1A2, nil, 0x0FFF},
		{"word on the start", 0x200000, false, 0xA1A2, map[int]byte{0: 0xA2}, 0x00A2},
		{"word after the start", 0x200002, false, 0xA1A2, map[int]byte{1: 0xA1, 2: 0xA2}, 0xA1A2},
		{"word on the end", 0x203FFE, false, 0xA1A2, map[int]byte{0x3FFD: 0xA1, 0x3FFE: 0xA2}, 0xA1A2},
		{"word after the range", 0x204000, false, 0xA1A2, nil, 0x0000},
		{"long before the range", 0x1FFFFC, true, 0xA1A2A3A4, nil, 0x0FFE0FFF},
		{"long across the start", 0x1FFFFE, true, 0xA1A2A3A4, map[int]byte{0: 0xA4}, 0x0FFF00A4},
		{"long on the start", 0x200000, true, 0xA1A2A3A4, map[int]byte{0: 0xA2, 1: 0xA3, 2: 0xA4}, 0x00A2A3A4},
		{"long across the end", 0x203FFE, true, 0xA1A2A3A4, map[int]byte{0x3FFD: 0xA1, 0x3FFE: 0xA2}, 0xA1A20000},
		{"long after the range", 0x204000, true, 0xA1A2A3A4, nil, 0x00000000},
	} {
		t.Run(c.name, func(t *testing.T) {
			bus := makeTestBusWithOddSRAM(0x200000)
			var read uint32
			if c.long {
				bus.Write32(c.addr, c.val)
				read = bus.Read32(c.addr)
			} else {
				bus.Write16(c.addr, uint16(c.val))
				read = uint32(bus.Read16(c.addr))
			}
			if read != c.read {
				t.Errorf("read 0x%08X, want 0x%08X", read, c.read)
			}
			for i, got := range bus.GetSRAM() {
				if want := c.sram[i]; got != want {
					t.Errorf("SRAM offset 0x%X: got 0x%02X, want 0x%02X", i, got, want)
				}
			}
		})
	}
}

// TestGenesisBus_SRAMEdgeControl checks that word and long word accesses on
// the odd start of SRAM that overlaps the ROM follow $A130F1.
func TestGenesisBus_SRAMEdgeControl(t *testing.T) {
	bus := makeTestBusWithOddSRAM(largeSRAMROMSize)
	romWord, romLong := bus.readROM16(0x200000), bus.readROM32(0x200000)
	write := func() {
		bus.Write16(0x200000, 0xB1B2)
		bus.Write32(0x200000, 0xB1B2B3B4)
	}

	write()
	if got := bus.Read16(0x200000); got != romWord {
		t.Errorf("unmapped word read 0x%04X, want ROM 0x%04X", got, romWord)
	}
	if got := bus.Read32(0x200000); got != romLong {
		t.Errorf("unmapped long read 0x%08X, want ROM 0x%08X", got, romLong)
	}

	bus.Write8(0xA130F1, 0x03)
	write()
	if got := bus.Read32(0x200000); got != 0 {
		t.Errorf("write while unmapped or protected reached SRAM: 0x%08X", got)
	}

	bus.Write8(0xA130F1, 0x01)
	write()
	if got := bus.Read32(0x200000); got != 0x00B2B3B4 {
		t.Errorf("mapped long read 0x%08X, want 0x00B2B3B4", got)
	}
}

func TestGenesisBus_SRAMPreservedOnReset(t *testing.T) {
	bus := makeTestBusWithSRAM()
	bus.Write8(0x200000, 0x55)
	bus.Reset()
	val := bus.Read8(0x200000)
	if val != 0x55 {
		t.Errorf("expected 0x55 (SRAM preserved after reset), got 0x%02X", val)
	}
}

func TestGenesisBus_SRAMGetSet(t *testing.T) {
	bus := makeTestBusWithSRAM()
	bus.Write8(0x200000, 0xAB)
	bus.Write8(0x200001, 0xCD)

	// GetSRAM should return a copy
	data := bus.GetSRAM()
	if data[0] != 0xAB || data[1] != 0xCD {
		t.Errorf("GetSRAM mismatch: got [0]=0x%02X [1]=0x%02X", data[0], data[1])
	}

	// Modify the copy - should not affect bus SRAM
	data[0] = 0xFF
	val := bus.Read8(0x200000)
	if val != 0xAB {
		t.Errorf("GetSRAM should return a copy, but bus was modified")
	}

	// SetSRAM loads new data
	newData := make([]byte, 0x4000)
	newData[0] = 0x11
	newData[1] = 0x22
	bus.SetSRAM(newData)
	val = bus.Read8(0x200000)
	if val != 0x11 {
		t.Errorf("expected 0x11 after SetSRAM, got 0x%02X", val)
	}
	val = bus.Read8(0x200001)
	if val != 0x22 {
		t.Errorf("expected 0x22 after SetSRAM, got 0x%02X", val)
	}
}

func TestGenesisBus_TASWriteSuppressed(t *testing.T) {
	bus := makeTestBus()
	// Place a TAS (An) instruction at the NOP location: 0x4A90 = TAS (A0)
	bus.rom[0x200] = 0x4A
	bus.rom[0x201] = 0x90
	// The TAS target: set up A0 to point to RAM
	// Write a known value to RAM at 0xFF0010
	bus.Write8(0xFF0010, 0x55)

	// Create CPU so the bus has the IR reference
	cpu := m68k.New(bus)
	bus.SetCPU(cpu)

	// Manually set A0 to point to our RAM address and set IR to TAS opcode
	regs := cpu.Registers()
	regs.A[0] = 0xFF0010
	regs.PC = 0x200
	regs.SR = 0x2700 // Supervisor mode, all interrupts masked
	cpu.SetState(regs)

	// Step the CPU to execute the TAS instruction
	cpu.Step()

	// RAM should be unchanged (write-back suppressed on Genesis)
	val := bus.Read8(0xFF0010)
	if val != 0x55 {
		t.Errorf("TAS should not write back on Genesis: expected 0x55, got 0x%02X", val)
	}

	// Flags should still reflect the test (N=0, Z=0 for value 0x55)
	regs = cpu.Registers()
	if regs.SR&0x04 != 0 {
		t.Error("Z flag should be clear (byte was 0x55, not zero)")
	}
}

func TestGenesisBus_TASRegisterNotSuppressed(t *testing.T) {
	bus := makeTestBus()
	// TAS D0 = 0x4AC0
	bus.rom[0x200] = 0x4A
	bus.rom[0x201] = 0xC0

	cpu := m68k.New(bus)
	bus.SetCPU(cpu)

	regs := cpu.Registers()
	regs.D[0] = 0x00000055
	regs.PC = 0x200
	regs.SR = 0x2700
	cpu.SetState(regs)

	cpu.Step()

	// Register TAS should still set bit 7 (no bus write involved)
	regs = cpu.Registers()
	if regs.D[0]&0xFF != 0xD5 {
		t.Errorf("TAS Dn should set bit 7: expected D0 low byte 0xD5, got 0x%02X", regs.D[0]&0xFF)
	}
}

func TestGenesisBus_A130F1Disable(t *testing.T) {
	bus := makeTestBusWithSRAMSize(largeSRAMROMSize)
	bus.rom[0x200000] = 0x99
	// Enable writable, write data
	bus.Write8(0xA130F1, 0x01)
	bus.Write8(0x200000, 0x42)
	// Disable SRAM: reads return ROM data
	bus.Write8(0xA130F1, 0x00)
	val := bus.Read8(0x200000)
	if val != 0x99 {
		t.Errorf("expected ROM byte 0x99 (SRAM disabled), got 0x%02X", val)
	}
	// Re-enable SRAM - data should still be there
	bus.Write8(0xA130F1, 0x01)
	val = bus.Read8(0x200000)
	if val != 0x42 {
		t.Errorf("expected 0x42 (SRAM data preserved), got 0x%02X", val)
	}
}
