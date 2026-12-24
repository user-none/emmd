// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// buildState writes the IO state as tagged fields: the port data, control
// and serial registers and each pad's 6-button state machine, which models
// the counter inside the pad. The controller type (SixButton), whether a
// pad is connected, the button states and the console region are not
// stored; the current settings apply after a load, the same as swapping
// the pad while running.
func (io *IO) buildState(w *fieldWriter) {
	w.u8("p1.data", io.p1Data)
	w.u8("p1.ctrl", io.p1Ctrl)
	w.u8("p2.data", io.p2Data)
	w.u8("p2.ctrl", io.p2Ctrl)
	w.u8("p3.data", io.p3Data)
	w.u8("p3.ctrl", io.p3Ctrl)
	w.raw("txData", io.txData[:])
	w.raw("sCtrl", io.sCtrl[:])

	w.u8("p1.thState", io.p1THState)
	w.flag("p1.lastTHHigh", io.p1LastTHHigh)
	w.u64("p1.lastCycle", io.p1LastCycle)

	w.u8("p2.thState", io.p2THState)
	w.flag("p2.lastTHHigh", io.p2LastTHHigh)
	w.u64("p2.lastCycle", io.p2LastCycle)
}

// decodeState reads the IO fields and returns a function that applies
// them. Nothing is changed until the returned function runs.
func (io *IO) decodeState(r *fieldReader) func() {
	p1Data := r.u8("p1.data")
	p1Ctrl := r.u8("p1.ctrl")
	p2Data := r.u8("p2.data")
	p2Ctrl := r.u8("p2.ctrl")
	p3Data := r.u8("p3.data")
	p3Ctrl := r.u8("p3.ctrl")
	txData := r.u8s("txData", len(io.txData), 0xFF)
	sCtrl := r.u8s("sCtrl", len(io.sCtrl), 0xFF)

	p1THState := r.u8max("p1.thState", 7)
	p1LastTHHigh := r.flag("p1.lastTHHigh")
	p1LastCycle := r.u64("p1.lastCycle")

	p2THState := r.u8max("p2.thState", 7)
	p2LastTHHigh := r.flag("p2.lastTHHigh")
	p2LastCycle := r.u64("p2.lastCycle")

	return func() {
		io.p1Data = p1Data
		io.p1Ctrl = p1Ctrl
		io.p2Data = p2Data
		io.p2Ctrl = p2Ctrl
		io.p3Data = p3Data
		io.p3Ctrl = p3Ctrl
		copy(io.txData[:], txData)
		for i, v := range sCtrl {
			io.sCtrl[i] = v & sCtrlWritable
		}

		io.p1THState = p1THState
		io.p1LastTHHigh = p1LastTHHigh
		io.p1LastCycle = p1LastCycle

		io.p2THState = p2THState
		io.p2LastTHHigh = p2LastTHHigh
		io.p2LastCycle = p2LastCycle
	}
}
