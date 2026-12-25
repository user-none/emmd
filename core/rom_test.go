// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"encoding/binary"
	"strings"
	"testing"
)

// makeValidationROM builds a ROM with the given system type at $100 and
// a valid checksum. The ROM is 0x400 bytes so there is data after $200
// for the checksum to cover.
func makeValidationROM(sysType string) []byte {
	rom := make([]byte, 0x400)

	// Fill system type field with spaces, then copy the string
	for i := 0x100; i < 0x110; i++ {
		rom[i] = ' '
	}
	copy(rom[0x100:0x110], []byte(sysType))

	// Put some data after $200 so checksum isn't trivially zero
	rom[0x200] = 0x01
	rom[0x201] = 0x23
	rom[0x300] = 0x45
	rom[0x301] = 0x67

	// Compute and store valid checksum
	var sum uint16
	for i := 0x200; i+1 < len(rom); i += 2 {
		sum += binary.BigEndian.Uint16(rom[i : i+2])
	}
	binary.BigEndian.PutUint16(rom[0x18E:0x190], sum)

	return rom
}

func TestValidateSystemType_MegaDrive(t *testing.T) {
	rom := makeValidationROM("SEGA MEGA DRIVE")
	if err := ValidateSystemType(rom); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestValidateSystemType_Genesis(t *testing.T) {
	rom := makeValidationROM("SEGA GENESIS")
	if err := ValidateSystemType(rom); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestValidateSystemType_Invalid(t *testing.T) {
	rom := makeValidationROM("NOT A GENESIS")
	if err := ValidateSystemType(rom); err == nil {
		t.Error("expected error for invalid system type, got nil")
	}
}

func TestValidateSystemType_TooShort(t *testing.T) {
	rom := make([]byte, 0x100)
	if err := ValidateSystemType(rom); err == nil {
		t.Error("expected error for short ROM, got nil")
	}
}

func TestValidateChecksum_Valid(t *testing.T) {
	rom := makeValidationROM("SEGA MEGA DRIVE")
	if err := ValidateChecksum(rom); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestValidateChecksum_Invalid(t *testing.T) {
	rom := makeValidationROM("SEGA MEGA DRIVE")
	// Corrupt one byte in the data area
	rom[0x200] = 0xFF
	if err := ValidateChecksum(rom); err == nil {
		t.Error("expected error for bad checksum, got nil")
	}
}

func TestValidateChecksum_TooShort(t *testing.T) {
	rom := make([]byte, 0x100)
	if err := ValidateChecksum(rom); err == nil {
		t.Error("expected error for short ROM, got nil")
	}
}

func TestValidateChecksum_OddLength(t *testing.T) {
	// Create a ROM with an odd number of bytes after $200
	rom := make([]byte, 0x203)
	for i := 0x100; i < 0x110; i++ {
		rom[i] = ' '
	}
	copy(rom[0x100:0x110], []byte("SEGA MEGA DRIVE"))

	rom[0x200] = 0xAA
	rom[0x201] = 0xBB
	rom[0x202] = 0xCC // odd trailing byte: treated as 0xCC00

	var sum uint16
	sum += binary.BigEndian.Uint16(rom[0x200:0x202]) // 0xAABB
	sum += uint16(rom[0x202]) << 8                   // 0xCC00
	binary.BigEndian.PutUint16(rom[0x18E:0x190], sum)

	if err := ValidateChecksum(rom); err != nil {
		t.Errorf("expected nil for odd-length ROM, got %v", err)
	}
}

// productCodeROM builds a ROM of the given size with field copied to the
// product code at $180.
func productCodeROM(size int, field string) []byte {
	rom := make([]byte, size)
	copy(rom[productCodeStart:], field)
	return rom
}

func TestProductNumber_KnownSerials(t *testing.T) {
	tests := []struct {
		field string
		want  string
	}{
		{"GM MK-1354 -00", "MK-1354-00"},
		{"GM T-239056-00", "T-239056-00"},
		{"GM T-25103 -00", "T-25103-00"},
		{"GM T-12046 -00", "T-12046-00"},
		{"GM G-4098  -00", "G-4098-00"},
		{"GM 00001009-00", "00001009-00"},
		{"GM T-95166-00 ", "T-95166-00"},
		{"GM T-25046 -00", "T-25046-00"},
		{"GM MK-1070 -50", "MK-1070-50"},
		{"GM G-5523  -00", "G-5523-00"},
		{"MK-1136       ", "MK-1136"},
	}
	for _, tt := range tests {
		got, ok := ProductNumber(productCodeROM(0x200, tt.field))
		if !ok || got != tt.want {
			t.Errorf("%q: got %q, %v; want %q, true", tt.field, got, ok, tt.want)
		}
	}
}

func TestProductNumber_ShortROM(t *testing.T) {
	for _, size := range []int{0, 0x17F, 0x180, 0x18D} {
		if got, ok := ProductNumber(make([]byte, size)); ok {
			t.Errorf("size 0x%X: got %q, true; want false", size, got)
		}
	}
}

func TestProductNumber_ExactLength(t *testing.T) {
	rom := productCodeROM(productCodeEnd, "GM T-25046 -00")
	if got, ok := ProductNumber(rom); !ok || got != "T-25046-00" {
		t.Errorf("got %q, %v; want T-25046-00, true", got, ok)
	}
}

func TestProductNumber_Type(t *testing.T) {
	tests := []struct {
		field string
		want  string
	}{
		{"AI T-12345 -00", "T-12345-00"},
		{"gm T-12345 -00", "T-12345-00"},
		{"G-4100        ", "G-4100"},
		{"T-15083       ", "T-15083"},
		{"00001009-00   ", "00001009-00"},
		{"GMT-12345-00  ", "GMT-12345-00"},
	}
	for _, tt := range tests {
		got, ok := ProductNumber(productCodeROM(0x200, tt.field))
		if !ok || got != tt.want {
			t.Errorf("%q: got %q, %v; want %q, true", tt.field, got, ok, tt.want)
		}
	}
}

func TestProductNumber_LeadingDash(t *testing.T) {
	tests := []struct {
		field string
		want  string
	}{
		{"GM -T-69046-00", "T-69046-00"},
		{"GM -T-69046-50", "T-69046-50"},
		{"GM --T-1234-00", "T-1234-00"},
		{"-T-1234-00    ", "T-1234-00"},
		{"GM - T-1234-00", "T-1234-00"},
		{"GM -0         ", "0"},
	}
	for _, tt := range tests {
		got, ok := ProductNumber(productCodeROM(0x200, tt.field))
		if !ok || got != tt.want {
			t.Errorf("%q: got %q, %v; want %q, true", tt.field, got, ok, tt.want)
		}
	}
}

func TestProductNumber_AllowedPunctuation(t *testing.T) {
	tests := []struct {
		field string
		want  string
	}{
		{"GM T-12016,0.0", "T-12016,0.0"},
		{"GM_T-08105600 ", "GM_T-08105600"},
		{"BIOSver2.11   ", "BIOSver2.11"},
		{"GM G-40861.00 ", "G-40861.00"},
		{"GM T-40___-00 ", "T-40___-00"},
	}
	for _, tt := range tests {
		got, ok := ProductNumber(productCodeROM(0x200, tt.field))
		if !ok || got != tt.want {
			t.Errorf("%q: got %q, %v; want %q, true", tt.field, got, ok, tt.want)
		}
	}
}

func TestProductNumber_Rejected(t *testing.T) {
	fields := []string{
		"GM ??-????-00 ",
		"GM ACLD???-00 ",
		"******???-00  ",
		"PROGRAMERBy:  ",
		"GM T-.oOOo.   ",
		"GM .          ",
		"GM ..         ",
		"GM -          ",
		"GM - - -      ",
	}
	for _, field := range fields {
		if got, ok := ProductNumber(productCodeROM(0x200, field)); ok {
			t.Errorf("%q: got %q, true; want false", field, got)
		}
	}
	for _, c := range "\"'*<>?|/\\:;`!#$%&()+=@[]^{}~" {
		field := "GM T-12" + string(c) + "46 -00"
		if got, ok := ProductNumber(productCodeROM(0x200, field)); ok {
			t.Errorf("%q: got %q, true; want false", field, got)
		}
	}
}

func TestProductNumber_NoSerial(t *testing.T) {
	for _, field := range []string{"              ", "GM            "} {
		if got, ok := ProductNumber(productCodeROM(0x200, field)); ok {
			t.Errorf("%q: got %q, true; want false", field, got)
		}
	}
}

func TestProductNumber_NUL(t *testing.T) {
	tests := []struct {
		field string
		want  string
	}{
		{"GM T139066-00\x00", "T139066-00"},
		{"GM T-23016   \x00", "T-23016"},
		{"GM G4031  -00\x00", "G4031-00"},
		{"SF-001\x00\x00\x00\x00\x00\x00\x00\x00", "SF-001"},
		{"GM T\x00\x00\x00\x0043 -00", "T43-00"},
		{"\x00GM-1234-00\x00\x00\x00", "GM-1234-00"},
	}
	for _, tt := range tests {
		got, ok := ProductNumber(productCodeROM(0x200, tt.field))
		if !ok || got != tt.want {
			t.Errorf("%q: got %q, %v; want %q, true", tt.field, got, ok, tt.want)
		}
	}
	for _, field := range []string{
		strings.Repeat("\x00", 14),
		"GM \x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00",
		"g\x00\x01\x98B9\x00\xFFp\x01#\xFC\xC0\x00",
	} {
		if got, ok := ProductNumber(productCodeROM(0x200, field)); ok {
			t.Errorf("%q: got %q, true; want false", field, got)
		}
	}
}

func TestProductNumber_InvalidBytes(t *testing.T) {
	for _, c := range []byte{0x01, 0x1F, 0x7F, 0x80, 0xFF} {
		for _, pos := range []int{0, 5, 13} {
			rom := productCodeROM(0x200, "GM T-25046 -00")
			rom[productCodeStart+pos] = c
			if got, ok := ProductNumber(rom); ok {
				t.Errorf("byte 0x%02X at %d: got %q, true; want false", c, pos, got)
			}
		}
	}
}

// checksumROM returns a ROM of size bytes with the given header ROM end
// address and words 0x0102, 0x0304 at $200
func checksumROM(size int, end uint32) []byte {
	rom := make([]byte, size)
	binary.BigEndian.PutUint32(rom[0x1A4:0x1A8], end)
	copy(rom[0x200:], []byte{0x01, 0x02, 0x03, 0x04})
	return rom
}

func TestFixChecksum(t *testing.T) {
	rom := checksumROM(0x400, 0x3FF)
	fixChecksum(rom)
	if got := binary.BigEndian.Uint16(rom[0x18E:0x190]); got != 0x0406 {
		t.Errorf("checksum = %04X, want 0406", got)
	}
}

func TestFixChecksum_StopsAtHeaderEnd(t *testing.T) {
	rom := checksumROM(0x400, 0x201)
	rom[0x300] = 0xFF
	fixChecksum(rom)
	if got := binary.BigEndian.Uint16(rom[0x18E:0x190]); got != 0x0102 {
		t.Errorf("checksum = %04X, want 0102 (only $200-$201)", got)
	}
}

func TestFixChecksum_OddEnd(t *testing.T) {
	rom := checksumROM(0x400, 0x202)
	fixChecksum(rom)
	if got := binary.BigEndian.Uint16(rom[0x18E:0x190]); got != 0x0402 {
		t.Errorf("checksum = %04X, want 0402 (0102 + 0300)", got)
	}
}

func TestFixChecksum_HeaderEndPastData(t *testing.T) {
	rom := checksumROM(0x204, 0xFFFFFFFF)
	fixChecksum(rom)
	if got := binary.BigEndian.Uint16(rom[0x18E:0x190]); got != 0x0406 {
		t.Errorf("checksum = %04X, want 0406", got)
	}
}

func TestFixChecksum_NotChanged(t *testing.T) {
	rom := checksumROM(0x400, 0x1FF)
	rom[0x18E], rom[0x18F] = 0xAB, 0xCD
	fixChecksum(rom)
	if rom[0x18E] != 0xAB || rom[0x18F] != 0xCD {
		t.Errorf("header end before $200: checksum changed to %02X%02X", rom[0x18E], rom[0x18F])
	}
	short := make([]byte, 0x1FF)
	fixChecksum(short)
}
