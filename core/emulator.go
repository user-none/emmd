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

	// Per-scanline cycle dispensers. These distribute the exact clock rate
	// across scanlines using a Bresenham-style accumulator so that the sum
	// over (fps * scanlines) calls equals exactly clockHz with zero drift.
	m68kDisp cycleDispenser
	z80Disp  cycleDispenser

	// Video standard timing
	videoStd  VideoStandard
	timing    VideoTiming
	scanlines int

	// Z80 V-blank interrupt pending delivery. Set at V-blank start,
	// cleared when the Z80 acknowledges the interrupt (IFF1 transitions
	// true->false). This keeps INT asserted until the Z80 is ready to
	// take it, regardless of bus-hold or DI state, while preventing
	// double-firing after the handler re-enables interrupts.
	z80IntPending bool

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

	// lineStartCycle is the 68K cycle count at the start of the current
	// scanline, and z80LineCycles the Z80 cycles run in it. They give the
	// time of Z80 accesses in 68K cycles.
	lineStartCycle uint64
	z80LineCycles  int
	z80Active      bool

	// z80Deficit is the T-states of a Z80 instruction that ran past the
	// end of its scanline's budget, charged against the next budget.
	z80Deficit int

	// vIntDelayCycles is the 68K cycles from the line 224 H-int point to
	// the V-int (14.7 us, vdp_reference.md section 16).
	vIntDelayCycles int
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

	ym2612 := NewYM2612(timing.M68KClockHz, sampleRate)
	psg := sn76489.New(timing.Z80ClockHz, sampleRate, psgBufferSize, sn76489.Sega)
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
	e.m68kDisp = newCycleDispenser(timing.M68KClockHz, timing.FPS, timing.Scanlines)
	e.z80Disp = newCycleDispenser(timing.Z80ClockHz, timing.FPS, timing.Scanlines)
	e.videoStd = videoStd
	e.timing = timing
	e.vIntDelayCycles = timing.M68KClockHz * 147 / 10000000
	ym2612.SetClock(e.ymClock)
	e.scanlines = timing.Scanlines
	e.audioBuffer = make([]int16, 0, 2048)
	e.gameID, _ = ProductNumber(rom)
	e.romModified = false
}

// SetDisc is a no-op; the Mega Drive is cartridge-based.
func (e *Emulator) SetDisc(disc coreif.DiscReader) {}

// RunFrame executes one frame of emulation.
func (e *Emulator) RunFrame() {
	e.audioBuffer = e.audioBuffer[:0]
	e.psg.ResetBuffer()

	activeHeight := e.vdp.ActiveHeight()

	for i := 0; i < e.scanlines; i++ {
		// Clear HBlank at the start of each scanline
		e.vdp.SetHBlank(false)

		// Update VDP scanline state. The interrupts it reports are raised
		// later in the line: H-int at the end of the display area and V-int
		// vIntDelayCycles after that (vdp_reference.md section 16).
		vInt, hInt := e.vdp.StartScanline(i)

		// Z80 V-blank interrupt: independent of VDP V-int enable.
		// On real hardware the Z80 INT is tied to the VDP V-blank output.
		// Mark as pending at V-blank start; INT stays asserted until the
		// Z80 acknowledges it during execution below.
		if i == activeHeight {
			e.z80IntPending = true
			e.z80.INT(true, 0xFF)
		}

		// Dispense this scanline's exact cycle counts for each clock domain.
		m68kCycles := e.m68kDisp.Next()
		z80Cycles := e.z80Disp.Next()

		// Initialize VDP scanline cycle tracking before M68K runs
		e.lineStartCycle = e.m68k.Cycles()
		e.vdp.BeginScanline(e.lineStartCycle, m68kCycles)

		hIntAt := min(displayEndMCLK/mclkPerM68KCycle, m68kCycles)
		vIntAt := min(hIntAt+e.vIntDelayCycles, m68kCycles)

		ran := e.runM68K(0, hIntAt)
		if hInt {
			e.vdp.RaiseHInt()
		}
		ran = e.runM68K(ran, vIntAt)
		if vInt {
			e.vdp.RaiseVInt()
		}
		ran = e.runM68K(ran, m68kCycles)
		scanlineCycles := min(ran, m68kCycles)

		// Update H counter based on where we ended up in the scanline
		e.vdp.UpdateHCounter(scanlineCycles, m68kCycles)

		// Enter HBlank at end of active display portion
		e.vdp.SetHBlank(true)

		// Handle Z80 reset transition (reset deasserted = Z80 can start)
		if e.bus.z80PendingReset {
			e.z80.Reset()
			e.z80Deficit = 0
			e.bus.z80PendingReset = false
		}

		// Run Z80 when not in reset and bus is not requested by the 68K.
		// On real hardware, the Z80 is paused while the 68K holds the bus.
		// This is critical: the 68K often deasserts Z80 reset before releasing
		// the bus, so the Z80 must not start executing until the bus is free.
		if e.bus.z80Reset && !e.bus.z80BusRequested {
			budget := z80Cycles
			e.z80Active = true
			e.z80LineCycles = 0
			for budget > 0 {
				// While INT is pending, check each step for acknowledgment
				// by watching for IFF1 to transition from true to false.
				var prevIFF1 bool
				if e.z80IntPending {
					prevIFF1 = e.z80.Registers().IFF1
				}

				consumed := e.stepZ80(budget)
				if consumed == 0 {
					break // Z80 halted
				}
				budget -= consumed
				e.z80LineCycles = z80Cycles - budget

				if e.z80IntPending && prevIFF1 && !e.z80.Registers().IFF1 {
					e.z80IntPending = false
					e.z80.INT(false, 0xFF)
				}
			}
			e.z80Active = false
		}

		// Render active scanlines
		if i < activeHeight {
			e.vdp.RenderScanline(i)
		}

		// Generate audio for this scanline
		e.ym2612.GenerateSamples(m68kCycles)
		e.psg.Run(z80Cycles)
	}

	e.mixAudio()
}

// ymClock returns the time of the current YM2612 access in 68K cycles:
// the 68K cycle count, or for a Z80 access the scanline start plus the
// Z80 cycles run in the line (the Z80 clock is master/15, the 68K
// master/7).
func (e *Emulator) ymClock() uint64 {
	if e.z80Active {
		return e.lineStartCycle + uint64(e.z80LineCycles)*15/7
	}
	return e.m68k.Cycles()
}

// runM68K runs the 68000 from ran cycles into the scanline until target,
// charging DMA stalls. The VDP interrupt level is driven onto the 68K
// before every instruction, so register writes and acknowledges take
// effect at once. It returns the cycles run into the scanline, which can
// pass target by the last instruction or stall.
func (e *Emulator) runM68K(ran, target int) int {
	for ran < target {
		e.m68k.SetIPL(e.vdp.IPL(), nil)
		consumed := e.m68k.StepCycles(target - ran)
		if consumed == 0 {
			break // CPU halted (double bus fault)
		}
		ran += consumed
		if stall := e.vdp.DMAStallCycles(); stall > 0 {
			e.m68k.AddCycles(uint64(stall))
			ran += stall
		}
	}
	return ran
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

// GetFramebufferStride returns the stride (bytes per row) of the framebuffer.
func (e *Emulator) GetFramebufferStride() int {
	return e.vdp.GetStride()
}

// GetActiveHeight returns the current active display height.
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

// HasSRAM returns true if the loaded ROM declares battery-backed SRAM.
func (e *Emulator) HasSRAM() bool {
	return e.bus.HasSRAM()
}

// GetSRAM returns a copy of the current SRAM contents.
func (e *Emulator) GetSRAM() []byte {
	return e.bus.GetSRAM()
}

// SetSRAM loads SRAM contents from a save file.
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

// SetOption applies a core option change identified by key.
func (e *Emulator) SetOption(key string, value string) {
	switch key {
	case "six_button":
		e.SetSixButton(value == "true")
	}
}

// SetBIOS is a no-op; the Mega Drive does not use an external BIOS.
func (e *Emulator) SetBIOS(key string, data []byte) error { return nil }

// stepZ80 runs the Z80 for up to budget T-states and returns the T-states
// used. An instruction that runs past budget uses the rest of it; the
// excess is kept in z80Deficit and paid from the next budget before
// another instruction runs.
func (e *Emulator) stepZ80(budget int) int {
	if e.z80Deficit > 0 {
		n := min(e.z80Deficit, budget)
		e.z80Deficit -= n
		return n
	}
	cost := e.z80.Step()
	if cost > budget {
		e.z80Deficit = cost - budget
		return budget
	}
	return cost
}
