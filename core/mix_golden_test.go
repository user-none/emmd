// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"testing"

	"github.com/user-none/go-chip-sn76489"
)

// ntscFrameSystemCycles is one NTSC frame of system cycles at the first
// frame's line width (53693175 / 15720 = 3415 system cycles per line).
const ntscFrameSystemCycles = (53693175 / (60 * 262)) * 262

// newMixTestPSG returns a PSG configured as the emulator configures it for
// NTSC.
func newMixTestPSG() *sn76489.SN76489 {
	psg := sn76489.New(NTSCTiming.PSGClockHz(), sampleRate, psgBufferSize, sn76489.Sega)
	psg.SetGain(psgGain)
	return psg
}

// newAudioTestEmulator returns an emulator with only the audio chips, for
// running its audio path.
func newAudioTestEmulator(ym *YM2612, psg *sn76489.SN76489) *Emulator {
	return &Emulator{
		ym2612:      ym,
		psg:         psg,
		audioBuffer: make([]int16, 0, 2048),
		ymBuf:       make([]int16, 0, 2*psgBufferSize),
	}
}

// runAudioFrame runs the emulator's audio path, advanceAudio and mixAudio,
// for one frame of frameSystemCycles as RunFrame does and returns the output.
func runAudioFrame(e *Emulator, frameSystemCycles uint64) []int16 {
	e.audioBuffer = e.audioBuffer[:0]
	e.psg.ResetBuffer()
	e.ymBuf = e.ymBuf[:0]
	e.psgPaired = 0
	end := e.systemCycles + frameSystemCycles
	e.advanceAudio(end)
	e.systemCycles = end
	e.mixAudio()
	return e.audioBuffer
}

// mixFrame returns the mixed output of one NTSC frame.
func mixFrame(ym *YM2612, psg *sn76489.SN76489) []int16 {
	return runAudioFrame(newAudioTestEmulator(ym, psg), ntscFrameSystemCycles)
}

// silencePSG mutes all four PSG channels.
func silencePSG(psg *sn76489.SN76489) {
	psg.Write(0x9F)
	psg.Write(0xBF)
	psg.Write(0xDF)
	psg.Write(0xFF)
}

// psgSingleTone sets PSG channel 0 to ~440 Hz at full volume, others silent.
func psgSingleTone(psg *sn76489.SN76489) {
	psg.Write(0x80 | 0x0E)
	psg.Write(0x0F)
	psg.Write(0x90 | 0x00)
	psg.Write(0xBF)
	psg.Write(0xDF)
	psg.Write(0xFF)
}

// --- Mix structure tests ---

func TestMix_PSGAndYMPairedPerSample(t *testing.T) {
	ym := setupTestChannel(7)
	psg := newMixTestPSG()
	psgSingleTone(psg)

	e := newAudioTestEmulator(ym, psg)
	psg.ResetBuffer()
	e.advanceAudio(ntscFrameSystemCycles)
	_, count := psg.GetChannelBuffers()
	if count == 0 {
		t.Fatal("no PSG samples in a frame")
	}
	if len(e.ymBuf) != 2*count {
		t.Errorf("YM2612 entries %d, want 2 * PSG samples %d", len(e.ymBuf), count)
	}
}

func TestMix_SamplesPerSecond(t *testing.T) {
	// NTSC frames at the emulator's line widths give 799 to 801 output
	// samples per frame and 48000 per second: the system clock run is at
	// most one scanline count short (cycleDispenser), which is under one
	// output sample, so after any whole number of seconds the count is
	// 48000 per second or one less.
	e := newAudioTestEmulator(NewYM2612(), newMixTestPSG())
	lines := newCycleDispenser(NTSCTiming.SystemClockHz, NTSCTiming.FPS, NTSCTiming.Scanlines)
	total := 0
	for s := 1; s <= 10; s++ {
		for f := 0; f < NTSCTiming.FPS; f++ {
			frameSystemCycles := uint64(lines.Next()) * uint64(NTSCTiming.Scanlines)
			n := len(runAudioFrame(e, frameSystemCycles)) / 2
			if n < 799 || n > 801 {
				t.Errorf("second %d frame %d: %d samples, want 799 to 801", s, f, n)
			}
			total += n
		}
		if want := s * sampleRate; total != want && total != want-1 {
			t.Errorf("after %d seconds: %d samples, want %d or %d", s, total, want-1, want)
		}
	}
}

// --- Mix Golden Tests ---

func TestMixGolden_YM2612Only(t *testing.T) {
	// YM2612 ch0 algo 7 + PSG silent
	ym := setupTestChannel(7)
	psg := newMixTestPSG()
	silencePSG(psg)

	mixed := mixFrame(ym, psg)

	expectedFirst := []int16{
		243, 243, 559, 559, 928, 928, 1335, 1335,
		1789, 1789, 2258, 2258, 2721, 2721, 3194, 3194,
		3538, 3538, 3789, 3789, 3972, 3972, 4105, 4105,
		4202, 4202, 4273, 4273, 4325, 4325, 4363, 4363,
		4390, 4390, 4410, 4410, 4425, 4425, 4435, 4435,
		4443, 4443, 4449, 4449, 4453, 4453, 4456, 4456,
		4458, 4458, 4460, 4460, 4461, 4461, 4462, 4462,
		4462, 4462, 4463, 4463, 4463, 4463, 4463, 4463,
	}
	expectedHash := "2c231e524f18b94a9746a6c6c197878c6d1cf5b6a3af947392e5cb4d45a5b050"

	compareGoldenInt16(t, "Mix_YM2612Only", mixed, expectedFirst, expectedHash)
}

func TestMixGolden_PSGOnly(t *testing.T) {
	// YM2612 no keys + PSG single tone
	ym := NewYM2612()
	psg := newMixTestPSG()
	psgSingleTone(psg)

	mixed := mixFrame(ym, psg)

	expectedFirst := []int16{
		515, 515, 994, 994, 1343, 1343, 1597, 1597,
		1783, 1783, 1918, 1918, 2017, 2017, 2089, 2089,
		2141, 2141, 2179, 2179, 2207, 2207, 2227, 2227,
		2242, 2242, 2253, 2253, 2261, 2261, 2267, 2267,
		2271, 2271, 2274, 2274, 2276, 2276, 2278, 2278,
		2279, 2279, 2280, 2280, 2280, 2280, 2281, 2281,
		2281, 2281, 2281, 2281, 2282, 2282, 2282, 2282,
		2282, 2282, 2282, 2282, 2282, 2282, 2282, 2282,
	}
	expectedHash := "44b52f53a2482b423432825849ca8d2f291569ae9e166d500d1fc2ee1bb32492"

	compareGoldenInt16(t, "Mix_PSGOnly", mixed, expectedFirst, expectedHash)
}

func TestMixGolden_BothActive(t *testing.T) {
	// YM2612 ch0 algo 7 + PSG tone
	ym := setupTestChannel(7)
	psg := newMixTestPSG()
	psgSingleTone(psg)

	mixed := mixFrame(ym, psg)

	expectedFirst := []int16{
		654, 654, 1372, 1372, 2035, 2035, 2657, 2657,
		3267, 3267, 3850, 3850, 4396, 4396, 4929, 4929,
		5317, 5317, 5600, 5600, 5807, 5807, 5957, 5957,
		6067, 6067, 6147, 6147, 6205, 6205, 6248, 6248,
		6279, 6279, 6301, 6301, 6318, 6318, 6330, 6330,
		6338, 6338, 6345, 6345, 6349, 6349, 6353, 6353,
		6355, 6355, 6357, 6357, 6358, 6358, 6359, 6359,
		6360, 6360, 6361, 6361, 6361, 6361, 6361, 6361,
	}
	expectedHash := "5d517df1d75c5cc3364ee9144b38c095424dde91446a8d732ad9d2a5c4885d5e"

	compareGoldenInt16(t, "Mix_BothActive", mixed, expectedFirst, expectedHash)
}

func TestMixGolden_Clipping(t *testing.T) {
	// YM2612 all 6 channels at max + PSG at max volume to force clipping
	ym := setupMaxOutputYM2612()
	psg := newMixTestPSG()

	// PSG: all 3 tone channels at max volume, low frequency for sustained output
	psg.Write(0x80 | 0x0E) // Ch0 tone low
	psg.Write(0x0F)        // Ch0 tone high -> 254
	psg.Write(0x90 | 0x00) // Ch0 vol=0 (max)
	psg.Write(0xA0 | 0x0E) // Ch1 tone low
	psg.Write(0x0F)        // Ch1 tone high -> 254
	psg.Write(0xB0 | 0x00) // Ch1 vol=0 (max)
	psg.Write(0xC0 | 0x0E) // Ch2 tone low
	psg.Write(0x1F)        // Ch2 tone high -> 0x1FE
	psg.Write(0xD0 | 0x00) // Ch2 vol=0 (max)
	psg.Write(0xFF)        // Noise vol=15 (off)

	mixed := mixFrame(ym, psg)

	expectedFirst := []int16{
		2169, 2169, 4894, 4894, 7712, 7712, 10599, 10599,
		13641, 13641, 16690, 16690, 19642, 19642, 22600, 22600,
		24757, 24757, 26329, 26329, 27475, 27475, 28311, 28311,
		28920, 28920, 29364, 29364, 29687, 29687, 29923, 29923,
		30095, 30095, 30221, 30221, 30312, 30312, 30379, 30379,
		30427, 30427, 30463, 30463, 30489, 30489, 30507, 30507,
		30521, 30521, 30531, 30531, 30538, 30538, 30544, 30544,
		30548, 30548, 30550, 30550, 30552, 30552, 30554, 30554,
	}
	expectedHash := "ac94e75d5b4422ca9b8420462c5d91cb9b96bccc9edf4ae0a27bbf56326720ce"

	compareGoldenInt16(t, "Mix_Clipping", mixed, expectedFirst, expectedHash)
}

func TestMixGolden_AsymmetricStereo(t *testing.T) {
	// YM2612 ch0 algo 7 panned left-only + PSG mono tone
	ym := setupTestChannel(7)
	// Override pan to left-only
	ym.WritePort(0, 0xB4)
	ym.WritePort(1, 0x80) // panL=true, panR=false

	psg := newMixTestPSG()
	psgSingleTone(psg)

	mixed := mixFrame(ym, psg)

	expectedFirst := []int16{
		654, 515, 1372, 994, 2035, 1343, 2657, 1597,
		3267, 1783, 3850, 1918, 4396, 2017, 4929, 2089,
		5317, 2141, 5600, 2179, 5807, 2207, 5957, 2227,
		6067, 2242, 6147, 2253, 6205, 2261, 6248, 2267,
		6279, 2271, 6301, 2274, 6318, 2276, 6330, 2278,
		6338, 2279, 6345, 2280, 6349, 2280, 6353, 2281,
		6355, 2281, 6357, 2281, 6358, 2282, 6359, 2282,
		6360, 2282, 6361, 2282, 6361, 2282, 6361, 2282,
	}
	expectedHash := "3f945d177c615d442b50912df783f8936eee0aab94bd3e15c3bbb4acfbd56f17"

	compareGoldenInt16(t, "Mix_AsymmetricStereo", mixed, expectedFirst, expectedHash)
}
