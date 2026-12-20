// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/user-none/go-chip-m68k"
	"github.com/user-none/go-chip-sn76489"
)

// makeTestBusWithEEPROM returns a test bus with a serial EEPROM of the
// given configuration.
func makeTestBusWithEEPROM(cfg eepromConfig) *GenesisBus {
	bus := makeTestBus()
	bus.eeprom = newEEPROM(cfg)
	return bus
}

// eepromMaster drives the EEPROM lines through the bus the way the games
// do: wirings A and E with byte writes of both lines, B and D with word
// writes to $200000, C with a byte write per line.
type eepromMaster struct {
	t   *testing.T
	bus *GenesisBus
	w   eepromWiring
	scl bool
	sda bool
}

func newEEPROMMaster(t *testing.T, bus *GenesisBus) *eepromMaster {
	return &eepromMaster{t: t, bus: bus, w: bus.eeprom.cfg.wiring, scl: true, sda: true}
}

// lineBit returns bit n set when v is true.
func lineBit(v bool, n uint8) uint8 {
	if v {
		return 1 << n
	}
	return 0
}

// set changes the lines with one bus access (or one per changed line for
// wiring C, whose lines are at different addresses).
func (m *eepromMaster) set(scl, sda bool) {
	w := m.w
	switch {
	case w.sclAddr != w.sdaAddr:
		if scl != m.scl {
			m.bus.Write8(w.sclAddr, lineBit(scl, w.sclBit))
		}
		if sda != m.sda {
			m.bus.Write8(w.sdaAddr, lineBit(sda, w.sdaBit))
		}
	case w == eepromWiringB || w == eepromWiringD:
		m.bus.Write16(0x200000, uint16(lineBit(scl, w.sclBit)|lineBit(sda, w.sdaBit)))
	default:
		m.bus.Write8(w.sdaAddr, lineBit(scl, w.sclBit)|lineBit(sda, w.sdaBit))
	}
	m.scl, m.sda = scl, sda
}

// line reads SDA as the game sees it.
func (m *eepromMaster) line() bool {
	if m.w == eepromWiringB || m.w == eepromWiringD {
		return m.bus.Read16(0x200000)>>m.w.inBit&1 != 0
	}
	return m.bus.Read8(m.w.inAddr)>>m.w.inBit&1 != 0
}

func (m *eepromMaster) start() {
	m.set(m.scl, true)
	m.set(true, true)
	m.set(true, false)
	m.set(false, false)
}

func (m *eepromMaster) stop() {
	m.set(false, false)
	m.set(true, false)
	m.set(true, true)
}

// send sends a byte and returns whether the chip acknowledged it.
func (m *eepromMaster) send(b uint8) bool {
	for i := 7; i >= 0; i-- {
		m.set(false, b>>uint(i)&1 != 0)
		m.set(true, m.sda)
		m.set(false, m.sda)
	}
	m.set(false, true)
	m.set(true, true)
	ack := !m.line()
	m.set(false, true)
	return ack
}

// recv reads a byte and then acknowledges it or not.
func (m *eepromMaster) recv(ack bool) uint8 {
	var b uint8
	m.set(false, true)
	for i := 0; i < 8; i++ {
		m.set(true, true)
		b = b<<1 | b2u8(m.line())
		m.set(false, true)
	}
	m.set(false, !ack)
	m.set(true, !ack)
	m.set(false, !ack)
	m.set(false, true)
	return b
}

func (m *eepromMaster) mustSend(b uint8) {
	m.t.Helper()
	if !m.send(b) {
		m.t.Fatalf("byte %02X not acknowledged", b)
	}
}

// writeDevice writes data at addr with the device address forms.
func (m *eepromMaster) writeDevice(form eepromForm, addr int, data []byte) {
	m.t.Helper()
	m.start()
	switch form {
	case eepromWordOnly:
		m.mustSend(uint8(addr << 1))
	case eepromOneByte:
		m.mustSend(0xA0 | uint8(addr>>8&7)<<1)
		m.mustSend(uint8(addr))
	case eepromTwoByte:
		m.mustSend(0xA0)
		m.mustSend(uint8(addr >> 8))
		m.mustSend(uint8(addr))
	}
	for _, b := range data {
		m.mustSend(b)
	}
	m.stop()
}

// readDevice reads n bytes from addr (random read for the device address
// forms).
func (m *eepromMaster) readDevice(form eepromForm, addr, n int) []byte {
	m.t.Helper()
	m.start()
	switch form {
	case eepromWordOnly:
		m.mustSend(uint8(addr<<1) | 1)
	case eepromOneByte:
		dev := 0xA0 | uint8(addr>>8&7)<<1
		m.mustSend(dev)
		m.mustSend(uint8(addr))
		m.start()
		m.mustSend(dev | 1)
	case eepromTwoByte:
		m.mustSend(0xA0)
		m.mustSend(uint8(addr >> 8))
		m.mustSend(uint8(addr))
		m.start()
		m.mustSend(0xA1)
	}
	out := make([]byte, n)
	for i := range out {
		out[i] = m.recv(i < n-1)
	}
	m.stop()
	return out
}

// TestEEPROM_WriteRead writes and reads back a page with every
// configuration, through the bus and the configuration's wiring.
func TestEEPROM_WriteRead(t *testing.T) {
	configs := []eepromConfig{eepromConfig1, eepromConfig2, eepromConfig3, eepromConfig4,
		eepromConfig5, eepromConfig6, eepromConfig7, eepromConfig8, eepromConfig9}
	for i, cfg := range configs {
		bus := makeTestBusWithEEPROM(cfg)
		m := newEEPROMMaster(t, bus)
		addr := cfg.size - cfg.page
		data := make([]byte, cfg.page)
		for j := range data {
			data[j] = uint8(0x40 + i*16 + j)
		}
		m.writeDevice(cfg.form, addr, data)
		if got := bus.eeprom.mem[addr : addr+cfg.page]; !bytes.Equal(got, data) {
			t.Fatalf("config %d: memory % X, want % X", i+1, got, data)
		}
		if got := m.readDevice(cfg.form, addr, cfg.page); !bytes.Equal(got, data) {
			t.Fatalf("config %d: read % X, want % X", i+1, got, data)
		}
	}
}

// TestEEPROM_PageRollOver checks that a write past the page end wraps to
// the start of the page (eeprom_reference.md section 4.3).
func TestEEPROM_PageRollOver(t *testing.T) {
	bus := makeTestBusWithEEPROM(eepromConfig1)
	m := newEEPROMMaster(t, bus)
	m.writeDevice(eepromWordOnly, 9, []byte{1, 2, 3, 4})
	want := []byte{4, 1, 2, 3}
	if got := bus.eeprom.mem[8:12]; !bytes.Equal(got, want) {
		t.Fatalf("page % X, want % X", got, want)
	}
}

// TestEEPROM_SequentialReadRollOver checks that a sequential read wraps
// from the last byte to the first (eeprom_reference.md section 4.4).
func TestEEPROM_SequentialReadRollOver(t *testing.T) {
	bus := makeTestBusWithEEPROM(eepromConfig1)
	bus.eeprom.mem[127] = 0x55
	bus.eeprom.mem[0] = 0xAA
	m := newEEPROMMaster(t, bus)
	if got := m.readDevice(eepromWordOnly, 127, 2); !bytes.Equal(got, []byte{0x55, 0xAA}) {
		t.Fatalf("read % X", got)
	}
}

// TestEEPROM_CurrentAddressRead checks that a read without an address
// continues from the address counter.
func TestEEPROM_CurrentAddressRead(t *testing.T) {
	bus := makeTestBusWithEEPROM(eepromConfig3)
	copy(bus.eeprom.mem[0x10:], []byte{1, 2, 3})
	m := newEEPROMMaster(t, bus)
	if got := m.readDevice(eepromOneByte, 0x10, 1); got[0] != 1 {
		t.Fatalf("random read %02X", got[0])
	}
	m.start()
	m.mustSend(0xA1)
	if got := m.recv(false); got != 2 {
		t.Fatalf("current address read %02X, want 02", got)
	}
	m.stop()
}

// TestEEPROM_BlockBits checks that the one-byte form above 256 bytes
// takes the top address bits from the device address.
func TestEEPROM_BlockBits(t *testing.T) {
	bus := makeTestBusWithEEPROM(eepromConfig4)
	m := newEEPROMMaster(t, bus)
	m.writeDevice(eepromOneByte, 0x5A3, []byte{0x77})
	if bus.eeprom.mem[0x5A3] != 0x77 || bus.eeprom.mem[0xA3] != 0 {
		t.Fatalf("mem[$5A3] = %02X, mem[$A3] = %02X", bus.eeprom.mem[0x5A3], bus.eeprom.mem[0xA3])
	}
}

// TestEEPROM_DeviceCodeMismatch checks that a device address without the
// 1010 code is not acknowledged.
func TestEEPROM_DeviceCodeMismatch(t *testing.T) {
	bus := makeTestBusWithEEPROM(eepromConfig3)
	m := newEEPROMMaster(t, bus)
	m.start()
	if m.send(0xB0) {
		t.Fatal("device code $B acknowledged")
	}
	m.stop()
}

// TestEEPROM_NoWriteCycle checks that the chip acknowledges again at once
// after a write (the write cycle is not modelled).
func TestEEPROM_NoWriteCycle(t *testing.T) {
	bus := makeTestBusWithEEPROM(eepromConfig5)
	m := newEEPROMMaster(t, bus)
	m.writeDevice(eepromTwoByte, 0x100, []byte{1, 2})
	m.start()
	if !m.send(0xA0) {
		t.Fatal("poll after the write not acknowledged")
	}
	m.stop()
}

// TestEEPROM_ReadBits checks that only the SDA bit is driven at the read
// address, for every wiring, with the line released.
func TestEEPROM_ReadBits(t *testing.T) {
	for _, w := range []eepromWiring{eepromWiringA, eepromWiringB, eepromWiringC, eepromWiringD, eepromWiringE} {
		bus := makeTestBusWithEEPROM(eepromConfig{wiring: w, form: eepromWordOnly, size: 128, page: 4})
		if got, want := bus.Read8(w.inAddr), uint8(1)<<w.inBit; got != want {
			t.Fatalf("wiring %+v: read %02X, want %02X", w, got, want)
		}
	}
}

// TestEEPROM_WilyWarsDriverBit checks that bit 1 of $200001 reads 0 with
// wiring A even with SCL high, which selects the 2-wire driver of Mega Man
// - The Wily Wars / Rockman - Mega World.
func TestEEPROM_WilyWarsDriverBit(t *testing.T) {
	bus := makeTestBusWithEEPROM(eepromConfig1)
	bus.Write8(0x200001, 0x03)
	if bus.Read8(0x200001)&0x02 != 0 {
		t.Fatal("bit 1 of $200001 reads 1")
	}
}

// TestEEPROM_SDAReadBack checks the wiring C boot check: with SCL low and
// the chip idle, SDA reads back the level written.
func TestEEPROM_SDAReadBack(t *testing.T) {
	bus := makeTestBusWithEEPROM(eepromConfig3)
	bus.Write16(0x200000, 0x0000)
	bus.Write8(0x200001, 1)
	if bus.Read8(0x200001)&1 != 1 {
		t.Fatal("SDA 1 reads 0")
	}
	bus.Write8(0x200001, 0)
	if bus.Read8(0x200001)&1 != 0 {
		t.Fatal("SDA 0 reads 1")
	}
}

// TestEEPROM_CombinedLineChange checks that one write changing both lines
// from low to high clocks a bit instead of making a STOP.
func TestEEPROM_CombinedLineChange(t *testing.T) {
	bus := makeTestBusWithEEPROM(eepromConfig1)
	m := newEEPROMMaster(t, bus)
	m.start()
	bus.Write8(0x200001, 0x00)
	bus.Write8(0x200001, 0x03)
	p := bus.eeprom
	if p.phase != eepromRecv || p.bits != 1 || p.shift != 1 {
		t.Fatalf("phase %d bits %d shift %d, want receiving with one bit 1", p.phase, p.bits, p.shift)
	}
}

// TestEEPROM_ROMLanes checks that on a ROM larger than 2 MB only the
// EEPROM read address replaces the ROM: the other byte of a word read at
// $200000 is ROM.
func TestEEPROM_ROMLanes(t *testing.T) {
	rom := make([]byte, 0x200010)
	rom[0x200000] = 0xAB
	rom[0x200001] = 0xCD
	vdp := NewVDP(false)
	psg := sn76489.New(3579545, 48000, psgBufferSize, sn76489.Sega)
	ym := NewYM2612()
	bus := NewGenesisBus(rom, vdp, NewIO(vdp, psg, ym, ConsoleUSA), psg, ym)
	bus.SetCPU(m68k.New(bus))
	bus.eeprom = newEEPROM(eepromConfig3)
	if got := bus.Read8(0x200000); got != 0xAB {
		t.Fatalf("Read8($200000) = %02X, want ROM AB", got)
	}
	if got := bus.Read16(0x200000); got != 0xAB01 {
		t.Fatalf("Read16($200000) = %04X, want AB01", got)
	}
	if got := bus.Read32(0x1FFFFE); got != 0x0000AB01 {
		t.Fatalf("Read32($1FFFFE) = %08X, want 0000AB01", got)
	}
}

// TestEEPROM_SaveMemory checks that an EEPROM game gets no SRAM even when
// its header declares SRAM, and that the save memory API carries the
// EEPROM contents.
func TestEEPROM_SaveMemory(t *testing.T) {
	bus := makeTestBusWithSRAM()
	bus.sram = nil
	bus.initSaveMemory(0x3ED83362) // Bill Walsh College Football, configuration 6
	if bus.sram != nil {
		t.Fatal("SRAM created for an EEPROM game")
	}
	if !bus.HasSRAM() {
		t.Fatal("HasSRAM false for an EEPROM game")
	}
	data := make([]byte, 200)
	for i := range data {
		data[i] = uint8(i)
	}
	bus.SetSRAM(data)
	got := bus.GetSRAM()
	if len(got) != 128 || !bytes.Equal(got, data[:128]) {
		t.Fatalf("GetSRAM length %d, contents differ: %v", len(got), !bytes.Equal(got, data[:128]))
	}
}

// TestEEPROM_GameTable spot-checks the table and checks that every
// configuration's size and page are powers of two with the page inside
// the memory. CRC uniqueness is enforced by the compiler (duplicate map
// keys).
func TestEEPROM_GameTable(t *testing.T) {
	checks := map[uint32]eepromConfig{
		0x0D901482: eepromConfig1, // Wonder Boy in Monster World (USA, Europe)
		0xE9FFCB37: eepromConfig3, // NBA Jam - Tournament Edition (World)
		0x3ED83362: eepromConfig6, // Bill Walsh College Football (USA, Europe)
		0x68865F6F: eepromConfig9, // Shane Warne Cricket (Australia)
	}
	for crc, want := range checks {
		if got, ok := eepromGames[crc]; !ok || got != want {
			t.Fatalf("CRC %08X: %+v, %v", crc, got, ok)
		}
	}
	if len(eepromGames) != 83 {
		t.Fatalf("%d games, want 83", len(eepromGames))
	}
	for crc, cfg := range eepromGames {
		if cfg.size&(cfg.size-1) != 0 || cfg.page&(cfg.page-1) != 0 || cfg.page > cfg.size {
			t.Fatalf("CRC %08X: size %d page %d", crc, cfg.size, cfg.page)
		}
	}
}

// TestEEPROM_SaveStateRoundTrip checks that the EEPROM contents and the
// protocol state survive a save state.
func TestEEPROM_SaveStateRoundTrip(t *testing.T) {
	e := createTestEmulator()
	e.bus.eeprom = newEEPROM(eepromConfig4)
	m := newEEPROMMaster(t, e.bus)
	m.writeDevice(eepromOneByte, 0x321, []byte{9, 8, 7})
	m.start()
	m.mustSend(0xA6)
	want := *e.bus.eeprom
	wantMem := append([]byte(nil), want.mem...)
	state := mustSerialize(t, e)

	e2 := createTestEmulator()
	e2.bus.eeprom = newEEPROM(eepromConfig4)
	if err := e2.Deserialize(state); err != nil {
		t.Fatal(err)
	}
	got := *e2.bus.eeprom
	if !bytes.Equal(got.mem, wantMem) {
		t.Fatal("contents differ")
	}
	got.mem, want.mem = nil, nil
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("state %+v, want %+v", got, want)
	}
}

// TestEEPROM_SaveStateRejects checks that a state with EEPROM fields does
// not load into a game without an EEPROM, and that an address past the
// memory is rejected.
func TestEEPROM_SaveStateRejects(t *testing.T) {
	e := createTestEmulator()
	e.bus.eeprom = newEEPROM(eepromConfig1)
	state := mustSerialize(t, e)
	if err := createTestEmulator().Deserialize(state); err == nil {
		t.Fatal("EEPROM state loaded into a game without an EEPROM")
	}
	bad := modifyState(t, state, func(c []stateChunk) []stateChunk {
		return setField(c, tagEEPROM, "addr", []byte{0, 128})
	})
	if err := e.Deserialize(bad); err == nil {
		t.Fatal("address 128 accepted for a 128-byte EEPROM")
	}
}
