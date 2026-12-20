// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/user-none/emmd/core"
)

// dumpTestState serializes a core running a blank ROM with a serial, so
// the test follows the real container layout.
func dumpTestState(t *testing.T) []byte {
	t.Helper()
	rom := make([]byte, 0x10000)
	copy(rom[0x180:], "GM T-25046 -00")
	emu := core.NewEmulator()
	emu.SetRom(rom)
	emu.Start()
	defer emu.Close()
	emu.RunFrame()
	state, err := emu.Serialize()
	if err != nil {
		t.Fatalf("Serialize: %v", err)
	}
	return state
}

func TestWriteStateDump(t *testing.T) {
	state := dumpTestState(t)
	base := t.TempDir()
	if err := writeStateDump(state, base); err != nil {
		t.Fatalf("writeStateDump: %v", err)
	}

	dirs, err := filepath.Glob(filepath.Join(base, "dump-*"))
	if err != nil || len(dirs) != 1 {
		t.Fatalf("dump directories = %v (%v), want one", dirs, err)
	}
	dir := dirs[0]

	saved, err := os.ReadFile(filepath.Join(dir, "save.state"))
	if err != nil || !bytes.Equal(saved, state) {
		t.Fatalf("save.state does not match the serialized state (%v)", err)
	}

	hdr, err := os.ReadFile(filepath.Join(dir, "header.txt"))
	if err != nil {
		t.Fatalf("header.txt: %v", err)
	}
	for _, want := range []string{"version: 3\n", "gameID: \"T-25046-00\"\n", " ok\n"} {
		if !strings.Contains(string(hdr), want) {
			t.Errorf("header.txt missing %q:\n%s", want, hdr)
		}
	}

	for _, tag := range []string{"M68K", "Z80", "PSG", "WRAM", "Z80_RAM", "SRAM", "EEPROM", "BUS", "VDP", "YM2612", "IO", "EMU"} {
		if info, err := os.Stat(filepath.Join(dir, tag)); err != nil || !info.IsDir() {
			t.Errorf("chunk directory %s missing (%v)", tag, err)
		}
	}
	wram, err := os.ReadFile(filepath.Join(dir, "WRAM", "data.bin"))
	if err != nil || len(wram) != 64*1024 {
		t.Errorf("WRAM/data.bin: %d bytes (%v), want 65536", len(wram), err)
	}
}

// TestExplodeStateRejects covers states that are truncated or carry
// names that would place a file outside the dump directory.
func TestExplodeStateRejects(t *testing.T) {
	header := func(body []byte) []byte {
		s := []byte(dumpStateMagic)
		s = binary.BigEndian.AppendUint32(s, 3)
		s = append(s, 0)
		s = binary.BigEndian.AppendUint32(s, 0)
		return append(s, body...)
	}
	chunk := func(tag string, payload []byte) []byte {
		var c [dumpStateTagLen]byte
		copy(c[:], tag)
		b := binary.BigEndian.AppendUint32(c[:], uint32(len(payload)))
		return append(b, payload...)
	}
	field := func(name string, data []byte) []byte {
		b := append([]byte{uint8(len(name))}, name...)
		b = binary.BigEndian.AppendUint32(b, uint32(len(data)))
		return append(b, data...)
	}

	cases := map[string][]byte{
		"short":           []byte("EMMD"),
		"bad magic":       append([]byte("XXXXXXXX"), make([]byte, 16)...),
		"chunk truncated": header(make([]byte, 10)),
		"chunk overrun":   header(chunk("VDP", []byte{1, 2, 3})[:dumpStateTagLen+4+1]),
		"tag parent":      header(chunk("..", nil)),
		"tag separator":   header(chunk("a/b", nil)),
		"field parent":    header(chunk("VDP", field("../x", []byte{1}))),
		"field overrun":   header(chunk("VDP", field("regs", []byte{1})[:6])),
	}
	for name, state := range cases {
		dir := t.TempDir()
		if _, _, err := explodeState(state, dir); err == nil {
			t.Errorf("%s: explodeState accepted the state", name)
		}
	}
}
