// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package adapter

import (
	"github.com/user-none/eblitui/coreif"
	"github.com/user-none/emmd"
	"github.com/user-none/emmd/core"
)

// Factory implements CoreFactory for the Mega Drive / Genesis emulator.
type Factory struct{}

// SystemInfo returns system metadata for UI configuration.
func (f *Factory) SystemInfo() coreif.SystemInfo {
	return coreif.SystemInfo{
		ConsoleName:  "Sega Mega Drive / Genesis",
		Extensions:   []string{".md", ".bin", ".gen"},
		ScreenWidth:  core.ScreenWidth,
		ScreenHeight: core.MaxScreenHeight,
		// NTSC pixel aspect ratio for H40 mode (32:35).
		// The Genesis master clock is 53.693175 MHz. In H40, the pixel
		// clock is master/8 and 320 active pixels span 2560 master clocks
		// (47.68 us). BT.601 defines 720 active samples at 13.5 MHz
		// (53.33 us) for a 4:3 NTSC display. The PAR is the ratio of
		// these active times scaled by the sample counts:
		// PAR = (2560/53693175) / (720/13500000) * (720/320)
		//     = 32/35
		// H32 (256px) and H40 (320px) share the same 2560 master clock
		// active time, so H32 pixels are wider: 32/35 * 320/256 = 8/7.
		// This is the H40 value; the emulator reports each frame's own
		// ratio through coreif.AspectProvider.
		// The PAL master clock (53.203424 MHz) differs by <1%, producing
		// a negligible PAR difference, so this value is used for both.
		PixelAspectRatio: 32.0 / 35.0,
		SampleRate:       48000,
		Buttons: []coreif.Button{
			{Name: "A", ID: 4, DefaultKey: "J", DefaultPad: "X"},
			{Name: "B", ID: 5, DefaultKey: "K", DefaultPad: "A"},
			{Name: "C", ID: 6, DefaultKey: "L", DefaultPad: "B"},
			{Name: "X", ID: 8, DefaultKey: "U", DefaultPad: "L1"},
			{Name: "Y", ID: 9, DefaultKey: "I", DefaultPad: "Y"},
			{Name: "Z", ID: 10, DefaultKey: "O", DefaultPad: "R1"},
			{Name: "Start", ID: 7, DefaultKey: "Enter", DefaultPad: "Start"},
		},
		Players: 2,
		CoreOptions: []coreif.CoreOption{
			{
				Key:         "six_button",
				Label:       "6-Button Controller",
				Description: "Enable 6-button controller mode",
				Type:        coreif.CoreOptionBool,
				Default:     "false",
				Category:    coreif.CoreOptionCategoryInput,
				PerGame:     true,
			},
		},
		CoreName:        emmd.CoreName,
		CoreVersion:     emmd.Version,
		SerializeSize:   core.SerializeSize(),
		BigEndianMemory: true,
	}
}

// CreateEmulator creates a new emulator instance. Cartridge content is
// provided afterwards via CartridgeSlot.SetRom.
func (f *Factory) CreateEmulator() coreif.Emulator {
	e := core.NewEmulator()
	return &e
}

// CartridgeInfo returns the cartridge's product number from the ROM
// header, and false when the header holds no usable product number.
func (f *Factory) CartridgeInfo(rom []byte) (coreif.CartridgeInfo, bool) {
	pn, ok := core.ProductNumber(rom)
	if !ok {
		return coreif.CartridgeInfo{}, false
	}
	return coreif.CartridgeInfo{ProductNumber: pn}, true
}
