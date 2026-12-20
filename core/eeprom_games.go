// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// Serial EEPROM configurations and the games that use them, from
// docs/eeprom_reference.md section 6.3. Each game is identified by the
// CRC-32 (IEEE) of the whole ROM as loaded: the header cannot identify
// them, and the product number and header checksum repeat across games
// with different configurations (section 6.3). Only exact dumps match; any
// other ROM keeps the SRAM handling from its header.
var (
	// 1: wiring A, word address only, 128 bytes, 4-byte page (X24C01).
	eepromConfig1 = eepromConfig{wiring: eepromWiringA, form: eepromWordOnly, size: 128, page: 4}
	// 2: wiring B, one address byte, 256 bytes, 8-byte page (24C02).
	eepromConfig2 = eepromConfig{wiring: eepromWiringB, form: eepromOneByte, size: 256, page: 8}
	// 3: wiring C, one address byte, 256 bytes, 8-byte page (24C02).
	eepromConfig3 = eepromConfig{wiring: eepromWiringC, form: eepromOneByte, size: 256, page: 8}
	// 4: wiring C, block bits and one address byte, 2 KB, 16-byte page (AT24C16A).
	eepromConfig4 = eepromConfig{wiring: eepromWiringC, form: eepromOneByte, size: 2048, page: 16}
	// 5: wiring C, two address bytes, 8 KB, 32-byte page (24C64).
	eepromConfig5 = eepromConfig{wiring: eepromWiringC, form: eepromTwoByte, size: 8192, page: 32}
	// 6: wiring D, word address only, 128 bytes, 4-byte page (X24C01).
	eepromConfig6 = eepromConfig{wiring: eepromWiringD, form: eepromWordOnly, size: 128, page: 4}
	// 7: wiring E, block bits and one address byte, 1 KB, 16-byte page (AT24C08A).
	eepromConfig7 = eepromConfig{wiring: eepromWiringE, form: eepromOneByte, size: 1024, page: 16}
	// 8: wiring E, block bits and one address byte, 2 KB, 16-byte page (AT24C16A).
	eepromConfig8 = eepromConfig{wiring: eepromWiringE, form: eepromOneByte, size: 2048, page: 16}
	// 9: wiring E, two address bytes, 8 KB, 64-byte page (24C65, see the
	// page write in eeprom.go).
	eepromConfig9 = eepromConfig{wiring: eepromWiringE, form: eepromTwoByte, size: 8192, page: 64}
)

// eepromGames maps a ROM's CRC-32 to its EEPROM configuration.
var eepromGames = map[uint32]eepromConfig{
	0x98149EAF: eepromConfig1, // 16t (Japan) (Game no Kanzume Otokuyou)
	0xCCBCA73F: eepromConfig1, // 16t (Japan) (Game no Kanzume Vol. 2) [b]
	0x537F04B6: eepromConfig1, // 16t (Japan) (Sega Game Toshokan)
	0x6A39E46D: eepromConfig1, // Aworg - Hero in the Sky (Japan) (Game no Kanzume Vol. 2) [b]
	0x069C27C1: eepromConfig1, // Aworg - Hero in the Sky (Japan) (Sega Game Toshokan)
	0x4FEF37C8: eepromConfig1, // Evander Holyfield's 'Real Deal' Boxing (World)
	0x9778C181: eepromConfig1, // Greatest Heavyweights (Europe)
	0x7EF8B162: eepromConfig1, // Greatest Heavyweights (Japan) (En)
	0x6E3621D5: eepromConfig1, // Greatest Heavyweights (USA)
	0x630F07C6: eepromConfig1, // Honoo no Toukyuuji - Dodge Danpei (Japan)
	0x9ED72146: eepromConfig1, // Hyper Marbles (Japan) (Game no Kanzume Otokuyou)
	0x7BF840B1: eepromConfig1, // Hyper Marbles (Japan) (Game no Kanzume Vol. 1) [b]
	0x83BB2799: eepromConfig1, // Hyper Marbles (Japan) (Sega Game Toshokan)
	0x22736650: eepromConfig1, // Ikasuze! Koi no Doki Doki Penguin Land MD (Japan) (Game no Kanzume Otokuyou)
	0x0053BFD6: eepromConfig1, // Ikasuze! Koi no Doki Doki Penguin Land MD (Japan) (Sega Game Toshokan)
	0xE487088C: eepromConfig1, // Kiss Shot (Japan) (Sega Game Toshokan)
	0x3EF4135D: eepromConfig1, // Medal City (Japan) (Sega Game Toshokan)
	0xDCF6E8B2: eepromConfig1, // Mega Man - The Wily Wars (Europe)
	0x0CD405DB: eepromConfig1, // Mega Man - The Wily Wars (USA) (Genesis Mini)
	0x76DF2AE2: eepromConfig1, // MegaMind (Japan) (Sega Game Toshokan)
	0xA8D828A0: eepromConfig1, // Ninja Burai Densetsu (Japan)
	0xEBEF05A4: eepromConfig1, // Paddle Fighter (Japan) (Game no Kanzume Otokuyou)
	0x3D8147E6: eepromConfig1, // Paddle Fighter (Japan) (Sega Game Toshokan)
	0xB1E01B9F: eepromConfig1, // Phantasy Star II - Amia's Adventure (Japan) (Game no Kanzume Vol. 1)
	0xA3A724AA: eepromConfig1, // Phantasy Star II - Amia's Adventure (Japan) (Sega Game Toshokan)
	0x699A64DF: eepromConfig1, // Phantasy Star II - Anne's Adventure (Japan) (Game no Kanzume Vol. 2)
	0xFAFA5B6F: eepromConfig1, // Phantasy Star II - Anne's Adventure (Japan) (Sega Game Toshokan)
	0xBCCF4FA7: eepromConfig1, // Phantasy Star II - Huey's Adventure (Japan) (Game no Kanzume Vol. 1)
	0x1A076F83: eepromConfig1, // Phantasy Star II - Huey's Adventure (Japan) (Sega Game Toshokan)
	0xFB5A6AE4: eepromConfig1, // Phantasy Star II - Kinds's Adventure (Japan) (Game no Kanzume Vol. 2)
	0xC334F308: eepromConfig1, // Phantasy Star II - Kinds's Adventure (Japan) (Sega Game Toshokan)
	0x3D9AD465: eepromConfig1, // Phantasy Star II - Nei's Adventure (Japan) (Sega Game Toshokan)
	0x6B5916D2: eepromConfig1, // Phantasy Star II - Rudger's Adventure (Japan) (Sega Game Toshokan)
	0x1F83BEB2: eepromConfig1, // Phantasy Star II - Shilka's Adventure (Japan) (Sega Game Toshokan)
	0xD40C76D6: eepromConfig1, // Phantasy Star II - Yushis's Adventure (Japan) (Sega Game Toshokan)
	0xA6557FAA: eepromConfig1, // Putter Golf (Japan) (Game no Kanzume Otokuyou)
	0x20F168A6: eepromConfig1, // Putter Golf (Japan) (Sega Game Toshokan)
	0xB20272EA: eepromConfig1, // Pyramid Magic (Japan) (Game no Kanzume Otokuyou)
	0x306D839E: eepromConfig1, // Pyramid Magic (Japan) (Sega Game Toshokan)
	0xC9DDAC72: eepromConfig1, // Pyramid Magic II (Japan) (Sega Game Toshokan)
	0x8329820A: eepromConfig1, // Pyramid Magic III (Japan) (Sega Game Toshokan)
	0x153A3AFA: eepromConfig1, // Pyramid Magic Special (Japan) (Sega Game Toshokan)
	0x107CBF61: eepromConfig1, // Renzhe Wu lei Chuanshuo (China) (Pirate)
	0xFAE3D720: eepromConfig1, // Riddle Wired (Japan) (Sega Game Toshokan)
	0xFDF23EFF: eepromConfig1, // Robot Battler (Japan) (Sega Game Toshokan)
	0x85C956EF: eepromConfig1, // Rockman - Mega World (Japan)
	0xE8F5668E: eepromConfig1, // Rockman - Mega World (Japan) (Mega Drive Mini)
	0xC185C819: eepromConfig1, // Sega Game Toshokan (Japan) (En) (Rev A) (Program)
	0xA6D7E02D: eepromConfig1, // Shi no Meikyuu - Labyrinth of Death (Japan) (Sega Game Toshokan)
	0x62D8A0E7: eepromConfig1, // Sonic Eraser (Japan) (Sega Game Toshokan)
	0x733D2EB3: eepromConfig1, // Teddy Boy Blues (Japan) (Sega Game Toshokan)
	0xF8288DE1: eepromConfig1, // Turma da Monica na Terra dos Monstros (Brazil)
	0x45A50F96: eepromConfig1, // Wonder Boy V - Monster World III (Japan, Korea) (Ja)
	0x0D901482: eepromConfig1, // Wonder Boy in Monster World (USA, Europe)
	0xA6C6305A: eepromConfig2, // NBA Jam (Japan) (En)
	0x10FA248F: eepromConfig2, // NBA Jam (USA, Europe)
	0xEB8360E6: eepromConfig2, // NBA Jam (USA, Europe) (Rev 1)
	0x4385E366: eepromConfig3, // Blockbuster World Video Game Championship II (USA)
	0xE9FFCB37: eepromConfig3, // NBA Jam - Tournament Edition (World)
	0x21979ABB: eepromConfig3, // NFL Quarterback Club (World)
	0xD5A37CAB: eepromConfig4, // NFL Quarterback Club 96 (USA, Europe)
	0x96A42431: eepromConfig5, // College Slam (USA)
	0x863E0950: eepromConfig5, // Frank Thomas Big Hurt Baseball (USA, Europe)
	0x3ED83362: eepromConfig6, // Bill Walsh College Football (USA, Europe)
	0xCA323B3E: eepromConfig6, // John Madden Football '93 (USA, Europe)
	0x6756D749: eepromConfig6, // John Madden Football '93 (USA, Europe) (Rev 1)
	0xCA534B1A: eepromConfig6, // John Madden Football - Championship Edition (USA)
	0xCBBF4262: eepromConfig6, // NHLPA Hockey 93 (USA, Europe)
	0xF361D0BF: eepromConfig6, // NHLPA Hockey 93 (USA, Europe) (Rev 1)
	0xEFA0D2CB: eepromConfig6, // NHLPA Hockey 93 (USA, Europe) (Rev 2)
	0x41FCC497: eepromConfig6, // Rings of Power (USA, Europe)
	0x408CF5C3: eepromConfig7, // Brian Lara Cricket (Australia)
	0x90F5C2B7: eepromConfig7, // Brian Lara Cricket (Europe)
	0xB33D01BC: eepromConfig7, // Micro Machines - Military (Europe) (Beta)
	0xB3ABB15E: eepromConfig7, // Micro Machines - Military (Europe) (J-Cart)
	0x42BFB7EB: eepromConfig7, // Micro Machines 2 - Turbo Tournament (Europe)
	0x01C22A5D: eepromConfig7, // Micro Machines 2 - Turbo Tournament (Europe) (Beta 1)
	0x51C9F851: eepromConfig7, // Micro Machines 2 - Turbo Tournament (Europe) (Beta 2)
	0x7492B1DE: eepromConfig8, // Micro Machines - Turbo Tournament 96 (Europe) (J-Cart)
	0x23319D0D: eepromConfig8, // Micro Machines - Turbo Tournament 96 (Europe) (Rev 1) (J-Cart)
	0xFA3024AF: eepromConfig9, // Brian Lara Cricket 96 (Europe)
	0xFE52F7E1: eepromConfig9, // Brian Lara Cricket 96 (Europe) (Rev 1)
	0x68865F6F: eepromConfig9, // Shane Warne Cricket (Australia)
}
