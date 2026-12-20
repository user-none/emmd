// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "testing"

// ymTestGen drives a YM2612 for tests in 68K cycles: 144 cycles per native
// sample, with the native samples held down to 48 kHz. This is the output
// the per-scanline loop produced, so golden values taken from it stay
// valid for the chip's synthesis now that the emulator steps the chip one
// native sample at a time.
type ymTestGen struct {
	cycleAccum  int
	resampAccum int
	buf         []int16
}

// ymTestGenNativeRate is the native sample rate of the NTSC test chips
// (7670454 / 144).
const ymTestGenNativeRate = 7670454 / 144

var ymTestGens = map[*YM2612]*ymTestGen{}

func ymGen(y *YM2612) *ymTestGen {
	g, ok := ymTestGens[y]
	if !ok {
		g = &ymTestGen{}
		ymTestGens[y] = g
	}
	return g
}

// ymGenerate runs y for the given number of 68K cycles, keeping the
// 48 kHz output for ymTakeBuffer.
func ymGenerate(y *YM2612, cycles int) {
	g := ymGen(y)
	g.cycleAccum += cycles
	for g.cycleAccum >= 144 {
		g.cycleAccum -= 144
		y.Step()
		g.resampAccum += sampleRate
		if g.resampAccum >= ymTestGenNativeRate {
			g.resampAccum -= ymTestGenNativeRate
			l, r := y.Output()
			g.buf = append(g.buf, l, r)
		}
	}
}

// ymTakeBuffer returns the output kept by ymGenerate and clears it.
func ymTakeBuffer(y *YM2612) []int16 {
	g := ymGen(y)
	out := g.buf
	g.buf = nil
	return out
}

// --- Native sample step tests ---

func TestYM2612_StepProducesOneSample(t *testing.T) {
	y := setupTestChannel(7)
	before := y.nativeSampleCount
	y.Step()
	if y.nativeSampleCount != before+1 {
		t.Errorf("nativeSampleCount = %d, want %d", y.nativeSampleCount, before+1)
	}
	l, r := y.Output()
	if l != y.lastOut[0] || r != y.lastOut[1] {
		t.Errorf("Output = (%d, %d), want lastOut (%d, %d)", l, r, y.lastOut[0], y.lastOut[1])
	}
}

func TestYM2612_OutputHeldUntilStep(t *testing.T) {
	y := setupTestChannel(7)
	for i := 0; i < 20; i++ {
		y.Step()
	}
	l1, r1 := y.Output()
	// Register writes do not produce output until the next step.
	y.WritePort(0, 0x28)
	y.WritePort(1, 0x00)
	l2, r2 := y.Output()
	if l1 != l2 || r1 != r2 {
		t.Errorf("Output changed without a step: (%d, %d) -> (%d, %d)", l1, r1, l2, r2)
	}
}

func TestYM2612_InitialOutputSilent(t *testing.T) {
	y := NewYM2612()
	if l, r := y.Output(); l != 0 || r != 0 {
		t.Errorf("Output before any step = (%d, %d), want (0, 0)", l, r)
	}
}

// --- Multi-channel mixing tests ---

func TestGenerate_SilenceNoKeys(t *testing.T) {
	// With ladder effect: each of 6 channels (panL=true, panR=true)
	// outputs applyLadder(0, true) = 128 per L/R. Sum = 768. After >>1 = 384.
	y := NewYM2612()
	ymGenerate(y, 7670454/60)
	buf := ymTakeBuffer(y)
	for i, s := range buf {
		if s != 384 {
			t.Errorf("no keys: sample[%d]=%d, want 384", i, s)
			break
		}
	}
}

func TestGenerate_SingleChannelOutput(t *testing.T) {
	y := setupTestChannel(7) // Algo 7: all carriers
	ymGenerate(y, 7670454/60)
	buf := ymTakeBuffer(y)
	nonZero := false
	for _, s := range buf {
		if s != 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		t.Error("single channel with key on should produce non-zero output")
	}
}

func TestGenerate_TwoChannelSum(t *testing.T) {
	// Single channel
	y1 := setupTestChannel(7)
	ymGenerate(y1, 7670454/60)
	buf1 := ymTakeBuffer(y1)

	// Two channels at different frequencies
	y2 := setupTestChannel(7)
	// Set ch1 with different freq
	y2.WritePort(0, 0xB1)
	y2.WritePort(1, 0x07) // algo 7 for ch1
	y2.WritePort(0, 0xB5)
	y2.WritePort(1, 0xC0) // pan L+R
	y2.WritePort(0, 0xA5)
	y2.WritePort(1, 0x24) // block=4, fNum_hi=4
	y2.WritePort(0, 0xA1)
	y2.WritePort(1, 0x00)
	// MUL=1 for all ch1 ops
	for _, reg := range []uint8{0x31, 0x35, 0x39, 0x3D} {
		y2.WritePort(0, reg)
		y2.WritePort(1, 0x01)
	}
	// TL=0 for all ch1 ops
	for _, reg := range []uint8{0x41, 0x45, 0x49, 0x4D} {
		y2.WritePort(0, reg)
		y2.WritePort(1, 0x00)
	}
	// RS=3, AR=31 for all ch1 ops
	for _, reg := range []uint8{0x51, 0x55, 0x59, 0x5D} {
		y2.WritePort(0, reg)
		y2.WritePort(1, 0xDF)
	}
	// D1R=0
	for _, reg := range []uint8{0x61, 0x65, 0x69, 0x6D} {
		y2.WritePort(0, reg)
		y2.WritePort(1, 0x00)
	}
	// D2R=0
	for _, reg := range []uint8{0x71, 0x75, 0x79, 0x7D} {
		y2.WritePort(0, reg)
		y2.WritePort(1, 0x00)
	}
	// D1L=0, RR=15
	for _, reg := range []uint8{0x81, 0x85, 0x89, 0x8D} {
		y2.WritePort(0, reg)
		y2.WritePort(1, 0x0F)
	}
	// Key on ch1
	y2.WritePort(0, 0x28)
	y2.WritePort(1, 0xF1)

	ymGenerate(y2, 7670454/60)
	buf2 := ymTakeBuffer(y2)

	// Two-channel output should differ from single-channel
	differs := false
	minLen := min(len(buf1), len(buf2))
	for i := 0; i < minLen; i++ {
		if buf1[i] != buf2[i] {
			differs = true
			break
		}
	}
	if !differs {
		t.Error("two-channel output should differ from single-channel")
	}
}

func TestGenerate_DACThroughGenerate(t *testing.T) {
	y := NewYM2612()

	// Enable DAC and write non-center sample
	y.WritePort(0, 0x2B)
	y.WritePort(1, 0x80) // DAC enable
	y.WritePort(0, 0x2A)
	y.WritePort(1, 0xFF) // Max DAC sample

	ymGenerate(y, 7670454/60)
	buf := ymTakeBuffer(y)

	nonZero := false
	for _, s := range buf {
		if s != 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		t.Error("DAC with non-center sample should produce non-zero output")
	}
}

func TestGenerate_DACMixedWithFM(t *testing.T) {
	y := setupTestChannel(7) // ch0 with FM

	// Enable DAC on ch5
	y.WritePort(0, 0x2B)
	y.WritePort(1, 0x80)
	y.WritePort(0, 0x2A)
	y.WritePort(1, 0xFF)

	ymGenerate(y, 7670454/60)
	buf := ymTakeBuffer(y)

	nonZero := false
	for _, s := range buf {
		if s != 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		t.Error("FM + DAC should produce non-zero output")
	}
}

// --- Scaling and clamping tests ---

func TestGenerate_ScalingReducesAmplitude(t *testing.T) {
	// Without >>1 scaling, 6 channels at max (~8288 each with ladder) would
	// sum to ~49728 which exceeds int16 range. With >>1: max ~24864.
	y := setupMaxOutputYM2612()
	var maxAbs int32
	for i := 0; i < 1000; i++ {
		y.Step()
		l, r := y.Output()
		maxAbs = max(maxAbs, int32(l), -int32(l), int32(r), -int32(r))
	}
	if maxAbs == 0 {
		t.Error("6 channels at max should produce non-zero output")
	}
	if maxAbs > 24864 {
		t.Errorf("scaled max (%d) exceeds the halved 6-channel maximum 24864", maxAbs)
	}
}

// --- EG/LFO/Timer integration tests ---

func TestGenerate_EGProgressesDuringGenerate(t *testing.T) {
	y := NewYM2612()

	// Set up ch0 with slow AR so we can see EG progress
	y.WritePort(0, 0xB0)
	y.WritePort(1, 0x07) // algo 7
	y.WritePort(0, 0xB4)
	y.WritePort(1, 0xC0)
	y.WritePort(0, 0xA4)
	y.WritePort(1, 0x22)
	y.WritePort(0, 0xA0)
	y.WritePort(1, 0x9A)
	y.WritePort(0, 0x30)
	y.WritePort(1, 0x01)

	// AR=10 (moderate, not instant)
	y.WritePort(0, 0x50)
	y.WritePort(1, 0x0A)

	// Key on
	y.WritePort(0, 0x28)
	y.WritePort(1, 0x10) // S1 only

	// EG should start at 0x3FF (attack state)
	if y.ch[0].op[0].egState != egAttack {
		t.Fatalf("expected egAttack state, got %d", y.ch[0].op[0].egState)
	}

	// Generate 1 frame
	ymGenerate(y, 7670454/60)

	// EG level should have decreased from 0x3FF
	if y.ch[0].op[0].egLevel >= 0x3FF {
		t.Errorf("after 1 frame, egLevel should decrease from 0x3FF, got 0x%03X",
			y.ch[0].op[0].egLevel)
	}
}

func TestGenerate_LFOProgressesDuringGenerate(t *testing.T) {
	y := NewYM2612()

	// Enable LFO with fast frequency
	y.WritePort(0, 0x22)
	y.WritePort(1, 0x0F) // LFO enable, freq=7 (fastest)

	if y.lfoStep != 0 {
		t.Fatalf("initial lfoStep should be 0, got %d", y.lfoStep)
	}

	// Generate 1 frame
	ymGenerate(y, 7670454/60)

	if y.lfoStep == 0 {
		t.Error("after 1 frame with fastest LFO, lfoStep should have advanced")
	}
}

func TestGenerate_TimerOverflowDuringGenerate(t *testing.T) {
	y := NewYM2612()

	// Timer A: period=1023 (overflows after 1 tick)
	y.WritePort(0, 0x24)
	y.WritePort(1, 0xFF)
	y.WritePort(0, 0x25)
	y.WritePort(1, 0x03)

	// Enable and load Timer A
	y.WritePort(0, 0x27)
	y.WritePort(1, 0x05) // load + enable

	// One native sample = one timer step
	y.Step()

	if !y.timerAOver {
		t.Error("Timer A should have overflowed after 1 native sample with period=1023")
	}
}

// setupMaxOutputYM2612 creates a YM2612 with all 6 channels configured at
// maximum output (algo 7, all ops TL=0, instant attack, all keyed on).
func setupMaxOutputYM2612() *YM2612 {
	y := NewYM2612()

	for ch := 0; ch < 6; ch++ {
		part := uint8(0)
		chSlot := uint8(ch)
		if ch >= 3 {
			part = 2
			chSlot = uint8(ch - 3)
		}

		// Algorithm 7, fb=0
		y.WritePort(part, 0xB0+chSlot)
		y.WritePort(part+1, 0x07)

		// Pan L+R
		y.WritePort(part, 0xB4+chSlot)
		y.WritePort(part+1, 0xC0)

		// Frequency
		y.WritePort(part, 0xA4+chSlot)
		y.WritePort(part+1, 0x22)
		y.WritePort(part, 0xA0+chSlot)
		y.WritePort(part+1, 0x9A)

		// All operators
		for slot := uint8(0); slot < 4; slot++ {
			off := (slot << 2) | chSlot
			// DT=0, MUL=1
			y.WritePort(part, 0x30+off)
			y.WritePort(part+1, 0x01)
			// TL=0
			y.WritePort(part, 0x40+off)
			y.WritePort(part+1, 0x00)
			// RS=3, AR=31
			y.WritePort(part, 0x50+off)
			y.WritePort(part+1, 0xDF)
			// D1R=0
			y.WritePort(part, 0x60+off)
			y.WritePort(part+1, 0x00)
			// D2R=0
			y.WritePort(part, 0x70+off)
			y.WritePort(part+1, 0x00)
			// D1L=0, RR=15
			y.WritePort(part, 0x80+off)
			y.WritePort(part+1, 0x0F)
		}

		// Key on all ops
		chVal := uint8(ch)
		if ch >= 3 {
			chVal = uint8(ch-3) | 0x04
		}
		y.WritePort(0, 0x28)
		y.WritePort(1, 0xF0|chVal)
	}

	return y
}
