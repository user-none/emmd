// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// Serial EEPROM cartridges (docs/eeprom_reference.md). The game drives the
// chip's clock (SCL) and data (SDA) lines by writing bits to cartridge
// addresses and reads the data line back. Which addresses and bits carry
// the lines (the wiring), how the chip is addressed, its size and its page
// size come from a table of games keyed by ROM CRC-32 (cart_games.go);
// the header cannot identify them (eeprom_reference.md section 6.3).

// eepromForm is how the chip is addressed after a START
// (eeprom_reference.md section 4.2).
type eepromForm uint8

const (
	// eepromWordOnly: no device address byte; the first byte is the 7-bit
	// word address and the R/W bit (X24C01).
	eepromWordOnly eepromForm = iota
	// eepromOneByte: device address `1010 A2 A1 A0 R/W`, then one address
	// byte. Parts above 256 bytes take the top address bits (P0-P2) from
	// the device address instead of A0-A2 (AT24C04/08A/16A).
	eepromOneByte
	// eepromTwoByte: device address, then the address high and low bytes
	// (24C64, 24C65).
	eepromTwoByte
)

// eepromWiring gives the cartridge byte address and data bit of each
// line (eeprom_reference.md section 5). SCL and SDA are set by writes, SDA
// is read back at inAddr.
type eepromWiring struct {
	sclAddr uint32
	sclBit  uint8
	sdaAddr uint32
	sdaBit  uint8
	inAddr  uint32
	inBit   uint8
}

// The five wirings, by byte lane: a word write to $200000 is a write of its
// high byte to $200000 and its low byte to $200001.
var (
	eepromWiringA = eepromWiring{sclAddr: 0x200001, sclBit: 1, sdaAddr: 0x200001, sdaBit: 0, inAddr: 0x200001, inBit: 0}
	eepromWiringB = eepromWiring{sclAddr: 0x200001, sclBit: 1, sdaAddr: 0x200001, sdaBit: 0, inAddr: 0x200001, inBit: 1}
	eepromWiringC = eepromWiring{sclAddr: 0x200000, sclBit: 0, sdaAddr: 0x200001, sdaBit: 0, inAddr: 0x200001, inBit: 0}
	eepromWiringD = eepromWiring{sclAddr: 0x200001, sclBit: 6, sdaAddr: 0x200001, sdaBit: 7, inAddr: 0x200001, inBit: 7}
	eepromWiringE = eepromWiring{sclAddr: 0x300000, sclBit: 1, sdaAddr: 0x300000, sdaBit: 0, inAddr: 0x380001, inBit: 7}
)

// eepromConfig is one cartridge configuration (eeprom_reference.md
// section 6.3). size and page are powers of two: the smallest part and
// page that hold what the games use.
type eepromConfig struct {
	wiring eepromWiring
	form   eepromForm
	size   int
	page   int
}

// The configurations of the known cartridges (eeprom_reference.md section
// 6.3).
var (
	// 1: wiring A, word address only, 128 bytes, 4-byte page (X24C01).
	eepromConfig1 = eepromConfig{wiring: eepromWiringA, form: eepromWordOnly, size: 128, page: 4}
	// 2: wiring B, one address byte, 256 bytes, 8-byte page (24C02).
	eepromConfig2 = eepromConfig{wiring: eepromWiringB, form: eepromOneByte, size: 256, page: 8}
	// 3: wiring C, one address byte, 256 bytes, 8-byte page (24C02).
	eepromConfig3 = eepromConfig{wiring: eepromWiringC, form: eepromOneByte, size: 256, page: 8}
	// 4: wiring C, block bits and one address byte, 2 KB, 16-byte page (AT24C16A).
	eepromConfig4 = eepromConfig{wiring: eepromWiringC, form: eepromOneByte, size: 2048, page: 16}
	// 5: wiring C, two address bytes, 8 KB, 32-byte page (24C64).
	eepromConfig5 = eepromConfig{wiring: eepromWiringC, form: eepromTwoByte, size: 8192, page: 32}
	// 6: wiring D, word address only, 128 bytes, 4-byte page (X24C01).
	eepromConfig6 = eepromConfig{wiring: eepromWiringD, form: eepromWordOnly, size: 128, page: 4}
	// 7: wiring E, block bits and one address byte, 1 KB, 16-byte page (AT24C08A).
	eepromConfig7 = eepromConfig{wiring: eepromWiringE, form: eepromOneByte, size: 1024, page: 16}
	// 8: wiring E, block bits and one address byte, 2 KB, 16-byte page (AT24C16A).
	eepromConfig8 = eepromConfig{wiring: eepromWiringE, form: eepromOneByte, size: 2048, page: 16}
	// 9: wiring E, two address bytes, 8 KB, 64-byte page (24C65, see the
	// page write below).
	eepromConfig9 = eepromConfig{wiring: eepromWiringE, form: eepromTwoByte, size: 8192, page: 64}
)

// Protocol phases.
const (
	eepromIdle     uint8 = iota // waiting for START
	eepromRecv                  // receiving a byte from the game
	eepromAckOut                // driving the acknowledge of a received byte
	eepromSend                  // sending a byte to the game
	eepromAckIn                 // reading the game's acknowledge of a sent byte
	eepromPhaseMax = eepromAckIn
)

// Roles of a received byte.
const (
	eepromStepDevice uint8 = iota // first byte after START
	eepromStepAddrHi              // two-byte form: address high byte
	eepromStepAddrLo              // address (low) byte
	eepromStepData                // write data
	eepromStepMax    = eepromStepData
)

// eeprom is a serial EEPROM on the cartridge bus.
type eeprom struct {
	cfg eepromConfig
	mem []byte

	// scl and sda are the levels the game last wrote. out is the chip's
	// SDA output; false pulls the line low. The line reads as sda AND out
	// (open drain, eeprom_reference.md section 4.1).
	scl bool
	sda bool
	out bool

	phase uint8
	step  uint8
	bits  uint8 // bits shifted in or out of the current byte
	shift uint8
	addr  int  // current address
	block int  // one-byte form: top address bits from the device address
	read  bool // the device address asked for a read
	ack   bool // the game acknowledged the last byte sent
}

// newEEPROM creates a chip with the lines released and the memory zero
// filled.
//
// Simplification: none of the datasheets gives the delivered contents
// (eeprom_reference.md section 3 sources were searched for erased, shipped
// and factory state). New memory is zero filled, as new SRAM is today. The
// games check their saves with checksums and initialise them when invalid.
func newEEPROM(cfg eepromConfig) *eeprom {
	return &eeprom{
		cfg: cfg,
		mem: make([]byte, cfg.size),
		scl: true,
		sda: true,
		out: true,
	}
}

// claims reports whether any of the n bytes at addr is one of the chip's
// line addresses.
//
// Simplification: the chip answers only at the exact byte addresses of its
// wiring. Every game in the table uses only those addresses, so mirrors of
// the cartridge decoding are not modelled.
func (p *eeprom) claims(addr uint32, n int) bool {
	w := &p.cfg.wiring
	for i := uint32(0); i < uint32(n); i++ {
		a := addr + i
		if a == w.sclAddr || a == w.sdaAddr || a == w.inAddr {
			return true
		}
	}
	return false
}

// readByte returns the value read at addr and whether the chip answers
// there.
//
// Simplification: only the SDA bit is driven; every other bit reads 0.
// What the cartridges put on the other bits is unknown. Mega Man - The
// Wily Wars / Rockman - Mega World read bit 1 of $200001 to choose between
// a 2-wire and a 3-wire driver (eeprom_reference.md section 7.6); 0 selects
// the 2-wire driver, which is the one implemented here. The 3-wire driver
// is not implemented because the games do not need it with bit 1 at 0.
func (p *eeprom) readByte(addr uint32) (uint8, bool) {
	w := &p.cfg.wiring
	if addr != w.inAddr {
		return 0, false
	}
	if p.sda && p.out {
		return 1 << w.inBit, true
	}
	return 0, true
}

// writeLanes applies a write of the n low bytes of val, most significant
// first, at addr. It reports whether any byte was one of the chip's line
// addresses. The lines of one access change together.
func (p *eeprom) writeLanes(addr uint32, val uint32, n int) bool {
	w := &p.cfg.wiring
	scl, sda := p.scl, p.sda
	hit := false
	for i := 0; i < n; i++ {
		a := addr + uint32(i)
		b := uint8(val >> (8 * (n - 1 - i)))
		if a == w.sclAddr {
			scl = b>>w.sclBit&1 != 0
			hit = true
		}
		if a == w.sdaAddr {
			sda = b>>w.sdaBit&1 != 0
			hit = true
		}
	}
	if hit {
		p.setLines(scl, sda)
	}
	return hit
}

// setLines applies new line levels.
//
// Simplification: when one write changes both lines, the SDA change is
// taken to happen while SCL is low: a falling SCL is applied first and a
// rising SCL last. A real chip sees the two edges in whatever order the
// board delivers them; with this order a combined write never makes a
// START or STOP, which matches what the games intend (they change one
// line at a time whenever the order matters).
func (p *eeprom) setLines(scl, sda bool) {
	if !scl && p.scl {
		p.scl = false
		p.clockFall()
	}
	if sda != p.sda {
		p.sda = sda
		if p.scl {
			if sda {
				p.stop()
			} else {
				p.start()
			}
		}
	}
	if scl && !p.scl {
		p.scl = true
		p.clockRise()
	}
}

// start begins a transfer: SDA fell while SCL was high.
func (p *eeprom) start() {
	p.phase = eepromRecv
	p.step = eepromStepDevice
	p.bits = 0
	p.shift = 0
	p.out = true
}

// stop ends a transfer: SDA rose while SCL was high.
//
// Simplification: the write cycle is not modelled. Data bytes are stored
// as they arrive and the chip answers again at once, instead of
// programming the page after STOP and not acknowledging during the write
// time (eeprom_reference.md section 4.6). Every game in the table waits a
// fixed time, polls the acknowledge, retries or reads back after a write,
// and works without the busy time (section 6.1).
func (p *eeprom) stop() {
	p.phase = eepromIdle
	p.out = true
}

// clockRise handles SCL going high: the chip samples SDA.
func (p *eeprom) clockRise() {
	switch p.phase {
	case eepromRecv:
		p.shift = p.shift<<1 | b2u8(p.sda)
		p.bits++
	case eepromAckIn:
		p.ack = !p.sda
	}
}

// clockFall handles SCL going low: the chip changes its output, which is
// valid during the low phase that follows (eeprom_reference.md 4.1).
func (p *eeprom) clockFall() {
	switch p.phase {
	case eepromRecv:
		if p.bits >= 8 {
			p.received(p.shift)
		}
	case eepromAckOut:
		p.out = true
		if p.read {
			p.loadSend()
			return
		}
		p.phase = eepromRecv
		p.bits = 0
		p.shift = 0
	case eepromSend:
		p.bits++
		if p.bits >= 8 {
			p.out = true
			p.phase = eepromAckIn
			return
		}
		p.out = p.shift>>(7-p.bits)&1 != 0
	case eepromAckIn:
		if p.ack {
			p.loadSend()
			return
		}
		p.phase = eepromIdle
		p.out = true
	}
}

// blockMask returns the mask of the device address block bits: one bit
// per 256 bytes above the first 256 (eeprom_reference.md section 4.2),
// none for parts of 256 bytes or less.
func (p *eeprom) blockMask() int {
	if p.cfg.size <= 256 {
		return 0
	}
	return p.cfg.size/256 - 1
}

// loadSend starts sending the byte at the current address and moves the
// address on, rolling over from the last byte to the first
// (eeprom_reference.md section 4.4).
func (p *eeprom) loadSend() {
	p.shift = p.mem[p.addr]
	p.addr = (p.addr + 1) & (p.cfg.size - 1)
	p.bits = 0
	p.phase = eepromSend
	p.out = p.shift&0x80 != 0
}

// received handles a complete byte from the game. It acknowledges the
// byte, or returns to idle without an acknowledge when the device address
// does not match.
func (p *eeprom) received(b uint8) {
	mask := p.cfg.size - 1
	switch p.step {
	case eepromStepDevice:
		p.read = b&1 != 0
		if p.cfg.form == eepromWordOnly {
			p.addr = int(b>>1) & mask
			p.step = eepromStepData
			break
		}
		// Simplification: only the `1010` device code is checked. The
		// A2-A0 bits are not compared with chip pins; every game in the
		// table sends 0 there, or block bits on the parts that use them.
		if b>>4 != 0xA {
			p.phase = eepromIdle
			p.out = true
			return
		}
		if p.cfg.form == eepromOneByte {
			p.block = int(b>>1&7) & p.blockMask()
		}
		switch {
		case p.read:
			// Current address read: the reading starts at the address
			// counter (eeprom_reference.md section 4.4).
			p.step = eepromStepData
		case p.cfg.form == eepromTwoByte:
			p.step = eepromStepAddrHi
		default:
			p.step = eepromStepAddrLo
		}
	case eepromStepAddrHi:
		// The top three bits of the high byte are not address bits
		// (eeprom_reference.md section 4.2). The 24C65 configuration
		// commands (bit 7 set) are not modelled; the games mask this
		// byte with $1F.
		p.addr = int(b&0x1F) << 8 & mask
		p.step = eepromStepAddrLo
	case eepromStepAddrLo:
		if p.cfg.form == eepromTwoByte {
			p.addr = (p.addr&^0xFF | int(b)) & mask
		} else {
			p.addr = (p.block<<8 | int(b)) & mask
		}
		p.step = eepromStepData
	case eepromStepData:
		// Page write: the low address bits roll over within the page
		// (eeprom_reference.md section 4.3).
		//
		// Simplification: the 24C65 (64-byte cache of eight 8-byte pages)
		// is a 64-byte page here. The games using it only write aligned
		// 64-byte blocks, where both give the same result.
		page := p.cfg.page - 1
		p.mem[p.addr] = b
		p.addr = p.addr&^page | (p.addr+1)&page
	}
	p.phase = eepromAckOut
	p.out = false
}

// buildState writes the chip state.
func (p *eeprom) buildState(w *fieldWriter) {
	w.raw("data", p.mem)
	w.flag("scl", p.scl)
	w.flag("sda", p.sda)
	w.flag("out", p.out)
	w.u8("phase", p.phase)
	w.u8("step", p.step)
	w.u8("bits", p.bits)
	w.u8("shift", p.shift)
	w.u16("addr", uint16(p.addr))
	w.u8("block", uint8(p.block))
	w.flag("read", p.read)
	w.flag("ack", p.ack)
}

// decodeState reads the chip state written by buildState.
func (p *eeprom) decodeState(r *fieldReader) func() {
	data := r.take("data", len(p.mem))
	scl := r.flag("scl")
	sda := r.flag("sda")
	out := r.flag("out")
	phase := r.u8max("phase", eepromPhaseMax)
	step := r.u8max("step", eepromStepMax)
	bits := r.u8max("bits", 8)
	shift := r.u8("shift")
	addr := r.u16max("addr", uint16(p.cfg.size-1))
	block := r.u8max("block", 7)
	read := r.flag("read")
	ack := r.flag("ack")
	return func() {
		copyOrZero(p.mem, data)
		p.scl, p.sda, p.out = scl, sda, out
		p.phase, p.step, p.bits, p.shift = phase, step, bits, shift
		p.addr = int(addr)
		p.block = int(block) & p.blockMask()
		p.read, p.ack = read, ack
	}
}
