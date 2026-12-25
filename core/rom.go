// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"encoding/binary"
	"fmt"
	"strings"
)

// ValidateSystemType checks that the ROM contains a recognized Genesis system
// type string at offset $100-$10F.
func ValidateSystemType(rom []byte) error {
	if len(rom) < 0x110 {
		return fmt.Errorf("ROM too short to contain system type header (%d bytes)", len(rom))
	}

	sysType := strings.TrimRight(string(rom[0x100:0x110]), " ")
	switch sysType {
	case "SEGA MEGA DRIVE", "SEGA GENESIS":
		return nil
	default:
		return fmt.Errorf("unrecognized system type: %q", sysType)
	}
}

// Header product code field ($180-$18D): usually a 2-letter type ("GM"
// for games) and a space, then the serial and its -VV version suffix,
// padded with spaces. Some carts omit the type and start the field with
// the serial ("MK-1136       ").
const (
	productCodeStart = 0x180
	productCodeEnd   = 0x18E
	productTypeLen   = 3 // type letters and the space after them
)

// ProductNumber returns the cartridge serial from the ROM header product
// code at $180-$18D, with the type (when present) removed, spaces and NUL
// bytes dropped and leading dashes trimmed ("GM G-4098  -00" gives
// "G-4098-00", "MK-1136       " gives "MK-1136", "GM -T-69046-00" gives
// "T-69046-00"). Some carts, retail ones included, have NUL bytes in the
// field, usually as its last byte ("GM T139066-00\x00" gives
// "T139066-00"). It returns false when the ROM is too short to hold the
// field, the field holds any other byte that is not printable ASCII, no
// serial remains, or the serial is not a valid product number: a character
// other than a letter, digit or one of - . , _ (the only characters
// found in real headers), or a trailing dot. Prototypes often carry
// such placeholders ("??-????-00").
func ProductNumber(rom []byte) (string, bool) {
	if len(rom) < productCodeEnd {
		return "", false
	}
	field := rom[productCodeStart:productCodeEnd]
	for _, c := range field {
		if c != 0 && (c < 0x20 || c > 0x7E) {
			return "", false
		}
	}
	if hasProductType(field) {
		field = field[productTypeLen:]
	}
	var b strings.Builder
	for _, c := range field {
		if c != ' ' && c != 0 {
			b.WriteByte(c)
		}
	}
	pn := strings.TrimLeft(b.String(), "-")
	if pn == "" || pn[len(pn)-1] == '.' {
		return "", false
	}
	for i := 0; i < len(pn); i++ {
		if !isProductNumberChar(pn[i]) {
			return "", false
		}
	}
	return pn, true
}

// isProductNumberChar reports whether c may appear in a product number.
func isProductNumberChar(c byte) bool {
	switch {
	case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		return true
	}
	return c == '-' || c == '.' || c == ',' || c == '_'
}

// hasProductType reports whether the product code field starts with a
// type: two letters followed by a space.
func hasProductType(field []byte) bool {
	isLetter := func(c byte) bool { return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }
	return isLetter(field[0]) && isLetter(field[1]) && field[2] == ' '
}

// ValidateChecksum verifies the ROM header checksum at offset $18E-$18F.
// The checksum is the 16-bit sum of all big-endian words from $200 to end of ROM.
func ValidateChecksum(rom []byte) error {
	if len(rom) < 0x200 {
		return fmt.Errorf("ROM too short to validate checksum (%d bytes)", len(rom))
	}

	expected := binary.BigEndian.Uint16(rom[0x18E:0x190])

	var computed uint16
	data := rom[0x200:]
	// Sum complete 16-bit words
	for i := 0; i+1 < len(data); i += 2 {
		computed += binary.BigEndian.Uint16(data[i : i+2])
	}
	// Odd trailing byte treated as high byte with low byte = 0
	if len(data)%2 != 0 {
		computed += uint16(data[len(data)-1]) << 8
	}

	if computed != expected {
		return fmt.Errorf("checksum mismatch: header=%04X computed=%04X", expected, computed)
	}
	return nil
}

// Header fields used by the checksum fix.
const (
	checksumStart  = 0x200 // first byte the checksum covers
	checksumOffset = 0x18E // header checksum word
	romEndOffset   = 0x1A4 // header ROM end address (inclusive)
)

// fixChecksum recomputes the header checksum of a ROM that was changed
// after loading and stores it at $18E, so a game that checks its ROM
// against the header at boot accepts the changes. The sum covers the
// big-endian words from $200 through the header's ROM end address, or the
// end of the data when that comes first; an odd trailing byte counts as a
// high byte. Nothing is changed when the ROM is shorter than $200 or the
// header's end address is before $200.
func fixChecksum(rom []byte) {
	if len(rom) < checksumStart {
		return
	}
	end := uint64(binary.BigEndian.Uint32(rom[romEndOffset:romEndOffset+4])) + 1
	if end <= checksumStart {
		return
	}
	end = min(end, uint64(len(rom)))

	var sum uint16
	data := rom[checksumStart:end]
	for i := 0; i+1 < len(data); i += 2 {
		sum += binary.BigEndian.Uint16(data[i : i+2])
	}
	if len(data)%2 != 0 {
		sum += uint16(data[len(data)-1]) << 8
	}
	binary.BigEndian.PutUint16(rom[checksumOffset:checksumOffset+2], sum)
}
