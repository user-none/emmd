// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// System clock divisors and fixed times in system cycles. The system clock
// is the master oscillator every component is clocked from; one system
// cycle is one period of it. Times passed between components are in system
// cycles (genesis_system_reference.md section 10).
const (
	// systemCyclesPerM68KCycle is the system cycles per 68K (and YM2612)
	// clock.
	systemCyclesPerM68KCycle = 7

	// systemCyclesPerZ80Cycle is the system cycles per Z80 (and PSG)
	// clock.
	systemCyclesPerZ80Cycle = 15

	// systemCyclesPerYMSample is the system cycles per YM2612 native
	// sample: 144 YM2612 clocks of 7 system cycles.
	systemCyclesPerYMSample = 144 * systemCyclesPerM68KCycle

	// z80IntPulseSystemCycles is how long the Z80 INT line is held: about
	// 228 Z80 clocks (genesis_system_reference.md section 5.5).
	z80IntPulseSystemCycles = 228 * systemCyclesPerZ80Cycle

	// sliceSystemCycles is the longest time the loop advances the
	// components before handing over to the next one. It is an emulator
	// setting, not a hardware value; it is at most one YM2612 native
	// sample.
	sliceSystemCycles = 1008

	// z80BankWaitTenths is the Z80 delay per access to the 68K bus
	// through the bank window, in tenths of a Z80 clock: 3.3 Z80 clocks
	// on average, and m68kBankStallSystemCycles the 68K's delay, 11 68K
	// clocks on average (genesis_system_reference.md section 3.3). The
	// parts of a single access depend on where the 68K is in its own bus
	// activity, so the averages are used.
	z80BankWaitTenths         = 33
	m68kBankStallSystemCycles = 11 * systemCyclesPerM68KCycle
)

// vIntDelaySystemCycles returns the time from the H-int point to the V-int
// on the first V-blank line, 14.7 us (vdp_reference.md section 16).
func vIntDelaySystemCycles(systemClockHz int) uint64 {
	return uint64(systemClockHz) * 147 / 10000000
}
