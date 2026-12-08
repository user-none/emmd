// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package gamedata

import (
	"io/fs"
	"strings"
	"testing"
)

// metadataFiles returns the product numbers of the embedded metadata files
func metadataFiles(t *testing.T) []string {
	t.Helper()
	entries, err := fs.ReadDir(Metadata, metadataDir)
	if err != nil {
		t.Fatalf("read embedded metadata: %v", err)
	}
	var serials []string
	for _, e := range entries {
		if serial, ok := strings.CutSuffix(e.Name(), ".json"); ok && !e.IsDir() {
			serials = append(serials, serial)
		}
	}
	return serials
}

func TestGameMetadata_EveryFileDecodes(t *testing.T) {
	serials := metadataFiles(t)
	if len(serials) == 0 {
		t.Fatal("no embedded metadata files")
	}
	var src MetadataSource
	for _, serial := range serials {
		m, ok := src.GameMetadata(serial)
		if !ok {
			t.Errorf("%s: does not decode", serial)
			continue
		}
		if m.Serial != serial {
			t.Errorf("%s: serial field is %q", serial, m.Serial)
		}
		if m.Title == "" {
			t.Errorf("%s: no title", serial)
		}
	}
}

func TestGameMetadata_Unknown(t *testing.T) {
	var src MetadataSource
	for _, serial := range []string{"", "NOT-A-SERIAL", "../metadata/MK-1079-00"} {
		if _, ok := src.GameMetadata(serial); ok {
			t.Errorf("GameMetadata(%q) found an entry", serial)
		}
	}
}

func TestAllGameMetadata(t *testing.T) {
	serials := metadataFiles(t)
	all := MetadataSource{}.AllGameMetadata()
	if len(all) != len(serials) {
		t.Fatalf("AllGameMetadata has %d entries, want %d", len(all), len(serials))
	}
	for _, serial := range serials {
		if m, ok := all[serial]; !ok || m.Serial != serial {
			t.Errorf("%s: missing or wrong entry", serial)
		}
	}
}
