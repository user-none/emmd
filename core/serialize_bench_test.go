// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "testing"

// benchROM returns a minimal ROM with a cartridge serial and 32 KB of
// declared SRAM ($200000-$207FFF), so the benchmark covers the SRAM path.
func benchROM() []byte {
	rom := make([]byte, 0x10000)
	rom[1] = 0xFF
	rom[6] = 0x02
	copy(rom[0x180:], "GM T-12345 -00")
	copy(rom[0x1B0:], "RA")
	rom[0x1B2] = 0xF8
	rom[0x1B3] = 0x20
	rom[0x1B5] = 0x20
	rom[0x1B9] = 0x20
	rom[0x1BA] = 0x7F
	rom[0x1BB] = 0xFF
	rom[0x200] = 0x60
	rom[0x201] = 0xFE
	return rom
}

func BenchmarkSerialize(b *testing.B) {
	e := NewEmulator()
	e.SetRom(benchROM())
	e.RunFrame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := e.Serialize(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDeserialize(b *testing.B) {
	e := NewEmulator()
	e.SetRom(benchROM())
	e.RunFrame()
	state, err := e.Serialize()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := e.Deserialize(state); err != nil {
			b.Fatal(err)
		}
	}
}
