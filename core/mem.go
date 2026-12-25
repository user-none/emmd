// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"hash/crc32"

	"github.com/user-none/go-chip-m68k"
	"github.com/user-none/go-chip-sn76489"
)

const (
	mainRAMSize = 0x10000  // 64KB main 68K RAM
	z80RAMSize  = 0x2000   // 8KB Z80 RAM
	maxROMSize  = 0x800000 // 8MB max ROM, the most the desktop ROM loader accepts
)

// GenesisBus implements m68k.Bus with the full Genesis memory map.
//
// Address map (M68K view, 24-bit):
//
//	0x000000-0x3FFFFF  ROM (read-only; up to 8MB through the bank
//	                   registers on a cartridge that has them)
//	0x200000-0x3FFFFF  SRAM (when enabled via $A130F1, overlays ROM)
//	0xA00000-0xA0FFFF  Z80 address space (0xA00000-0xA01FFF = 8KB Z80 RAM)
//	0xA10000-0xA1001F  I/O registers
//	0xA11100-0xA11101  Z80 bus request
//	0xA11200-0xA11201  Z80 reset
//	0xA130F1           SRAM control register
//	0xA130F3-0xA130FF  Bank registers for areas 1-7 (odd addresses)
//	0xC00000-0xC00003  VDP data port
//	0xC00004-0xC00007  VDP control port
//	0xC00008-0xC0000F  VDP HV counter, PSG, debug
//	0xC00011           PSG write port
//	0xE00000-0xFFFFFF  68K main RAM (64KB physical, mirrored every $10000)
type GenesisBus struct {
	rom    []byte
	ram    [mainRAMSize]byte
	z80RAM [z80RAMSize]byte
	vdp    *VDP
	io     *IO
	psg    *sn76489.SN76489
	ym2612 *YM2612

	// SRAM fields
	sram         []byte // Battery-backed SRAM
	sramStart    uint32 // SRAM start address from ROM header
	sramEnd      uint32 // SRAM end address from ROM header
	sramReg      uint8  // SRAM control register ($A130F1) bits 1-0 as written
	sramEnabled  bool   // SRAM mapped into address space (vs ROM)
	sramWritable bool   // SRAM is mapped and not write-protected

	// eeprom is the cartridge's serial EEPROM, nil when the game has none.
	// A game with an EEPROM has no SRAM.
	eeprom *eeprom

	// romLayout is where the parts of a ROM that is not at consecutive
	// addresses are (rom_layout.go); zero for any other. rom is already laid
	// out.
	romLayout romLayout

	// Bank switching (mapper.go). hasMapper is set for a cartridge with
	// the bank registers; bankReg holds each area's register as written
	// (area 0 always 0) and bankBase the image offset of its bank.
	hasMapper bool
	bankReg   [bankAreas]uint8
	bankBase  [bankAreas]uint32

	z80BusRequested bool
	z80Reset        bool   // true when the Z80 is out of reset (running)
	grantTime       uint64 // time in system cycles from which a bus request is granted

	// CPU reference for instruction-aware bus behavior (e.g., TAS write suppression)
	cpu *m68k.CPU

	// clock returns the time in system cycles of the current access. When nil the
	// 68K's cycle count is used.
	clock func() uint64

	// hold makes the CPU whose access is running wait for a time in system
	// cycles. When nil no access waits.
	hold func(cycles uint64)

	// z80Ctl applies writes to the bus request and reset registers in
	// time order with the Z80. When nil the registers are set directly.
	z80Ctl z80Controller
}

// z80Controller is implemented by the emulator loop. It brings the Z80 up
// to the time of a 68K write to $A11100 or $A11200 before the write takes
// effect.
type z80Controller interface {
	setBusRequest(req bool)
	setZ80Run(run bool)
}

// NewGenesisBus creates a new GenesisBus with the given ROM, VDP, IO, PSG, and YM2612.
func NewGenesisBus(rom []byte, vdp *VDP, io *IO, psg *sn76489.SN76489, ym2612 *YM2612) *GenesisBus {
	if len(rom) > maxROMSize {
		rom = rom[:maxROMSize]
	}

	bus := &GenesisBus{
		vdp:    vdp,
		io:     io,
		psg:    psg,
		ym2612: ym2612,
	}
	crc := crc32.ChecksumIEEE(rom)
	bus.layoutROM(rom, romLayoutGames[crc])
	bus.initSaveMemory(crc)
	bus.initMapper(mapperGames[crc])
	bus.updateSRAMMapping()
	return bus
}

// initSaveMemory sets up the save memory of the cartridge whose ROM has the
// given CRC-32: the serial EEPROM of a game in the EEPROM table, whatever
// its header declares; the SRAM of a game in the SRAM table, which its
// header does not declare; otherwise the SRAM its header declares.
func (b *GenesisBus) initSaveMemory(crc uint32) {
	if cfg, ok := eepromGames[crc]; ok {
		b.eeprom = newEEPROM(cfg)
		return
	}
	if r, ok := sramGames[crc]; ok {
		b.initSRAM(r.start, r.end)
		return
	}
	b.parseSRAMHeader()
}

// initSRAM creates the SRAM at start-end.
func (b *GenesisBus) initSRAM(start, end uint32) {
	b.sram = make([]byte, end-start+1)
	b.sramStart = start
	b.sramEnd = end
}

// SetCPU sets the CPU reference for instruction-aware bus behavior.
// Called after CPU creation due to circular construction dependency.
func (b *GenesisBus) SetCPU(cpu *m68k.CPU) {
	b.cpu = cpu
}

// now returns the time in system cycles of the current access.
func (b *GenesisBus) now() uint64 {
	if b.clock != nil {
		return b.clock()
	}
	if b.cpu != nil {
		return b.cpu.Cycles() * systemCyclesPerM68KCycle
	}
	return 0
}

// busGranted reports whether a bus request has been granted at the time
// of the current access: the request is set and the Z80 has given up the
// bus.
func (b *GenesisBus) busGranted() bool {
	return b.z80BusRequested && b.now() >= b.grantTime
}

// writeBusRequest applies a write to the bus request register ($A11100).
func (b *GenesisBus) writeBusRequest(req bool) {
	if b.z80Ctl != nil {
		b.z80Ctl.setBusRequest(req)
		return
	}
	b.z80BusRequested = req
}

// writeZ80Reset applies a write to the reset register ($A11200); run is
// true when the Z80 is released from reset.
func (b *GenesisBus) writeZ80Reset(run bool) {
	if b.z80Ctl != nil {
		b.z80Ctl.setZ80Run(run)
		return
	}
	b.z80Reset = run
}

// isTASWriteBack returns true if the current 68K instruction is TAS with a
// memory operand. On Genesis hardware, the TAS read-modify-write bus cycle
// does not complete the write-back phase because the VDP bus arbiter does
// not support RMW cycles.
func (b *GenesisBus) isTASWriteBack() bool {
	if b.cpu == nil {
		return false
	}
	ir := b.cpu.IR()
	// TAS opcode: 0100 1010 11MM MRRR (0x4AC0-0x4AFF)
	// Mode 000 = data register (write goes to register, not bus)
	return ir&0xFFC0 == 0x4AC0 && ir&0x0038 != 0
}

// parseSRAMHeader reads the ROM header at $1B0-$1BB for SRAM metadata.
func (b *GenesisBus) parseSRAMHeader() {
	if len(b.rom) < 0x1BC {
		return
	}
	// Check for "RA" signature at $1B0
	if b.rom[0x1B0] != 'R' || b.rom[0x1B1] != 'A' {
		return
	}
	start := uint32(b.rom[0x1B4])<<24 | uint32(b.rom[0x1B5])<<16 |
		uint32(b.rom[0x1B6])<<8 | uint32(b.rom[0x1B7])
	end := uint32(b.rom[0x1B8])<<24 | uint32(b.rom[0x1B9])<<16 |
		uint32(b.rom[0x1BA])<<8 | uint32(b.rom[0x1BB])

	// Validate address range is within SRAM region
	if start < 0x200000 || end < start || end > 0x3FFFFF {
		return
	}
	b.initSRAM(start, end)
}

// sramReadByte returns the SRAM byte value, or 0 if out of range.
func (b *GenesisBus) sramReadByte(addr uint32) byte {
	offset := addr - b.sramStart
	if offset < uint32(len(b.sram)) {
		return b.sram[offset]
	}
	return 0
}

// Read8 implements m68k.Bus.
func (b *GenesisBus) Read8(addr uint32) uint8 {
	addr &= 0xFFFFFF
	switch {
	case addr < 0x400000:
		if b.eeprom != nil {
			if v, ok := b.eeprom.readByte(addr); ok {
				return v
			}
		}
		if b.sramEnabled && b.sram != nil && addr >= b.sramStart && addr <= b.sramEnd {
			return b.sramReadByte(addr)
		}
		return b.readROM8(addr)
	case addr >= 0xA00000 && addr <= 0xA0FFFF:
		return b.readZ808(addr)
	case addr >= 0xA10000 && addr <= 0xA1001F:
		return b.io.ReadRegister(b.now(), addr)
	case addr >= 0xA11100 && addr <= 0xA11101:
		word := b.openBus()
		open := uint8(word >> 8)
		if addr&1 != 0 {
			open = uint8(word)
		}
		if b.busGranted() {
			return open &^ 0x01
		}
		return open | 0x01
	case addr >= 0xA11200 && addr <= 0xA11201:
		return 0x00
	case addr >= 0xC00000 && addr <= 0xDFFFFF:
		port := addr & 0x1F
		switch {
		case port <= 0x03:
			val := b.readVDPData()
			if addr&1 == 0 {
				return uint8(val >> 8)
			}
			return uint8(val)
		case port <= 0x07:
			val := b.readVDPStatus()
			if addr&1 == 0 {
				return uint8(val >> 8)
			}
			return uint8(val)
		case port <= 0x0F:
			val := b.vdp.ReadHVCounterAtCycle(b.now())
			if addr&1 == 0 {
				return uint8(val >> 8)
			}
			return uint8(val)
		default:
			return 0
		}
	case addr >= 0xA130F0 && addr <= 0xA130FF:
		if addr == 0xA130F1 {
			return b.sramControl()
		}
		return 0
	case addr >= 0xE00000:
		return b.ram[addr&0xFFFF]
	default:
		return 0
	}
}

// Read16 implements m68k.Bus.
func (b *GenesisBus) Read16(addr uint32) uint16 {
	addr &= 0xFFFFFF
	switch {
	case addr < 0x400000:
		if b.eeprom != nil && b.eeprom.claims(addr, 2) {
			return uint16(b.Read8(addr))<<8 | uint16(b.Read8(addr+1))
		}
		if b.sramEnabled && b.sram != nil && addr >= b.sramStart && addr <= b.sramEnd {
			return uint16(b.sramReadByte(addr))<<8 | uint16(b.sramReadByte(addr+1))
		}
		return b.readROM16(addr)
	case addr >= 0xA00000 && addr <= 0xA0FFFF:
		return b.readZ8016(addr)
	case addr >= 0xA10000 && addr <= 0xA1001F:
		cycle := b.now()
		return uint16(b.io.ReadRegister(cycle, addr))<<8 | uint16(b.io.ReadRegister(cycle, addr+1))
	case addr >= 0xA11100 && addr <= 0xA11101:
		open := b.openBus()
		if b.busGranted() {
			return open &^ 0x0100
		}
		return open | 0x0100
	case addr >= 0xA11200 && addr <= 0xA11201:
		return 0x0000
	case addr >= 0xC00000 && addr <= 0xDFFFFF:
		port := addr & 0x1F
		switch {
		case port <= 0x03:
			return b.readVDPData()
		case port <= 0x07:
			return b.readVDPStatus()
		case port <= 0x0F:
			return b.vdp.ReadHVCounterAtCycle(b.now())
		default:
			return 0
		}
	case addr >= 0xA130F0 && addr <= 0xA130FF:
		if addr == 0xA130F1 {
			return uint16(b.sramControl())
		}
		return 0
	case addr >= 0xE00000:
		idx := addr & 0xFFFF
		return uint16(b.ram[idx])<<8 | uint16(b.ram[(idx+1)&0xFFFF])
	default:
		return 0
	}
}

// Read32 implements m68k.Bus.
func (b *GenesisBus) Read32(addr uint32) uint32 {
	addr &= 0xFFFFFF
	switch {
	case addr < 0x400000:
		if b.eeprom != nil && b.eeprom.claims(addr, 4) {
			return uint32(b.Read16(addr))<<16 | uint32(b.Read16(addr+2))
		}
		if b.sramEnabled && b.sram != nil && addr >= b.sramStart && addr <= b.sramEnd {
			return uint32(b.sramReadByte(addr))<<24 | uint32(b.sramReadByte(addr+1))<<16 |
				uint32(b.sramReadByte(addr+2))<<8 | uint32(b.sramReadByte(addr+3))
		}
		return b.readROM32(addr)
	case addr >= 0xA00000 && addr <= 0xA0FFFF:
		return b.readZ8032(addr)
	case addr >= 0xA10000 && addr <= 0xA1001F:
		cycle := b.now()
		return uint32(b.io.ReadRegister(cycle, addr))<<24 | uint32(b.io.ReadRegister(cycle, addr+1))<<16 |
			uint32(b.io.ReadRegister(cycle, addr+2))<<8 | uint32(b.io.ReadRegister(cycle, addr+3))
	case addr >= 0xA11100 && addr <= 0xA11101:
		if b.busGranted() {
			return 0x00000000
		}
		return 0x01000000
	case addr >= 0xA11200 && addr <= 0xA11201:
		return 0x00000000
	case addr >= 0xC00000 && addr <= 0xDFFFFF:
		port := addr & 0x1F
		switch {
		case port <= 0x03:
			hi := uint32(b.readVDPData())
			lo := uint32(b.readVDPData())
			return hi<<16 | lo
		case port <= 0x07:
			hi := uint32(b.readVDPStatus())
			lo := uint32(b.readVDPStatus())
			return hi<<16 | lo
		case port <= 0x0F:
			hv := uint32(b.vdp.ReadHVCounterAtCycle(b.now()))
			return hv<<16 | hv
		default:
			return 0
		}
	case addr >= 0xA130F0 && addr <= 0xA130FF:
		if addr == 0xA130F1 {
			return uint32(b.sramControl())
		}
		return 0
	case addr >= 0xE00000:
		idx := addr & 0xFFFF
		return uint32(b.ram[idx])<<24 | uint32(b.ram[(idx+1)&0xFFFF])<<16 |
			uint32(b.ram[(idx+2)&0xFFFF])<<8 | uint32(b.ram[(idx+3)&0xFFFF])
	default:
		return 0
	}
}

// Write8 implements m68k.Bus.
// Genesis hardware: TAS memory write-back fails because the VDP bus
// arbiter does not support read-modify-write cycles. Suppress the write.
func (b *GenesisBus) Write8(addr uint32, val uint8) {
	if b.isTASWriteBack() {
		return
	}
	b.write8(addr, val)
}

// write8 writes a byte to the 68K address space. The Z80 bank window uses
// it directly: the TAS write-back check applies only to the 68K's own
// writes.
func (b *GenesisBus) write8(addr uint32, val uint8) {
	addr &= 0xFFFFFF
	switch {
	case addr < 0x400000:
		if b.eeprom != nil && b.eeprom.writeLanes(addr, uint32(val), 1) {
			return
		}
		if b.sramWritable && b.sram != nil && addr >= b.sramStart && addr <= b.sramEnd {
			offset := addr - b.sramStart
			if offset < uint32(len(b.sram)) {
				b.sram[offset] = val
			}
		}
	case addr >= 0xA00000 && addr <= 0xA0FFFF:
		b.writeZ808(addr, val)
	case addr >= 0xA10000 && addr <= 0xA1001F:
		b.io.WriteRegister(b.now(), addr, val)
	case addr >= 0xA11100 && addr <= 0xA11101:
		if addr == 0xA11100 {
			b.writeBusRequest(val&0x01 != 0)
		}
	case addr >= 0xA11200 && addr <= 0xA11201:
		if addr == 0xA11200 {
			b.writeZ80Reset(val&0x01 != 0)
		}
	case addr >= 0xC00000 && addr <= 0xDFFFFF:
		port := addr & 0x1F
		switch {
		case port <= 0x03:
			b.writeVDPData(uint16(val)<<8 | uint16(val))
		case port <= 0x07:
			b.vdp.WriteControl(b.now(), uint16(val)<<8|uint16(val))
		case port >= 0x10 && port < 0x18:
			b.psg.Write(val)
		}
	case addr >= 0xA130F0 && addr <= 0xA130FF:
		if addr == 0xA130F1 {
			b.setSRAMControl(val)
		} else if addr >= bankRegFirst {
			b.writeBankRegister(addr, val)
		}
	case addr >= 0xE00000:
		b.ram[addr&0xFFFF] = val
	}
}

// Write16 implements m68k.Bus.
func (b *GenesisBus) Write16(addr uint32, val uint16) {
	addr &= 0xFFFFFF
	switch {
	case addr < 0x400000:
		if b.eeprom != nil && b.eeprom.writeLanes(addr, uint32(val), 2) {
			return
		}
		if b.sramWritable && b.sram != nil && addr >= b.sramStart && addr <= b.sramEnd {
			offset := addr - b.sramStart
			sramLen := uint32(len(b.sram))
			if offset < sramLen {
				b.sram[offset] = byte(val >> 8)
			}
			if offset+1 < sramLen {
				b.sram[offset+1] = byte(val)
			}
		}
	case addr >= 0xA00000 && addr <= 0xA0FFFF:
		b.writeZ8016(addr, val)
	case addr >= 0xA10000 && addr <= 0xA1001F:
		cycle := b.now()
		b.io.WriteRegister(cycle, addr, byte(val>>8))
		b.io.WriteRegister(cycle, addr+1, byte(val))
	case addr >= 0xA11100 && addr <= 0xA11101:
		b.writeBusRequest(val&0x0100 != 0)
	case addr >= 0xA11200 && addr <= 0xA11201:
		b.writeZ80Reset(val&0x0100 != 0)
	case addr >= 0xC00000 && addr <= 0xDFFFFF:
		port := addr & 0x1F
		switch {
		case port <= 0x03:
			b.writeVDPData(val)
		case port <= 0x07:
			b.vdp.WriteControl(b.now(), val)
		case port >= 0x10 && port < 0x18:
			b.psg.Write(byte(val))
		}
	case addr >= 0xA130F0 && addr <= 0xA130FF:
		if addr == 0xA130F1 {
			b.setSRAMControl(uint8(val))
		}
	case addr >= 0xE00000:
		idx := addr & 0xFFFF
		b.ram[idx] = byte(val >> 8)
		b.ram[(idx+1)&0xFFFF] = byte(val)
	}
}

// Write32 implements m68k.Bus.
func (b *GenesisBus) Write32(addr uint32, val uint32) {
	addr &= 0xFFFFFF
	switch {
	case addr < 0x400000:
		if b.eeprom != nil && b.eeprom.writeLanes(addr, val, 4) {
			return
		}
		if b.sramWritable && b.sram != nil && addr >= b.sramStart && addr <= b.sramEnd {
			offset := addr - b.sramStart
			sramLen := uint32(len(b.sram))
			for i := uint32(0); i < 4; i++ {
				if offset+i < sramLen {
					b.sram[offset+i] = byte(val >> (24 - i*8))
				}
			}
		}
	case addr >= 0xA00000 && addr <= 0xA0FFFF:
		b.writeZ8032(addr, val)
	case addr >= 0xA10000 && addr <= 0xA1001F:
		cycle := b.now()
		b.io.WriteRegister(cycle, addr, byte(val>>24))
		b.io.WriteRegister(cycle, addr+1, byte(val>>16))
		b.io.WriteRegister(cycle, addr+2, byte(val>>8))
		b.io.WriteRegister(cycle, addr+3, byte(val))
	case addr >= 0xA11100 && addr <= 0xA11101:
		b.writeBusRequest(val&0x0100 != 0)
	case addr >= 0xA11200 && addr <= 0xA11201:
		b.writeZ80Reset(val&0x0100 != 0)
	case addr >= 0xC00000 && addr <= 0xDFFFFF:
		port := addr & 0x1F
		switch {
		case port <= 0x03:
			b.writeVDPData(uint16(val >> 16))
			b.writeVDPData(uint16(val))
		case port <= 0x07:
			cycle := b.now()
			b.vdp.WriteControl(cycle, uint16(val>>16))
			b.vdp.WriteControl(cycle, uint16(val))
		case port >= 0x10 && port < 0x18:
			b.psg.Write(byte(val))
		}
	case addr >= 0xA130F0 && addr <= 0xA130FF:
		if addr == 0xA130F1 {
			b.setSRAMControl(uint8(val))
		}
	case addr >= 0xE00000:
		idx := addr & 0xFFFF
		b.ram[idx] = byte(val >> 24)
		b.ram[(idx+1)&0xFFFF] = byte(val >> 16)
		b.ram[(idx+2)&0xFFFF] = byte(val >> 8)
		b.ram[(idx+3)&0xFFFF] = byte(val)
	}
}

// AcknowledgeInterrupt implements m68k.InterruptAcknowledger. The VDP is
// the only device that interrupts the 68K.
func (b *GenesisBus) AcknowledgeInterrupt(level uint8) {
	b.vdp.AcknowledgeInterrupt(level)
}

// readVDPData reads a word from the VDP data port. The VDP does the read after
// the writes in the FIFO, and the CPU waits for it.
func (b *GenesisBus) readVDPData() uint16 {
	if now := b.now(); b.hold != nil {
		if idle := b.vdp.fifoIdle(now); idle > now {
			b.hold(idle - now)
		}
	}
	return b.vdp.ReadData()
}

// writeVDPData writes a word to the VDP data port. While the write FIFO is
// full the VDP does not end the bus cycle and the CPU waits.
func (b *GenesisBus) writeVDPData(val uint16) {
	if wait := b.vdp.fifoWait(b.now()); wait > 0 && b.hold != nil {
		b.hold(wait)
	}
	b.vdp.WriteData(b.now(), val)
}

// readVDPStatus returns the VDP status register as the 68K reads it. The VDP
// does not drive bits 15-10 (vdp_reference.md section 4).
func (b *GenesisBus) readVDPStatus() uint16 {
	return b.vdp.ReadControl(b.now()) | b.openBus()&0xFC00
}

// openBus returns the value of undriven data bus lines: the instruction
// word after the current instruction, which is what the 68000 last
// prefetched. Used for the undocumented bits of $A11100
// (genesis_system_reference.md section 4.1) and of the VDP status register.
func (b *GenesisBus) openBus() uint16 {
	if b.cpu == nil {
		return 0
	}
	pc := b.cpu.PC() & 0xFFFFFE
	if pc >= 0xE00000 {
		idx := pc & 0xFFFF
		return uint16(b.ram[idx])<<8 | uint16(b.ram[(idx+1)&0xFFFF])
	}
	return b.readROM16(pc)
}

// Reset implements m68k.Bus. The 68000 RESET instruction only pulses the
// reset output; work RAM and Z80 RAM have no reset input and keep their
// contents, so nothing changes here.
func (b *GenesisBus) Reset() {}

// sramDirectROMSize is the largest ROM whose backup RAM at $200000 is
// accessed directly, without the SRAM control register
// (genesis_system_reference.md section 8.1).
const sramDirectROMSize = 0x200000

// sramControl returns the SRAM control register ($A130F1) value as last
// written.
func (b *GenesisBus) sramControl() uint8 {
	return b.sramReg
}

// setSRAMControl applies a write to the SRAM control register ($A130F1):
// bit 0 maps SRAM over ROM, bit 1 write-protects it.
func (b *GenesisBus) setSRAMControl(val uint8) {
	b.sramReg = val & 0x03
	b.updateSRAMMapping()
}

// updateSRAMMapping derives whether SRAM is mapped and writable. On a
// cartridge of up to 2 MB of ROM, or with the SRAM between two parts of the
// ROM, nothing else is at its addresses, so SRAM is always mapped and
// writable; otherwise the control register decides.
func (b *GenesisBus) updateSRAMMapping() {
	if len(b.rom) <= sramDirectROMSize || b.inROMGap(b.sramStart, b.sramEnd) {
		b.sramEnabled = true
		b.sramWritable = true
		return
	}
	b.sramEnabled = b.sramReg&0x01 != 0
	b.sramWritable = b.sramEnabled && b.sramReg&0x02 == 0
}

// readROM8 reads a byte from the cartridge ROM, or 0 outside it.
func (b *GenesisBus) readROM8(addr uint32) uint8 {
	if off, ok := b.romOffset(addr, 1); ok {
		return b.rom[off]
	}
	return 0
}

// readROM16 reads a big-endian word from the cartridge ROM, or 0 outside
// it.
func (b *GenesisBus) readROM16(addr uint32) uint16 {
	if off, ok := b.romOffset(addr, 2); ok {
		return uint16(b.rom[off])<<8 | uint16(b.rom[off+1])
	}
	return 0
}

// readROM32 reads a big-endian long from the cartridge ROM as two word
// reads, as the 68000 does, so a long read at the last word of an area
// takes its second word from the next area's bank.
func (b *GenesisBus) readROM32(addr uint32) uint32 {
	return uint32(b.readROM16(addr))<<16 | uint32(b.readROM16(addr+2))
}

// saveMemory returns the cartridge's save memory: the EEPROM contents for
// an EEPROM game, otherwise the SRAM (nil when there is none).
func (b *GenesisBus) saveMemory() []byte {
	if b.eeprom != nil {
		return b.eeprom.mem
	}
	return b.sram
}

// HasSRAM returns true if the cartridge has save memory: SRAM declared in
// the header, or a serial EEPROM.
func (b *GenesisBus) HasSRAM() bool {
	return b.saveMemory() != nil
}

// GetSRAM returns a copy of the save memory contents.
func (b *GenesisBus) GetSRAM() []byte {
	mem := b.saveMemory()
	if mem == nil {
		return nil
	}
	out := make([]byte, len(mem))
	copy(out, mem)
	return out
}

// SetSRAM loads save memory contents (e.g. from a save file). Data longer
// than the save memory is cut off; shorter data fills its start.
func (b *GenesisBus) SetSRAM(data []byte) {
	copy(b.saveMemory(), data)
}

// readZ808 reads a byte from Z80 address space.
func (b *GenesisBus) readZ808(addr uint32) uint8 {
	offset := addr - 0xA00000
	if offset < z80RAMSize {
		return b.z80RAM[offset]
	}
	if offset >= 0x4000 && offset < 0x6000 {
		return b.ym2612.ReadPort(uint8(offset & 0x03))
	}
	return 0
}

// readZ8016 reads a big-endian word from Z80 address space.
func (b *GenesisBus) readZ8016(addr uint32) uint16 {
	offset := addr - 0xA00000
	if offset < z80RAMSize {
		hi := uint16(b.z80RAM[offset])
		var lo uint16
		if offset+1 < z80RAMSize {
			lo = uint16(b.z80RAM[offset+1])
		}
		return hi<<8 | lo
	}
	if offset >= 0x4000 && offset < 0x6000 {
		port := uint8(offset & 0x03)
		return uint16(b.ym2612.ReadPort(port))<<8 | uint16(b.ym2612.ReadPort(port|1))
	}
	return 0
}

// readZ8032 reads a big-endian long from Z80 address space.
func (b *GenesisBus) readZ8032(addr uint32) uint32 {
	offset := addr - 0xA00000
	if offset < z80RAMSize {
		var val uint32
		for i := uint32(0); i < 4; i++ {
			if offset+i < z80RAMSize {
				val |= uint32(b.z80RAM[offset+i]) << (24 - i*8)
			}
		}
		return val
	}
	if offset >= 0x4000 && offset < 0x6000 {
		port := uint8(offset & 0x03)
		return uint32(b.ym2612.ReadPort(port))<<24 | uint32(b.ym2612.ReadPort(port|1))<<16 |
			uint32(b.ym2612.ReadPort(port|2))<<8 | uint32(b.ym2612.ReadPort(port|3))
	}
	return 0
}

// writeZ808 writes a byte to Z80 address space.
func (b *GenesisBus) writeZ808(addr uint32, val uint8) {
	offset := addr - 0xA00000
	if offset < z80RAMSize {
		b.z80RAM[offset] = val
	} else if offset >= 0x4000 && offset < 0x6000 {
		b.ym2612.WritePort(uint8(offset&0x03), val)
	}
}

// writeZ8016 writes a big-endian word to Z80 address space.
func (b *GenesisBus) writeZ8016(addr uint32, val uint16) {
	offset := addr - 0xA00000
	if offset < z80RAMSize {
		b.z80RAM[offset] = byte(val >> 8)
		if offset+1 < z80RAMSize {
			b.z80RAM[offset+1] = byte(val)
		}
	} else if offset >= 0x4000 && offset < 0x6000 {
		port := uint8(offset & 0x03)
		b.ym2612.WritePort(port, byte(val>>8))
		b.ym2612.WritePort(port|1, byte(val))
	}
}

// writeZ8032 writes a big-endian long to Z80 address space.
func (b *GenesisBus) writeZ8032(addr uint32, val uint32) {
	offset := addr - 0xA00000
	if offset < z80RAMSize {
		for i := uint32(0); i < 4; i++ {
			if offset+i < z80RAMSize {
				b.z80RAM[offset+i] = byte(val >> (24 - i*8))
			}
		}
	} else if offset >= 0x4000 && offset < 0x6000 {
		port := uint8(offset & 0x03)
		b.ym2612.WritePort(port, byte(val>>24))
		b.ym2612.WritePort(port|1, byte(val>>16))
		b.ym2612.WritePort(port|2, byte(val>>8))
		b.ym2612.WritePort(port|3, byte(val))
	}
}

// ReadWord reads a 16-bit word from the bus at the given address.
// Used by the VDP for DMA 68K transfers.
func (b *GenesisBus) ReadWord(addr uint32) uint16 {
	return b.Read16(addr)
}
