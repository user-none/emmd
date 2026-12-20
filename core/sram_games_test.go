// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "testing"

// sramTestCRC is the CRC-32 of Sonic & Knuckles + Sonic The Hedgehog 3
// (USA) (Lock-on Combination), an entry in the SRAM table.
const sramTestCRC = 0x63522553

// makeUndeclaredSRAMBus returns a bus for a 4 MB ROM with no SRAM in its
// header, given the SRAM of the table entry sramTestCRC. Each ROM byte from
// $200000 to $2003FF holds its address's low byte.
func makeUndeclaredSRAMBus() *GenesisBus {
	rom := make([]byte, 0x400000)
	for addr := 0x200000; addr <= 0x2003FF; addr++ {
		rom[addr] = byte(addr)
	}
	bus := newBusFromROM(rom)
	bus.initSaveMemory(sramTestCRC)
	bus.updateSRAMMapping()
	return bus
}

// TestSRAMGames_Table checks the table entries and that no game is also in
// the EEPROM or bank switching table.
func TestSRAMGames_Table(t *testing.T) {
	want := []uint32{0x92F0929E, 0x0C06AA82, 0x63522553}
	if len(sramGames) != len(want) {
		t.Fatalf("%d games, want %d", len(sramGames), len(want))
	}
	for _, crc := range want {
		r, ok := sramGames[crc]
		if !ok {
			t.Errorf("CRC %08X missing", crc)
			continue
		}
		if r.start != 0x200001 || r.end != 0x2003FF {
			t.Errorf("CRC %08X: $%06X-$%06X, want $200001-$2003FF", crc, r.start, r.end)
		}
	}
	for crc := range sramGames {
		if _, ok := eepromGames[crc]; ok {
			t.Errorf("CRC %08X is also in the EEPROM table", crc)
		}
		if mapperGames[crc] {
			t.Errorf("CRC %08X is also in the bank switching table", crc)
		}
	}
}

// TestSRAMGames_NoHeaderSRAM checks that a ROM without an SRAM header and
// not in the table has no save memory.
func TestSRAMGames_NoHeaderSRAM(t *testing.T) {
	bus := newBusFromROM(make([]byte, 0x400000))
	if bus.HasSRAM() {
		t.Fatal("save memory for a ROM without an SRAM header")
	}
}

// TestSRAMGames_Created checks that a table entry gets SRAM of the range's
// size, through the save memory API.
func TestSRAMGames_Created(t *testing.T) {
	bus := makeUndeclaredSRAMBus()
	if !bus.HasSRAM() {
		t.Fatal("HasSRAM false for a table entry")
	}
	if got := len(bus.GetSRAM()); got != 0x3FF {
		t.Fatalf("save memory size %d, want %d", got, 0x3FF)
	}
}

// TestSRAMGames_ControlRegister checks the access the game makes: ROM until
// $A130F1 bit 0 maps the SRAM, odd-address writes and reads while mapped,
// write protect with bit 1, and ROM again after $A130F1 = 0.
func TestSRAMGames_ControlRegister(t *testing.T) {
	bus := makeUndeclaredSRAMBus()
	if got := bus.Read8(0x200011); got != 0x11 {
		t.Fatalf("$200011 before mapping = %02X, want ROM 11", got)
	}
	bus.Write8(0x200011, 0x77)

	bus.Write8(0xA130F1, 0x01)
	if got := bus.Read8(0x200011); got != 0x00 {
		t.Fatalf("$200011 mapped = %02X, want 00 (write while unmapped reached SRAM)", got)
	}
	bus.Write8(0x200011, 0x77)
	bus.Write8(0x2003FF, 0x66)
	if got := bus.Read8(0x200011); got != 0x77 {
		t.Fatalf("$200011 mapped = %02X, want 77", got)
	}
	bus.rom[0x200000] = 0xA5
	if got := bus.Read8(0x200000); got != 0xA5 {
		t.Fatalf("$200000 mapped = %02X, want ROM A5 (below the SRAM range)", got)
	}

	bus.Write8(0xA130F1, 0x03)
	bus.Write8(0x200011, 0x55)
	if got := bus.Read8(0x200011); got != 0x77 {
		t.Fatalf("$200011 write-protected = %02X, want 77", got)
	}

	bus.Write8(0xA130F1, 0x00)
	if got := bus.Read8(0x200011); got != 0x11 {
		t.Fatalf("$200011 after unmapping = %02X, want ROM 11", got)
	}

	mem := bus.GetSRAM()
	if mem[0x10] != 0x77 || mem[0x3FE] != 0x66 {
		t.Fatalf("save memory [10]=%02X [3FE]=%02X, want 77 66", mem[0x10], mem[0x3FE])
	}
}

// TestSRAMGames_SetSRAM checks that save file contents loaded with SetSRAM
// are read at the SRAM addresses.
func TestSRAMGames_SetSRAM(t *testing.T) {
	bus := makeUndeclaredSRAMBus()
	data := make([]byte, 0x3FF)
	data[0x10] = 0x42
	bus.SetSRAM(data)
	bus.Write8(0xA130F1, 0x01)
	if got := bus.Read8(0x200011); got != 0x42 {
		t.Fatalf("$200011 = %02X, want 42", got)
	}
}
