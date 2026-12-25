// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "strings"

// The write FIFO holds the data port writes until the VDP gives the CPU
// access to memory, which it does at fixed slots of the line
// (vdp_reference.md section 2). Only the timing is emulated: a word is in
// memory when it is written, and the FIFO keeps the time its access ends.
// From these times come the wait of the CPU and the status flags.

// The accesses of a line in slot order: '~' is a CPU access, 'r' a refresh
// and any other letter an access of the VDP itself.
const (
	slotsLead  = "HssssAsaaBsbb"
	slotsCells = "A~aaBSbb" + "A~aaBSbb" + "A~aaBSbb" + "AraaBSbb" // 8 cells

	slotsH32 = slotsLead + slotsCells + slotsCells + slotsCells + slotsCells +
		"~~" + "sssssssssssss" + "~" + "sssssssssssss" + "~"
	slotsH40 = slotsLead + slotsCells + slotsCells + slotsCells + slotsCells + slotsCells +
		"~~" + "sssssssssssssssssssssss" + "~" + "sssssssssss"
)

const (
	// slotPixels is the length of a slot in pixels, slotLeadPixels the
	// pixels from the start of slot 0 to the first displayed pixel.
	slotPixels     = 2
	slotLeadPixels = 47

	// In H40 the pixel clock is slower during HSYNC, which makes the line
	// 60 system cycles longer.
	hsyncStartPixel = 343
	hsyncPixels     = 32
	hsyncExtraH40   = 60

	fifoSize = 4

	// fifoDelaySlots is the time from the write of a word to the earliest
	// slot it can use.
	fifoDelaySlots = 3

	// fifoMaxWait bounds a restored time in system cycles. Four words are
	// done within a line; the rest is for the Z80, whose accesses can be
	// earlier than those the 68K has already made.
	fifoMaxWait = 4 * 3420

	// slotLookup is the step in system cycles of slotTable.first, at most
	// the length of a slot.
	slotLookup = 16
)

// slotTable holds the CPU slots of one line.
type slotTable struct {
	length int     // length of a slot in system cycles
	lead   int     // system cycles from the start of slot 0 to the first pixel
	starts []int   // slot starts in system cycles from the first pixel, in order
	first  []uint8 // index in starts of the first slot at or after each slotLookup step
}

// slotTables is indexed by H40, by whether the line is displayed and by
// whether the next line is.
var slotTables = [2][2][2]*slotTable{
	{
		{newSlotTable(slotsH32, 10, 0, false, false), newSlotTable(slotsH32, 10, 0, false, true)},
		{newSlotTable(slotsH32, 10, 0, true, false), newSlotTable(slotsH32, 10, 0, true, true)},
	},
	{
		{newSlotTable(slotsH40, 8, hsyncExtraH40, false, false), newSlotTable(slotsH40, 8, hsyncExtraH40, false, true)},
		{newSlotTable(slotsH40, 8, hsyncExtraH40, true, false), newSlotTable(slotsH40, 8, hsyncExtraH40, true, true)},
	},
}

// newSlotTable lists the CPU slots of a layout for a pixel length and the
// extra length of HSYNC in system cycles. On a line that is not displayed
// the CPU has every slot but the refresh. The slots after the last cells
// fetch the sprites of the next line and depend on that line.
func newSlotTable(layout string, pixel, hsyncExtra int, displayed, nextDisplayed bool) *slotTable {
	cellsEnd := strings.Index(layout, "~~")
	table := &slotTable{length: slotPixels * pixel, lead: slotLeadPixels * pixel}
	for i, access := range layout {
		used := displayed
		if i >= cellsEnd {
			used = nextDisplayed
		}
		if access == 'r' || used && access != '~' {
			continue
		}
		at := slotPixels*i - slotLeadPixels
		slow := min(max(at-hsyncStartPixel, 0), hsyncPixels)
		table.starts = append(table.starts, at*pixel+slow*hsyncExtra/hsyncPixels)
	}
	for i, start := range table.starts {
		for len(table.first)*slotLookup-table.lead <= start {
			table.first = append(table.first, uint8(i))
		}
	}
	return table
}

// next returns the index of the first slot at pos or later, in system cycles
// from the first pixel, or the number of slots when there is none.
func (s *slotTable) next(pos int) int {
	step := max(pos+s.lead, 0) / slotLookup
	if step >= len(s.first) {
		return len(s.starts)
	}
	i := int(s.first[step])
	for i < len(s.starts) && s.starts[i] < pos {
		i++
	}
	return i
}

// lineSlots returns the CPU slots of a line in the current mode.
func (v *VDP) lineSlots(line int) *slotTable {
	mode, displayed, next := 0, 0, 0
	if v.h40Mode() {
		mode = 1
	}
	if v.displayEnabled() {
		if line < v.frameHeight {
			displayed = 1
		}
		if (line+1)%v.totalScanlines() < v.frameHeight {
			next = 1
		}
	}
	return slotTables[mode][displayed][next]
}

// nextSlotEnd returns the end of the first CPU slot that starts at time t or
// later. The slots before the first pixel of a line are in the time of the
// line before.
func (v *VDP) nextSlotEnd(t uint64) uint64 {
	pos := int(int64(t - v.scanlineStartCycle))
	line := v.currentLine
	for {
		slots := v.lineSlots(line)
		if i := slots.next(pos); i < len(slots.starts) {
			return t + uint64(slots.starts[i]-pos+slots.length)
		}
		pos -= v.scanlineTotalCycles
		line = (line + 1) % v.totalScanlines()
	}
}

// fifoLast returns the time at which the FIFO is empty.
func (v *VDP) fifoLast() uint64 {
	return v.fifo[(v.fifoNext+fifoSize-1)%fifoSize]
}

// fifoWait returns how long a data port write at time t waits for a free
// entry, in system cycles.
func (v *VDP) fifoWait(t uint64) uint64 {
	if free := v.fifo[v.fifoNext]; free > t {
		return min(free-t, fifoMaxWait)
	}
	return 0
}

// fifoIdle returns the first time from t on at which the FIFO is empty.
func (v *VDP) fifoIdle(t uint64) uint64 {
	return max(t, min(v.fifoLast(), t+fifoMaxWait))
}

// fifoPush queues the word written at time t. VRAM is written in bytes, so a
// word for it takes two slots.
func (v *VDP) fifoPush(t uint64) {
	if v.scanlineTotalCycles == 0 {
		return
	}
	delay := uint64(fifoDelaySlots * v.lineSlots(v.currentLine).length)
	end := v.nextSlotEnd(max(t+delay, v.fifoIdle(t)))
	if v.code&0x0F == 0x01 {
		end = v.nextSlotEnd(end)
	}
	v.fifo[v.fifoNext] = end
	v.fifoNext = (v.fifoNext + 1) % fifoSize
}
