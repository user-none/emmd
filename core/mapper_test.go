// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"testing"

	"github.com/user-none/go-chip-m68k"
	"github.com/user-none/go-chip-sn76489"
)

// mapperTestROMSize is the size of the Super Street Fighter II ROMs: 10
// banks of 512 KB.
const mapperTestROMSize = 10 * bankSize

// makeBankedROM returns a ROM of size bytes where every byte of bank n
// is $B0+n, except the first word of each bank, which is $Bn followed by
// $00, and the last word, which is $00 followed by $Bn.
func makeBankedROM(size int) []byte {
	rom := make([]byte, size)
	for i := range rom {
		rom[i] = 0xB0 + byte(i/bankSize)
	}
	for n := 0; n*bankSize < size; n++ {
		base := n * bankSize
		rom[base], rom[base+1] = 0xB0+byte(n), 0x00
		rom[base+bankSize-2], rom[base+bankSize-1] = 0x00, 0xB0+byte(n)
	}
	return rom
}

// newBusFromROM builds a bus for rom with the chips it needs.
func newBusFromROM(rom []byte) *GenesisBus {
	vdp := NewVDP(false)
	psg := sn76489.New(3579545, 48000, psgBufferSize, sn76489.Sega)
	ym := NewYM2612()
	io := NewIO(vdp, psg, ym, ConsoleUSA)
	bus := NewGenesisBus(rom, vdp, io, psg, ym)
	bus.SetCPU(m68k.New(bus))
	return bus
}

// makeMapperBus returns a bus for a 5 MB banked ROM with the mapper on.
func makeMapperBus() *GenesisBus {
	bus := newBusFromROM(makeBankedROM(mapperTestROMSize))
	bus.initMapper(true)
	return bus
}

// bankFill is the fill byte of bank n in makeBankedROM.
func bankFill(n int) uint8 { return 0xB0 + uint8(n) }

func TestMapper_ResetMapping(t *testing.T) {
	bus := makeMapperBus()
	for area := 0; area < bankAreas; area++ {
		if got := bus.Read8(uint32(area*bankSize) + 2); got != bankFill(area) {
			t.Errorf("area %d reads %02X, want %02X", area, got, bankFill(area))
		}
		if got := bus.bankReg[area]; got != uint8(area) {
			t.Errorf("bankReg[%d] = %d, want %d", area, got, area)
		}
	}
}

func TestMapper_RegisterWriteMapsArea(t *testing.T) {
	bus := makeMapperBus()
	bus.Write8(0xA130FD, 8)
	bus.Write8(0xA130FF, 9)
	bus.Write8(0xA130F3, 3)
	checks := []struct {
		addr uint32
		want uint8
	}{
		{0x000002, bankFill(0)},
		{0x080002, bankFill(3)},
		{0x100002, bankFill(2)},
		{0x300002, bankFill(8)},
		{0x380002, bankFill(9)},
	}
	for _, c := range checks {
		if got := bus.Read8(c.addr); got != c.want {
			t.Errorf("Read8(%06X) = %02X, want %02X", c.addr, got, c.want)
		}
	}
	if got := bus.Read16(0x380000); got != 0xB900 {
		t.Errorf("Read16(380000) = %04X, want B900", got)
	}
}

func TestMapper_AreaZeroFixed(t *testing.T) {
	bus := makeMapperBus()
	for addr := uint32(0xA130F0); addr <= 0xA130FF; addr++ {
		bus.Write8(addr, 9)
	}
	if got := bus.Read8(0x000002); got != bankFill(0) {
		t.Errorf("area 0 reads %02X, want %02X", got, bankFill(0))
	}
}

func TestMapper_BankNumberMasked(t *testing.T) {
	bus := makeMapperBus()
	bus.Write8(0xA130FF, 0xC9)
	if got := bus.bankReg[7]; got != 9 {
		t.Errorf("bankReg[7] = %d, want 9", got)
	}
	if got := bus.Read8(0x380002); got != bankFill(9) {
		t.Errorf("area 7 reads %02X, want %02X", got, bankFill(9))
	}
}

func TestMapper_RegistersReadZero(t *testing.T) {
	bus := makeMapperBus()
	bus.Write8(0xA130FF, 9)
	if got := bus.Read8(0xA130FF); got != 0 {
		t.Errorf("Read8(A130FF) = %02X, want 0", got)
	}
	if got := bus.Read16(0xA130FE); got != 0 {
		t.Errorf("Read16(A130FE) = %04X, want 0", got)
	}
}

func TestMapper_WordWritesIgnored(t *testing.T) {
	bus := makeMapperBus()
	bus.Write16(0xA130FE, 0x0009)
	bus.Write32(0xA130FC, 0x00080009)
	if bus.bankReg[6] != 6 || bus.bankReg[7] != 7 {
		t.Errorf("banks after word writes = %d, %d; want 6, 7", bus.bankReg[6], bus.bankReg[7])
	}
}

func TestMapper_Read32AcrossAreas(t *testing.T) {
	bus := makeMapperBus()
	bus.Write8(0xA130FD, 8)
	bus.Write8(0xA130FF, 2)
	if got := bus.Read32(0x37FFFE); got != 0x00B8B200 {
		t.Errorf("Read32(37FFFE) = %08X, want 00B8B200", got)
	}
}

func TestMapper_BankPastEndReadsZero(t *testing.T) {
	bus := makeMapperBus()
	bus.Write8(0xA130FF, 20)
	if got := bus.Read8(0x380002); got != 0 {
		t.Errorf("Read8 = %02X, want 0", got)
	}
	if got := bus.Read16(0x380002); got != 0 {
		t.Errorf("Read16 = %04X, want 0", got)
	}
	if got := bus.Read32(0x380002); got != 0 {
		t.Errorf("Read32 = %08X, want 0", got)
	}
}

func TestMapper_SRAMOverlaysBanks(t *testing.T) {
	rom := makeBankedROM(mapperTestROMSize)
	copy(rom[0x1B0:], []byte{'R', 'A', 0xF8, 0x20, 0x00, 0x20, 0x00, 0x00, 0x00, 0x20, 0x3F, 0xFF})
	bus := newBusFromROM(rom)
	bus.initMapper(true)
	bus.Write8(0xA130F9, 9)
	bus.Write8(0xA130F1, 0x01)
	bus.Write8(0x200001, 0x5A)
	if got := bus.Read8(0x200001); got != 0x5A {
		t.Errorf("SRAM read %02X, want 5A", got)
	}
	bus.Write8(0xA130F1, 0x00)
	if got := bus.Read8(0x200002); got != bankFill(9) {
		t.Errorf("ROM read %02X, want %02X", got, bankFill(9))
	}
}

func TestMapper_Z80WindowAndDMASeeBanks(t *testing.T) {
	bus := makeMapperBus()
	bus.Write8(0xA130FF, 9)
	z := NewZ80Memory(bus)
	z.bankRegister = 0x380000 >> 15
	if got := z.Read(0x8002); got != bankFill(9) {
		t.Errorf("Z80 window reads %02X, want %02X", got, bankFill(9))
	}
	if got := bus.ReadWord(0x380000); got != 0xB900 {
		t.Errorf("ReadWord(380000) = %04X, want B900", got)
	}
}

func TestMapper_OffWithoutTableEntry(t *testing.T) {
	bus := newBusFromROM(makeBankedROM(mapperTestROMSize))
	if bus.hasMapper {
		t.Fatal("mapper on for a ROM not in the table")
	}
	bus.Write8(0xA130FF, 9)
	if bus.bankReg[7] != 7 {
		t.Errorf("bankReg[7] = %d after a write without the mapper, want 7", bus.bankReg[7])
	}
	if got := bus.Read8(0x380002); got != bankFill(7) {
		t.Errorf("Read8(380002) = %02X, want %02X", got, bankFill(7))
	}
	if got := bus.Read8(0x400002); got != 0 {
		t.Errorf("Read8(400002) = %02X, want 0", got)
	}
}

func TestMapper_ROMOverMaxCut(t *testing.T) {
	bus := newBusFromROM(make([]byte, maxROMSize+bankSize))
	if len(bus.rom) != maxROMSize {
		t.Errorf("ROM length %d, want %d", len(bus.rom), maxROMSize)
	}
}

func TestMapper_ROMByteStopsAtCartArea(t *testing.T) {
	e := &Emulator{bus: newBusFromROM(makeBankedROM(mapperTestROMSize))}
	buf := make([]byte, 2)
	if n := e.ReadROM(cartROMAreaSize-1, buf); n != 1 || buf[0] != bankFill(7) {
		t.Errorf("ReadROM at the area end = %d, % X; want 1, %02X", n, buf, bankFill(7))
	}
	if n := e.WriteROM(cartROMAreaSize, []byte{0xAA}); n != 0 {
		t.Errorf("WriteROM at %06X returned %d, want 0", cartROMAreaSize, n)
	}
	if e.bus.rom[cartROMAreaSize] != bankFill(8) {
		t.Error("ROM past the cartridge area was changed")
	}
}

// TestMapper_GameTable checks the table holds the six Super Street
// Fighter II releases and none of them is also an EEPROM game.
func TestMapper_GameTable(t *testing.T) {
	want := []uint32{0x165DEFBF, 0x682C192F, 0xD8EEB2BD, 0x0BDCCC83, 0xBFDE41C8, 0xEA6E8AFC}
	if len(mapperGames) != len(want) {
		t.Fatalf("%d games, want %d", len(mapperGames), len(want))
	}
	for _, crc := range want {
		if !mapperGames[crc] {
			t.Errorf("CRC %08X missing", crc)
		}
	}
	for crc := range mapperGames {
		if _, ok := eepromGames[crc]; ok {
			t.Errorf("CRC %08X is in both tables", crc)
		}
	}
}

func TestMapper_SaveStateRoundTrip(t *testing.T) {
	e := createTestEmulator()
	e.bus.initMapper(true)
	e.bus.Write8(0xA130FD, 8)
	e.bus.Write8(0xA130FF, 9)
	state := mustSerialize(t, e)

	e2 := createTestEmulator()
	e2.bus.initMapper(true)
	if err := e2.Deserialize(state); err != nil {
		t.Fatal(err)
	}
	if e2.bus.bankReg != e.bus.bankReg || e2.bus.bankBase != e.bus.bankBase {
		t.Errorf("banks %v %v, want %v %v", e2.bus.bankReg, e2.bus.bankBase, e.bus.bankReg, e.bus.bankBase)
	}
}

// TestMapper_SaveStateWithoutMapper checks that the banks are plain bus
// state: they load into a game without the mapper.
func TestMapper_SaveStateWithoutMapper(t *testing.T) {
	e := createTestEmulator()
	e.bus.initMapper(true)
	e.bus.Write8(0xA130F3, 5)
	state := mustSerialize(t, e)

	e2 := createTestEmulator()
	if err := e2.Deserialize(state); err != nil {
		t.Fatal(err)
	}
	if e2.bus.bankReg[1] != 5 || e2.bus.hasMapper {
		t.Errorf("bankReg[1] = %d, hasMapper %v; want 5, false", e2.bus.bankReg[1], e2.bus.hasMapper)
	}
}
