// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"path/filepath"
	"testing"

	"github.com/user-none/emmd/adapter"
)

// serialROM builds a ROM whose header product code field holds field.
func serialROM(field string) []byte {
	rom := make([]byte, 0x200)
	copy(rom[0x180:], field)
	return rom
}

func TestResolveSavePath(t *testing.T) {
	rom := serialROM("GM T-25046 -00")

	if got := resolveSavePath("", rom); got != "" {
		t.Errorf("empty arg = %q, want empty", got)
	}
	if got, want := resolveSavePath(".", rom), filepath.Join(".", "T-25046-00.srm"); got != want {
		t.Errorf("directory arg = %q, want %q", got, want)
	}
	if got := resolveSavePath("game.srm", rom); got != "game.srm" {
		t.Errorf("file arg = %q, want game.srm", got)
	}
}

func TestResolveSavePathNoUsableProductNumber(t *testing.T) {
	roms := map[string][]byte{
		"short ROM": make([]byte, 0x100),
		"blank":     serialROM("GM            "),
		"separator": serialROM("GM T-1/2   -00"),
		"backslash": serialROM("GM T-1\\2   -00"),
		"dot dot":   serialROM("GM ..         "),
	}
	for name, rom := range roms {
		if got := resolveSavePath(".", rom); got != "" {
			t.Errorf("%s: directory arg = %q, want empty", name, got)
		}
	}
	if got := resolveSavePath("game.srm", roms["short ROM"]); got != "game.srm" {
		t.Errorf("file arg = %q, want game.srm", got)
	}
}

func TestAudioSampleRateMatchesCore(t *testing.T) {
	if rate := (&adapter.Factory{}).SystemInfo().SampleRate; rate != audioSampleRate {
		t.Errorf("core sample rate %d, dev_runner audio %d", rate, audioSampleRate)
	}
}
