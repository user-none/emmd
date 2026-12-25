// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "hash/crc32"

// VideoStandard represents the video standard (NTSC or PAL).
type VideoStandard int

const (
	VideoNTSC VideoStandard = iota
	VideoPAL
)

// VideoTiming holds timing constants for a specific video standard. Every
// component is clocked from the system clock, the master oscillator
// (genesis_system_reference.md sections 10.1 and 10.2): the 68K at
// system clock / 7, the Z80 and PSG at system clock / 15, the YM2612 at
// system clock / 7 with a native sample every 144 of its clocks.
type VideoTiming struct {
	SystemClockHz int // System (master) clock frequency
	Scanlines     int // Total scanlines per frame
	FPS           int // Frames per second
}

// NTSCTiming: system clock 53.693175 MHz, 262 scanlines, 60 Hz
var NTSCTiming = VideoTiming{
	SystemClockHz: 53693175,
	Scanlines:     262,
	FPS:           60,
}

// PALTiming: system clock 53.203424 MHz, 313 scanlines, 50 Hz
var PALTiming = VideoTiming{
	SystemClockHz: 53203424,
	Scanlines:     313,
	FPS:           50,
}

// PSGClockHz returns the PSG input clock, system clock / 15, rounded to
// the nearest integer: NTSC 3579545 exactly, PAL 3546894.93 to 3546895
// (section 10.2 gives 3.546895 MHz).
func (t VideoTiming) PSGClockHz() int {
	return (t.SystemClockHz + systemCyclesPerZ80Cycle/2) / systemCyclesPerZ80Cycle
}

// GetVideoTiming returns the appropriate timing constants.
func GetVideoTiming(v VideoStandard) VideoTiming {
	if v == VideoPAL {
		return PALTiming
	}
	return NTSCTiming
}

// ConsoleRegion represents the hardware region identity of the console.
// This determines the version register value ($A10001) which games use
// for region lockout checks. It is separate from the video standard
// (NTSC/PAL).
type ConsoleRegion int

const (
	ConsoleUnknown ConsoleRegion = iota // No region given
	ConsoleJapan                        // Domestic, NTSC
	ConsoleUSA                          // Overseas, NTSC
	ConsoleEurope                       // Overseas, PAL
)

// DetectConsoleRegion returns the console region for a ROM: the one cartGames
// gives for the cartridge, otherwise the region in the ROM header field at
// offset $1F0-$1F2. The field uses either character format
// ('J', 'U', 'E') or hex digit format ('0'-'9', 'A'-'F') where bits encode
// regions: bit 0 = Japan, bit 2 = Americas, bit 3 = Europe.
// A few headers have the word EUROPE instead, whose U is not a region code.
// Character format is checked first. If no character codes are found, the
// first non-space byte is parsed as a hex digit.
// For multi-region ROMs, priority is U > J > E.
// Returns ConsoleUSA for unknown or missing region data.
func DetectConsoleRegion(rom []byte) ConsoleRegion {
	if len(rom) < 0x200 {
		return ConsoleUSA
	}

	if r := cartGames[crc32.ChecksumIEEE(rom)].region; r != ConsoleUnknown {
		return r
	}

	const europe = "EUROPE"
	if string(rom[0x1F0:0x1F0+len(europe)]) == europe {
		return ConsoleEurope
	}

	hasJ := false
	hasU := false
	hasE := false

	// Phase 1: scan first 3 bytes for character format codes.
	for _, b := range rom[0x1F0:0x1F3] {
		switch b {
		case 'J':
			hasJ = true
		case 'U':
			hasU = true
		case 'E':
			hasE = true
		}
	}

	// Phase 2: if no character codes found, try hex digit format.
	if !hasJ && !hasU && !hasE {
		for _, b := range rom[0x1F0:0x1F3] {
			if b == ' ' {
				continue
			}
			var val int
			if b >= '0' && b <= '9' {
				val = int(b - '0')
			} else if b >= 'A' && b <= 'F' {
				val = int(b-'A') + 10
			} else {
				break
			}
			if val&0x1 != 0 {
				hasJ = true
			}
			if val&0x4 != 0 {
				hasU = true
			}
			if val&0x8 != 0 {
				hasE = true
			}
			break
		}
	}

	if hasU {
		return ConsoleUSA
	}
	if hasJ {
		return ConsoleJapan
	}
	if hasE {
		return ConsoleEurope
	}
	return ConsoleUSA
}

// DetectVideoStandard returns the video standard of the console region for a ROM
// (DetectConsoleRegion). ConsoleEurope maps to PAL; ConsoleJapan and ConsoleUSA
// map to NTSC.
func DetectVideoStandard(rom []byte) VideoStandard {
	if DetectConsoleRegion(rom) == ConsoleEurope {
		return VideoPAL
	}
	return VideoNTSC
}
