// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/user-none/emmd/adapter"
)

func TestResolvePadAssignment(t *testing.T) {
	tests := []struct {
		name         string
		p1, p2       string
		p1Set, p2Set bool
		want         padAssignment
		wantErr      bool
	}{
		{name: "defaults", p1: "0", p2: "1", want: padAssignment{0, 1}},
		{name: "none", p1: "none", p2: "none", p1Set: true, p2Set: true, want: padAssignment{-1, -1}},
		{name: "p1 steals defaulted p2", p1: "1", p2: "1", p1Set: true, want: padAssignment{1, -1}},
		{name: "p2 steals defaulted p1", p1: "0", p2: "0", p2Set: true, want: padAssignment{-1, 0}},
		{name: "both explicit collide", p1: "2", p2: "2", p1Set: true, p2Set: true, wantErr: true},
		{name: "negative", p1: "-1", p2: "1", p1Set: true, wantErr: true},
		{name: "not a number", p1: "x", p2: "1", p1Set: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolvePadAssignment(tt.p1, tt.p2, tt.p1Set, tt.p2Set)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPadForPlayer(t *testing.T) {
	ids := []ebiten.GamepadID{10, 20}
	pa := padAssignment{1, 5}

	if id, ok := padForPlayer(pa, ids, 0); !ok || id != 20 {
		t.Errorf("player 0 = %d, %v; want 20, true", id, ok)
	}
	if _, ok := padForPlayer(pa, ids, 1); ok {
		t.Error("player 1 resolved a pad index past the connected list")
	}
	if _, ok := padForPlayer(pa, ids, -1); ok {
		t.Error("player -1 resolved a pad")
	}
	if _, ok := padForPlayer(pa, ids, maxPlayers); ok {
		t.Error("player maxPlayers resolved a pad")
	}
}

func TestButtonBitsMatchAdapter(t *testing.T) {
	info := (&adapter.Factory{}).SystemInfo()
	want := map[string]int{
		"A": btnA, "B": btnB, "C": btnC,
		"X": btnX, "Y": btnY, "Z": btnZ,
		"Start": btnStart,
	}
	for _, b := range info.Buttons {
		bit, ok := want[b.Name]
		if !ok {
			t.Errorf("adapter button %s has no dev_runner mapping", b.Name)
			continue
		}
		if bit != b.ID {
			t.Errorf("button %s: dev_runner bit %d, adapter bit %d", b.Name, bit, b.ID)
		}
	}
}

func TestKeyAndPadMapsCoverSameButtons(t *testing.T) {
	keys := buildKeyMap()
	pads := buildPadMap()
	if len(keys) != len(pads) {
		t.Fatalf("key map has %d buttons, pad map has %d", len(keys), len(pads))
	}
	for bit := range keys {
		if _, ok := pads[bit]; !ok {
			t.Errorf("bit %d has a key but no pad button", bit)
		}
	}
}
