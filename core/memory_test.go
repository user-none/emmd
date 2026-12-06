// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"testing"

	"github.com/user-none/eblitui/coreif"
)

func TestReadMemory_MainRAM(t *testing.T) {
	e := &Emulator{bus: makeTestBus()}
	e.bus.ram[0x1234] = 0xAB
	e.bus.ram[0x1235] = 0xCD

	buf := make([]byte, 2)
	if n := e.ReadMemory(0xFF1234, buf); n != 2 {
		t.Fatalf("ReadMemory returned %d, want 2", n)
	}
	if buf[0] != 0xAB || buf[1] != 0xCD {
		t.Errorf("ReadMemory got %02X %02X, want AB CD", buf[0], buf[1])
	}
}

func TestReadMemory_MainRAMMirror(t *testing.T) {
	e := &Emulator{bus: makeTestBus()}
	e.bus.ram[0x0010] = 0x5A

	buf := make([]byte, 1)
	if n := e.ReadMemory(0xE00010, buf); n != 1 || buf[0] != 0x5A {
		t.Errorf("ReadMemory(0xE00010) = %d, %02X; want 1, 5A", n, buf[0])
	}
}

func TestReadMemory_Z80RAM(t *testing.T) {
	e := &Emulator{bus: makeTestBus()}
	e.bus.z80RAM[0x10] = 0x77

	buf := make([]byte, 1)
	if n := e.ReadMemory(0xA00010, buf); n != 1 || buf[0] != 0x77 {
		t.Errorf("ReadMemory(0xA00010) = %d, %02X; want 1, 77", n, buf[0])
	}
}

func TestReadMemory_StopsAtRegionEnd(t *testing.T) {
	e := &Emulator{bus: makeTestBus()}
	buf := make([]byte, 4)

	if n := e.ReadMemory(0xFFFFFE, buf); n != 2 {
		t.Errorf("ReadMemory at main RAM end returned %d, want 2", n)
	}
	if n := e.ReadMemory(0xA01FFF, buf); n != 1 {
		t.Errorf("ReadMemory at Z80 RAM end returned %d, want 1", n)
	}
}

func TestReadMemory_Unmapped(t *testing.T) {
	e := &Emulator{bus: makeTestBus()}
	buf := make([]byte, 4)

	for _, addr := range []uint32{0x000000, 0x200000, 0xA02000, 0xC00000, 0x1FF0000, 0xFFFFFFFF} {
		if n := e.ReadMemory(addr, buf); n != 0 {
			t.Errorf("ReadMemory(0x%X) returned %d, want 0", addr, n)
		}
	}
}

func TestReadMemory_SRAMNotNative(t *testing.T) {
	e := &Emulator{bus: makeTestBusWithSRAM()}
	buf := make([]byte, 1)
	if n := e.ReadMemory(0x200000, buf); n != 0 {
		t.Errorf("ReadMemory(0x200000) returned %d, want 0", n)
	}
}

func TestWriteMemory(t *testing.T) {
	e := &Emulator{bus: makeTestBus()}

	if n := e.WriteMemory(0xFF0100, []byte{0x11, 0x22}); n != 2 {
		t.Fatalf("WriteMemory main RAM returned %d, want 2", n)
	}
	if e.bus.ram[0x0100] != 0x11 || e.bus.ram[0x0101] != 0x22 {
		t.Errorf("main RAM got %02X %02X, want 11 22", e.bus.ram[0x0100], e.bus.ram[0x0101])
	}

	if n := e.WriteMemory(0xA01FFF, []byte{0x33, 0x44}); n != 1 {
		t.Errorf("WriteMemory at Z80 RAM end returned %d, want 1", n)
	}
	if e.bus.z80RAM[0x1FFF] != 0x33 {
		t.Errorf("Z80 RAM got %02X, want 33", e.bus.z80RAM[0x1FFF])
	}

	if n := e.WriteMemory(0x000000, []byte{0x55}); n != 0 {
		t.Errorf("WriteMemory to ROM returned %d, want 0", n)
	}
}

func TestMemory_NoBus(t *testing.T) {
	e := &Emulator{}
	buf := make([]byte, 1)
	if n := e.ReadMemory(0xFF0000, buf); n != 0 {
		t.Errorf("ReadMemory without ROM returned %d, want 0", n)
	}
	if n := e.WriteMemory(0xFF0000, buf); n != 0 {
		t.Errorf("WriteMemory without ROM returned %d, want 0", n)
	}
	if n := e.ReadMemoryFlat(0, buf); n != 0 {
		t.Errorf("ReadMemoryFlat without ROM returned %d, want 0", n)
	}
	if n := e.WriteMemoryFlat(0, buf); n != 0 {
		t.Errorf("WriteMemoryFlat without ROM returned %d, want 0", n)
	}
}

func TestRegions(t *testing.T) {
	e := &Emulator{}
	want := []coreif.BusRegion{
		{Name: "Main RAM", Start: 0xFF0000, Size: 0x10000},
		{Name: "Z80 RAM", Start: 0xA00000, Size: 0x2000},
	}
	got := e.Regions()
	if len(got) != len(want) {
		t.Fatalf("Regions returned %d entries, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Regions[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestRegions_ReadableThroughReadMemory(t *testing.T) {
	e := &Emulator{bus: makeTestBus()}
	for _, r := range e.Regions() {
		buf := make([]byte, r.Size)
		if n := e.ReadMemory(r.Start, buf); n != r.Size {
			t.Errorf("region %s: ReadMemory returned %d, want %d", r.Name, n, r.Size)
		}
	}
}

func TestReadMemoryFlat_MainRAM(t *testing.T) {
	e := &Emulator{bus: makeTestBus()}
	e.bus.ram[0x0000] = 0x01
	e.bus.ram[0xFFFF] = 0x02

	buf := make([]byte, 1)
	if n := e.ReadMemoryFlat(0x0000, buf); n != 1 || buf[0] != 0x01 {
		t.Errorf("ReadMemoryFlat(0) = %d, %02X; want 1, 01", n, buf[0])
	}
	if n := e.ReadMemoryFlat(0xFFFF, buf); n != 1 || buf[0] != 0x02 {
		t.Errorf("ReadMemoryFlat(0xFFFF) = %d, %02X; want 1, 02", n, buf[0])
	}
}

func TestReadMemoryFlat_CartRAM(t *testing.T) {
	e := &Emulator{bus: makeTestBusWithSRAM()}
	e.bus.sram[0] = 0x9A
	e.bus.sram[len(e.bus.sram)-1] = 0x9B

	buf := make([]byte, 1)
	if n := e.ReadMemoryFlat(0x10000, buf); n != 1 || buf[0] != 0x9A {
		t.Errorf("ReadMemoryFlat(0x10000) = %d, %02X; want 1, 9A", n, buf[0])
	}
	last := uint32(0x10000 + len(e.bus.sram) - 1)
	if n := e.ReadMemoryFlat(last, buf); n != 1 || buf[0] != 0x9B {
		t.Errorf("ReadMemoryFlat(0x%X) = %d, %02X; want 1, 9B", last, n, buf[0])
	}
}

func TestReadMemoryFlat_ContiguousAcrossRegions(t *testing.T) {
	e := &Emulator{bus: makeTestBusWithSRAM()}
	e.bus.ram[0xFFFF] = 0x10
	e.bus.sram[0] = 0x20

	buf := make([]byte, 2)
	if n := e.ReadMemoryFlat(0xFFFF, buf); n != 2 {
		t.Fatalf("ReadMemoryFlat across boundary returned %d, want 2", n)
	}
	if buf[0] != 0x10 || buf[1] != 0x20 {
		t.Errorf("ReadMemoryFlat got %02X %02X, want 10 20", buf[0], buf[1])
	}
}

func TestReadMemoryFlat_StopsAtCartRAMEnd(t *testing.T) {
	e := &Emulator{bus: makeTestBusWithSRAM()}
	buf := make([]byte, 4)
	last := uint32(0x10000 + len(e.bus.sram) - 1)
	if n := e.ReadMemoryFlat(last, buf); n != 1 {
		t.Errorf("ReadMemoryFlat at cart RAM end returned %d, want 1", n)
	}
}

func TestReadMemoryFlat_NoCartRAM(t *testing.T) {
	e := &Emulator{bus: makeTestBus()}
	e.bus.z80RAM[0] = 0x66

	buf := make([]byte, 1)
	if n := e.ReadMemoryFlat(0x10000, buf); n != 0 {
		t.Errorf("ReadMemoryFlat(0x10000) without SRAM returned %d, want 0", n)
	}
	if n := e.ReadMemoryFlat(0xFFFF, make([]byte, 2)); n != 1 {
		t.Errorf("ReadMemoryFlat(0xFFFF, 2) without SRAM returned %d, want 1", n)
	}
}

func TestReadMemoryFlat_NoWrap(t *testing.T) {
	e := &Emulator{bus: makeTestBus()}
	buf := make([]byte, 2)
	if n := e.ReadMemoryFlat(0xFFFFFFFF, buf); n != 0 {
		t.Errorf("ReadMemoryFlat(0xFFFFFFFF) returned %d, want 0", n)
	}
}

func TestWriteMemoryFlat(t *testing.T) {
	e := &Emulator{bus: makeTestBusWithSRAM()}

	if n := e.WriteMemoryFlat(0xFFFF, []byte{0xA1, 0xA2}); n != 2 {
		t.Fatalf("WriteMemoryFlat across boundary returned %d, want 2", n)
	}
	if e.bus.ram[0xFFFF] != 0xA1 || e.bus.sram[0] != 0xA2 {
		t.Errorf("got ram %02X sram %02X, want A1 A2", e.bus.ram[0xFFFF], e.bus.sram[0])
	}

	past := uint32(0x10000 + len(e.bus.sram))
	if n := e.WriteMemoryFlat(past, []byte{0xFF}); n != 0 {
		t.Errorf("WriteMemoryFlat past cart RAM returned %d, want 0", n)
	}
}
