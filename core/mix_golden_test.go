// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"math"
	"testing"

	"github.com/user-none/go-chip-sn76489"
)

// mixBuffers replicates the mixing logic from emulator.go lines 191-209.
// YM2612 produces stereo L/R pairs, PSG produces mono samples.
func mixBuffers(ym2612Samples []int16, psgBuf []float32, psgCount int) []int16 {
	ymPairs := len(ym2612Samples) / 2
	mixCount := ymPairs
	if psgCount < mixCount {
		mixCount = psgCount
	}

	var out []int16

	for i := 0; i < mixCount; i++ {
		fmL := int32(ym2612Samples[i*2])
		fmR := int32(ym2612Samples[i*2+1])
		psgVal := int32(psgBuf[i])
		mixL := clampInt32(fmL+psgVal, -32768, 32767)
		mixR := clampInt32(fmR+psgVal, -32768, 32767)
		out = append(out, int16(mixL), int16(mixR))
	}

	// Append remaining YM2612 stereo samples
	if ymPairs > mixCount {
		out = append(out, ym2612Samples[mixCount*2:]...)
	}

	// Append remaining PSG samples as stereo (mono duplicated)
	for i := mixCount; i < psgCount; i++ {
		s := int16(psgBuf[i])
		out = append(out, s, s)
	}

	return out
}

func lowPassStereo(buf []int16) []int16 {
	var prevL, prevR float64
	for i := 0; i < len(buf); i += 2 {
		inL := float64(buf[i])
		inR := float64(buf[i+1])
		prevL = lpfAlpha*inL + (1-lpfAlpha)*prevL
		prevR = lpfAlpha*inR + (1-lpfAlpha)*prevR
		buf[i] = int16(math.Round(prevL))
		buf[i+1] = int16(math.Round(prevR))
	}
	return buf
}

// --- Mix Golden Tests ---

func TestMixGolden_YM2612Only(t *testing.T) {
	// YM2612 ch0 algo 7 + PSG silent
	ym := setupTestChannel(7)
	psg := sn76489.New(3579545, 48000, 1024, sn76489.Sega)
	psg.SetGain(1898.0)

	// Silence all PSG channels
	psg.Write(0x9F)
	psg.Write(0xBF)
	psg.Write(0xDF)
	psg.Write(0xFF)

	// Generate one frame
	cyclesPerScanline := (7670454 / 60) / 262
	z80CyclesPerScanline := (3579545 / 60) / 262
	psg.ResetBuffer()
	for i := 0; i < 262; i++ {
		ym.GenerateSamples(cyclesPerScanline)
		psg.Run(z80CyclesPerScanline)
	}

	ymBuf := ym.GetBuffer()
	psgBuf, psgCount := psg.GetBuffer()
	mixed := lowPassStereo(mixBuffers(ymBuf, psgBuf, psgCount))

	expectedFirst := []int16{
		382, 382, 799, 799, 1241, 1241, 1720, 1720,
		2208, 2208, 2685, 2685, 3167, 3167, 3518, 3518,
		3775, 3775, 3962, 3962, 4098, 4098, 4197, 4197,
		4269, 4269, 4322, 4322, 4361, 4361, 4389, 4389,
		4409, 4409, 4424, 4424, 4435, 4435, 4443, 4443,
		4448, 4448, 4453, 4453, 4456, 4456, 4458, 4458,
		4460, 4460, 4461, 4461, 4462, 4462, 4462, 4462,
		4463, 4463, 4463, 4463, 4463, 4463, 4464, 4464,
	}
	expectedHash := "3a3040f0271a898609c6f505b6836b4d563e8ddbc8d8a1e3590f7aca8d32fcc1"

	compareGoldenInt16(t, "Mix_YM2612Only", mixed, expectedFirst, expectedHash)
}

func TestMixGolden_PSGOnly(t *testing.T) {
	// YM2612 no keys + PSG single tone
	ym := NewYM2612(7670454, 48000)
	psg := sn76489.New(3579545, 48000, 1024, sn76489.Sega)
	psg.SetGain(1898.0)

	// PSG: ch0 ~440Hz, vol=0 (max), others silent
	psg.Write(0x80 | 0x0E)
	psg.Write(0x0F)
	psg.Write(0x90 | 0x00)
	psg.Write(0xBF)
	psg.Write(0xDF)
	psg.Write(0xFF)

	// Generate one frame
	cyclesPerScanline := (7670454 / 60) / 262
	z80CyclesPerScanline := (3579545 / 60) / 262
	psg.ResetBuffer()
	for i := 0; i < 262; i++ {
		ym.GenerateSamples(cyclesPerScanline)
		psg.Run(z80CyclesPerScanline)
	}

	ymBuf := ym.GetBuffer()
	psgBuf, psgCount := psg.GetBuffer()
	mixed := lowPassStereo(mixBuffers(ymBuf, psgBuf, psgCount))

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
	expectedHash := "1390a53875ecffa9d3d519aaf8cb6748782f920ae5fe4ed80995caac01e7cb29"

	compareGoldenInt16(t, "Mix_PSGOnly", mixed, expectedFirst, expectedHash)
}

func TestMixGolden_BothActive(t *testing.T) {
	// YM2612 ch0 algo 7 + PSG tone
	ym := setupTestChannel(7)
	psg := sn76489.New(3579545, 48000, 1024, sn76489.Sega)
	psg.SetGain(1898.0)

	// PSG: ch0 ~440Hz, vol=0 (max), others silent
	psg.Write(0x80 | 0x0E)
	psg.Write(0x0F)
	psg.Write(0x90 | 0x00)
	psg.Write(0xBF)
	psg.Write(0xDF)
	psg.Write(0xFF)

	// Generate one frame
	cyclesPerScanline := (7670454 / 60) / 262
	z80CyclesPerScanline := (3579545 / 60) / 262
	psg.ResetBuffer()
	for i := 0; i < 262; i++ {
		ym.GenerateSamples(cyclesPerScanline)
		psg.Run(z80CyclesPerScanline)
	}

	ymBuf := ym.GetBuffer()
	psgBuf, psgCount := psg.GetBuffer()
	mixed := lowPassStereo(mixBuffers(ymBuf, psgBuf, psgCount))

	expectedFirst := []int16{
		792, 792, 1612, 1612, 2349, 2349, 3042, 3042,
		3686, 3686, 4277, 4277, 4842, 4842, 5254, 5254,
		5554, 5554, 5773, 5773, 5933, 5933, 6049, 6049,
		6134, 6134, 6196, 6196, 6241, 6241, 6274, 6274,
		6298, 6298, 6315, 6315, 6328, 6328, 6337, 6337,
		6344, 6344, 6349, 6349, 6352, 6352, 6355, 6355,
		6357, 6357, 6358, 6358, 6359, 6359, 6360, 6360,
		6361, 6361, 6361, 6361, 6361, 6361, 6361, 6361,
	}
	expectedHash := "b9dab231c58ec5da34b83cb490e810c2ca597e7c2f069a96673ef37da0e08f5c"

	compareGoldenInt16(t, "Mix_BothActive", mixed, expectedFirst, expectedHash)
}

func TestMixGolden_Clipping(t *testing.T) {
	// YM2612 all 6 channels at max + PSG at max volume to force clipping
	ym := setupMaxOutputYM2612()
	psg := sn76489.New(3579545, 48000, 1024, sn76489.Sega)
	psg.SetGain(1898.0)

	// PSG: all 3 tone channels at max volume, low frequency for sustained output
	psg.Write(0x80 | 0x0E) // Ch0 tone low
	psg.Write(0x0F)        // Ch0 tone high -> 254
	psg.Write(0x90 | 0x00) // Ch0 vol=0 (max)
	psg.Write(0xA0 | 0x0E) // Ch1 tone low
	psg.Write(0x0F)        // Ch1 tone high -> 254
	psg.Write(0xB0 | 0x00) // Ch1 vol=0 (max)
	psg.Write(0xC0 | 0x0E) // Ch2 tone low
	psg.Write(0x1F)        // Ch2 tone high -> 254+256=510? No: 0x0FE
	psg.Write(0xD0 | 0x00) // Ch2 vol=0 (max)
	psg.Write(0xFF)        // Noise vol=15 (off)

	// Generate one frame
	cyclesPerScanline := (7670454 / 60) / 262
	z80CyclesPerScanline := (3579545 / 60) / 262
	psg.ResetBuffer()
	for i := 0; i < 262; i++ {
		ym.GenerateSamples(cyclesPerScanline)
		psg.Run(z80CyclesPerScanline)
	}

	ymBuf := ym.GetBuffer()
	psgBuf, psgCount := psg.GetBuffer()
	mixed := lowPassStereo(mixBuffers(ymBuf, psgBuf, psgCount))

	expectedFirst := []int16{
		3002, 3002, 6333, 6333, 9594, 9594, 12908, 12908,
		16156, 16156, 19253, 19253, 22316, 22316, 24550, 24550,
		26178, 26178, 27365, 27365, 28230, 28230, 28861, 28861,
		29321, 29321, 29656, 29656, 29901, 29901, 30079, 30079,
		30209, 30209, 30303, 30303, 30372, 30372, 30423, 30423,
		30459, 30459, 30486, 30486, 30506, 30506, 30520, 30520,
		30530, 30530, 30538, 30538, 30543, 30543, 30547, 30547,
		30550, 30550, 30552, 30552, 30554, 30554, 30555, 30555,
	}
	expectedHash := "777824c8f24feacdea40a547fc5b78d9e908205d5a696677dae1a1a27fa97a9d"

	compareGoldenInt16(t, "Mix_Clipping", mixed, expectedFirst, expectedHash)
}

func TestMixGolden_ExtraYM2612Samples(t *testing.T) {
	// Generate YM2612 for more scanlines than PSG to produce extra FM samples
	ym := setupTestChannel(7)
	psg := sn76489.New(3579545, 48000, 1024, sn76489.Sega)
	psg.SetGain(1898.0)

	// PSG: single tone
	psg.Write(0x80 | 0x0E)
	psg.Write(0x0F)
	psg.Write(0x90 | 0x00)
	psg.Write(0xBF)
	psg.Write(0xDF)
	psg.Write(0xFF)

	cyclesPerScanline := (7670454 / 60) / 262
	z80CyclesPerScanline := (3579545 / 60) / 262

	psg.ResetBuffer()
	// Run YM2612 for 262 scanlines but PSG for only 200
	for i := 0; i < 262; i++ {
		ym.GenerateSamples(cyclesPerScanline)
		if i < 200 {
			psg.Run(z80CyclesPerScanline)
		}
	}

	ymBuf := ym.GetBuffer()
	psgBuf, psgCount := psg.GetBuffer()
	mixed := lowPassStereo(mixBuffers(ymBuf, psgBuf, psgCount))

	expectedFirst := []int16{
		792, 792, 1612, 1612, 2349, 2349, 3042, 3042,
		3686, 3686, 4277, 4277, 4842, 4842, 5254, 5254,
		5554, 5554, 5773, 5773, 5933, 5933, 6049, 6049,
		6134, 6134, 6196, 6196, 6241, 6241, 6274, 6274,
		6298, 6298, 6315, 6315, 6328, 6328, 6337, 6337,
		6344, 6344, 6349, 6349, 6352, 6352, 6355, 6355,
		6357, 6357, 6358, 6358, 6359, 6359, 6360, 6360,
		6361, 6361, 6361, 6361, 6361, 6361, 6361, 6361,
	}
	expectedHash := "9b16dffe2feaf7e87937c9dae52c841d4271acf8ef13864fa1156939a228a88d"

	compareGoldenInt16(t, "Mix_ExtraYM2612Samples", mixed, expectedFirst, expectedHash)
}

func TestMixGolden_ExtraPSGSamples(t *testing.T) {
	// Generate PSG for more scanlines than YM2612 to produce extra PSG samples
	ym := setupTestChannel(7)
	psg := sn76489.New(3579545, 48000, 1024, sn76489.Sega)
	psg.SetGain(1898.0)

	// PSG: single tone
	psg.Write(0x80 | 0x0E)
	psg.Write(0x0F)
	psg.Write(0x90 | 0x00)
	psg.Write(0xBF)
	psg.Write(0xDF)
	psg.Write(0xFF)

	cyclesPerScanline := (7670454 / 60) / 262
	z80CyclesPerScanline := (3579545 / 60) / 262

	psg.ResetBuffer()
	// Run YM2612 for 200 scanlines but PSG for 262
	for i := 0; i < 262; i++ {
		if i < 200 {
			ym.GenerateSamples(cyclesPerScanline)
		}
		psg.Run(z80CyclesPerScanline)
	}

	ymBuf := ym.GetBuffer()
	psgBuf, psgCount := psg.GetBuffer()
	mixed := lowPassStereo(mixBuffers(ymBuf, psgBuf, psgCount))

	expectedFirst := []int16{
		792, 792, 1612, 1612, 2349, 2349, 3042, 3042,
		3686, 3686, 4277, 4277, 4842, 4842, 5254, 5254,
		5554, 5554, 5773, 5773, 5933, 5933, 6049, 6049,
		6134, 6134, 6196, 6196, 6241, 6241, 6274, 6274,
		6298, 6298, 6315, 6315, 6328, 6328, 6337, 6337,
		6344, 6344, 6349, 6349, 6352, 6352, 6355, 6355,
		6357, 6357, 6358, 6358, 6359, 6359, 6360, 6360,
		6361, 6361, 6361, 6361, 6361, 6361, 6361, 6361,
	}
	expectedHash := "11c82f95204c29f7fe7731fe933c20dfd75a8b996463eaa22f430cecf58bb759"

	compareGoldenInt16(t, "Mix_ExtraPSGSamples", mixed, expectedFirst, expectedHash)
}

func TestMixGolden_AsymmetricStereo(t *testing.T) {
	// YM2612 ch0 algo 7 panned left-only + PSG mono tone
	ym := setupTestChannel(7)
	// Override pan to left-only
	ym.WritePort(0, 0xB4)
	ym.WritePort(1, 0x80) // panL=true, panR=false

	psg := sn76489.New(3579545, 48000, 1024, sn76489.Sega)
	psg.SetGain(1898.0)

	// PSG: ch0 ~440Hz, vol=0 (max), others silent
	psg.Write(0x80 | 0x0E)
	psg.Write(0x0F)
	psg.Write(0x90 | 0x00)
	psg.Write(0xBF)
	psg.Write(0xDF)
	psg.Write(0xFF)

	// Generate one frame per-scanline
	cyclesPerScanline := (7670454 / 60) / 262
	z80CyclesPerScanline := (3579545 / 60) / 262
	psg.ResetBuffer()
	for i := 0; i < 262; i++ {
		ym.GenerateSamples(cyclesPerScanline)
		psg.Run(z80CyclesPerScanline)
	}

	ymBuf := ym.GetBuffer()
	psgBuf, psgCount := psg.GetBuffer()
	mixed := lowPassStereo(mixBuffers(ymBuf, psgBuf, psgCount))

	expectedFirst := []int16{
		792, 515, 1612, 994, 2349, 1343, 3042, 1597,
		3686, 1783, 4277, 1918, 4842, 2017, 5254, 2089,
		5554, 2141, 5773, 2179, 5933, 2207, 6049, 2227,
		6134, 2242, 6196, 2253, 6241, 2261, 6274, 2267,
		6298, 2271, 6315, 2274, 6328, 2276, 6337, 2278,
		6344, 2279, 6349, 2280, 6352, 2280, 6355, 2281,
		6357, 2281, 6358, 2281, 6359, 2282, 6360, 2282,
		6361, 2282, 6361, 2282, 6361, 2282, 6361, 2282,
	}
	expectedHash := "9fc1d85df70fb51cd7674049efc6a3b58ca44ce3a82388e96546ed3216763f73"

	compareGoldenInt16(t, "Mix_AsymmetricStereo", mixed, expectedFirst, expectedHash)
}
