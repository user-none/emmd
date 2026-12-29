// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package adapter

import (
	"testing"

	"github.com/user-none/eblitui/coreif"
	"github.com/user-none/emmd"
	"github.com/user-none/emmd/core"
)

func TestSystemInfo(t *testing.T) {
	info := (&Factory{}).SystemInfo()

	if info.ConsoleName != "Sega Mega Drive / Genesis" {
		t.Errorf("ConsoleName = %q", info.ConsoleName)
	}
	if info.ScreenWidth != core.ScreenWidth || info.ScreenHeight != core.MaxScreenHeight {
		t.Errorf("screen = %dx%d, want %dx%d", info.ScreenWidth, info.ScreenHeight, core.ScreenWidth, core.MaxScreenHeight)
	}
	if info.SampleRate != 48000 {
		t.Errorf("SampleRate = %d, want 48000", info.SampleRate)
	}
	if info.Players != 2 {
		t.Errorf("Players = %d, want 2", info.Players)
	}
	if !info.BigEndianMemory {
		t.Error("BigEndianMemory = false, want true")
	}
	if info.Disc {
		t.Error("Disc = true, want false")
	}
	if info.CoreName != emmd.CoreName || info.CoreVersion != emmd.Version {
		t.Errorf("core = %q %q, want %q %q", info.CoreName, info.CoreVersion, emmd.CoreName, emmd.Version)
	}
	if info.SerializeSize != core.SerializeSize() {
		t.Errorf("SerializeSize = %d, want %d", info.SerializeSize, core.SerializeSize())
	}
	if len(info.Extensions) == 0 {
		t.Error("Extensions is empty")
	}
}

func TestSystemInfoButtonsUnique(t *testing.T) {
	info := (&Factory{}).SystemInfo()
	seen := make(map[int]string)
	for _, b := range info.Buttons {
		if b.ID < 4 {
			t.Errorf("button %s uses d-pad bit %d", b.Name, b.ID)
		}
		if prev, ok := seen[b.ID]; ok {
			t.Errorf("buttons %s and %s share bit %d", prev, b.Name, b.ID)
		}
		seen[b.ID] = b.Name
	}
}

func TestSystemInfoSixButtonOption(t *testing.T) {
	info := (&Factory{}).SystemInfo()
	for _, o := range info.CoreOptions {
		if o.Key == "six_button" {
			if o.Type != coreif.CoreOptionBool || o.Category != coreif.CoreOptionCategoryInput {
				t.Errorf("six_button option = %+v", o)
			}
			if o.Default != "false" {
				t.Errorf("six_button Default = %q, want false (most owners had the 3-button pad)", o.Default)
			}
			if !o.PerGame {
				t.Error("six_button PerGame = false, want true")
			}
			return
		}
	}
	t.Error("six_button option missing")
}

func TestCreateEmulatorInterfaces(t *testing.T) {
	emu := (&Factory{}).CreateEmulator()
	defer emu.Close()

	if _, ok := emu.(coreif.Memory); !ok {
		t.Error("emulator does not implement coreif.Memory")
	}
	if _, ok := emu.(coreif.SaveStater); !ok {
		t.Error("emulator does not implement coreif.SaveStater")
	}
	if _, ok := emu.(coreif.BatterySaver); !ok {
		t.Error("emulator does not implement coreif.BatterySaver")
	}
	if _, ok := emu.(coreif.AspectProvider); !ok {
		t.Error("emulator does not implement coreif.AspectProvider")
	}
	if _, ok := emu.(coreif.GameROM); !ok {
		t.Error("emulator does not implement coreif.GameROM")
	}
	if _, ok := emu.(coreif.Resetter); !ok {
		t.Error("emulator does not implement coreif.Resetter")
	}
}

func TestCartridgeInfo(t *testing.T) {
	var f coreif.CoreFactory = &Factory{}
	id, ok := f.(coreif.CartridgeIdentifier)
	if !ok {
		t.Fatal("Factory does not implement coreif.CartridgeIdentifier")
	}

	rom := make([]byte, 0x200)
	copy(rom[0x180:], "GM G-4098  -00")
	info, ok := id.CartridgeInfo(rom)
	if !ok || info.ProductNumber != "G-4098-00" {
		t.Errorf("got %+v, %v; want G-4098-00, true", info, ok)
	}

	if info, ok := id.CartridgeInfo(make([]byte, 0x100)); ok {
		t.Errorf("short ROM: got %+v, true; want false", info)
	}
}
