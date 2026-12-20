// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// Cartridge bank switching (genesis_system_reference.md section 2.2,
// Genesis Technical Bulletin #20). The cartridge area $000000-$3FFFFF is
// split into eight areas of 512 KB. Area 0 is fixed to bank 0; registers 1-7
// at the odd addresses $A130F3-$A130FF select the 512 KB ROM bank shown in
// areas 1-7.
const (
	bankSize        = 0x80000  // 512 KB: one bank and one area
	bankShift       = 19       // log2(bankSize)
	bankAreas       = 8        // areas in the cartridge area
	bankNumberMask  = 0x3F     // D5-D0: bank number BN5-BN0
	bankRegFirst    = 0xA130F3 // register 1 (area 1); register 7 is $A130FF
	cartROMAreaSize = 0x400000 // the cartridge area, $000000-$3FFFFF
)

// initMapper turns bank switching on for a cartridge with the bank
// registers (hasMapper) and sets the reset mapping, areas 0-7 showing banks
// 0-7.
func (b *GenesisBus) initMapper(hasMapper bool) {
	b.hasMapper = hasMapper
	for area := range bankAreas {
		b.setBank(area, uint8(area))
	}
}

// setBank sets an area's bank register and the ROM image offset that reads
// of the area start from.
func (b *GenesisBus) setBank(area int, bank uint8) {
	b.bankReg[area] = bank
	b.bankBase[area] = uint32(bank) << bankShift
}

// writeBankRegister applies a byte write to $A130F3-$A130FF; the caller
// checks the range. Only the odd addresses are registers, D7-D6 are not
// used, and a cartridge without the bank registers ignores the write.
func (b *GenesisBus) writeBankRegister(addr uint32, val uint8) {
	if !b.hasMapper || addr&1 == 0 {
		return
	}
	b.setBank(int(addr-bankRegFirst)>>1+1, val&bankNumberMask)
}

// romOffset returns the ROM image offset of size bytes at a cartridge bus
// address, and whether they are all inside the cartridge area and the ROM.
// On a cartridge with the bank registers, areas 1-7 are read through their
// banks; area 0 is fixed. size must not cross an area boundary.
func (b *GenesisBus) romOffset(addr, size uint32) (uint32, bool) {
	if addr+size > cartROMAreaSize {
		return 0, false
	}
	if b.hasMapper && addr >= bankSize {
		addr = b.bankBase[addr>>bankShift] | addr&(bankSize-1)
	}
	return addr, addr+size <= uint32(len(b.rom))
}
