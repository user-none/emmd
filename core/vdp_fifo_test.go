// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "testing"

const (
	fifoStatusEmpty = 1 << 9
	fifoStatusFull  = 1 << 8

	fifoTestLine = 3420 // system cycles of a line
)

// newFIFOTestVDP returns a VDP at the start of a line, set up for writes to
// the target in code.
func newFIFOTestVDP(h40, display bool, line int, code uint8) *VDP {
	vdp := makeTestVDP()
	if h40 {
		vdp.regs[12] = 0x81
	}
	if display {
		vdp.regs[1] |= 0x40
	}
	vdp.regs[15] = 2
	vdp.code = code
	vdp.currentLine = line
	vdp.BeginScanline(uint64(line)*fifoTestLine, fifoTestLine)
	return vdp
}

// fifoWriteWait writes a word at time t like the bus does and returns the
// time the write is taken.
func fifoWriteWait(vdp *VDP, t uint64) uint64 {
	t += vdp.fifoWait(t)
	vdp.WriteData(t, 0x1234)
	return t
}

func TestFIFO_SlotCounts(t *testing.T) {
	cases := []struct {
		name            string
		h40, display    bool
		want, slot, gap int
	}{
		{"H32 display", false, true, 16, 20, 320},
		{"H40 display", true, true, 18, 16, 256},
		{"H32 blank", false, false, 167, 20, 40},
		{"H40 blank", true, false, 205, 16, 32},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			vdp := newFIFOTestVDP(c.h40, c.display, 100, 0x03)
			start := vdp.scanlineStartCycle
			count, longest, last := 0, 0, 0
			for at := start; ; {
				end := vdp.nextSlotEnd(at)
				pos := int(end-start) - c.slot
				if pos >= fifoTestLine {
					break
				}
				// The gap is checked in the display area, where Sega's
				// longest waits apply.
				if count > 0 && pos < displayEndSystemCycles {
					longest = max(longest, pos-last)
				}
				last = pos
				count++
				at = end
			}
			if count != c.want {
				t.Errorf("CPU slots in a line = %d, want %d", count, c.want)
			}
			if longest != c.gap {
				t.Errorf("longest gap in the display area = %d system cycles, want %d", longest, c.gap)
			}
		})
	}
}

func TestFIFO_FifthWriteWaits(t *testing.T) {
	cases := []struct {
		name string
		code uint8
		n    int // accesses per word
	}{
		{"VRAM", 0x01, 2},
		{"CRAM", 0x03, 1},
		{"VSRAM", 0x05, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			vdp := newFIFOTestVDP(true, true, 100, c.code)
			now := vdp.scanlineStartCycle
			first := vdp.nextSlotEnd(now + fifoDelaySlots*16)
			for i := 1; i < c.n; i++ {
				first = vdp.nextSlotEnd(first)
			}
			for i := 0; i < fifoSize; i++ {
				if w := vdp.fifoWait(now); w != 0 {
					t.Fatalf("write %d waits %d, want 0", i+1, w)
				}
				vdp.WriteData(now, 0)
			}
			if w := vdp.fifoWait(now); now+w != first {
				t.Errorf("write 5 waits until %d, want %d (the end of the first word)", now+w, first)
			}
		})
	}
}

// A loop faster than the VDP writes the number of words Sega gives for a
// line: 18 and 16 accesses, two for a VRAM word.
func TestFIFO_TightLoopRate(t *testing.T) {
	cases := []struct {
		name string
		h40  bool
		code uint8
		want int // words in 100 lines
	}{
		{"H40 VRAM", true, 0x01, 900},
		{"H32 VRAM", false, 0x01, 800},
		{"H40 CRAM", true, 0x03, 1800},
		{"H32 CRAM", false, 0x03, 1600},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			vdp := newFIFOTestVDP(c.h40, true, 10, c.code)
			now := vdp.scanlineStartCycle
			words := 0
			for vdp.currentLine < 110 {
				now = fifoWriteWait(vdp, now+70)
				words++
				for now >= vdp.scanlineStartCycle+fifoTestLine {
					vdp.currentLine++
					vdp.BeginScanline(vdp.scanlineStartCycle+fifoTestLine, fifoTestLine)
				}
			}
			if words < c.want || words > c.want+fifoSize+1 {
				t.Errorf("%d words in 100 lines, want %d plus the FIFO", words, c.want)
			}
		})
	}
}

func TestFIFO_DisplayBoundaries(t *testing.T) {
	const slot = 16
	next := func(line int, pos uint64) uint64 {
		vdp := newFIFOTestVDP(true, true, line, 0x03)
		return vdp.nextSlotEnd(vdp.scanlineStartCycle+pos) - vdp.scanlineStartCycle - slot
	}
	// The slots after the last tile fetch of line 223 have no sprites to
	// fetch and are free; before it the line is displayed.
	if got := next(223, 2510); got-2510 >= slot {
		t.Errorf("line 223 at 2510: next slot at %d, want the following slot", got)
	}
	if got := next(222, 2510); got-2510 < slot {
		t.Errorf("line 222 at 2510: next slot at %d, want a gap for sprites", got)
	}
	// The end of the last line fetches the sprites of line 0.
	if got := next(261, 2510); got-2510 < slot {
		t.Errorf("line 261 at 2510: next slot at %d, want a gap for sprites", got)
	}
	if got := next(261, 1000); got-1000 >= 2*slot {
		t.Errorf("line 261 at 1000: next slot at %d, want a free slot", got)
	}
	// A time past the end of the line is in the next line.
	vdp := newFIFOTestVDP(true, true, 100, 0x03)
	other := newFIFOTestVDP(true, true, 101, 0x03)
	at := other.scanlineStartCycle + 500
	if a, b := vdp.nextSlotEnd(at), other.nextSlotEnd(at); a != b {
		t.Errorf("slot at 500 of the next line = %d, want %d", a, b)
	}
}

func TestFIFO_StatusFlags(t *testing.T) {
	const mask = fifoStatusEmpty | fifoStatusFull
	vdp := newFIFOTestVDP(true, true, 100, 0x01)
	now := vdp.scanlineStartCycle
	check := func(when string, at uint64, want uint16) {
		t.Helper()
		if got := vdp.ReadControl(at) & mask; got != want {
			t.Errorf("%s: flags = $%04X, want $%04X", when, got, want)
		}
	}
	check("no writes", now, fifoStatusEmpty)
	vdp.WriteData(now, 0)
	check("one word", now, 0)
	for i := 1; i < fifoSize; i++ {
		vdp.WriteData(now, 0)
	}
	check("four words", now, fifoStatusFull)
	free := now + vdp.fifoWait(now)
	check("before the first word is done", free-1, fifoStatusFull)
	check("first word done", free, 0)
	last := vdp.fifoLast()
	check("before the last word is done", last-1, 0)
	check("last word done", last, fifoStatusEmpty)
}

func TestFIFO_DMAStartsAfterQueuedWords(t *testing.T) {
	vdp := newFIFOTestVDP(true, true, 100, 0x01)
	vdp.regs[1] |= 0x10
	now := vdp.scanlineStartCycle
	for i := 0; i < fifoSize; i++ {
		vdp.WriteData(now, 0)
	}
	last := vdp.fifoLast()
	vdp.regs[19], vdp.regs[20], vdp.regs[23] = 9, 0, 0xC0 // copy of 9 bytes: a line
	vdp.executeDMA(now)
	if want := last + fifoTestLine; vdp.dmaEndCycle != want {
		t.Errorf("DMA ends at %d, want %d (a line after the FIFO is empty)", vdp.dmaEndCycle, want)
	}
}

func TestFIFO_WaitBounded(t *testing.T) {
	// Times restored far in the future neither stop the CPU nor the search
	// for a slot without limit.
	vdp := newFIFOTestVDP(true, true, 100, 0x01)
	for i := range vdp.fifo {
		vdp.fifo[i] = 1 << 62
	}
	now := vdp.scanlineStartCycle
	if w := vdp.fifoWait(now); w > fifoMaxWait {
		t.Errorf("wait = %d, want at most %d", w, fifoMaxWait)
	}
	vdp.WriteData(now, 0)
	if last := vdp.fifoLast(); last > now+2*fifoMaxWait {
		t.Errorf("a new word is done at %d, want at most %d", last, now+2*fifoMaxWait)
	}
}

// fifoTestProgram sets up H40, the display and VRAM writes, then runs body.
func fifoTestProgram(body ...uint16) []uint16 {
	return append([]uint16{
		0x43F9, 0x00C0, 0x0000, // lea $C00000,a1
		0x337C, 0x8144, 0x0004, // move.w #$8144,4(a1)
		0x337C, 0x8C81, 0x0004, // move.w #$8C81,4(a1)
		0x337C, 0x8F02, 0x0004, // move.w #$8F02,4(a1)
		0x237C, 0x4000, 0x0000, 0x0004, // move.l #$40000000,4(a1)
	}, body...)
}

func TestLoop_FIFOHolds68K(t *testing.T) {
	// A long write is two words. The third of three writes finds the FIFO
	// full, and each of its words waits for an entry.
	body := []uint16{0x2280, 0x2280, 0x2280, op68kBraSelf} // move.l d0,(a1)
	e := newLoopTestEmulator(t, loopTestROM(fifoTestProgram(body...), nil, nil))
	e.vdp.currentLine = 100
	e.vdp.BeginScanline(0, fifoTestLine)
	for i := 0; i < 5; i++ {
		e.m68k.Step()
		e.m68kPos = e.m68k.Cycles() * systemCyclesPerM68KCycle
	}
	var cost [3]uint64
	for i := range cost {
		e.m68kPos = e.m68k.Cycles() * systemCyclesPerM68KCycle
		e.m68kStepStart = e.m68k.Cycles()
		e.m68kExecuting = true
		cost[i] = uint64(e.m68k.Step())
		e.m68kExecuting = false
	}
	if cost[0] != 12 || cost[1] != 12 {
		t.Errorf("first two writes took %d and %d cycles, want 12 each", cost[0], cost[1])
	}
	if cost[2] <= 12 {
		t.Errorf("write to a full FIFO took %d cycles, want more than 12", cost[2])
	}
	if e.vdp.address != 12 {
		t.Errorf("address = %d after six words, want 12", e.vdp.address)
	}
}

func TestLoop_FIFOHoldsZ80(t *testing.T) {
	// A Z80 write to a full FIFO holds the Z80, through the VDP ports and
	// through the bank window.
	for _, addr := range []uint16{0x7F00, 0x8000} {
		e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
		e.z80Mem.bankRegister = 0xC00000 >> 15
		e.vdp.regs[1] |= 0x44
		e.vdp.regs[12] = 0x81
		e.vdp.code = 0x01
		e.vdp.currentLine = 100
		e.vdp.BeginScanline(0, fifoTestLine)
		for i := 0; i < fifoSize; i++ {
			e.vdp.WriteData(0, 0)
		}
		beginZ80Step(e, 0)
		z80Cycles, m68kCycles := e.z80.Cycles(), e.m68k.Cycles()
		free := e.vdp.fifoWait(0)
		e.z80Mem.Write(addr, 0)
		if got := (e.z80.Cycles() - z80Cycles) * systemCyclesPerZ80Cycle; got < free {
			t.Errorf("$%04X: Z80 held for %d system cycles, want at least %d", addr, got, free)
		}
		if e.m68k.Cycles() != m68kCycles {
			t.Errorf("$%04X: the 68K was held by a Z80 write", addr)
		}
	}
}

func TestLoop_ReadWaitsForEmptyFIFO(t *testing.T) {
	// Four words, a read command and two reads: the command does not wait,
	// the first read waits until the FIFO is empty and the second does not.
	body := []uint16{
		0x2280, 0x2280, // move.l d0,(a1) twice
		0x2341, 0x0004, // move.l d1,4(a1)
		0x3411, 0x3611, // move.w (a1),d2; move.w (a1),d3
		op68kBraSelf,
	}
	e := newLoopTestEmulator(t, loopTestROM(fifoTestProgram(body...), nil, nil))
	regs := e.m68k.Registers()
	regs.D[0], regs.D[1] = 0x12345678, 0
	e.m68k.SetState(regs)
	e.vdp.currentLine = 100
	e.vdp.BeginScanline(0, fifoTestLine)

	step := func() uint64 {
		e.m68kPos = e.m68k.Cycles() * systemCyclesPerM68KCycle
		e.m68kStepStart = e.m68k.Cycles()
		e.m68kExecuting = true
		defer func() { e.m68kExecuting = false }()
		return uint64(e.m68k.Step())
	}
	for i := 0; i < 7; i++ {
		step()
	}
	if cost := step(); cost != 16 {
		t.Errorf("read command took %d cycles, want 16", cost)
	}
	empty := e.vdp.fifoLast()
	if now := e.m68k.Cycles() * systemCyclesPerM68KCycle; now >= empty {
		t.Fatalf("the FIFO is empty at %d, before the read at %d", empty, now)
	}
	if cost := step(); cost <= 8 {
		t.Errorf("read with words queued took %d cycles, want more than 8", cost)
	}
	now := e.m68k.Cycles() * systemCyclesPerM68KCycle
	if now < empty || now > empty+9*systemCyclesPerM68KCycle {
		t.Errorf("read done at %d, want just after the FIFO is empty at %d", now, empty)
	}
	if cost := step(); cost != 8 {
		t.Errorf("read with the FIFO empty took %d cycles, want 8", cost)
	}
	if d := e.m68k.Registers().D; uint16(d[2]) != 0x1234 || uint16(d[3]) != 0x5678 {
		t.Errorf("read $%04X $%04X, want the words written $1234 $5678", uint16(d[2]), uint16(d[3]))
	}
}

func TestLoop_ReadHoldsZ80(t *testing.T) {
	for _, addr := range []uint16{0x7F00, 0x8000} {
		e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
		e.z80Mem.bankRegister = 0xC00000 >> 15
		e.vdp.regs[1] |= 0x44
		e.vdp.code = 0x01
		e.vdp.currentLine = 100
		e.vdp.BeginScanline(0, fifoTestLine)
		e.vdp.WriteData(0, 0)
		e.vdp.code = 0x00
		beginZ80Step(e, 0)
		z80Cycles, m68kCycles := e.z80.Cycles(), e.m68k.Cycles()
		empty := e.vdp.fifoLast()
		e.z80Mem.Read(addr)
		if got := (e.z80.Cycles() - z80Cycles) * systemCyclesPerZ80Cycle; got < empty {
			t.Errorf("$%04X: Z80 held for %d system cycles, want at least %d", addr, got, empty)
		}
		if e.m68k.Cycles() != m68kCycles {
			t.Errorf("$%04X: the 68K was held by a Z80 read", addr)
		}
	}
}

func TestSerialize_FIFO(t *testing.T) {
	e := createTestEmulator()
	e.RunFrame()
	// Four different times, with the oldest entry not at the start.
	for i := range e.vdp.fifo {
		e.vdp.fifo[i] = e.systemCycles + 100*uint64((i+fifoSize-1)%fifoSize+1)
	}
	e.vdp.fifoNext = 1
	want := e.systemCycles
	state := mustSerialize(t, e)

	e2 := createTestEmulator()
	if err := e2.Deserialize(state); err != nil {
		t.Fatal(err)
	}
	if got := e2.vdp.fifoWait(want); got != 100 {
		t.Errorf("wait after a load = %d, want 100", got)
	}
	if got := e2.vdp.fifoLast(); got != want+400 {
		t.Errorf("last word done at %d after a load, want %d", got, want+400)
	}
}
