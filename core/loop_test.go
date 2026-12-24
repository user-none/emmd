// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"encoding/binary"
	"reflect"
	"testing"
)

// --- Test machine setup ---

// 68K test program words.
const (
	op68kBraSelf = 0x60FE // bra.s *
	op68kRTE     = 0x4E73 // rte
)

// m68kMoveW returns move.w #val,(addr).l.
func m68kMoveW(val uint16, addr uint32) []uint16 {
	return []uint16{0x33FC, val, uint16(addr >> 16), uint16(addr)}
}

// m68kMoveL returns move.l #val,(addr).l.
func m68kMoveL(val uint32, addr uint32) []uint16 {
	return []uint16{0x23FC, uint16(val >> 16), uint16(val), uint16(addr >> 16), uint16(addr)}
}

// m68kTstW returns tst.w (addr).l.
func m68kTstW(addr uint32) []uint16 {
	return []uint16{0x4A79, uint16(addr >> 16), uint16(addr)}
}

// m68kSR2000 is move #$2000,SR (interrupts enabled).
var m68kSR2000 = []uint16{0x46FC, 0x2000}

func words(parts ...[]uint16) []uint16 {
	var out []uint16
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// loopTestROM builds an NTSC ROM: the main program at $200, the V-int
// (level 6) handler at $300 and the H-int (level 4) handler at $400. A nil
// handler is a plain rte.
func loopTestROM(main, vint, hint []uint16) []byte {
	rom := make([]byte, 0x2000)
	binary.BigEndian.PutUint32(rom[0:], 0x00FF0000)
	binary.BigEndian.PutUint32(rom[4:], 0x00000200)
	binary.BigEndian.PutUint32(rom[0x70:], 0x00000400)
	binary.BigEndian.PutUint32(rom[0x78:], 0x00000300)
	copy(rom[0x180:], "GM T-12345 -00")
	put := func(at int, prog []uint16) {
		if prog == nil {
			prog = []uint16{op68kRTE}
		}
		for i, w := range prog {
			binary.BigEndian.PutUint16(rom[at+i*2:], w)
		}
	}
	put(0x200, main)
	put(0x300, vint)
	put(0x400, hint)
	return rom
}

func newLoopTestEmulator(t *testing.T, rom []byte) *Emulator {
	t.Helper()
	e := NewEmulator()
	e.SetRom(rom)
	e.Start()
	return &e
}

// recordAccessTimes makes the bus record the time of every access that
// asks for one (VDP, I/O, $A11100), and returns the recording.
func recordAccessTimes(e *Emulator) *[]uint64 {
	var times []uint64
	e.bus.clock = func() uint64 {
		t := e.accessTime()
		times = append(times, t)
		return t
	}
	return &times
}

// nextLineWidth returns the line width the next RunFrame uses.
func nextLineWidth(e *Emulator) uint64 {
	d := e.lineDisp
	return uint64(d.Next())
}

// startZ80 copies prog into Z80 RAM at 0 and releases the Z80 from reset.
func startZ80(e *Emulator, prog map[uint16][]byte) {
	for at, code := range prog {
		copy(e.bus.z80RAM[at:], code)
	}
	e.z80.Reset()
	e.bus.z80Reset = true
	e.z80Pos = max(e.z80Pos, e.systemCycles)
}

// beginZ80Step puts the emulator inside a Z80 step at time pos, as
// runZ80To does, so accesses are timed from the Z80.
func beginZ80Step(e *Emulator, pos uint64) {
	e.z80Pos = pos
	e.z80StepStart = e.z80.Cycles()
	e.z80Executing = true
}

// --- Timebase ---

func TestLoop_SystemCyclesPerSecond(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	for f := 0; f < NTSCTiming.FPS; f++ {
		e.RunFrame()
	}
	hz := uint64(NTSCTiming.SystemClockHz)
	if e.systemCycles > hz || hz-e.systemCycles >= uint64(NTSCTiming.Scanlines) {
		t.Errorf("after one second systemCycles = %d, want %d to %d", e.systemCycles, hz-uint64(NTSCTiming.Scanlines)+1, hz)
	}
	if e.m68kPos < e.systemCycles {
		t.Errorf("m68kPos %d behind systemCycles %d", e.m68kPos, e.systemCycles)
	}
	if e.z80Pos < e.systemCycles {
		t.Errorf("z80Pos %d behind systemCycles %d", e.z80Pos, e.systemCycles)
	}
}

func TestLoop_AudioPerFrame(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	for f := 0; f < 120; f++ {
		e.RunFrame()
		n := len(e.GetAudioSamples()) / 2
		if n < 799 || n > 801 {
			t.Fatalf("frame %d: %d samples, want 799 to 801", f, n)
		}
		if _, psgCount := e.psg.GetChannelBuffers(); psgCount != n || len(e.ymBuf) != 2*n {
			t.Fatalf("frame %d: PSG %d, YM2612 %d pairs, output %d: want equal", f, psgCount, len(e.ymBuf)/2, n)
		}
	}
}

func TestLoop_AccessTime(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	e.systemCycles = 5000

	// Between steps: the loop time.
	if got := e.accessTime(); got != 5000 {
		t.Errorf("between steps: %d, want 5000", got)
	}

	// Inside a 68K step: position plus the cycles charged so far.
	e.m68kPos = 6000
	e.m68kStepStart = e.m68k.Cycles()
	e.m68kExecuting = true
	e.m68k.AddCycles(5)
	if got, want := e.accessTime(), uint64(6000+5*systemCyclesPerM68KCycle); got != want {
		t.Errorf("68K mid-step: %d, want %d", got, want)
	}

	// Inside a Z80 step, also while the 68K is inside its own (catch-up).
	beginZ80Step(e, 7000)
	e.z80.AddCycles(3)
	if got, want := e.accessTime(), uint64(7000+3*systemCyclesPerZ80Cycle); got != want {
		t.Errorf("Z80 mid-step: %d, want %d", got, want)
	}
}

// --- Events ---

// handlerEntries returns the recorded access times at or after from: the
// handlers' tst.w accesses, the main loop makes none.
func handlerEntries(times []uint64, from uint64) []uint64 {
	var out []uint64
	for _, t := range times {
		if t >= from {
			out = append(out, t)
		}
	}
	return out
}

// interruptLatency bounds the time from an interrupt event to the
// handler's first access: the rest of a bra.s, the exception and the
// tst.w fetch.
const interruptLatency = 1000

func TestLoop_VIntAtVIntPoint(t *testing.T) {
	main := words(m68kMoveW(0x8164, 0xC00004), m68kSR2000, []uint16{op68kBraSelf})
	vint := words(m68kTstW(0xC00004), []uint16{op68kRTE})
	e := newLoopTestEmulator(t, loopTestROM(main, vint, nil))
	e.RunFrame()

	times := recordAccessTimes(e)
	frameStart := e.systemCycles
	width := nextLineWidth(e)
	e.RunFrame()

	entries := handlerEntries(*times, frameStart)
	if len(entries) != 1 {
		t.Fatalf("V-int handler entries in a frame: %d, want 1", len(entries))
	}
	vIntAt := frameStart + 224*width + displayEndSystemCycles + vIntDelaySystemCycles(NTSCTiming.SystemClockHz)
	if entries[0] < vIntAt || entries[0] >= vIntAt+interruptLatency {
		t.Errorf("V-int handler at %d, want %d to %d", entries[0], vIntAt, vIntAt+interruptLatency)
	}
}

func TestLoop_VIntPointClampedToLineEnd(t *testing.T) {
	// A V-int point past the line end is raised at the line end rather
	// than skipped.
	main := words(m68kMoveW(0x8164, 0xC00004), m68kSR2000, []uint16{op68kBraSelf})
	vint := words(m68kTstW(0xC00004), []uint16{op68kRTE})
	e := newLoopTestEmulator(t, loopTestROM(main, vint, nil))
	e.RunFrame()

	e.vIntDelay = 5000
	times := recordAccessTimes(e)
	frameStart := e.systemCycles
	width := nextLineWidth(e)
	e.RunFrame()

	entries := handlerEntries(*times, frameStart)
	if len(entries) != 1 {
		t.Fatalf("V-int handler entries in a frame: %d, want 1", len(entries))
	}
	lineEnd := frameStart + 225*width
	if entries[0] < lineEnd || entries[0] >= lineEnd+interruptLatency {
		t.Errorf("V-int handler at %d, want %d to %d (the line end)", entries[0], lineEnd, lineEnd+interruptLatency)
	}
}

func TestLoop_NoVIntWhenDisabled(t *testing.T) {
	main := words(m68kMoveW(0x8144, 0xC00004), m68kSR2000, []uint16{op68kBraSelf})
	vint := words(m68kTstW(0xC00004), []uint16{op68kRTE})
	e := newLoopTestEmulator(t, loopTestROM(main, vint, nil))
	e.RunFrame()

	times := recordAccessTimes(e)
	frameStart := e.systemCycles
	e.RunFrame()
	if entries := handlerEntries(*times, frameStart); len(entries) != 0 {
		t.Errorf("V-int handler entries with IE0 clear: %d, want 0", len(entries))
	}
}

func TestLoop_HIntAtDisplayEnd(t *testing.T) {
	main := words(
		m68kMoveW(0x8A00, 0xC00004), // H-int every line
		m68kMoveW(0x8014, 0xC00004), // IE1
		m68kMoveW(0x8144, 0xC00004), // display on, IE0 clear
		m68kSR2000,
		[]uint16{op68kBraSelf},
	)
	hint := words(m68kTstW(0xC00004), []uint16{op68kRTE})
	e := newLoopTestEmulator(t, loopTestROM(main, nil, hint))
	e.RunFrame()

	times := recordAccessTimes(e)
	frameStart := e.systemCycles
	width := nextLineWidth(e)
	e.RunFrame()

	entries := handlerEntries(*times, frameStart)
	if len(entries) != 225 { // Lines 0-224
		t.Fatalf("H-int handler entries in a frame: %d, want 225", len(entries))
	}
	for line, at := range entries {
		hIntAt := frameStart + uint64(line)*width + displayEndSystemCycles
		if at < hIntAt || at >= hIntAt+interruptLatency {
			t.Fatalf("line %d: H-int handler at %d, want %d to %d", line, at, hIntAt, hIntAt+interruptLatency)
		}
	}
}

// TestLoop_VIntAfterLine224HInt checks that the H-int of line 224 does not
// replace the V-int that follows it.
func TestLoop_VIntAfterLine224HInt(t *testing.T) {
	main := words(
		m68kMoveW(0x8A00, 0xC00004), // H-int every line
		m68kMoveW(0x8014, 0xC00004), // IE1
		m68kMoveW(0x8164, 0xC00004), // display on, IE0
		m68kSR2000,
		[]uint16{op68kBraSelf},
	)
	handler := words(m68kTstW(0xC00004), []uint16{op68kRTE})
	e := newLoopTestEmulator(t, loopTestROM(main, handler, handler))
	e.RunFrame()

	times := recordAccessTimes(e)
	frameStart := e.systemCycles
	width := nextLineWidth(e)
	e.RunFrame()

	entries := handlerEntries(*times, frameStart)
	if len(entries) != 226 {
		t.Fatalf("handler entries in a frame: %d, want 226", len(entries))
	}
	hIntAt := frameStart + 224*width + displayEndSystemCycles
	vIntAt := hIntAt + vIntDelaySystemCycles(NTSCTiming.SystemClockHz)
	for i, want := range []uint64{hIntAt, vIntAt} {
		if at := entries[224+i]; at < want || at >= want+interruptLatency {
			t.Errorf("entry %d at %d, want %d to %d", 224+i, at, want, want+interruptLatency)
		}
	}
}

func TestLoop_RenderAtDisplayEnd(t *testing.T) {
	// The H-int handler (after display end of every active line) sets the
	// backdrop white; the V-int handler sets it black. Line 0 is rendered
	// at its display end, before its H-int, so it stays black; line 1
	// shows the write made after line 0's display end.
	cramColor0 := func(color uint16) []uint16 {
		return words(m68kMoveL(0xC0000000, 0xC00004), m68kMoveW(color, 0xC00000), []uint16{op68kRTE})
	}
	main := words(
		m68kMoveW(0x8104, 0xC00004), // Mega Drive mode, unlocks registers 11-23
		m68kMoveW(0x8A00, 0xC00004),
		m68kMoveW(0x8014, 0xC00004),
		m68kMoveW(0x8C81, 0xC00004),
		m68kMoveW(0x8F02, 0xC00004),
		m68kMoveW(0x8700, 0xC00004),
		m68kMoveW(0x8164, 0xC00004),
		m68kSR2000,
		[]uint16{op68kBraSelf},
	)
	e := newLoopTestEmulator(t, loopTestROM(main, cramColor0(0x0000), cramColor0(0x0EEE)))
	e.RunFrame()
	e.RunFrame()

	fb := e.GetFramebuffer()
	stride := e.GetFramebufferStride()
	pixel := func(line int) [3]byte {
		i := line*stride + 160*4
		return [3]byte{fb[i], fb[i+1], fb[i+2]}
	}
	if p := pixel(0); p != [3]byte{0, 0, 0} {
		t.Errorf("line 0 backdrop = %v, want black (write after display end must not reach it)", p)
	}
	if p := pixel(1); p == [3]byte{0, 0, 0} {
		t.Errorf("line 1 backdrop = %v, want white (the write after line 0's display end)", p)
	}
}

// --- Z80 INT pulse ---

// z80IntCounterProg is a Z80 program in IM 1 whose interrupt handler
// counts at $1000. delay inserts a DJNZ loop of that many iterations
// before the EI; main runs mainCode in a loop after EI.
func z80IntCounterProg(delay byte, di bool) map[uint16][]byte {
	main := []byte{0xED, 0x56, 0xFB} // IM 1; EI
	if di {
		main = append(main, 0xF3) // DI
	}
	main = append(main, 0x18, 0xFE)                             // JR $
	handler := []byte{0x3A, 0x00, 0x10, 0x3C, 0x32, 0x00, 0x10} // LD A,($1000); INC A; LD ($1000),A
	if delay > 0 {
		handler = append(handler, 0x06, delay, 0x10, 0xFE) // LD B,n; DJNZ $
	}
	handler = append(handler, 0xFB, 0xED, 0x4D) // EI; RETI
	return map[uint16][]byte{0: main, 0x38: handler}
}

func runZ80IntFrames(t *testing.T, prog map[uint16][]byte, frames int) byte {
	t.Helper()
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	startZ80(e, prog)
	for f := 0; f < frames; f++ {
		e.RunFrame()
		if e.z80IntEnd != 0 {
			t.Fatalf("frame %d: Z80 INT still asserted at the frame end", f)
		}
	}
	return e.bus.z80RAM[0x1000]
}

func TestLoop_Z80IntOncePerFrame(t *testing.T) {
	// A handler longer than the pulse (about 30 x 13 T-states before EI)
	// is interrupted once per frame.
	if got := runZ80IntFrames(t, z80IntCounterProg(30, false), 10); got != 10 {
		t.Errorf("interrupts in 10 frames: %d, want 10", got)
	}
}

func TestLoop_Z80IntRetakenInsidePulse(t *testing.T) {
	// A short handler that re-enables interrupts inside the 228 T-state
	// pulse is interrupted again (genesis_system_reference.md 5.5).
	got := runZ80IntFrames(t, z80IntCounterProg(0, false), 10)
	if got <= 10 {
		t.Errorf("interrupts in 10 frames: %d, want more than one per frame", got)
	}
}

func TestLoop_Z80IntLostUnderDI(t *testing.T) {
	if got := runZ80IntFrames(t, z80IntCounterProg(0, true), 10); got != 0 {
		t.Errorf("interrupts with DI: %d, want 0", got)
	}
}

// --- BUSREQ and reset ---

// z80LongLoop is LD HL,($1000) (16 T-states) in a loop with JR (12).
var z80LongLoop = map[uint16][]byte{0: {0x2A, 0x00, 0x10, 0x18, 0xFB}}

// z80MaxInstrSystemCycles bounds one instruction of z80LongLoop in system cycles.
const z80MaxInstrSystemCycles = 16 * systemCyclesPerZ80Cycle

func busReqTestEmulator(t *testing.T) *Emulator {
	t.Helper()
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	e.systemCycles = 1000
	startZ80(e, z80LongLoop)
	e.z80Pos = 1000
	e.sliceEnd = 1000 + sliceSystemCycles
	return e
}

func TestLoop_BusRequestGrantAtWriteTime(t *testing.T) {
	e := busReqTestEmulator(t)
	e.systemCycles = 1500 // the 68K's write time (between steps the loop time)
	e.bus.Write16(0xA11100, 0x0100)

	if !e.bus.z80BusRequested {
		t.Fatal("bus not requested after the write")
	}
	// The Z80 ran up to the write and finished its instruction.
	if e.z80Pos < 1500 || e.z80Pos >= 1500+z80MaxInstrSystemCycles {
		t.Fatalf("Z80 stopped at %d, want the end of the instruction at 1500 (1500 to %d)", e.z80Pos, 1500+z80MaxInstrSystemCycles)
	}
	// The register reads granted from the time of the write.
	if e.bus.grantTime != 1500 {
		t.Errorf("grantTime = %d, want the write time 1500", e.bus.grantTime)
	}
	if e.bus.Read16(0xA11100)&0x0100 != 0 {
		t.Error("$A11100 reads not granted right after the request")
	}
	e.systemCycles = 1499
	if e.bus.Read16(0xA11100)&0x0100 == 0 {
		t.Error("$A11100 reads granted before the request")
	}

	// Held: the Z80 does not run.
	cycles := e.z80.Cycles()
	e.runZ80To(e.z80Pos + 5000)
	if e.z80.Cycles() != cycles {
		t.Error("Z80 ran while the bus was requested")
	}
}

func TestLoop_BusReleaseAtWriteTime(t *testing.T) {
	e := busReqTestEmulator(t)
	e.bus.Write16(0xA11100, 0x0100)
	e.runZ80To(1200)

	e.systemCycles = 1800
	e.bus.Write16(0xA11100, 0x0000)
	if e.z80Pos != 1800 {
		t.Errorf("Z80 position after release = %d, want the release time 1800", e.z80Pos)
	}
}

func TestLoop_RequestAndReleaseInOneSlice(t *testing.T) {
	e := busReqTestEmulator(t)
	start := e.z80.Cycles()

	e.systemCycles = 1300
	e.bus.Write16(0xA11100, 0x0100)
	ranBefore := e.z80.Cycles() - start
	e.systemCycles = 1700
	e.bus.Write16(0xA11100, 0x0000)
	if e.z80Pos != 1700 {
		t.Fatalf("Z80 position after release = %d, want 1700", e.z80Pos)
	}
	e.runZ80To(e.sliceEnd)

	// The Z80 ran from 1000 to the request at 1300 and from the release
	// at 1700 to the slice end, and not in between.
	ran := (e.z80.Cycles() - start) * systemCyclesPerZ80Cycle
	want := (1300 - 1000) + (e.sliceEnd - 1700)
	if ranBefore == 0 {
		t.Error("Z80 did not run up to the request")
	}
	if ran < want || ran >= want+2*z80MaxInstrSystemCycles {
		t.Errorf("Z80 ran %d system cycles, want about %d (held between request and release)", ran, want)
	}
}

func TestLoop_ResetReleaseAtWriteTime(t *testing.T) {
	e := busReqTestEmulator(t)
	e.bus.Write16(0xA11200, 0x0000) // assert reset
	if e.bus.z80Reset {
		t.Fatal("Z80 still running after reset assert")
	}
	e.runZ80To(1400)
	e.systemCycles = 1600
	e.bus.Write16(0xA11200, 0x0100) // release
	if !e.bus.z80Reset {
		t.Fatal("Z80 not running after reset release")
	}
	if e.z80Pos != 1600 {
		t.Errorf("Z80 position after reset release = %d, want 1600", e.z80Pos)
	}
	if pc := e.z80.Registers().PC; pc != 0 {
		t.Errorf("Z80 PC after reset release = %#x, want 0", pc)
	}
}

func TestLoop_Z80ResetResetsYM2612(t *testing.T) {
	e := busReqTestEmulator(t)
	y := e.ym2612
	write := func(reg, val uint8) {
		y.WritePort(0, reg)
		y.WritePort(1, val)
	}

	// A sounding note, the DAC, both timers and the LFO running
	write(0x22, 0x0F)
	write(0x24, 0xFF)
	write(0x26, 0xFF)
	write(0x27, 0x4F)
	write(0x2A, 0x20)
	write(0x2B, 0x80)
	write(0x50, 0x1F)
	write(0xA4, 0x22)
	write(0xA0, 0x9A)
	write(0xB0, 0x07)
	write(0xB4, 0x00)
	write(0x28, 0xF0)
	for range 100 {
		y.Step()
	}
	samples := y.nativeSampleCount
	if !y.timerAOver || y.ch[0].op[0].egLevel != 0 {
		t.Fatal("setup: the chip is not active before the reset")
	}

	// Asserting the reset puts the chip in its power-on state. Time and the
	// sample already output are kept.
	e.bus.Write16(0xA11200, 0x0000)
	if y.nativeSampleCount != samples {
		t.Errorf("sample count = %d, want %d", y.nativeSampleCount, samples)
	}
	if y.clock == nil {
		t.Fatal("the reset removed the clock")
	}
	got, want := *y, *NewYM2612()
	got.clock = nil
	want.nativeSampleCount, want.lastOut = y.nativeSampleCount, y.lastOut
	if !reflect.DeepEqual(got, want) {
		t.Errorf("state after the reset:\n got %+v\nwant %+v", got, want)
	}

	// Only asserting it resets the chip, not releasing it or writing the
	// same value again
	e.bus.Write16(0xA11200, 0x0100)
	write(0x2B, 0x80)
	e.bus.Write16(0xA11200, 0x0100)
	if !y.dacEnable {
		t.Error("a write without a reset edge reset the YM2612")
	}
	e.bus.Write16(0xA11200, 0x0000)
	if y.dacEnable {
		t.Error("the second reset did not reset the YM2612")
	}
}

func TestLoop_CatchUpLimitedToSliceEnd(t *testing.T) {
	e := busReqTestEmulator(t)
	e.sliceEnd = 1200
	e.systemCycles = 1500 // a 68K write timed past the slice end (overshoot)
	e.bus.Write16(0xA11100, 0x0100)
	if e.z80Pos >= 1200+z80MaxInstrSystemCycles {
		t.Errorf("Z80 caught up to %d, want no further than the slice end 1200 (plus one instruction)", e.z80Pos)
	}
}

// --- 68K DMA stall carry ---

// startTestDMAStall makes the next 68K step look like it started a 68K
// memory to VDP DMA ending at end.
func startTestDMAStall(e *Emulator, end uint64) {
	e.vdp.dmaStallSystemCycles = 1
	e.vdp.dma68KEnd = end
}

func TestLoop_DMAStallResumesAtDMAEnd(t *testing.T) {
	// The 68K resumes at the DMA end, not at the end of its instruction
	// plus the stall: the part of the instruction after the trigger is
	// not counted twice.
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	startTestDMAStall(e, 5000)
	e.run68KTo(100)
	if e.m68kPos != 5000 {
		t.Errorf("m68kPos after a DMA ending at 5000 = %d, want 5000", e.m68kPos)
	}

	// A DMA that ends before the instruction does leaves the position at
	// the instruction end.
	e = newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	startTestDMAStall(e, 1)
	e.run68KTo(1)
	if want := uint64(10 * systemCyclesPerM68KCycle); e.m68kPos != want {
		t.Errorf("m68kPos after a DMA that ended inside the instruction = %d, want the bra.s end %d", e.m68kPos, want)
	}
}

func TestLoop_DMAStallBounded(t *testing.T) {
	// A restored DMA end far in the future does not stop the 68K without
	// limit.
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	startTestDMAStall(e, ^uint64(0))
	e.run68KTo(1)
	if max := uint64(10*systemCyclesPerM68KCycle) + vdpMaxStallSystemCycles; e.m68kPos > max {
		t.Errorf("m68kPos after a huge DMA end = %d, want at most %d", e.m68kPos, max)
	}
}

func TestLoop_DMAStallCarriesPastSliceEnd(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	startTestDMAStall(e, 5000)
	e.run68KTo(100)
	if e.m68kPos < 5000 {
		t.Fatalf("m68kPos after a stall of 5000 system cycles = %d, want at least 5000", e.m68kPos)
	}
	cycles := e.m68k.Cycles()
	e.run68KTo(3415) // the next line: still stalled
	if e.m68k.Cycles() != cycles {
		t.Error("68K ran during the stall carried from the previous slice")
	}
	e.run68KTo(e.m68kPos + 100)
	if e.m68k.Cycles() == cycles {
		t.Error("68K did not run after the stall")
	}
}

// --- Audio ---

func TestLoop_TwoDACWritesInOneLine(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	e.ym2612.WritePort(0, 0x2B)
	e.ym2612.WritePort(1, 0x80) // DAC enable
	e.psg.ResetBuffer()

	dac := func(v uint8, until uint64) {
		e.ym2612.WritePort(0, 0x2A)
		e.ym2612.WritePort(1, v)
		e.advanceAudio(until)
		e.systemCycles = until
	}
	// Two writes 1200 system cycles apart, inside one line of 3415.
	dac(0xFF, 1200)
	dac(0x00, 2400)

	var sawHigh, sawLow bool
	for i := 0; i < len(e.ymBuf); i += 2 {
		sawHigh = sawHigh || e.ymBuf[i] > 1000
		sawLow = sawLow || e.ymBuf[i] < -1000
	}
	if !sawHigh || !sawLow {
		t.Errorf("both DAC writes should be in the output: high %v, low %v", sawHigh, sawLow)
	}
}

// --- Z80 accesses to the VDP and I/O ---

func TestLoop_Z80VDPStatusAtZ80Time(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	e.vdp.BeginScanline(0, 3415)

	beginZ80Step(e, 100)
	if e.z80Mem.Read(0x7F05)&0x04 != 0 {
		t.Error("Z80 status read early in the line: HB set, want clear")
	}
	early := e.z80Mem.Read(0x7F09)
	beginZ80Step(e, 3300)
	if e.z80Mem.Read(0x7F05)&0x04 == 0 {
		t.Error("Z80 status read late in the line: HB clear, want set")
	}
	if late := e.z80Mem.Read(0x7F09); late <= early {
		t.Errorf("Z80 H counter late (%#x) not past early (%#x)", late, early)
	}
}

func TestLoop_Z80BankWindowUsesZ80Time(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	e.vdp.BeginScanline(0, 3415)
	e.z80Mem.bankRegister = 0xC00000 >> 15

	// The 68K's counter is far into the line; the Z80 is early in it.
	e.m68k.AddCycles(480)
	beginZ80Step(e, 100)
	if e.z80Mem.Read(0x8005)&0x04 != 0 {
		t.Error("Z80 status read through the bank window: HB set, want clear at the Z80's time")
	}
	if h := e.z80Mem.Read(0x8009); h >= 0x80 {
		t.Errorf("Z80 H counter through the bank window = %#x, want early in the line", h)
	}

	// An I/O write through the window records the Z80's time.
	e.io.InputP1.SixButton = true
	e.io.p1Ctrl = 0x40
	e.z80Mem.bankRegister = 0xA10000 >> 15
	beginZ80Step(e, 2000)
	e.z80Mem.Write(0x8003, 0x00)
	if want := e.accessTime(); e.io.p1LastCycle != want {
		t.Errorf("TH write through the bank window at %d, want the Z80's time %d", e.io.p1LastCycle, want)
	}
}

// --- Z80 bank window wait states ---

func TestLoop_BankWindowWaitStates(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	e.z80Mem.bankRegister = 0
	beginZ80Step(e, 1000)
	e.m68kPos = 2000
	cycles := e.z80.Cycles()

	for i := 0; i < 5; i++ {
		e.z80Mem.Read(0x8000)
		e.z80Mem.Write(0x8000, 0)
	}
	if got := e.z80.Cycles() - cycles; got != 33 {
		t.Errorf("Z80 wait states for 10 accesses = %d T-states, want 33", got)
	}
	if got := e.m68kPos - 2000; got != 110*systemCyclesPerM68KCycle {
		t.Errorf("68K delay for 10 accesses = %d system cycles, want %d", got, 110*systemCyclesPerM68KCycle)
	}

	// Z80 RAM accesses are not charged.
	cycles = e.z80.Cycles()
	e.z80Mem.Read(0x0000)
	e.z80Mem.Write(0x0000, 0)
	if got := e.z80.Cycles() - cycles; got != 0 {
		t.Errorf("Z80 RAM access charged %d T-states, want 0", got)
	}
}

func TestLoop_BankWindowWaitsForDMA(t *testing.T) {
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	e.z80Mem.bankRegister = 0
	beginZ80Step(e, 1000)
	e.vdp.dma68KEnd = 2500 // 68K memory DMA until 2500

	cycles := e.z80.Cycles()
	e.z80Mem.Read(0x0000) // own RAM: not delayed
	if e.z80.Cycles() != cycles {
		t.Error("Z80 RAM access delayed by the DMA")
	}
	e.z80Mem.Read(0x8000)
	got := e.z80.Cycles() - cycles
	wait := uint64((2500 - 1000 + systemCyclesPerZ80Cycle - 1) / systemCyclesPerZ80Cycle)
	if got != wait+3 {
		t.Errorf("bank access during DMA charged %d T-states, want %d (DMA) + 3", got, wait)
	}
}

func TestLoop_BankWindowDMAWaitBounded(t *testing.T) {
	// A restored DMA end far in the future does not stall the Z80 without
	// limit.
	e := newLoopTestEmulator(t, loopTestROM([]uint16{op68kBraSelf}, nil, nil))
	e.z80Mem.bankRegister = 0
	beginZ80Step(e, 1000)
	e.vdp.dma68KEnd = ^uint64(0)

	cycles := e.z80.Cycles()
	e.z80Mem.Read(0x8000)
	maxWait := uint64((vdpMaxStallSystemCycles+systemCyclesPerZ80Cycle-1)/systemCyclesPerZ80Cycle) + 4
	if got := e.z80.Cycles() - cycles; got > maxWait {
		t.Errorf("bank access with a huge DMA end charged %d T-states, want at most %d", got, maxWait)
	}
}

// --- TAS ---

func TestLoop_Z80BankWriteDuringTAS(t *testing.T) {
	// tas $FF0000 leaves IR holding a memory TAS.
	main := []uint16{0x4AF9, 0x00FF, 0x0000, op68kBraSelf}
	e := newLoopTestEmulator(t, loopTestROM(main, nil, nil))
	e.bus.ram[0] = 0x12
	e.m68k.Step()
	if ir := e.m68k.IR(); ir&0xFFC0 != 0x4AC0 {
		t.Fatalf("IR = %#04x, want a TAS", ir)
	}
	if e.bus.ram[0] != 0x12 {
		t.Errorf("68K TAS write-back reached RAM: %#02x, want 0x12", e.bus.ram[0])
	}

	e.z80Mem.bankRegister = 0xFF0000 >> 15
	beginZ80Step(e, 0)
	e.z80Mem.Write(0x8001, 0x5A)
	if e.bus.ram[1] != 0x5A {
		t.Errorf("Z80 bank write during a 68K TAS = %#02x, want 0x5A", e.bus.ram[1])
	}
}
