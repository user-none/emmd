// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// vdpMaxStallSystemCycles bounds a restored 68K DMA stall in system cycles. A
// stall covers at most the remainder of one DMA, far below this.
const vdpMaxStallSystemCycles = 1 << 27

// fifoFieldNames are the fields of the write FIFO entries, oldest first.
var fifoFieldNames = [fifoSize]string{"fifo0", "fifo1", "fifo2", "fifo3"}

// buildState writes the VDP state as tagged fields. The video standard
// (isPAL) is configuration from the cartridge and is not stored. The
// per-scanline CRAM/VSRAM change tracking and the framebuffer are rebuilt
// during the next frame.
func (v *VDP) buildState(w *fieldWriter) {
	w.raw("vram", v.vram[:])
	w.raw("cram", v.cram[:])
	w.raw("vsram", v.vsram[:])
	w.raw("regs", v.regs[:])

	w.flag("writePending", v.writePending)
	w.u8("code", v.code)
	w.u16("address", v.address)
	w.u16("readBuffer", v.readBuffer)
	w.u16s("lastWrites", v.lastWrites[:])
	for i, name := range fifoFieldNames {
		w.u64(name, v.fifo[(v.fifoNext+i)%fifoSize])
	}

	w.flag("vIntPending", v.vIntPending)
	w.flag("vipStatus", v.vipStatus)
	w.flag("hIntPending", v.hIntPending)
	w.flag("spriteOverflow", v.spriteOverflow)
	w.flag("spriteCollision", v.spriteCollision)
	w.flag("vBlank", v.vBlank)
	w.u64("dmaEndCycle", v.dmaEndCycle)
	w.u64("dma68KEnd", v.dma68KEnd)
	w.i64("dmaStallSystemCycles", int64(v.dmaStallSystemCycles))

	w.u16("vCounter", v.vCounter)
	w.i64("currentLine", int64(v.currentLine))
	w.flag("hvLatched", v.hvLatched)
	w.u16("hvLatchValue", v.hvLatchValue)

	w.i64("hIntCounter", int64(v.hIntCounter))
	w.flag("dmaFillPending", v.dmaFillPending)
	w.flag("oddField", v.oddField)
}

// decodeState reads the VDP fields and returns a function that applies
// them. Nothing is changed until the returned function runs.
func (v *VDP) decodeState(r *fieldReader) func() {
	vram := r.take("vram", len(v.vram))
	cram := r.take("cram", len(v.cram))
	vsram := r.take("vsram", len(v.vsram))
	regs := r.take("regs", len(v.regs))

	writePending := r.flag("writePending")
	code := r.u8max("code", 0x3F)
	address := r.u16("address")
	readBuffer := r.u16("readBuffer")
	lastWrites := r.u16s("lastWrites", len(v.lastWrites), 0xFFFF)
	var fifo [fifoSize]uint64
	for i, name := range fifoFieldNames {
		fifo[i] = r.u64(name)
	}

	vIntPending := r.flag("vIntPending")
	vipStatus := r.flag("vipStatus")
	hIntPending := r.flag("hIntPending")
	spriteOverflow := r.flag("spriteOverflow")
	spriteCollision := r.flag("spriteCollision")
	vBlank := r.flag("vBlank")
	dmaEndCycle := r.u64("dmaEndCycle")
	dma68KEnd := r.u64("dma68KEnd")
	dmaStallSystemCycles := r.i64range("dmaStallSystemCycles", 0, vdpMaxStallSystemCycles)

	vCounter := r.u16max("vCounter", 0x1FF)
	currentLine := r.i64range("currentLine", 0, int64(PALTiming.Scanlines)-1)
	hvLatched := r.flag("hvLatched")
	hvLatchValue := r.u16("hvLatchValue")

	hIntCounter := r.i64range("hIntCounter", 0, 0xFF)
	dmaFillPending := r.flag("dmaFillPending")
	oddField := r.flag("oddField")

	return func() {
		copyOrZero(v.vram[:], vram)
		copyOrZero(v.cram[:], cram)
		v.updateColors()
		copyOrZero(v.vsram[:], vsram)
		copyOrZero(v.regs[:], regs)

		v.writePending = writePending
		v.code = code
		v.address = address
		v.readBuffer = readBuffer
		copy(v.lastWrites[:], lastWrites)
		v.fifo = fifo
		v.fifoNext = 0

		v.vIntPending = vIntPending
		v.vipStatus = vipStatus
		v.hIntPending = hIntPending
		v.spriteOverflow = spriteOverflow
		v.spriteCollision = spriteCollision
		v.vBlank = vBlank
		v.dmaEndCycle = dmaEndCycle
		v.dma68KEnd = dma68KEnd
		v.dmaStallSystemCycles = dmaStallSystemCycles

		v.vCounter = vCounter
		v.currentLine = currentLine
		v.hvLatched = hvLatched
		v.hvLatchValue = hvLatchValue

		v.hIntCounter = hIntCounter
		v.dmaFillPending = dmaFillPending
		v.oddField = oddField
	}
}
