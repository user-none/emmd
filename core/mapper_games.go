// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// mapperGames holds the CRC-32 (IEEE) of the whole ROM, as loaded, of each
// cartridge with the bank switching registers at $A130F3-$A130FF
// (genesis_system_reference.md section 2.2). The header cannot identify
// them: Super Street Fighter II gives $3FFFFF as its ROM end. Only exact
// dumps match; any other ROM is read without bank switching.
var mapperGames = map[uint32]bool{
	0x165DEFBF: true, // Super Street Fighter II (USA)
	0x682C192F: true, // Super Street Fighter II (Europe)
	0xD8EEB2BD: true, // Super Street Fighter II - The New Challengers (Japan)
	0x0BDCCC83: true, // Super Street Fighter II (USA) (Virtual Console)
	0xBFDE41C8: true, // Super Street Fighter II (Europe) (Virtual Console)
	0xEA6E8AFC: true, // Super Street Fighter II - The New Challengers (Japan) (Virtual Console)
}
