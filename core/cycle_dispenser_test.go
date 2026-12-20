// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "testing"

// secondOfLines returns the system cycles over one second of frames, with
// the line width taken once per frame as RunFrame does.
func secondOfLines(t VideoTiming, d *cycleDispenser) int {
	total := 0
	for f := 0; f < t.FPS; f++ {
		total += d.Next() * t.Scanlines
	}
	return total
}

// checkTotalBound checks that after the given seconds the lines total
// less than one scanline count below the system clock times the seconds,
// and never above it.
func checkTotalBound(t *testing.T, tm VideoTiming, seconds, total int) {
	t.Helper()
	want := seconds * tm.SystemClockHz
	if total > want || want-total >= tm.Scanlines {
		t.Fatalf("%d Hz: %d seconds of lines = %d system cycles, want %d to %d",
			tm.FPS, seconds, total, want-tm.Scanlines+1, want)
	}
}

func TestCycleDispenserNTSCTotalPerSecond(t *testing.T) {
	d := newCycleDispenser(NTSCTiming.SystemClockHz, NTSCTiming.FPS, NTSCTiming.Scanlines)
	checkTotalBound(t, NTSCTiming, 1, secondOfLines(NTSCTiming, &d))
}

func TestCycleDispenserPALTotalPerSecond(t *testing.T) {
	d := newCycleDispenser(PALTiming.SystemClockHz, PALTiming.FPS, PALTiming.Scanlines)
	checkTotalBound(t, PALTiming, 1, secondOfLines(PALTiming, &d))
}

func TestCycleDispenserLineWidthsAreAdjacentIntegers(t *testing.T) {
	// NTSC: 53693175 / (60*262) = 3415.6 system cycles per line, so every frame's
	// line width is 3415 or 3416. PAL: 53203424 / (50*313) = 3399.6.
	for _, tm := range []VideoTiming{NTSCTiming, PALTiming} {
		d := newCycleDispenser(tm.SystemClockHz, tm.FPS, tm.Scanlines)
		divisor := tm.FPS * tm.Scanlines
		floor := tm.SystemClockHz / divisor
		ceil := floor + 1
		sawFloor, sawCeil := false, false
		for i := 0; i < tm.FPS*3; i++ {
			n := d.Next()
			if n != floor && n != ceil {
				t.Fatalf("%d Hz frame %d: width %d; want %d or %d", tm.FPS, i, n, floor, ceil)
			}
			sawFloor = sawFloor || n == floor
			sawCeil = sawCeil || n == ceil
		}
		if !sawFloor || !sawCeil {
			t.Fatalf("%d Hz: expected both %d and %d; sawFloor=%v sawCeil=%v", tm.FPS, floor, ceil, sawFloor, sawCeil)
		}
	}
}

func TestCycleDispenserResidueBounded(t *testing.T) {
	d := newCycleDispenser(NTSCTiming.SystemClockHz, NTSCTiming.FPS, NTSCTiming.Scanlines)
	divisor := NTSCTiming.FPS * NTSCTiming.Scanlines
	for i := 0; i < NTSCTiming.FPS*10; i++ {
		d.Next()
		if d.accum < 0 || d.accum >= divisor {
			t.Fatalf("frame %d: accum=%d out of [0, %d)", i, d.accum, divisor)
		}
	}
}

func TestCycleDispenserNoLongTermDrift(t *testing.T) {
	// The shortfall stays bounded by one scanline count, however long the
	// run: it is the carry, not an accumulating error.
	for _, tm := range []VideoTiming{NTSCTiming, PALTiming} {
		d := newCycleDispenser(tm.SystemClockHz, tm.FPS, tm.Scanlines)
		total := 0
		for s := 1; s <= 600; s++ {
			total += secondOfLines(tm, &d)
			checkTotalBound(t, tm, s, total)
		}
	}
}
