// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"testing"
)

// resetTestROM is a program that tells a power-on from a reset the way
// Sega's initialization code does, by the controller control registers: it
// counts power-ons at $FF0000 and resets at $FF0002.
func resetTestROM() []byte {
	const addqW = 0x5279 // addq.w #1,(addr).l
	return loopTestROM(words(
		m68kTstW(0xA10008),
		[]uint16{0x6610}, // bne.s to the reset part
		[]uint16{addqW, 0x00FF, 0x0000},
		m68kMoveW(0x0040, 0xA10008), // port 1 control
		[]uint16{op68kBraSelf},
		[]uint16{addqW, 0x00FF, 0x0002},
		[]uint16{op68kBraSelf},
	), nil, nil)
}

func TestReset_RunsAsReset(t *testing.T) {
	e := newLoopTestEmulator(t, resetTestROM())
	e.RunFrame()
	for n := uint16(1); n <= 2; n++ {
		e.Reset()
		e.RunFrame()
		if got := e.bus.Read16(0xFF0000); got != 1 {
			t.Errorf("reset %d: power-on count = %d, want 1", n, got)
		}
		if got := e.bus.Read16(0xFF0002); got != n {
			t.Errorf("reset %d: reset count = %d, want %d", n, got, n)
		}
	}
}

func TestReset_M68K(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM(words(m68kSR2000, []uint16{op68kBraSelf}), nil, nil))
	e.RunFrame()
	if sr := e.m68k.Registers().SR; sr&0x0700 != 0 {
		t.Fatalf("SR before the reset = $%04X, want interrupts enabled", sr)
	}
	e.Reset()
	regs := e.m68k.Registers()
	if regs.PC != 0x200 || regs.SR != 0x2700 || regs.A[7] != 0x00FF0000 {
		t.Errorf("after reset PC = $%X SR = $%04X A7 = $%X, want $200 $2700 $FF0000", regs.PC, regs.SR, regs.A[7])
	}
}

func TestReset_HaltedM68KRuns(t *testing.T) {
	rom := resetTestROM()
	rom[7] |= 1 // an odd PC halts the 68K
	e := newLoopTestEmulator(t, rom)
	e.RunFrame()
	if !e.m68k.Halted() {
		t.Fatal("68K not halted by an odd reset PC")
	}
	e.bus.rom[7] &^= 1
	e.Reset()
	e.RunFrame()
	if e.m68k.Halted() || e.bus.Read16(0xFF0000) != 1 {
		t.Error("68K did not run after the reset")
	}
}

func TestReset_Kept(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	e.RunFrame()

	e.bus.ram[0x800] = 0x57
	e.bus.z80RAM[0x100] = 0x42
	e.bus.initSRAM(0x200000, 0x2000FF)
	e.bus.sram[5] = 0x99
	e.vdp.WriteControl(e.systemCycles, 0x8F02)
	e.vdp.vram[0x1234] = 0xAB
	e.vdp.cram[2] = 0x0E
	e.vdp.vsram[4] = 0x11
	e.vdp.WriteControl(e.systemCycles, 0x4000) // first half of a command
	e.io.WriteRegister(e.systemCycles, 0xA10009, 0x40)
	e.io.WriteRegister(e.systemCycles, 0xA1000D, 0x80)
	e.io.WriteRegister(e.systemCycles, 0xA10003, 0x40)
	e.psg.Write(0x90) // channel 0 at full volume

	vdp, psg := *e.vdp, e.psg.GetVolume(0)
	now := e.systemCycles
	e.Reset()

	if e.bus.ram[0x800] != 0x57 {
		t.Error("work RAM changed")
	}
	if e.bus.z80RAM[0x100] != 0x42 {
		t.Error("Z80 RAM changed")
	}
	if e.bus.sram[5] != 0x99 {
		t.Error("SRAM changed")
	}
	if e.vdp.vram != vdp.vram || e.vdp.cram != vdp.cram || e.vdp.vsram != vdp.vsram {
		t.Error("VDP memory changed")
	}
	if e.vdp.regs != vdp.regs || e.vdp.writePending != vdp.writePending || !e.vdp.writePending {
		t.Error("VDP registers or the pending command changed")
	}
	if e.io.p1Ctrl != 0x40 || e.io.p3Ctrl != 0x80 || e.io.p1Data != 0x40 {
		t.Errorf("I/O registers = $%02X $%02X $%02X, want $40 $80 $40", e.io.p1Ctrl, e.io.p3Ctrl, e.io.p1Data)
	}
	if got := e.psg.GetVolume(0); got != psg || got != 0 {
		t.Errorf("PSG volume = %d, want 0", got)
	}
	if e.systemCycles != now {
		t.Errorf("systemCycles = %d, want %d", e.systemCycles, now)
	}
}

func TestReset_Z80AndYM2612(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	startZ80(e, map[uint16][]byte{0: {0x18, 0xFE}}) // jr $
	e.RunFrame()
	e.z80Mem.bankRegister = 0x1A3
	e.ym2612.WritePort(0, 0x2B) // DAC on
	e.ym2612.WritePort(1, 0x80)
	e.bus.Write16(0xA11100, 0x0100)
	if !e.ym2612.dacEnable {
		t.Fatal("DAC not enabled before the reset")
	}

	e.Reset()

	if e.bus.z80Reset || e.bus.z80BusRequested {
		t.Errorf("Z80 running = %v, bus requested = %v, want false and false", e.bus.z80Reset, e.bus.z80BusRequested)
	}
	if e.z80Mem.bankRegister != 0 {
		t.Errorf("Z80 bank register = $%03X, want 0", e.z80Mem.bankRegister)
	}
	if e.ym2612.dacEnable {
		t.Error("YM2612 not reset")
	}
	cycles := e.z80.Cycles()
	e.RunFrame()
	if e.z80.Cycles() != cycles {
		t.Error("Z80 ran while held in reset")
	}

	// The 68K can start it again
	e.bus.Write16(0xA11200, 0x0100)
	e.RunFrame()
	if e.z80.Cycles() == 0 {
		t.Error("Z80 did not run after its reset was released")
	}
}

func TestReset_CartridgeRegisters(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	e.bus = makeMapperBus()
	e.bus.initSRAM(0x200000, 0x20FFFF)
	e.z80Mem.bus = e.bus
	e.bus.Write8(0xA130F1, 0x03)
	e.bus.Write8(0xA130F3, 8)
	e.bus.Write8(0xA130FF, 9)

	e.Reset()

	if got := e.bus.sramControl(); got != 0 {
		t.Errorf("SRAM control = %d, want 0", got)
	}
	if e.bus.sramEnabled || e.bus.sramWritable {
		t.Error("SRAM that overlaps the ROM is still mapped")
	}
	if !e.bus.hasMapper {
		t.Error("the cartridge lost its bank registers")
	}
	for area := range bankAreas {
		if got := e.bus.bankReg[area]; got != uint8(area) {
			t.Errorf("area %d shows bank %d, want %d", area, got, area)
		}
	}
}

func TestReset_DuringDMA(t *testing.T) {
	// The VDP finishes a DMA in progress, and the 68K waits for it
	e := newLoopTestEmulator(t, resetTestROM())
	e.RunFrame()
	end := e.systemCycles + 5000
	e.vdp.dmaEndCycle = end
	e.vdp.dma68KEnd = end
	e.m68kPos = end

	e.Reset()

	if e.vdp.dmaEndCycle != end || e.m68kPos != end {
		t.Errorf("DMA end %d, 68K position %d, want both %d", e.vdp.dmaEndCycle, e.m68kPos, end)
	}
	e.run68KTo(end)
	if e.m68k.Cycles() != 0 {
		t.Error("68K ran before the DMA ended")
	}
	e.RunFrame()
	if got := e.bus.Read16(0xFF0002); got != 1 {
		t.Errorf("reset count = %d, want 1", got)
	}
}

func TestReset_SaveState(t *testing.T) {
	e := newLoopTestEmulator(t, resetTestROM())
	e.RunFrame()
	e.Reset()
	state := mustSerialize(t, e)
	e.RunFrame()
	want := mustSerialize(t, e)

	if err := e.Deserialize(state); err != nil {
		t.Fatalf("Deserialize: %v", err)
	}
	e.RunFrame()
	if string(mustSerialize(t, e)) != string(want) {
		t.Error("a state saved after a reset does not run the same")
	}
}
