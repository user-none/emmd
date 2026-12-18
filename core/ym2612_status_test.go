// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "testing"

// advanceNativeSamples generates enough M68K cycles to advance n native samples.
// Each native sample requires 144 M68K cycles.
func advanceNativeSamples(y *YM2612, n int) {
	y.GenerateSamples(n * 144)
	y.GetBuffer() // Drain buffer to avoid accumulation
}

// --- Busy Flag Tests ---

func TestYM2612_BusyFlag_SetOnDataWrite(t *testing.T) {
	y := NewYM2612(7670454, 48000)

	// Write address latch then data (port 1 = data write)
	y.WritePort(0, 0x2A) // Address latch: DAC data register
	y.WritePort(1, 0x80) // Data write: should set busy

	status := y.ReadPort(0)
	if status&0x80 == 0 {
		t.Errorf("expected busy flag (bit 7) set after data write, got 0x%02X", status)
	}
}

func TestYM2612_BusyFlag_SetOnPort3DataWrite(t *testing.T) {
	y := NewYM2612(7670454, 48000)

	// Write via Part II (port 2/3)
	y.WritePort(2, 0x30) // Address latch Part II
	y.WritePort(3, 0x00) // Data write Part II: should set busy

	status := y.ReadPort(0)
	if status&0x80 == 0 {
		t.Errorf("expected busy flag set after port 3 data write, got 0x%02X", status)
	}
}

// newClockedYM2612 returns a YM2612 whose time in 68K cycles is *now.
func newClockedYM2612(now *uint64) *YM2612 {
	y := NewYM2612(7670454, 48000)
	y.SetClock(func() uint64 { return *now })
	return y
}

// checkBusyWindow checks that the busy flag is set from the current time up
// to cycles-1 later and clear at cycles later.
func checkBusyWindow(t *testing.T, y *YM2612, now *uint64, cycles uint64, what string) {
	t.Helper()
	start := *now
	*now = start + cycles - 1
	if y.ReadPort(0)&0x80 == 0 {
		t.Errorf("%s: busy clear at +%d cycles, want set until +%d", what, cycles-1, cycles)
	}
	*now = start + cycles
	if y.ReadPort(0)&0x80 != 0 {
		t.Errorf("%s: busy set at +%d cycles, want clear", what, cycles)
	}
	*now = start
}

// The busy times follow ym2612_reference.md, Write Wait Times.

func TestYM2612_BusyFlag_AddressWrite(t *testing.T) {
	now := uint64(1000)
	y := newClockedYM2612(&now)
	y.WritePort(0, 0x2A)
	checkBusyWindow(t, y, &now, busyAddressCycles, "port 0 address")

	y = newClockedYM2612(&now)
	y.WritePort(2, 0x30)
	checkBusyWindow(t, y, &now, busyAddressCycles, "port 2 address")
}

func TestYM2612_BusyFlag_DataWrite(t *testing.T) {
	now := uint64(1000)
	y := newClockedYM2612(&now)
	y.WritePort(0, 0x2A)
	now += 100
	y.WritePort(1, 0x80)
	checkBusyWindow(t, y, &now, busyDataCycles, "data $2A")

	y.WritePort(2, 0x9E)
	now += 100
	y.WritePort(3, 0x00)
	checkBusyWindow(t, y, &now, busyDataCycles, "data $9E")
}

func TestYM2612_BusyFlag_ChannelDataWrite(t *testing.T) {
	now := uint64(1000)
	y := newClockedYM2612(&now)
	y.WritePort(0, 0xA4)
	now += 100
	y.WritePort(1, 0x22)
	checkBusyWindow(t, y, &now, busyChannelCycles, "data $A4")

	y.WritePort(2, 0xB6)
	now += 100
	y.WritePort(3, 0xC0)
	checkBusyWindow(t, y, &now, busyChannelCycles, "data $B6")
}

func TestYM2612_BusyFlag_MultipleWritesExtend(t *testing.T) {
	now := uint64(1000)
	y := newClockedYM2612(&now)
	y.WritePort(0, 0x2A)
	now += 100
	y.WritePort(1, 0x80)
	now += 50
	y.WritePort(1, 0x40) // second data write restarts the window
	checkBusyWindow(t, y, &now, busyDataCycles, "second data write")
}

// TestYM2612_BusyFlag_SampleClock checks the fallback time without a clock:
// native samples of 144 68K cycles each.
func TestYM2612_BusyFlag_SampleClock(t *testing.T) {
	y := NewYM2612(7670454, 48000)
	y.WritePort(0, 0x2A)
	advanceNativeSamples(y, 1)
	y.WritePort(1, 0x80)
	if y.ReadPort(0)&0x80 == 0 {
		t.Error("busy clear right after a data write")
	}
	advanceNativeSamples(y, 1)
	if status := y.ReadPort(0); status&0x80 != 0 {
		t.Errorf("busy set one native sample (144 cycles) after a data write, got 0x%02X", status)
	}
}

// --- Status Port Caching Tests ---

func TestYM2612_StatusCache_Port1ReturnsLastPort0(t *testing.T) {
	y := NewYM2612(7670454, 48000)

	// Set up Timer A to overflow
	y.WritePort(0, 0x24)
	y.WritePort(1, 0xFF) // Timer A MSB = max (short period)
	y.WritePort(0, 0x25)
	y.WritePort(1, 0x03) // Timer A LSB
	y.WritePort(0, 0x27)
	y.WritePort(1, 0x05) // Load Timer A + enable flag

	// Advance to overflow
	advanceNativeSamples(y, 2000)

	// Read port 0 to get status with timer A flag and cache it
	// Need to clear busy first (from the writes above)
	status0 := y.ReadPort(0)
	if status0&0x01 == 0 {
		t.Fatalf("expected Timer A overflow flag set, got 0x%02X", status0)
	}

	// Port 1 should return cached status (same value, minus any timing changes)
	status1 := y.ReadPort(1)
	if status1 != status0 {
		t.Errorf("expected port 1 to return cached status 0x%02X, got 0x%02X", status0, status1)
	}
}

func TestYM2612_StatusCache_Port3ReturnsLastPort2(t *testing.T) {
	y := NewYM2612(7670454, 48000)

	// Set up Timer A to overflow
	y.WritePort(0, 0x24)
	y.WritePort(1, 0xFF) // Timer A MSB
	y.WritePort(0, 0x25)
	y.WritePort(1, 0x03) // Timer A LSB
	y.WritePort(0, 0x27)
	y.WritePort(1, 0x05) // Load Timer A + enable flag

	// Advance to overflow
	advanceNativeSamples(y, 2000)

	// Read port 2 to get and cache status
	status2 := y.ReadPort(2)
	if status2&0x01 == 0 {
		t.Fatalf("expected Timer A overflow flag set, got 0x%02X", status2)
	}

	// Port 3 should return cached status from port 2 read
	status3 := y.ReadPort(3)
	if status3 != status2 {
		t.Errorf("expected port 3 to return cached status 0x%02X, got 0x%02X", status2, status3)
	}
}

func TestYM2612_StatusCache_DecaysToZero(t *testing.T) {
	y := NewYM2612(7670454, 48000)

	// Set up Timer A to overflow
	y.WritePort(0, 0x24)
	y.WritePort(1, 0xFF)
	y.WritePort(0, 0x25)
	y.WritePort(1, 0x03)
	y.WritePort(0, 0x27)
	y.WritePort(1, 0x05)

	// Advance to overflow
	advanceNativeSamples(y, 2000)

	// Read port 0 to cache a non-zero status
	status0 := y.ReadPort(0)
	if status0 == 0 {
		t.Fatal("expected non-zero status from port 0")
	}

	// Advance past decay threshold
	advanceNativeSamples(y, statusDecayDuration)

	// Port 1 should now return 0 (decayed)
	status1 := y.ReadPort(1)
	if status1 != 0 {
		t.Errorf("expected port 1 to return 0 after decay, got 0x%02X", status1)
	}
}

func TestYM2612_StatusCache_Port1DoesNotUpdateCache(t *testing.T) {
	y := NewYM2612(7670454, 48000)

	// Read port 0 - caches status (should be 0, no timers)
	y.ReadPort(0)

	// Set up Timer A to overflow
	y.WritePort(0, 0x24)
	y.WritePort(1, 0xFF)
	y.WritePort(0, 0x25)
	y.WritePort(1, 0x03)
	y.WritePort(0, 0x27)
	y.WritePort(1, 0x05)

	// Advance to overflow
	advanceNativeSamples(y, 2000)

	// Read port 1 - should return cached value (0 from earlier port 0 read),
	// NOT the current live status. The cache was set before timers overflowed.
	// However, the cache may have decayed since we advanced 2000 samples,
	// which is within the decay window (13300). So it should return the cached 0.
	status1 := y.ReadPort(1)
	if status1 != 0 {
		t.Errorf("expected port 1 to return cached 0 (not live timer status), got 0x%02X", status1)
	}

	// Now read port 0 to get and cache the current live status
	status0 := y.ReadPort(0)
	if status0&0x01 == 0 {
		t.Fatalf("expected Timer A flag set on port 0, got 0x%02X", status0)
	}

	// Reading port 1 again should now reflect the newly cached value
	status1 = y.ReadPort(1)
	if status1 != status0 {
		t.Errorf("expected port 1 to return newly cached 0x%02X, got 0x%02X", status0, status1)
	}
}

// --- Combined Tests ---

func TestYM2612_BusyAndTimerCombined(t *testing.T) {
	y := NewYM2612(7670454, 48000)

	// Set up Timer A to overflow
	y.WritePort(0, 0x24)
	y.WritePort(1, 0xFF)
	y.WritePort(0, 0x25)
	y.WritePort(1, 0x03)
	y.WritePort(0, 0x27)
	y.WritePort(1, 0x05) // This is a data write, sets busy

	// The last write was a data write - busy should be set
	// Read port 0: should show both busy (bit 7) and possibly timer flags
	status := y.ReadPort(0)
	if status&0x80 == 0 {
		t.Errorf("expected busy flag set immediately after register write, got 0x%02X", status)
	}

	// Advance past busy (one native sample is 144 cycles) but not long
	// enough for timer overflow
	advanceNativeSamples(y, 1)

	status = y.ReadPort(0)
	if status&0x80 != 0 {
		t.Errorf("expected busy flag cleared, got 0x%02X", status)
	}

	// Advance to timer overflow
	advanceNativeSamples(y, 2000)

	// Read port 0: timer A should be set, busy should be clear
	status = y.ReadPort(0)
	if status&0x01 == 0 {
		t.Errorf("expected Timer A flag after overflow, got 0x%02X", status)
	}
	if status&0x80 != 0 {
		t.Errorf("expected no busy flag long after write, got 0x%02X", status)
	}

	// Port 1 should return the cached value from the port 0 read above
	status1 := y.ReadPort(1)
	if status1 != status {
		t.Errorf("expected port 1 cached status 0x%02X, got 0x%02X", status, status1)
	}
}

func TestYM2612_BusyCachedOnPort0Read(t *testing.T) {
	y := NewYM2612(7670454, 48000)

	// Write register to set busy
	y.WritePort(0, 0x2A)
	y.WritePort(1, 0x80)

	// Read port 0: gets busy flag, caches it
	status0 := y.ReadPort(0)
	if status0&0x80 == 0 {
		t.Fatalf("expected busy flag on port 0, got 0x%02X", status0)
	}

	// Read port 1: should return cached value including busy bit
	status1 := y.ReadPort(1)
	if status1 != status0 {
		t.Errorf("expected port 1 to return cached 0x%02X, got 0x%02X", status0, status1)
	}
}
