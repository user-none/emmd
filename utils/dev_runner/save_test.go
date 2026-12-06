// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"hash/crc32"
	"path/filepath"
	"testing"

	"github.com/user-none/emmd/adapter"
)

func TestResolveSavePath(t *testing.T) {
	rom := []byte("test rom data")
	crc := fmt.Sprintf("%08x", crc32.ChecksumIEEE(rom))

	if got := resolveSavePath("", rom); got != "" {
		t.Errorf("empty arg = %q, want empty", got)
	}
	if got, want := resolveSavePath(".", rom), filepath.Join(".", crc+".srm"); got != want {
		t.Errorf("directory arg = %q, want %q", got, want)
	}
	if got := resolveSavePath("game.srm", rom); got != "game.srm" {
		t.Errorf("file arg = %q, want game.srm", got)
	}
}

func TestAudioSampleRateMatchesCore(t *testing.T) {
	if rate := (&adapter.Factory{}).SystemInfo().SampleRate; rate != audioSampleRate {
		t.Errorf("core sample rate %d, dev_runner audio %d", rate, audioSampleRate)
	}
}
