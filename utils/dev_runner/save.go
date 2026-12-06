// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/user-none/emmd/core"
)

// resolveSavePath turns the user's -save argument into the actual file
// path the emulator should read from on start and write to on close.
// If the argument is empty, returns "" (save handling disabled). If
// the argument names an existing directory, the file inside it is
// <product number>.srm, the ROM header serial the desktop UI uses as the
// game ID; a ROM without a product number usable as a file name gets ""
// (save handling disabled). If the argument names anything else (an
// existing file or a path that doesn't yet exist), it is used verbatim.
func resolveSavePath(arg string, rom []byte) string {
	if arg == "" {
		return ""
	}
	if info, err := os.Stat(arg); err == nil && info.IsDir() {
		pn, ok := core.ProductNumber(rom)
		if !ok || strings.ContainsAny(pn, `/\`) || pn == "." || pn == ".." {
			log.Printf("Warning: ROM has no usable product number; pass a save file path instead of a directory")
			return ""
		}
		return filepath.Join(arg, pn+".srm")
	}
	return arg
}

// loadSaveFile reads the file at path and feeds it to the emulator via
// SetSRAM. A missing file is fine - writeSaveFile creates it on close.
// Any other read error is logged and skipped.
func loadSaveFile(emu *core.Emulator, path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		log.Printf("Warning: failed to read save file %q: %v", path, err)
		return
	}
	emu.SetSRAM(data)
}

// writeSaveFile writes the emulator's current SRAM to the given path.
// Logs and continues on error so close-time failures don't mask other
// shutdown work.
func writeSaveFile(emu *core.Emulator, path string) {
	if err := os.WriteFile(path, emu.GetSRAM(), 0644); err != nil {
		log.Printf("Warning: failed to write save file %q: %v", path, err)
	}
}
