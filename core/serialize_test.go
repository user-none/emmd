// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"strings"
	"testing"
)

const testSerial = "T-12345-00"

// testROM returns a minimal ROM with a valid vector table (SSP at
// address 0, PC at address 4), the cartridge serial testSerial, and a
// program at $200 that counts in RAM, enables the display and V-int, and
// counts V-ints in D1.
func testROM() []byte {
	rom := make([]byte, 0x1000)
	binary.BigEndian.PutUint32(rom[0:], 0x00FF0000)
	binary.BigEndian.PutUint32(rom[4:], 0x00000200)
	binary.BigEndian.PutUint32(rom[0x78:], 0x00000300) // level 6 vector
	copy(rom[0x180:], "GM T-12345 -00")
	prog := []uint16{
		0x33FC, 0x8164, 0x00C0, 0x0004, // move.w #$8164,$C00004 (DE, IE0)
		0x46FC, 0x2000, // move #$2000,SR
		0x5240,                 // loop: addq.w #1,d0
		0x33C0, 0x00FF, 0x0000, // move.w d0,$FF0000
		0x60F6, // bra.s loop
	}
	for i, w := range prog {
		binary.BigEndian.PutUint16(rom[0x200+i*2:], w)
	}
	binary.BigEndian.PutUint16(rom[0x300:], 0x5241) // addq.w #1,d1
	binary.BigEndian.PutUint16(rom[0x302:], 0x4E73) // rte
	return rom
}

// testROMWithSRAM returns testROM with an "RA" header declaring SRAM
// from $200001 to end.
func testROMWithSRAM(end uint32) []byte {
	rom := testROM()
	copy(rom[0x1B0:], "RA")
	rom[0x1B2] = 0xF8
	rom[0x1B3] = 0x20
	binary.BigEndian.PutUint32(rom[0x1B4:], 0x00200001)
	binary.BigEndian.PutUint32(rom[0x1B8:], end)
	return rom
}

func newTestEmulatorFromROM(rom []byte) *Emulator {
	e := NewEmulator()
	e.SetRom(rom)
	return &e
}

// createTestEmulator creates an Emulator from testROM.
func createTestEmulator() *Emulator {
	return newTestEmulatorFromROM(testROM())
}

// stateChunk is one decoded chunk, used to build modified states.
type stateChunk struct {
	tag    string
	fields []stateField
}

// splitState decodes a state into its header and chunks, in file order.
func splitState(t *testing.T, state []byte) ([]byte, []stateChunk) {
	t.Helper()
	idLen := int(state[len(stateMagic)+4])
	hdrLen := len(stateMagic) + 4 + 1 + idLen + 4
	body := state[hdrLen:]
	var chunks []stateChunk
	pos := 0
	for pos < len(body) {
		tag, err := parseTag(body[pos : pos+stateTagLen])
		if err != nil {
			t.Fatal(err)
		}
		pos += stateTagLen
		n := int(binary.BigEndian.Uint32(body[pos:]))
		pos += 4
		fields, err := parseStateFields(tag, body[pos:pos+n])
		if err != nil {
			t.Fatal(err)
		}
		chunks = append(chunks, stateChunk{tag: tag, fields: fields})
		pos += n
	}
	return append([]byte(nil), state[:hdrLen]...), chunks
}

// joinState encodes a header and chunks back into a state with a valid
// data CRC.
func joinState(hdr []byte, chunks []stateChunk) []byte {
	var body []byte
	for _, c := range chunks {
		var tag [stateTagLen]byte
		copy(tag[:], c.tag)
		var payload []byte
		for _, f := range c.fields {
			payload = append(payload, uint8(len(f.name)))
			payload = append(payload, f.name...)
			payload = binary.BigEndian.AppendUint32(payload, uint32(len(f.data)))
			payload = append(payload, f.data...)
		}
		body = append(body, tag[:]...)
		body = binary.BigEndian.AppendUint32(body, uint32(len(payload)))
		body = append(body, payload...)
	}
	out := append([]byte(nil), hdr...)
	binary.BigEndian.PutUint32(out[len(out)-4:], crc32.ChecksumIEEE(body))
	return append(out, body...)
}

// modifyState applies fn to a state's chunks and re-encodes it.
func modifyState(t *testing.T, state []byte, fn func([]stateChunk) []stateChunk) []byte {
	t.Helper()
	hdr, chunks := splitState(t, state)
	return joinState(hdr, fn(chunks))
}

// setField replaces one field's data in a chunk.
func setField(chunks []stateChunk, tag, name string, data []byte) []stateChunk {
	for i := range chunks {
		if chunks[i].tag != tag {
			continue
		}
		for j := range chunks[i].fields {
			if chunks[i].fields[j].name == name {
				chunks[i].fields[j].data = data
			}
		}
	}
	return chunks
}

func mustSerialize(t *testing.T, e *Emulator) []byte {
	t.Helper()
	state, err := e.Serialize()
	if err != nil {
		t.Fatalf("Serialize failed: %v", err)
	}
	return state
}

func TestSerialize_RoundTrip(t *testing.T) {
	e := newTestEmulatorFromROM(testROMWithSRAM(0x00203FFF))
	for i := 0; i < 3; i++ {
		e.RunFrame()
	}

	e.bus.Write8(0xFF1234, 0xAB)
	e.bus.z80RAM[0x10] = 0x5A
	e.bus.sram[0x20] = 0xC3
	e.bus.setSRAMControl(0x03)
	e.vdp.vram[0x8000] = 0x77
	e.vdp.cram[5] = 0x0E
	e.vdp.vsram[3] = 0x21
	e.vdp.lastWrites = [4]uint16{0x1234, 0x5678, 0x9ABC, 0xDEF0}
	e.ym2612.ch[2].op[1].tl = 0x42
	e.ym2612.ch[5].fNum = 0x3A5
	e.ym2612.lfoFreq = 5
	e.io.p1Ctrl = 0x40
	e.io.p2THState = 4
	e.io.p3Data = 0x85
	e.io.p3Ctrl = 0x0F
	e.io.txData = [3]byte{0x11, 0x22, 0x33}
	e.io.sCtrl = [3]byte{0x48, 0x90, 0xF8}
	e.z80Mem.bankRegister = 0x1A3
	e.filterPrevL = 0.25

	state := mustSerialize(t, e)
	want := e.m68k.Registers()

	for i := 0; i < 2; i++ {
		e.RunFrame()
	}
	e.bus.ram[0x1234] = 0
	e.bus.z80RAM[0x10] = 0
	e.bus.sram[0x20] = 0
	e.bus.setSRAMControl(0)
	e.vdp.vram[0x8000] = 0
	e.vdp.cram[5] = 0
	e.vdp.vsram[3] = 0
	e.vdp.lastWrites = [4]uint16{}
	e.ym2612.ch[2].op[1].tl = 0
	e.ym2612.ch[5].fNum = 0
	e.ym2612.lfoFreq = 0
	e.io.p1Ctrl = 0
	e.io.p2THState = 0
	e.io.p3Data = 0
	e.io.p3Ctrl = 0
	e.io.txData = [3]byte{}
	e.io.sCtrl = [3]byte{}
	e.z80Mem.bankRegister = 0
	e.filterPrevL = 0

	if err := e.Deserialize(state); err != nil {
		t.Fatalf("Deserialize failed: %v", err)
	}

	checks := []struct {
		name      string
		got, want int
	}{
		{"ram", int(e.bus.ram[0x1234]), 0xAB},
		{"z80RAM", int(e.bus.z80RAM[0x10]), 0x5A},
		{"sram", int(e.bus.sram[0x20]), 0xC3},
		{"sramCtrl", int(e.bus.sramControl()), 0x03},
		{"vram", int(e.vdp.vram[0x8000]), 0x77},
		{"cram", int(e.vdp.cram[5]), 0x0E},
		{"vsram", int(e.vdp.vsram[3]), 0x21},
		{"vdp lastWrites 1", int(e.vdp.lastWrites[0]), 0x1234},
		{"vdp lastWrites 2", int(e.vdp.lastWrites[1]), 0x5678},
		{"vdp lastWrites 3", int(e.vdp.lastWrites[2]), 0x9ABC},
		{"vdp lastWrites 4", int(e.vdp.lastWrites[3]), 0xDEF0},
		{"ym tl", int(e.ym2612.ch[2].op[1].tl), 0x42},
		{"ym fNum", int(e.ym2612.ch[5].fNum), 0x3A5},
		{"ym lfoFreq", int(e.ym2612.lfoFreq), 5},
		{"io p1Ctrl", int(e.io.p1Ctrl), 0x40},
		{"io p2THState", int(e.io.p2THState), 4},
		{"io p3Data", int(e.io.p3Data), 0x85},
		{"io p3Ctrl", int(e.io.p3Ctrl), 0x0F},
		{"io txData 1", int(e.io.txData[0]), 0x11},
		{"io txData 2", int(e.io.txData[1]), 0x22},
		{"io txData 3", int(e.io.txData[2]), 0x33},
		{"io sCtrl 1", int(e.io.sCtrl[0]), 0x48},
		{"io sCtrl 2", int(e.io.sCtrl[1]), 0x90},
		{"io sCtrl 3", int(e.io.sCtrl[2]), 0xF8},
		{"z80 bank", int(e.z80Mem.bankRegister), 0x1A3},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %#x, want %#x", c.name, c.got, c.want)
		}
	}
	colors := e.vdp.colors
	e.vdp.updateColors()
	if colors != e.vdp.colors {
		t.Error("output colors do not match the restored CRAM")
	}
	if e.filterPrevL != 0.25 {
		t.Errorf("filterPrevL = %v, want 0.25", e.filterPrevL)
	}
	if got := e.m68k.Registers(); got != want {
		t.Errorf("M68K registers not restored: got %+v, want %+v", got, want)
	}
}

func TestSerialize_Header(t *testing.T) {
	e := createTestEmulator()
	state := mustSerialize(t, e)

	if string(state[:len(stateMagic)]) != stateMagic {
		t.Errorf("magic = %q, want %q", state[:len(stateMagic)], stateMagic)
	}
	pos := len(stateMagic)
	if v := binary.BigEndian.Uint32(state[pos:]); v != stateVersion {
		t.Errorf("version = %d, want %d", v, stateVersion)
	}
	pos += 4
	idLen := int(state[pos])
	pos++
	if id := string(state[pos : pos+idLen]); id != testSerial {
		t.Errorf("game ID = %q, want %q", id, testSerial)
	}
	pos += idLen
	crc := binary.BigEndian.Uint32(state[pos:])
	if crc != crc32.ChecksumIEEE(state[pos+4:]) {
		t.Error("data CRC does not match the body")
	}
}

func TestSerialize_ReturnsNewSlice(t *testing.T) {
	e := createTestEmulator()
	a := mustSerialize(t, e)
	keep := append([]byte(nil), a...)
	e.RunFrame()
	_ = mustSerialize(t, e)
	if !bytes.Equal(a, keep) {
		t.Error("a later Serialize changed a previously returned state")
	}
}

func TestSerialize_NoSerial(t *testing.T) {
	rom := testROM()
	copy(rom[0x180:], "              ")
	e := newTestEmulatorFromROM(rom)
	if _, err := e.Serialize(); err == nil {
		t.Error("Serialize should fail for a cartridge with no serial")
	}
	if err := e.Deserialize(mustSerialize(t, createTestEmulator())); err == nil {
		t.Error("Deserialize should fail for a cartridge with no serial")
	}
}

func TestDeserialize_WrongGameID(t *testing.T) {
	state := mustSerialize(t, createTestEmulator())
	rom := testROM()
	copy(rom[0x180:], "GM T-54321 -00")
	other := newTestEmulatorFromROM(rom)
	err := other.Deserialize(state)
	if err == nil || !strings.Contains(err.Error(), `state is for "T-12345-00", loaded cartridge is "T-54321-00"`) {
		t.Errorf("Deserialize error = %v, want a game ID mismatch", err)
	}
}

func TestDeserialize_Versions(t *testing.T) {
	e := createTestEmulator()
	state := mustSerialize(t, e)
	for _, v := range []uint32{stateMinVersion - 1, stateVersion + 1} {
		s := append([]byte(nil), state...)
		binary.BigEndian.PutUint32(s[len(stateMagic):], v)
		if err := e.Deserialize(s); err == nil {
			t.Errorf("version %d should be rejected", v)
		}
	}
}

func TestDeserialize_LegacyFormat(t *testing.T) {
	e := createTestEmulator()
	old := make([]byte, 200)
	copy(old, "eMMDSState\x00\x00")
	err := e.Deserialize(old)
	if err == nil || !strings.Contains(err.Error(), "older emmd format") {
		t.Errorf("Deserialize error = %v, want the older format error", err)
	}
}

func TestDeserialize_BadMagic(t *testing.T) {
	e := createTestEmulator()
	state := mustSerialize(t, e)
	state[0] = 'X'
	if err := e.Deserialize(state); err == nil {
		t.Error("bad magic should be rejected")
	}
}

func TestDeserialize_BadCRC(t *testing.T) {
	e := createTestEmulator()
	state := mustSerialize(t, e)
	state[len(state)-1] ^= 0xFF
	if err := e.Deserialize(state); err == nil {
		t.Error("corrupt body should be rejected")
	}
}

func TestDeserialize_Truncated(t *testing.T) {
	e := createTestEmulator()
	state := mustSerialize(t, e)
	for n := 0; n < len(state); n++ {
		if n > 64 && n%997 != 0 {
			continue
		}
		if err := e.Deserialize(state[:n]); err == nil {
			t.Fatalf("state truncated to %d bytes should be rejected", n)
		}
	}
	// Truncated with a recomputed CRC reaches the chunk parser.
	hdr, chunks := splitState(t, state)
	full := joinState(hdr, chunks)
	body := full[len(hdr):]
	for _, n := range []int{1, stateTagLen, stateTagLen + 3, stateTagLen + 10, len(body) - 1} {
		cut := append([]byte(nil), hdr...)
		binary.BigEndian.PutUint32(cut[len(cut)-4:], crc32.ChecksumIEEE(body[:n]))
		cut = append(cut, body[:n]...)
		if err := e.Deserialize(cut); err == nil {
			t.Errorf("body truncated to %d bytes should be rejected", n)
		}
	}
}

func TestDeserialize_OversizedLengths(t *testing.T) {
	e := createTestEmulator()
	state := mustSerialize(t, e)
	hdr, chunks := splitState(t, state)
	good := joinState(hdr, chunks)
	body := good[len(hdr):]

	fix := func(b []byte) []byte {
		out := append([]byte(nil), hdr...)
		binary.BigEndian.PutUint32(out[len(out)-4:], crc32.ChecksumIEEE(b))
		return append(out, b...)
	}

	chunkLen := append([]byte(nil), body...)
	binary.BigEndian.PutUint32(chunkLen[stateTagLen:], 0xFFFFFFF0)
	if err := e.Deserialize(fix(chunkLen)); err == nil {
		t.Error("oversized chunk length should be rejected")
	}

	fieldLen := append([]byte(nil), body...)
	off := stateTagLen + 4 + 1 + len("blob")
	binary.BigEndian.PutUint32(fieldLen[off:], 0xFFFFFFF0)
	if err := e.Deserialize(fix(fieldLen)); err == nil {
		t.Error("oversized field size should be rejected")
	}
}

func TestDeserialize_UnknownChunk(t *testing.T) {
	e := createTestEmulator()
	state := modifyState(t, mustSerialize(t, e), func(c []stateChunk) []stateChunk {
		return append(c, stateChunk{tag: "EXTRA", fields: []stateField{{name: "x", data: []byte{1}}}})
	})
	if err := e.Deserialize(state); err == nil || !strings.Contains(err.Error(), "unknown chunk") {
		t.Errorf("Deserialize error = %v, want unknown chunk", err)
	}
}

func TestDeserialize_MissingChunk(t *testing.T) {
	e := createTestEmulator()
	state := modifyState(t, mustSerialize(t, e), func(c []stateChunk) []stateChunk {
		var out []stateChunk
		for _, ch := range c {
			if ch.tag != tagYM2612 {
				out = append(out, ch)
			}
		}
		return out
	})
	if err := e.Deserialize(state); err == nil || !strings.Contains(err.Error(), "missing chunk") {
		t.Errorf("Deserialize error = %v, want missing chunk", err)
	}
}

func TestDeserialize_DuplicateChunk(t *testing.T) {
	e := createTestEmulator()
	state := modifyState(t, mustSerialize(t, e), func(c []stateChunk) []stateChunk {
		return append(c, c[len(c)-1])
	})
	if err := e.Deserialize(state); err == nil || !strings.Contains(err.Error(), "duplicate chunk") {
		t.Errorf("Deserialize error = %v, want duplicate chunk", err)
	}
}

func TestDeserialize_UnknownField(t *testing.T) {
	e := createTestEmulator()
	state := modifyState(t, mustSerialize(t, e), func(c []stateChunk) []stateChunk {
		for i := range c {
			if c[i].tag == tagIO {
				c[i].fields = append(c[i].fields, stateField{name: "newField", data: []byte{0}})
			}
		}
		return c
	})
	if err := e.Deserialize(state); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Errorf("Deserialize error = %v, want unknown field", err)
	}
}

// TestDeserialize_PreLoopStateRejected checks that a version 6 state
// written before the system clock loop, which still has the per-line loop
// fields, is rejected rather than loaded with those fields ignored.
func TestDeserialize_PreLoopStateRejected(t *testing.T) {
	i64 := func(v int64) []byte { return binary.BigEndian.AppendUint64(nil, uint64(v)) }
	removed := []struct {
		tag, name string
		data      []byte
	}{
		{tagEmu, "m68kAccum", i64(0)},
		{tagEmu, "z80Accum", i64(0)},
		{tagEmu, "z80Deficit", i64(0)},
		{tagEmu, "z80IntPending", []byte{0}},
		{tagBus, "z80PendingReset", []byte{0}},
		{tagYM2612, "cycleAccum", i64(0)},
		{tagYM2612, "resampAccum", i64(0)},
		{tagVDP, "hBlank", []byte{0}},
	}
	for _, f := range removed {
		t.Run(f.tag+"/"+f.name, func(t *testing.T) {
			e := createTestEmulator()
			state := modifyState(t, mustSerialize(t, e), func(c []stateChunk) []stateChunk {
				for i := range c {
					if c[i].tag == f.tag {
						c[i].fields = append(c[i].fields, stateField{name: f.name, data: f.data})
					}
				}
				return c
			})
			if err := e.Deserialize(state); err == nil || !strings.Contains(err.Error(), "unknown field") {
				t.Errorf("Deserialize error = %v, want unknown field", err)
			}
		})
	}
}

func TestDeserialize_TooManyFields(t *testing.T) {
	e := createTestEmulator()
	state := modifyState(t, mustSerialize(t, e), func(c []stateChunk) []stateChunk {
		for i := range c {
			if c[i].tag == tagIO {
				for j := 0; j < stateMaxFields; j++ {
					c[i].fields = append(c[i].fields, stateField{name: "f" + string(rune('A'+j%26)) + string(rune('A'+j/26)), data: nil})
				}
			}
		}
		return c
	})
	if err := e.Deserialize(state); err == nil || !strings.Contains(err.Error(), "more than") {
		t.Errorf("Deserialize error = %v, want a field count error", err)
	}
}

func TestDeserialize_MissingFieldReadsZero(t *testing.T) {
	e := createTestEmulator()
	e.ym2612.lastStatus = 0x83
	state := modifyState(t, mustSerialize(t, e), func(c []stateChunk) []stateChunk {
		for i := range c {
			if c[i].tag != tagYM2612 {
				continue
			}
			var keep []stateField
			for _, f := range c[i].fields {
				if f.name != "lastStatus" {
					keep = append(keep, f)
				}
			}
			c[i].fields = keep
		}
		return c
	})
	if err := e.Deserialize(state); err != nil {
		t.Fatalf("Deserialize failed: %v", err)
	}
	if e.ym2612.lastStatus != 0 {
		t.Errorf("lastStatus = %#x, want 0 for a missing field", e.ym2612.lastStatus)
	}
}

func TestDeserialize_InvalidValues(t *testing.T) {
	i64 := func(v int64) []byte { return binary.BigEndian.AppendUint64(nil, uint64(v)) }
	cases := []struct {
		tag, name string
		data      []byte
	}{
		{tagYM2612, "lfoFreq", []byte{8}},
		{tagYM2612, "op.dt", bytes.Repeat([]byte{8}, ymOperators)},
		{tagYM2612, "ch.ams", []byte{0, 0, 0, 0, 0, 4}},
		{tagYM2612, "lastOut", []byte{1, 2, 3}},
		{tagYM2612, "dacEnable", []byte{2}},
		{tagVDP, "code", []byte{0x40}},
		{tagVDP, "currentLine", i64(-1)},
		{tagVDP, "vram", []byte{1, 2, 3}},
		{tagVDP, "dmaStallSystemCycles", i64(-1)},
		{tagIO, "p1.thState", []byte{8}},
		{tagBus, "z80Bank", []byte{0x02, 0x00}},
		{tagBus, "sramCtrl", []byte{4}},
		{tagBus, "bank7", []byte{0x40}},
		{tagEmu, "lineAccum", i64(-5)},
		{tagEmu, "bankWaitAccum", i64(10)},
		{tagEmu, "systemCycles", i64(1<<62 + 1)},
		{tagEmu, "m68kPos", i64(1 << 40)},
		{tagEmu, "z80Pos", i64(1 << 40)},
		{tagEmu, "filterPrevL", binary.BigEndian.AppendUint64(nil, 0x7FF8000000000001)},
		{tagSRAM, "data", []byte{1}},
	}
	for _, c := range cases {
		t.Run(c.tag+"/"+c.name, func(t *testing.T) {
			e := createTestEmulator()
			state := modifyState(t, mustSerialize(t, e), func(ch []stateChunk) []stateChunk {
				return setField(ch, c.tag, c.name, c.data)
			})
			if err := e.Deserialize(state); err == nil {
				t.Error("invalid value should be rejected")
			}
		})
	}
}

func TestDeserialize_FailureLeavesStateUnchanged(t *testing.T) {
	e := createTestEmulator()
	e.RunFrame()
	state := mustSerialize(t, e)

	e.RunFrame()
	e.bus.ram[0x100] = 0x99
	before := mustSerialize(t, e)

	// An invalid emmd field is caught before anything is applied.
	bad := modifyState(t, state, func(c []stateChunk) []stateChunk {
		return setField(c, tagIO, "p2.thState", []byte{9})
	})
	if err := e.Deserialize(bad); err == nil {
		t.Fatal("invalid state should be rejected")
	}
	if after := mustSerialize(t, e); !bytes.Equal(before, after) {
		t.Error("a rejected field changed the emulator state")
	}

	// A bad PSG blob is rejected while decoding, before anything is
	// applied.
	badPSG := modifyState(t, state, func(c []stateChunk) []stateChunk {
		for i := range c {
			if c[i].tag == tagPSG {
				blob := append([]byte(nil), c[i].fields[0].data...)
				blob[0] = 0xEE // version byte
				c[i].fields[0].data = blob
			}
		}
		return c
	})
	if err := e.Deserialize(badPSG); err == nil {
		t.Fatal("bad PSG blob should be rejected")
	}
	if after := mustSerialize(t, e); !bytes.Equal(before, after) {
		t.Error("a rejected module blob changed the emulator state")
	}
}

func TestSerialize_LargeSRAM(t *testing.T) {
	e := newTestEmulatorFromROM(testROMWithSRAM(0x003FFFFF))
	if n := len(e.bus.sram); n < 0x1FFFFF {
		t.Fatalf("SRAM size = %d, want about 2 MB", n)
	}
	e.bus.sram[len(e.bus.sram)-1] = 0x5C
	state := mustSerialize(t, e)
	e.bus.sram[len(e.bus.sram)-1] = 0
	if err := e.Deserialize(state); err != nil {
		t.Fatalf("Deserialize failed: %v", err)
	}
	if e.bus.sram[len(e.bus.sram)-1] != 0x5C {
		t.Error("last SRAM byte not restored")
	}
}

func TestSerializeSize(t *testing.T) {
	noSRAM := len(mustSerialize(t, createTestEmulator()))
	withSRAM := len(mustSerialize(t, newTestEmulatorFromROM(testROMWithSRAM(0x00200000+stateSRAMAllowance))))
	if SerializeSize() < noSRAM {
		t.Errorf("SerializeSize %d is below a state without SRAM (%d)", SerializeSize(), noSRAM)
	}
	if SerializeSize() < withSRAM {
		t.Errorf("SerializeSize %d is below a state with %d bytes of SRAM (%d)", SerializeSize(), stateSRAMAllowance, withSRAM)
	}
	if SerializeSize() > withSRAM+16*1024 {
		t.Errorf("SerializeSize %d is far above a state with %d bytes of SRAM (%d)", SerializeSize(), stateSRAMAllowance, withSRAM)
	}
}

func TestDeserialize_PreservesRegion(t *testing.T) {
	e := createTestEmulator()
	state := mustSerialize(t, e)
	if e.videoStd != VideoNTSC {
		t.Fatal("initial video standard should be NTSC")
	}
	e.vdp.isPAL = false
	if err := e.Deserialize(state); err != nil {
		t.Fatalf("Deserialize failed: %v", err)
	}
	if e.videoStd != VideoNTSC || e.vdp.isPAL {
		t.Error("video standard should be preserved as NTSC")
	}
}

func TestDeserialize_InputConfigNotRestored(t *testing.T) {
	e := createTestEmulator()
	e.io.InputP1.SixButton = true
	state := mustSerialize(t, e)
	e.io.InputP1.SixButton = false
	e.io.InputP2.Connected = false
	if err := e.Deserialize(state); err != nil {
		t.Fatalf("Deserialize failed: %v", err)
	}
	if e.io.InputP1.SixButton {
		t.Error("SixButton should keep the current setting after a load")
	}
	if e.io.InputP2.Connected {
		t.Error("Connected should keep the current setting after a load")
	}
}

// TestSerialize_Determinism checks that a loaded state runs the same as
// a straight run: the state, framebuffer and audio after N more frames
// match.
func TestSerialize_Determinism(t *testing.T) {
	e := createTestEmulator()
	e.ym2612.WritePort(0, 0x28)
	e.ym2612.WritePort(1, 0xF0) // key on channel 1
	for i := 0; i < 20; i++ {
		e.RunFrame()
	}
	state := mustSerialize(t, e)

	run := func() ([]byte, []byte, []int16) {
		var audio []int16
		for i := 0; i < 30; i++ {
			e.RunFrame()
			audio = append(audio, e.GetAudioSamples()...)
		}
		fb := append([]byte(nil), e.GetFramebuffer()...)
		return mustSerialize(t, e), fb, audio
	}

	wantState, wantFB, wantAudio := run()
	if err := e.Deserialize(state); err != nil {
		t.Fatalf("Deserialize failed: %v", err)
	}
	gotState, gotFB, gotAudio := run()

	if !bytes.Equal(gotState, wantState) {
		t.Error("state after a load and 30 frames differs from a straight run")
	}
	if !bytes.Equal(gotFB, wantFB) {
		t.Error("framebuffer after a load and 30 frames differs from a straight run")
	}
	if len(gotAudio) != len(wantAudio) {
		t.Fatalf("audio length %d, want %d", len(gotAudio), len(wantAudio))
	}
	for i := range gotAudio {
		if gotAudio[i] != wantAudio[i] {
			t.Fatalf("audio differs at sample %d", i)
		}
	}
	if e.m68k.Registers().D[1] == 0 {
		t.Error("test program took no V-ints; the determinism run is not exercising interrupts")
	}
}
