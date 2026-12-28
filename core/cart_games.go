// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// cartInfo is what a cartridge has that its ROM header does not tell. The zero
// value is a cartridge that is as its header says.
type cartInfo struct {
	// eeprom is the configuration of the serial EEPROM (eeprom.go). A
	// cartridge with an EEPROM has no SRAM, whatever its header declares.
	eeprom *eepromConfig

	// sram is the range of SRAM the header does not declare.
	sram *sramRange

	// mapper is set for a cartridge with the bank switching registers at
	// $A130F3-$A130FF (mapper.go).
	mapper bool

	// layout is set for a ROM that is not at consecutive addresses
	// (rom_layout.go).
	layout romLayout

	// region is the console region for a game that does not run in the one
	// its header gives (region.go), otherwise ConsoleUnknown. A game that
	// runs in its header's region has none, even if it was only sold
	// elsewhere.
	region ConsoleRegion
}

// sramRange is the address range of a cartridge's SRAM, as the header's
// start and end addresses at $1B4-$1BB would give it.
type sramRange struct {
	start uint32
	end   uint32
}

// cartGames maps the CRC-32 (IEEE) of a whole ROM, as loaded, to what its
// header does not tell. Only exact dumps match; any other ROM is used as its
// header says.
var cartGames = map[uint32]cartInfo{
	// Bank switching (genesis_system_reference.md section 2.2). The header
	// cannot identify these: Super Street Fighter II gives $3FFFFF as its ROM
	// end.
	0x165DEFBF: {mapper: true}, // Super Street Fighter II (USA)
	0x682C192F: {mapper: true}, // Super Street Fighter II (Europe)
	0xD8EEB2BD: {mapper: true}, // Super Street Fighter II - The New Challengers (Japan)
	0x0BDCCC83: {mapper: true}, // Super Street Fighter II (USA) (Virtual Console)
	0xBFDE41C8: {mapper: true}, // Super Street Fighter II (Europe) (Virtual Console)
	0xEA6E8AFC: {mapper: true}, // Super Street Fighter II - The New Challengers (Japan) (Virtual Console)

	// ROM in two parts (genesis_system_reference.md section 2.2). The
	// header's ROM end address is past the end of the file for these games,
	// but also for some with a normal layout, so it cannot identify them.
	0x9E5BE31B: {layout: romLayout{0x200000, 0x300000}}, // Triple Play 96 (USA)
	0x5396796F: {layout: romLayout{0x200000, 0x300000}}, // Triple Play - Gold Edition (USA)
	0x5DD28DD7: {layout: romLayout{0x40000, 0x100000}},  // QuackShot Starring Donald Duck (World) (En,Ja) (Rev A)

	// Wrong region in the header. Back to the Future Part III tests bit 6
	// (PAL) of the version register $A10001 at $000312 and stops with a black
	// screen on an NTSC console, but its header gives JUE.
	0x2737F92E: {region: ConsoleEurope}, // Back to the Future Part III (Europe)

	// Undeclared SRAM. The Sonic & Knuckles + Sonic The Hedgehog 3 lock-on
	// combinations start with the Sonic & Knuckles header, which declares no
	// SRAM. The SRAM is on the Sonic The Hedgehog 3 cartridge, and its header,
	// at $2001B0 in these ROMs, gives $200001-$2003FF. The game maps it with
	// $A130F1 and accesses it at odd addresses in that range.
	0x92F0929E: {sram: &sramRange{0x200001, 0x2003FF}}, // Sonic & Knuckles + Sonic The Hedgehog 3 (Europe) (Lock-on Combination)
	0x0C06AA82: {sram: &sramRange{0x200001, 0x2003FF}}, // Sonic & Knuckles + Sonic The Hedgehog 3 (Japan) (En) (Lock-on Combination)
	0x63522553: {sram: &sramRange{0x200001, 0x2003FF}}, // Sonic & Knuckles + Sonic The Hedgehog 3 (USA) (Lock-on Combination)

	// Undeclared SRAM on games whose header has no external memory entry. The
	// ranges are from the addresses the games use, or from the header of
	// another release or game in the series that declares it. All are 8-bit
	// SRAM at odd addresses.
	0xA4F2F011: {sram: &sramRange{0x200001, 0x20FFFF}}, // Al Michaels Announces HardBall III (USA, Europe)
	0x44E3BFFF: {sram: &sramRange{0x200001, 0x203FFF}}, // Buck Rogers - Countdown to Doomsday (USA, Europe)
	0xB9075385: {sram: &sramRange{0x200001, 0x203FFF}}, // College Football USA 96 (USA)
	0xE70BD01D: {sram: &sramRange{0x200001, 0x203FFF}}, // College Football USA 96 (USA) (Beta) (1995-06-21)
	0x647DF504: {sram: &sramRange{0x200001, 0x203FFF}}, // FIFA Soccer 2000 (China) (En,Fr,De,Es,It,Sv) (Pirate)
	0x012591F9: {sram: &sramRange{0x200001, 0x203FFF}}, // FIFA Soccer 95 (Korea) (En,Fr,De,Es)
	0xA33D5803: {sram: &sramRange{0x200001, 0x203FFF}}, // FIFA Soccer 97 (USA, Europe) (En,Fr,De,Es,It,Sv)
	0xE051EA62: {sram: &sramRange{0x200001, 0x20FFFF}}, // Madden NFL 98 (USA)
	0xF509145F: {sram: &sramRange{0x200001, 0x203FFF}}, // Might and Magic - Gates to Another World (USA, Europe)
	0x0D486ED5: {sram: &sramRange{0x200001, 0x203FFF}}, // NFL Football '94 Starring Joe Montana (USA)
	0x0489FF8E: {sram: &sramRange{0x200001, 0x203FFF}}, // PGA Tour Golf (USA, Europe)
	0xC1F0B4E1: {sram: &sramRange{0x200001, 0x203FFF}}, // PGA Tour Golf (USA, Europe) (Rev 1)
	0xA948AB7E: {sram: &sramRange{0x200001, 0x203FFF}}, // Pro Yakyuu Super League '91 (Japan)
	0xD550C928: {sram: &sramRange{0x200001, 0x203FFF}}, // Starflight (USA, Europe)
	0x1217DBEA: {sram: &sramRange{0x200001, 0x203FFF}}, // Starflight (USA, Europe) (Rev A)
	0xD7D53DC1: {sram: &sramRange{0x200001, 0x203FFF}}, // Summer Challenge (USA, Europe) (Unl)
	0x599BE386: {sram: &sramRange{0x200001, 0x203FFF}}, // Super Hydlide (Japan)
	0xF9BDF8C5: {sram: &sramRange{0x200001, 0x203FFF}}, // Test Drive II - The Duel (USA, Europe) (Unl)
	0xDBC3ED1C: {sram: &sramRange{0x200001, 0x203FFF}}, // Winter Challenge (USA, Europe) (Unl)
	0xF57C7068: {sram: &sramRange{0x200001, 0x203FFF}}, // Winter Challenge (USA, Europe) (Rev 1)
	0x771ADAFE: {sram: &sramRange{0x200001, 0x203FFF}}, // Winter Challenge (World) (Evercade)
	0x85189825: {sram: &sramRange{0x200001, 0x203FFF}}, // Winter Challenger (China) (En) (Pirate)

	// As above, but these write words starting at $200000, so the range
	// includes that even address.
	0x23473A8A: {sram: &sramRange{0x200000, 0x203FFF}}, // NBA Live 98 (USA)
	0x779C1244: {sram: &sramRange{0x200000, 0x203FFF}}, // NBA Live Nong-gu 95 (Korea)
	0x8135702C: {sram: &sramRange{0x200000, 0x203FFF}}, // NHL 96 (USA, Europe)
	0x7B64CD98: {sram: &sramRange{0x200000, 0x20FFFF}}, // NHL 98 (USA)

	// Serial EEPROM, from docs/eeprom_reference.md section 6.3. The header
	// cannot identify these, and the product number and header checksum repeat
	// across games with different configurations.
	0x98149EAF: {eeprom: &eepromConfig1}, // 16t (Japan) (Game no Kanzume Otokuyou)
	0xCCBCA73F: {eeprom: &eepromConfig1}, // 16t (Japan) (Game no Kanzume Vol. 2) [b]
	0x537F04B6: {eeprom: &eepromConfig1}, // 16t (Japan) (Sega Game Toshokan)
	0x6A39E46D: {eeprom: &eepromConfig1}, // Aworg - Hero in the Sky (Japan) (Game no Kanzume Vol. 2) [b]
	0x069C27C1: {eeprom: &eepromConfig1}, // Aworg - Hero in the Sky (Japan) (Sega Game Toshokan)
	0x4FEF37C8: {eeprom: &eepromConfig1}, // Evander Holyfield's 'Real Deal' Boxing (World)
	0x9778C181: {eeprom: &eepromConfig1}, // Greatest Heavyweights (Europe)
	0x7EF8B162: {eeprom: &eepromConfig1}, // Greatest Heavyweights (Japan) (En)
	0x6E3621D5: {eeprom: &eepromConfig1}, // Greatest Heavyweights (USA)
	0x630F07C6: {eeprom: &eepromConfig1}, // Honoo no Toukyuuji - Dodge Danpei (Japan)
	0x9ED72146: {eeprom: &eepromConfig1}, // Hyper Marbles (Japan) (Game no Kanzume Otokuyou)
	0x7BF840B1: {eeprom: &eepromConfig1}, // Hyper Marbles (Japan) (Game no Kanzume Vol. 1) [b]
	0x83BB2799: {eeprom: &eepromConfig1}, // Hyper Marbles (Japan) (Sega Game Toshokan)
	0x22736650: {eeprom: &eepromConfig1}, // Ikasuze! Koi no Doki Doki Penguin Land MD (Japan) (Game no Kanzume Otokuyou)
	0x0053BFD6: {eeprom: &eepromConfig1}, // Ikasuze! Koi no Doki Doki Penguin Land MD (Japan) (Sega Game Toshokan)
	0xE487088C: {eeprom: &eepromConfig1}, // Kiss Shot (Japan) (Sega Game Toshokan)
	0x3EF4135D: {eeprom: &eepromConfig1}, // Medal City (Japan) (Sega Game Toshokan)
	0xDCF6E8B2: {eeprom: &eepromConfig1}, // Mega Man - The Wily Wars (Europe)
	0x0CD405DB: {eeprom: &eepromConfig1}, // Mega Man - The Wily Wars (USA) (Genesis Mini)
	0x76DF2AE2: {eeprom: &eepromConfig1}, // MegaMind (Japan) (Sega Game Toshokan)
	0xA8D828A0: {eeprom: &eepromConfig1}, // Ninja Burai Densetsu (Japan)
	0xEBEF05A4: {eeprom: &eepromConfig1}, // Paddle Fighter (Japan) (Game no Kanzume Otokuyou)
	0x3D8147E6: {eeprom: &eepromConfig1}, // Paddle Fighter (Japan) (Sega Game Toshokan)
	0xB1E01B9F: {eeprom: &eepromConfig1}, // Phantasy Star II - Amia's Adventure (Japan) (Game no Kanzume Vol. 1)
	0xA3A724AA: {eeprom: &eepromConfig1}, // Phantasy Star II - Amia's Adventure (Japan) (Sega Game Toshokan)
	0x699A64DF: {eeprom: &eepromConfig1}, // Phantasy Star II - Anne's Adventure (Japan) (Game no Kanzume Vol. 2)
	0xFAFA5B6F: {eeprom: &eepromConfig1}, // Phantasy Star II - Anne's Adventure (Japan) (Sega Game Toshokan)
	0xBCCF4FA7: {eeprom: &eepromConfig1}, // Phantasy Star II - Huey's Adventure (Japan) (Game no Kanzume Vol. 1)
	0x1A076F83: {eeprom: &eepromConfig1}, // Phantasy Star II - Huey's Adventure (Japan) (Sega Game Toshokan)
	0xFB5A6AE4: {eeprom: &eepromConfig1}, // Phantasy Star II - Kinds's Adventure (Japan) (Game no Kanzume Vol. 2)
	0xC334F308: {eeprom: &eepromConfig1}, // Phantasy Star II - Kinds's Adventure (Japan) (Sega Game Toshokan)
	0x3D9AD465: {eeprom: &eepromConfig1}, // Phantasy Star II - Nei's Adventure (Japan) (Sega Game Toshokan)
	0x6B5916D2: {eeprom: &eepromConfig1}, // Phantasy Star II - Rudger's Adventure (Japan) (Sega Game Toshokan)
	0x1F83BEB2: {eeprom: &eepromConfig1}, // Phantasy Star II - Shilka's Adventure (Japan) (Sega Game Toshokan)
	0xD40C76D6: {eeprom: &eepromConfig1}, // Phantasy Star II - Yushis's Adventure (Japan) (Sega Game Toshokan)
	0xA6557FAA: {eeprom: &eepromConfig1}, // Putter Golf (Japan) (Game no Kanzume Otokuyou)
	0x20F168A6: {eeprom: &eepromConfig1}, // Putter Golf (Japan) (Sega Game Toshokan)
	0xB20272EA: {eeprom: &eepromConfig1}, // Pyramid Magic (Japan) (Game no Kanzume Otokuyou)
	0x306D839E: {eeprom: &eepromConfig1}, // Pyramid Magic (Japan) (Sega Game Toshokan)
	0xC9DDAC72: {eeprom: &eepromConfig1}, // Pyramid Magic II (Japan) (Sega Game Toshokan)
	0x8329820A: {eeprom: &eepromConfig1}, // Pyramid Magic III (Japan) (Sega Game Toshokan)
	0x153A3AFA: {eeprom: &eepromConfig1}, // Pyramid Magic Special (Japan) (Sega Game Toshokan)
	0x107CBF61: {eeprom: &eepromConfig1}, // Renzhe Wu lei Chuanshuo (China) (Pirate)
	0xFAE3D720: {eeprom: &eepromConfig1}, // Riddle Wired (Japan) (Sega Game Toshokan)
	0xFDF23EFF: {eeprom: &eepromConfig1}, // Robot Battler (Japan) (Sega Game Toshokan)
	0x85C956EF: {eeprom: &eepromConfig1}, // Rockman - Mega World (Japan)
	0xE8F5668E: {eeprom: &eepromConfig1}, // Rockman - Mega World (Japan) (Mega Drive Mini)
	0xC185C819: {eeprom: &eepromConfig1}, // Sega Game Toshokan (Japan) (En) (Rev A) (Program)
	0xA6D7E02D: {eeprom: &eepromConfig1}, // Shi no Meikyuu - Labyrinth of Death (Japan) (Sega Game Toshokan)
	0x62D8A0E7: {eeprom: &eepromConfig1}, // Sonic Eraser (Japan) (Sega Game Toshokan)
	0x733D2EB3: {eeprom: &eepromConfig1}, // Teddy Boy Blues (Japan) (Sega Game Toshokan)
	0xF8288DE1: {eeprom: &eepromConfig1}, // Turma da Monica na Terra dos Monstros (Brazil)
	0x45A50F96: {eeprom: &eepromConfig1}, // Wonder Boy V - Monster World III (Japan, Korea) (Ja)
	0x0D901482: {eeprom: &eepromConfig1}, // Wonder Boy in Monster World (USA, Europe)
	0xA6C6305A: {eeprom: &eepromConfig2}, // NBA Jam (Japan) (En)
	0x10FA248F: {eeprom: &eepromConfig2}, // NBA Jam (USA, Europe)
	0xEB8360E6: {eeprom: &eepromConfig2}, // NBA Jam (USA, Europe) (Rev 1)
	0x4385E366: {eeprom: &eepromConfig3}, // Blockbuster World Video Game Championship II (USA)
	0xE9FFCB37: {eeprom: &eepromConfig3}, // NBA Jam - Tournament Edition (World)
	0x21979ABB: {eeprom: &eepromConfig3}, // NFL Quarterback Club (World)
	0xD5A37CAB: {eeprom: &eepromConfig4}, // NFL Quarterback Club 96 (USA, Europe)
	0x96A42431: {eeprom: &eepromConfig5}, // College Slam (USA)
	0x863E0950: {eeprom: &eepromConfig5}, // Frank Thomas Big Hurt Baseball (USA, Europe)
	0x3ED83362: {eeprom: &eepromConfig6}, // Bill Walsh College Football (USA, Europe)
	0xCA323B3E: {eeprom: &eepromConfig6}, // John Madden Football '93 (USA, Europe)
	0x6756D749: {eeprom: &eepromConfig6}, // John Madden Football '93 (USA, Europe) (Rev 1)
	0xCA534B1A: {eeprom: &eepromConfig6}, // John Madden Football - Championship Edition (USA)
	0xCBBF4262: {eeprom: &eepromConfig6}, // NHLPA Hockey 93 (USA, Europe)
	0xF361D0BF: {eeprom: &eepromConfig6}, // NHLPA Hockey 93 (USA, Europe) (Rev 1)
	0xEFA0D2CB: {eeprom: &eepromConfig6}, // NHLPA Hockey 93 (USA, Europe) (Rev 2)
	0x41FCC497: {eeprom: &eepromConfig6}, // Rings of Power (USA, Europe)
	0x408CF5C3: {eeprom: &eepromConfig7}, // Brian Lara Cricket (Australia)
	0x90F5C2B7: {eeprom: &eepromConfig7}, // Brian Lara Cricket (Europe)
	0xB33D01BC: {eeprom: &eepromConfig7}, // Micro Machines - Military (Europe) (Beta)
	0xB3ABB15E: {eeprom: &eepromConfig7}, // Micro Machines - Military (Europe) (J-Cart)
	0x42BFB7EB: {eeprom: &eepromConfig7}, // Micro Machines 2 - Turbo Tournament (Europe)
	0x01C22A5D: {eeprom: &eepromConfig7}, // Micro Machines 2 - Turbo Tournament (Europe) (Beta 1)
	0x51C9F851: {eeprom: &eepromConfig7}, // Micro Machines 2 - Turbo Tournament (Europe) (Beta 2)
	0x7492B1DE: {eeprom: &eepromConfig8}, // Micro Machines - Turbo Tournament 96 (Europe) (J-Cart)
	0x23319D0D: {eeprom: &eepromConfig8}, // Micro Machines - Turbo Tournament 96 (Europe) (Rev 1) (J-Cart)
	0xFA3024AF: {eeprom: &eepromConfig9}, // Brian Lara Cricket 96 (Europe)
	0xFE52F7E1: {eeprom: &eepromConfig9}, // Brian Lara Cricket 96 (Europe) (Rev 1)
	0x68865F6F: {eeprom: &eepromConfig9}, // Shane Warne Cricket (Australia)
}
