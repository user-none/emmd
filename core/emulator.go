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

		// Update VDP scanline state and check for interrupts
		vInt, hInt := e.vdp.StartScanline(i)
		if vInt {
			e.m68k.RequestInterrupt(6, nil)
			e.vdp.AcknowledgeVInt()
		}
		if hInt {
			e.m68k.RequestInterrupt(4, nil)
		}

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
		e.vdp.BeginScanline(e.m68k.Cycles(), m68kCycles)

		// Run M68K for this scanline using budget-based execution
		budget := m68kCycles
		for budget > 0 {
			consumed := e.m68k.StepCycles(budget)
			if consumed == 0 {
				break // CPU halted (double bus fault)
			}
			budget -= consumed
			if stall := e.vdp.DMAStallCycles(); stall > 0 {
				e.m68k.AddCycles(uint64(stall))
				budget -= stall
			}
			// Check for VDP register-triggered interrupts (e.g., enabling
			// V-int while V-int is pending asserts the interrupt line).
			if level := e.vdp.TakeAssertedInterrupt(); level > 0 {
				e.m68k.RequestInterrupt(level, nil)
			}
		}
		scanlineCycles := m68kCycles - budget

		// Update H counter based on where we ended up in the scanline
		e.vdp.UpdateHCounter(scanlineCycles, m68kCycles)

		// Enter HBlank at end of active display portion
		e.vdp.SetHBlank(true)

		// Handle Z80 reset transition (reset deasserted = Z80 can start)
		if e.bus.z80PendingReset {
			e.z80.Reset()
			e.bus.z80PendingReset = false
		}

		// Run Z80 when not in reset and bus is not requested by the 68K.
		// On real hardware, the Z80 is paused while the 68K holds the bus.
		// This is critical: the 68K often deasserts Z80 reset before releasing
		// the bus, so the Z80 must not start executing until the bus is free.
		if e.bus.z80Reset && !e.bus.z80BusRequested {
			budget := z80Cycles
			for budget > 0 {
				// While INT is pending, check each step for acknowledgment
				// by watching for IFF1 to transition from true to false.
				var prevIFF1 bool
				if e.z80IntPending {
					prevIFF1 = e.z80.Registers().IFF1
				}

				consumed := e.z80.StepCycles(budget)
				if consumed == 0 {
					break // Z80 halted
				}
				budget -= consumed

				if e.z80IntPending && prevIFF1 && !e.z80.Registers().IFF1 {
					e.z80IntPending = false
					e.z80.INT(false, 0xFF)
				}
			}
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
