// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"github.com/user-none/eblitui/coreif"
	"github.com/user-none/go-chip-m68k"
	"github.com/user-none/go-chip-sn76489"
	"github.com/user-none/go-chip-z80"
)

// Emulator contains fields shared by all platform implementations
type Emulator struct {
	m68k   *m68k.CPU
	z80    *z80.CPU
	z80Mem *Z80Memory
	bus    *GenesisBus
	vdp    *VDP
	psg    *sn76489.SN76489
	ym2612 *YM2612
	io     *IO

	// lineDisp gives the scanline width in system cycles, once per frame.
	// The system clock is divided over (fps * scanlines) lines with the
	// remainder carried, so every line of a frame has the same width and
	// the total follows the system clock without drift (see
	// cycleDispenser).
	lineDisp cycleDispenser

	// Video standard timing
	videoStd  VideoStandard
	timing    VideoTiming
	scanlines int

	// Pre-allocated audio buffer for external consumption
	audioBuffer []int16

	// romModified is set when WriteROM changes the ROM before Start, which
	// then fixes the header checksum
	romModified bool

	// Low-pass filter state (Model 1 RC filter, persists across frames)
	filterPrevL float64
	filterPrevR float64

	// gameID is the cartridge serial from the ROM header, stored in save
	// state headers. Empty when the ROM has none.
	gameID string

	// stateBuf is reused by Serialize to assemble the state body.
	stateBuf []byte

	// System clock timebase, in system cycles since power on.
	// systemCycles is the loop time: every component has been advanced to
	// it. m68kPos and z80Pos are the times each CPU has run to; an
	// instruction or stall that passes the end of a slice leaves the
	// position past it, and the CPU waits until the loop time catches up.
	systemCycles uint64
	m68kPos      uint64
	z80Pos       uint64

	// sliceEnd is the end of the slice being run. A Z80 catch-up started
	// by a 68K write does not go past it.
	sliceEnd uint64

	// The chip cycle counters at the start of the step in progress, and
	// whether a step is running. They give the time of a bus access
	// (accessTime).
	m68kStepStart uint64
	z80StepStart  uint64
	m68kExecuting bool
	z80Executing  bool

	// z80IntEnd is the time the Z80 INT pulse ends, 0 while INT is not
	// asserted.
	z80IntEnd uint64

	// vIntDelay is the time from the H-int point to the V-int on the first
	// V-blank line, in system cycles.
	vIntDelay uint64

	// bankWaitAccum carries the tenths of a Z80 clock of the bank window
	// wait states between accesses.
	bankWaitAccum int

	// ymBuf holds the YM2612 output (stereo pairs) for each PSG sample of
	// the frame; psgPaired is the number of PSG samples paired so far.
	ymBuf     []int16
	psgPaired int
}

// NewEmulator creates an empty emulator. Cartridge content is provided
// afterwards via SetRom before Start; the video standard is then
// auto-detected from the ROM header.
func NewEmulator() Emulator {
	return Emulator{}
}

// SetRom provides cartridge ROM data and builds the shared emulator
// components from it. Must be called after NewEmulator and before
// Start; the video standard and console region are auto-detected from
// the ROM header.
func (e *Emulator) SetRom(rom []byte) {
	videoStd := DetectVideoStandard(rom)
	consoleRegion := DetectConsoleRegion(rom)
	vdp := NewVDP(videoStd == VideoPAL)
	timing := GetVideoTiming(videoStd)

	ym2612 := NewYM2612()
	psg := sn76489.New(timing.PSGClockHz(), sampleRate, psgBufferSize, sn76489.Sega)
	psg.SetGain(psgGain)
	io := NewIO(vdp, psg, ym2612, consoleRegion)

	bus := NewGenesisBus(rom, vdp, io, psg, ym2612)
	vdp.SetBus(bus)

	cpu := m68k.New(bus)
	bus.SetCPU(cpu)

	z80Mem := NewZ80Memory(bus)
	z80CPU := z80.New(z80Mem)

	e.m68k = cpu
	e.z80 = z80CPU
	e.z80Mem = z80Mem
	e.bus = bus
	e.vdp = vdp
	e.psg = psg
	e.ym2612 = ym2612
	e.io = io
	e.lineDisp = newCycleDispenser(timing.SystemClockHz, timing.FPS, timing.Scanlines)
	e.videoStd = videoStd
	e.timing = timing
	e.vIntDelay = vIntDelaySystemCycles(timing.SystemClockHz)
	e.systemCycles, e.m68kPos, e.z80Pos = 0, 0, 0

	bus.clock = e.accessTime
	bus.hold = e.holdAccess
	bus.z80Ctl = e
	z80Mem.bankAccess = e.z80BankAccess
	ym2612.SetClock(e.accessTime)

	e.scanlines = timing.Scanlines
	e.audioBuffer = make([]int16, 0, 2048)
	e.ymBuf = make([]int16, 0, 2*psgBufferSize)
	e.gameID, _ = ProductNumber(rom)
	e.romModified = false
}

// SetDisc is a no-op; the Mega Drive is cartridge-based.
func (e *Emulator) SetDisc(disc coreif.DiscReader) {}

// RunFrame executes one frame of emulation. The frame is walked a
// scanline at a time; each line is cut into slices of at most
// sliceSystemCycles, ending early at the line's timing events. In every
// slice the 68K runs to the slice end, then the Z80, then the audio chips.
func (e *Emulator) RunFrame() {
	e.audioBuffer = e.audioBuffer[:0]
	e.psg.ResetBuffer()
	e.ymBuf = e.ymBuf[:0]
	e.psgPaired = 0

	lineWidth := uint64(e.lineDisp.Next())
	activeHeight := e.vdp.ActiveHeight()

	for i := 0; i < e.scanlines; i++ {
		lineStart := e.systemCycles
		lineEnd := lineStart + lineWidth

		// Line start. The interrupts are raised later in the line: H-int
		// at the end of the display area, where V-blank also starts on its
		// first line, and V-int vIntDelay after that
		// (vdp_reference.md section 16).
		vInt := e.vdp.StartScanline(i)
		e.vdp.BeginScanline(lineStart, int(lineWidth))

		// The Z80 INT is tied to the VDP V-blank output, independent of
		// the VDP V-int enable. It is a pulse from the start of the first
		// V-blank line, not held until acknowledged
		// (genesis_system_reference.md section 5.5).
		if i == activeHeight {
			e.z80.INT(true, 0xFF)
			e.z80IntEnd = lineStart + z80IntPulseSystemCycles
		}

		// Both points are inside the line for both regions; the bound
		// keeps the V-int from being skipped if that ever changes.
		displayEnd := lineStart + displayEndSystemCycles
		vIntAt := min(displayEnd+e.vIntDelay, lineEnd)

		for e.systemCycles < lineEnd {
			end := min(e.systemCycles+sliceSystemCycles, lineEnd)
			if e.systemCycles < displayEnd {
				end = min(end, displayEnd)
			}
			if vInt && e.systemCycles < vIntAt {
				end = min(end, vIntAt)
			}
			if e.z80IntEnd > e.systemCycles {
				end = min(end, e.z80IntEnd)
			}

			e.sliceEnd = end
			e.run68KTo(end)
			e.runZ80To(end)
			e.advanceAudio(end)
			e.systemCycles = end

			if end == displayEnd {
				if i < activeHeight {
					e.vdp.RenderScanline(i)
				}
				e.vdp.EndDisplay()
			}
			if vInt && end == vIntAt {
				e.vdp.RaiseVInt()
			}
			if end == e.z80IntEnd {
				e.z80.INT(false, 0xFF)
				e.z80IntEnd = 0
			}
		}
	}

	e.mixAudio()
}

// accessTime returns the time of the current bus access in system cycles:
// the position of the CPU whose step is running plus the cycles it has
// charged so far in the step, or the loop time between steps.
func (e *Emulator) accessTime() uint64 {
	if e.z80Executing {
		return e.z80Pos + (e.z80.Cycles()-e.z80StepStart)*systemCyclesPerZ80Cycle
	}
	if e.m68kExecuting {
		return e.m68kPos + (e.m68k.Cycles()-e.m68kStepStart)*systemCyclesPerM68KCycle
	}
	return e.systemCycles
}

// run68KTo runs the 68000 until its position reaches t. The VDP interrupt
// level is driven onto the 68K before every instruction, so register
// writes and acknowledges take effect at once. A 68K memory to VDP DMA
// started by the instruction stops the 68K until the DMA ends; a halted
// 68K (double bus fault) only follows time.
func (e *Emulator) run68KTo(t uint64) {
	for e.m68kPos < t {
		e.m68k.SetIPL(e.vdp.IPL(), nil)
		e.m68kStepStart = e.m68k.Cycles()
		e.m68kExecuting = true
		cost := e.m68k.Step()
		e.m68kExecuting = false
		if cost == 0 {
			e.m68kPos = t
			return
		}
		e.m68kPos += uint64(cost) * systemCyclesPerM68KCycle
		// The stall runs from the DMA trigger, inside the instruction, to
		// the DMA end; the rest of the instruction is already in the cost.
		// The bound keeps a restored end time from stopping the 68K
		// without limit.
		if e.vdp.DMAStallSystemCycles() > 0 {
			if end := e.vdp.DMA68KEnd(); end > e.m68kPos {
				e.m68kPos = min(end, e.m68kPos+vdpMaxStallSystemCycles)
			}
		}
	}
}

// runZ80To runs the Z80 until its position reaches t. While the Z80 is
// held in reset or the 68K has the bus it does not execute and its
// position follows time.
func (e *Emulator) runZ80To(t uint64) {
	for e.z80Pos < t {
		if !e.bus.z80Reset || e.bus.z80BusRequested {
			e.z80Pos = t
			return
		}
		e.z80StepStart = e.z80.Cycles()
		e.z80Executing = true
		e.z80.Step()
		e.z80Executing = false
		e.z80Pos += (e.z80.Cycles() - e.z80StepStart) * systemCyclesPerZ80Cycle
	}
}

// holdAccess makes the CPU whose step is running wait for a time in system
// cycles, rounded up to its clock. The wait is part of the step's cost.
func (e *Emulator) holdAccess(cycles uint64) {
	if e.z80Executing {
		e.z80.AddCycles((cycles + systemCyclesPerZ80Cycle - 1) / systemCyclesPerZ80Cycle)
		return
	}
	e.m68k.AddCycles((cycles + systemCyclesPerM68KCycle - 1) / systemCyclesPerM68KCycle)
}

// catchUpZ80 runs the Z80 up to the time of a 68K access, but not past the
// end of the slice, so a write to the bus request or reset register takes
// effect in time order with the Z80. A write made by the Z80 itself needs
// no catch-up.
func (e *Emulator) catchUpZ80(t uint64) {
	if !e.z80Executing {
		e.runZ80To(min(t, e.sliceEnd))
	}
}

// setBusRequest applies a write to the bus request register ($A11100). On
// a request the Z80 runs up to the time of the write and finishes the
// instruction in progress, then stops. The register reads granted from the
// time of the write: hardware gives up the bus within one Z80 machine
// cycle (genesis_system_reference.md section 4.1), and games read the
// grant once, a few 68K cycles after the request, so a grant at the end of
// the Z80 instruction comes too late for them. On a release the Z80
// continues from the time of the write.
func (e *Emulator) setBusRequest(req bool) {
	t := e.accessTime()
	e.catchUpZ80(t)
	switch {
	case req && !e.bus.z80BusRequested:
		e.bus.grantTime = t
	case !req && e.bus.z80BusRequested:
		e.z80Pos = max(e.z80Pos, t)
	}
	e.bus.z80BusRequested = req
}

// setZ80Run applies a write to the reset register ($A11200). Releasing the
// reset resets the Z80, which starts from $0000 at the time of the write.
// The YM2612 is on the same reset line and is reset when it is asserted
// (genesis_system_reference.md section 4.2).
func (e *Emulator) setZ80Run(run bool) {
	t := e.accessTime()
	e.catchUpZ80(t)
	switch {
	case run && !e.bus.z80Reset:
		e.z80.Reset()
		e.z80Pos = max(e.z80Pos, t)
	case !run && e.bus.z80Reset:
		e.ym2612.Reset()
	}
	e.bus.z80Reset = run
}

// z80BankAccess charges a Z80 access to the 68K bus through the bank
// window. During a 68K memory to VDP DMA the 68K bus is busy and the Z80
// waits for the DMA to end (Genesis Software Manual, DMA). Every access
// then delays the Z80 by 3.3 Z80 clocks and the 68K by 11 68K clocks on
// average (genesis_system_reference.md section 3.3).
func (e *Emulator) z80BankAccess() {
	if !e.z80Executing {
		return
	}
	if t, end := e.accessTime(), e.vdp.DMA68KEnd(); t < end {
		// A DMA lasts far less than vdpMaxStallSystemCycles; the bound keeps a
		// restored end time from stalling the Z80 without limit.
		wait := min(end-t, vdpMaxStallSystemCycles)
		e.z80.AddCycles((wait + systemCyclesPerZ80Cycle - 1) / systemCyclesPerZ80Cycle)
	}
	e.bankWaitAccum += z80BankWaitTenths
	n := e.bankWaitAccum / 10
	e.bankWaitAccum -= n * 10
	e.z80.AddCycles(uint64(n))
	e.m68kPos += m68kBankStallSystemCycles
}

// advanceAudio advances the YM2612 and the PSG from the loop time to t.
// The YM2612 produces a native sample every systemCyclesPerYMSample from
// time 0; the PSG is given its input clocks (every systemCyclesPerZ80Cycle
// from time 0) up to each native sample time. Each PSG output sample is
// paired with the YM2612's output at that time.
func (e *Emulator) advanceAudio(t uint64) {
	from := e.systemCycles
	for from < t {
		next := (from/systemCyclesPerYMSample + 1) * systemCyclesPerYMSample
		end := min(next, t)
		e.runPSG(from, end)
		from = end
		if end == next {
			e.ym2612.Step()
		}
	}
}

// runPSG runs the PSG for its input clocks in (from, to] and pairs every
// sample it produces with the current YM2612 output.
func (e *Emulator) runPSG(from, to uint64) {
	if n := to/systemCyclesPerZ80Cycle - from/systemCyclesPerZ80Cycle; n > 0 {
		e.psg.Run(int(n))
	}
	_, count := e.psg.GetChannelBuffers()
	if count > e.psgPaired {
		l, r := e.ym2612.Output()
		for ; e.psgPaired < count; e.psgPaired++ {
			e.ymBuf = append(e.ymBuf, l, r)
		}
	}
}

// SetInput unpacks a button bitmask and sets controller state for the given player.
func (e *Emulator) SetInput(player int, buttons uint32) {
	up := buttons&(1<<coreif.ButtonUp) != 0
	down := buttons&(1<<coreif.ButtonDown) != 0
	left := buttons&(1<<coreif.ButtonLeft) != 0
	right := buttons&(1<<coreif.ButtonRight) != 0
	btnA := buttons&(1<<4) != 0
	btnB := buttons&(1<<5) != 0
	btnC := buttons&(1<<6) != 0
	start := buttons&(1<<7) != 0
	btnX := buttons&(1<<8) != 0
	btnY := buttons&(1<<9) != 0
	btnZ := buttons&(1<<10) != 0
	btnMode := buttons&(1<<11) != 0

	switch player {
	case 0:
		e.io.InputP1.Set(up, down, left, right, btnA, btnB, btnC, start, btnX, btnY, btnZ, btnMode)
	case 1:
		e.io.InputP2.Set(up, down, left, right, btnA, btnB, btnC, start, btnX, btnY, btnZ, btnMode)
	}
}

// SetSixButton enables or disables 6-button controllers on both ports.
// When disabled, controllers behave as 3-button pads and games
// will not detect 6-button support.
func (e *Emulator) SetSixButton(enabled bool) {
	e.io.InputP1.SixButton = enabled
	e.io.InputP2.SixButton = enabled
}

// GetFramebuffer returns raw RGBA pixel data for current frame.
func (e *Emulator) GetFramebuffer() []byte {
	return e.vdp.GetFramebuffer()
}

// GetFramebufferStride returns the stride (bytes per row) of the current frame.
func (e *Emulator) GetFramebufferStride() int {
	return e.vdp.GetStride()
}

// PixelAspectRatio returns the pixel aspect ratio of the current frame, which
// depends on its width and on interlace mode 2.
func (e *Emulator) PixelAspectRatio() float64 {
	return e.vdp.PixelAspectRatio()
}

// GetActiveHeight returns the height of the current frame.
// Returns doubled height for interlace mode 2.
func (e *Emulator) GetActiveHeight() int {
	return e.vdp.RenderHeight()
}

// GetTiming returns FPS and scanline count for the current video standard.
func (e *Emulator) GetTiming() coreif.Timing {
	return coreif.Timing{
		FPS:       e.timing.FPS,
		Scanlines: e.timing.Scanlines,
	}
}

// HasSRAM returns true if the cartridge has save memory: battery-backed
// SRAM declared in its header, or a serial EEPROM.
func (e *Emulator) HasSRAM() bool {
	return e.bus.HasSRAM()
}

// GetSRAM returns a copy of the current save memory contents (SRAM or
// EEPROM).
func (e *Emulator) GetSRAM() []byte {
	return e.bus.GetSRAM()
}

// SetSRAM loads save memory contents (SRAM or EEPROM) from a save file.
func (e *Emulator) SetSRAM(data []byte) {
	e.bus.SetSRAM(data)
}

// Close releases any resources held by the emulator.
func (e *Emulator) Close() {}

// Start finalizes emulator state after all options are applied. When the
// ROM was changed between SetRom and Start, its header checksum is fixed so
// games that check it at boot run. The 68000 is then reset again so it
// reads the reset vectors after the ROM writes.
func (e *Emulator) Start() {
	if e.bus != nil && e.romModified {
		fixChecksum(e.bus.rom)
	}
	if e.m68k != nil {
		e.m68k.Reset()
	}
}

// Reset presses the console's reset button. It is called between frames,
// after Start. The 68000 and the cartridge are reset; the VDP with the PSG
// and the I/O chip are not, and all memory keeps its contents
// (genesis_system_reference.md section 11.1). Games tell a reset from
// power-on by the I/O registers and by what they left in work RAM.
//
// Simplification: what the button does to the Z80 side is not documented.
// It is put in its power-on state: the Z80 and the YM2612 held in reset.
//
// It reports whether the console accepted the press. Software cannot
// disable the button on this console, so it is always true.
func (e *Emulator) Reset() bool {
	e.setZ80Run(false)
	e.setBusRequest(false)
	e.z80Mem.bankRegister = 0
	e.bus.resetCartridge()
	e.m68k.Reset()
	return true
}

// SetOption applies a core option change identified by key.
func (e *Emulator) SetOption(key string, value string) {
	switch key {
	case "six_button":
		e.SetSixButton(value == "true")
	}
}

// SetBIOS is a no-op; the Mega Drive does not use an external BIOS.
func (e *Emulator) SetBIOS(key string, data []byte) error { return nil }
