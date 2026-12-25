// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// The layout of the Triple Play cartridges, for a synthetic ROM.
var layoutTest = romLayout{split: 0x200000, base: 0x300000}

// makeSplitROM returns a 3 MB ROM with an SRAM header for $200001-$20FFFF.
// Its first part is filled with $11 after the header and the second with $22.
func makeSplitROM() []byte {
	rom := bytes.Repeat([]byte{0x11}, 0x300000)
	for i := 0x200000; i < len(rom); i++ {
		rom[i] = 0x22
	}
	clear(rom[:0x200])
	copy(rom[0x1B0:], "RA\xF8\x20")
	binary.BigEndian.PutUint32(rom[0x1B4:], 0x200001)
	binary.BigEndian.PutUint32(rom[0x1B8:], 0x20FFFF)
	return rom
}

// makeSplitBus returns a bus for the ROM of makeSplitROM, laid out as if its
// CRC was in the table.
func makeSplitBus() *GenesisBus {
	bus := newBusFromROM(make([]byte, 0x400))
	bus.layoutROM(makeSplitROM(), layoutTest)
	bus.parseSRAMHeader()
	bus.updateSRAMMapping()
	return bus
}

// TestROMLayout_Table checks the entries: the second part starts on the
// boundary it has in the file, after a gap, and ends in the cartridge area.
func TestROMLayout_Table(t *testing.T) {
	want := map[uint32]struct {
		layout romLayout
		size   uint32
	}{
		0x9E5BE31B: {romLayout{0x200000, 0x300000}, 0x300000},
		0x5396796F: {romLayout{0x200000, 0x300000}, 0x300000},
		0x5DD28DD7: {romLayout{0x40000, 0x100000}, 0x80000},
	}
	if len(romLayoutGames) != len(want) {
		t.Fatalf("%d games, want %d", len(romLayoutGames), len(want))
	}
	for crc, w := range want {
		got, ok := romLayoutGames[crc]
		if !ok || got != w.layout {
			t.Errorf("CRC %08X: %+v, want %+v", crc, got, w.layout)
		}
		if end := got.base + w.size - got.split; got.base <= got.split || end > cartROMAreaSize {
			t.Errorf("CRC %08X: second part at $%06X-$%06X", crc, got.base, end-1)
		}
		if mapperGames[crc] {
			t.Errorf("CRC %08X is also in the bank switching table", crc)
		}
	}
}

func TestROMLayout_Reads(t *testing.T) {
	bus := makeSplitBus()
	for _, c := range []struct {
		addr uint32
		want uint8
	}{
		{0x000200, 0x11},
		{0x1FFFFF, 0x11},
		{0x210000, 0x00}, // gap, above the SRAM
		{0x2FFFFF, 0x00},
		{0x300000, 0x22},
		{0x3FFFFF, 0x22},
	} {
		if got := bus.Read8(c.addr); got != c.want {
			t.Errorf("$%06X = $%02X, want $%02X", c.addr, got, c.want)
		}
	}
	if got := bus.Read16(0x3FFFFE); got != 0x2222 {
		t.Errorf("$3FFFFE = $%04X, want $2222", got)
	}
}

// The game accesses its SRAM without writing $A130F1: no ROM is there.
func TestROMLayout_SRAMInGap(t *testing.T) {
	bus := makeSplitBus()
	bus.Write8(0x200003, 0xAA)
	if got := bus.Read8(0x200003); got != 0xAA {
		t.Errorf("$200003 = $%02X after a write, want $AA", got)
	}
	save := bus.GetSRAM()
	if save[2] != 0xAA {
		t.Errorf("save memory [2] = $%02X, want $AA", save[2])
	}
	other := makeSplitBus()
	other.SetSRAM(save)
	if got := other.Read8(0x200003); got != 0xAA {
		t.Errorf("$200003 = $%02X with the save loaded, want $AA", got)
	}
}

// SRAM that a second ROM part covers still needs $A130F1.
func TestROMLayout_SRAMOutsideGap(t *testing.T) {
	bus := newBusFromROM(make([]byte, 0x400))
	rom := makeSplitROM()
	binary.BigEndian.PutUint32(rom[0x1B4:], 0x300001)
	binary.BigEndian.PutUint32(rom[0x1B8:], 0x30FFFF)
	bus.layoutROM(rom, layoutTest)
	bus.parseSRAMHeader()
	bus.updateSRAMMapping()
	if got := bus.Read8(0x300001); got != 0x22 {
		t.Errorf("$300001 = $%02X, want the ROM $22", got)
	}
}

// Any other ROM is used as it is, and a file too short for its entry (its CRC
// can be forged) is not split.
func TestROMLayout_Unchanged(t *testing.T) {
	rom := makeSplitROM()
	bus := newBusFromROM(rom)
	if !bytes.Equal(bus.rom, rom) {
		t.Error("a ROM that is not in the table was changed")
	}
	short := make([]byte, 0x1000)
	bus.layoutROM(short, layoutTest)
	if !bytes.Equal(bus.rom, short) {
		t.Error("a ROM shorter than its first part was changed")
	}
}

// ROM patches use cartridge addresses, so they reach the second part, and the
// checksum is taken over the addresses, as the game does it.
func TestROMLayout_WriteROM(t *testing.T) {
	e := newTestEmulatorFromROM(testROM())
	rom := makeSplitROM()
	binary.BigEndian.PutUint32(rom[romEndOffset:], 0x3FFFFF)
	e.bus.layoutROM(rom, layoutTest)
	if n := e.WriteROM(0x300010, []byte{0x33}); n != 1 {
		t.Fatalf("WriteROM wrote %d bytes, want 1", n)
	}
	if got := e.bus.Read8(0x300010); got != 0x33 {
		t.Errorf("$300010 = $%02X, want $33", got)
	}
	fixChecksum(e.bus.rom)
	var sum uint16
	for a := uint32(checksumStart); a < cartROMAreaSize; a += 2 {
		sum += e.bus.readROM16(a)
	}
	if got := e.bus.readROM16(checksumOffset); got != sum {
		t.Errorf("checksum = $%04X, want $%04X", got, sum)
	}
}
