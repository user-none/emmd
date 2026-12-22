// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "testing"

func TestVDP_WindowBounds(t *testing.T) {
	const width = 320
	tests := []struct {
		name       string
		reg17      uint8
		reg18      uint8
		line       int
		start, end int
	}{
		// Position 0: RIGT/DOWN = 0 is empty, RIGT/DOWN = 1 is everything
		{"both 0", 0x00, 0x00, 0, 0, 0},
		{"RIGT at 0", 0x80, 0x00, 0, 0, width},
		{"DOWN at 0, first line", 0x00, 0x80, 0, 0, width},
		{"DOWN at 0, last line", 0x00, 0x80, 223, 0, width},
		{"RIGT and DOWN at 0", 0x80, 0x80, 100, 0, width},

		// Position 0 combined with a position on the other axis
		{"left 32, up 0", 0x02, 0x00, 0, 0, 32},
		{"right 32, up 0", 0x82, 0x00, 0, 32, width},
		{"left 32, DOWN at 0", 0x02, 0x80, 100, 0, width},
		{"right 32, DOWN at 0", 0x82, 0x80, 100, 0, width},
		{"RIGT at 0, up 16, outside V", 0x80, 0x02, 100, 0, width},
		{"RIGT at 0, down 16, outside V", 0x80, 0x82, 0, 0, width},
		{"left 0, up 16, inside V", 0x00, 0x02, 15, 0, width},
		{"left 0, up 16, outside V", 0x00, 0x02, 16, 0, 0},
		{"left 0, down 16, outside V", 0x00, 0x82, 15, 0, 0},
		{"left 0, down 16, inside V", 0x00, 0x82, 16, 0, width},

		// Both positions set: union of the two areas
		{"left 32, up 16, inside V", 0x02, 0x02, 15, 0, width},
		{"left 32, up 16, outside V", 0x02, 0x02, 16, 0, 32},
		{"right 32, down 16, outside V", 0x82, 0x82, 15, 32, width},
		{"right 32, down 16, inside V", 0x82, 0x82, 16, 0, width},

		// Positions past the active width are clamped
		{"left past width", 0x1F, 0x00, 0, 0, width},
		{"right past width", 0x9F, 0x00, 0, width, width},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			vdp := makeTestVDP()
			vdp.regs[17] = tc.reg17
			vdp.regs[18] = tc.reg18
			start, end := vdp.windowBounds(tc.line, width)
			if start != tc.start || end != tc.end {
				t.Errorf("windowBounds(%d) = %d, %d, want %d, %d", tc.line, start, end, tc.start, tc.end)
			}
		})
	}
}
