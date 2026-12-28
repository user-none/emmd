// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "testing"

// TestCartGames_Entries checks that every entry says something, and nothing
// that cannot be on one cartridge. CRC uniqueness is enforced by the compiler
// (duplicate map keys).
func TestCartGames_Entries(t *testing.T) {
	var eeproms, srams, mappers, layouts, regions int
	for crc, info := range cartGames {
		if info == (cartInfo{}) {
			t.Errorf("CRC %08X: empty entry", crc)
		}
		if c := info.eeprom; c != nil {
			eeproms++
			if info.sram != nil {
				t.Errorf("CRC %08X: EEPROM and SRAM", crc)
			}
			if info.mapper {
				t.Errorf("CRC %08X: EEPROM and bank switching", crc)
			}
			// Size and page are powers of two, the page inside the memory.
			if c.size&(c.size-1) != 0 || c.page&(c.page-1) != 0 || c.page > c.size {
				t.Errorf("CRC %08X: EEPROM size %d page %d", crc, c.size, c.page)
			}
		}
		if r := info.sram; r != nil {
			srams++
			if info.mapper {
				t.Errorf("CRC %08X: undeclared SRAM and bank switching", crc)
			}
			if r.start < 0x200000 || r.end < r.start || r.end >= cartROMAreaSize {
				t.Errorf("CRC %08X: SRAM $%06X-$%06X", crc, r.start, r.end)
			}
		}
		if info.mapper {
			mappers++
		}
		if l := info.layout; l != (romLayout{}) {
			layouts++
			if info.mapper {
				t.Errorf("CRC %08X: ROM in two parts and bank switching", crc)
			}
			if l.base <= l.split || l.base >= cartROMAreaSize {
				t.Errorf("CRC %08X: layout %+v", crc, l)
			}
		}
		if info.region != ConsoleUnknown {
			regions++
		}
	}
	if eeproms != 83 || srams != 29 || mappers != 6 || layouts != 3 || regions != 1 {
		t.Errorf("%d EEPROM, %d SRAM, %d mapper, %d layout, %d region entries; want 83, 29, 6, 3, 1",
			eeproms, srams, mappers, layouts, regions)
	}
}

func TestCartGames_Region(t *testing.T) {
	// Back to the Future Part III (Europe)
	if got := cartGames[0x2737F92E].region; got != ConsoleEurope {
		t.Errorf("CRC 2737F92E: region %v, want ConsoleEurope", got)
	}
}

func TestCartGames_EEPROM(t *testing.T) {
	for crc, want := range map[uint32]*eepromConfig{
		0x0D901482: &eepromConfig1, // Wonder Boy in Monster World (USA, Europe)
		0xE9FFCB37: &eepromConfig3, // NBA Jam - Tournament Edition (World)
		0x3ED83362: &eepromConfig6, // Bill Walsh College Football (USA, Europe)
		0x68865F6F: &eepromConfig9, // Shane Warne Cricket (Australia)
	} {
		if got := cartGames[crc].eeprom; got != want {
			t.Errorf("CRC %08X: %+v, want %+v", crc, got, *want)
		}
	}
}

func TestCartGames_SRAM(t *testing.T) {
	for want, crcs := range map[sramRange][]uint32{
		{0x200001, 0x2003FF}: {
			0x92F0929E, // Sonic & Knuckles + Sonic The Hedgehog 3 (Europe)
			0x0C06AA82, // Sonic & Knuckles + Sonic The Hedgehog 3 (Japan)
			0x63522553, // Sonic & Knuckles + Sonic The Hedgehog 3 (USA)
		},
		{0x200001, 0x203FFF}: {
			0x44E3BFFF, // Buck Rogers - Countdown to Doomsday
			0xB9075385, // College Football USA 96
			0x012591F9, // FIFA Soccer 95 (Korea)
			0xA33D5803, // FIFA Soccer 97
			0xF509145F, // Might and Magic - Gates to Another World
			0x0D486ED5, // NFL Football '94 Starring Joe Montana
			0x0489FF8E, // PGA Tour Golf
			0xD550C928, // Starflight
			0x599BE386, // Super Hydlide (Japan)
		},
		{0x200001, 0x20FFFF}: {
			0xA4F2F011, // Al Michaels Announces HardBall III
			0xE051EA62, // Madden NFL 98
		},
		{0x200000, 0x203FFF}: {
			0x23473A8A, // NBA Live 98
			0x779C1244, // NBA Live Nong-gu 95
			0x8135702C, // NHL 96
		},
		{0x200000, 0x20FFFF}: {
			0x7B64CD98, // NHL 98
		},
	} {
		for _, crc := range crcs {
			if r := cartGames[crc].sram; r == nil || *r != want {
				t.Errorf("CRC %08X: %+v, want $%06X-$%06X", crc, r, want.start, want.end)
			}
		}
	}
}

func TestCartGames_Mapper(t *testing.T) {
	for _, crc := range []uint32{0x165DEFBF, 0x682C192F, 0xD8EEB2BD, 0x0BDCCC83, 0xBFDE41C8, 0xEA6E8AFC} {
		if !cartGames[crc].mapper {
			t.Errorf("CRC %08X: no bank switching", crc)
		}
	}
}

// TestCartGames_Layout checks that the second part of each ROM ends inside the
// cartridge area.
func TestCartGames_Layout(t *testing.T) {
	for crc, want := range map[uint32]struct {
		layout romLayout
		size   uint32
	}{
		0x9E5BE31B: {romLayout{0x200000, 0x300000}, 0x300000},
		0x5396796F: {romLayout{0x200000, 0x300000}, 0x300000},
		0x5DD28DD7: {romLayout{0x40000, 0x100000}, 0x80000},
	} {
		got := cartGames[crc].layout
		if got != want.layout {
			t.Errorf("CRC %08X: %+v, want %+v", crc, got, want.layout)
		}
		if end := got.base + want.size - got.split; end > cartROMAreaSize {
			t.Errorf("CRC %08X: ROM ends at $%06X", crc, end-1)
		}
	}
}
