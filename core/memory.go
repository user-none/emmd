// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "github.com/user-none/eblitui/coreif"

// Native 68K bus addresses of the RAM exposed through coreif.Memory.
// Main RAM is canonical at 0xFF0000 and mirrored every 64KB from 0xE00000.
const (
	mainRAMBase       = 0xFF0000
	mainRAMMirrorBase = 0xE00000
	busAddrMax        = 0xFFFFFF
	z80RAMBase        = 0xA00000
)

// Flat memory layout (the RetroAchievements Mega Drive convention):
// 68K main RAM at 0x000000-0x00FFFF followed by cartridge RAM at
// 0x010000-0x01FFFF.
const (
	flatCartRAMBase = 0x010000
	flatCartRAMSize = 0x010000
)

// regions is the static table of native bus regions exposed by Regions.
var regions = []coreif.BusRegion{
	{Name: "Main RAM", Start: mainRAMBase, Size: mainRAMSize},
	{Name: "Z80 RAM", Start: z80RAMBase, Size: z80RAMSize},
}

// nativeByte returns the byte backing a native bus address, or nil when
// the address is not in an exposed region.
func (e *Emulator) nativeByte(addr uint32) *byte {
	switch {
	case addr >= mainRAMMirrorBase && addr <= busAddrMax:
		return &e.bus.ram[addr&(mainRAMSize-1)]
	case addr >= z80RAMBase && addr < z80RAMBase+z80RAMSize:
		return &e.bus.z80RAM[addr-z80RAMBase]
	}
	return nil
}

// flatByte returns the byte backing a flat memory offset, or nil when the
// offset is outside main RAM and the loaded cartridge's RAM.
func (e *Emulator) flatByte(off uint32) *byte {
	switch {
	case off < mainRAMSize:
		return &e.bus.ram[off]
	case off >= flatCartRAMBase && off-flatCartRAMBase < flatCartRAMSize &&
		off-flatCartRAMBase < uint32(len(e.bus.sram)):
		return &e.bus.sram[off-flatCartRAMBase]
	}
	return nil
}

// romByte returns the byte backing a cartridge ROM bus address, or nil
// when the address is past the end of the loaded ROM or outside the
// cartridge area. The reset mapping is used: ROM writes happen before
// Start, when every area shows its own bank, so a bus address is the
// offset in the ROM image, and ROM past the cartridge area cannot be
// reached.
func (e *Emulator) romByte(addr uint32) *byte {
	if addr < cartROMAreaSize && addr < uint32(len(e.bus.rom)) {
		return &e.bus.rom[addr]
	}
	return nil
}

// copyMemory copies between buf and the bytes at consecutive addresses
// starting at addr, stopping at the first unmapped address or on address
// wraparound. It returns the number of bytes copied.
func (e *Emulator) copyMemory(addr uint32, buf []byte, at func(uint32) *byte, write bool) uint32 {
	if e.bus == nil {
		return 0
	}
	for i := range buf {
		cur := addr + uint32(i)
		if cur < addr {
			return uint32(i)
		}
		p := at(cur)
		if p == nil {
			return uint32(i)
		}
		if write {
			*p = buf[i]
		} else {
			buf[i] = *p
		}
	}
	return uint32(len(buf))
}

// ReadMemory reads from a native 68K bus address into buf and returns the
// number of bytes read. RAM is read directly, without bus side effects.
func (e *Emulator) ReadMemory(addr uint32, buf []byte) uint32 {
	return e.copyMemory(addr, buf, e.nativeByte, false)
}

// WriteMemory writes data to a native 68K bus address and returns the
// number of bytes written.
func (e *Emulator) WriteMemory(addr uint32, data []byte) uint32 {
	return e.copyMemory(addr, data, e.nativeByte, true)
}

// Regions returns the native bus regions accessible through ReadMemory
// and WriteMemory.
func (e *Emulator) Regions() []coreif.BusRegion {
	out := make([]coreif.BusRegion, len(regions))
	copy(out, regions)
	return out
}

// ReadMemoryFlat reads from the flat memory layout into buf and returns
// the number of bytes read.
func (e *Emulator) ReadMemoryFlat(off uint32, buf []byte) uint32 {
	return e.copyMemory(off, buf, e.flatByte, false)
}

// WriteMemoryFlat writes data to the flat memory layout and returns the
// number of bytes written.
func (e *Emulator) WriteMemoryFlat(off uint32, data []byte) uint32 {
	return e.copyMemory(off, data, e.flatByte, true)
}

// ReadROM reads from a cartridge ROM bus address into buf and returns the
// number of bytes read.
func (e *Emulator) ReadROM(addr uint32, buf []byte) uint32 {
	return e.copyMemory(addr, buf, e.romByte, false)
}

// WriteROM writes data to a cartridge ROM bus address and returns the
// number of bytes written. The change lasts until the game is closed and
// is not part of save states. A write marks the ROM modified, so Start
// fixes the header checksum.
func (e *Emulator) WriteROM(addr uint32, data []byte) uint32 {
	n := e.copyMemory(addr, data, e.romByte, true)
	if n > 0 {
		e.romModified = true
	}
	return n
}
