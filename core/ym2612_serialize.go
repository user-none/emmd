// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// ymOperators is the number of operators (6 channels x 4 slots).
const ymOperators = 6 * 4

// buildState writes the YM2612 state as tagged fields. Operator fields
// are arrays of 24 values indexed by channel*4 + slot; channel fields are
// arrays of 6. The sample rate, clock and output buffer are configuration
// or per-frame output and are not stored.
func (y *YM2612) buildState(w *fieldWriter) {
	var u8 [ymOperators]uint8
	var fl [ymOperators]bool
	var u16 [ymOperators]uint16
	var u32 [ymOperators]uint32

	opU8 := func(name string, get func(*ymOperator) uint8) {
		for i := range u8 {
			u8[i] = get(&y.ch[i/4].op[i%4])
		}
		w.raw(name, u8[:])
	}
	opFlag := func(name string, get func(*ymOperator) bool) {
		for i := range fl {
			fl[i] = get(&y.ch[i/4].op[i%4])
		}
		w.flags(name, fl[:])
	}

	opU8("op.dt", func(o *ymOperator) uint8 { return o.dt })
	opU8("op.mul", func(o *ymOperator) uint8 { return o.mul })
	opU8("op.tl", func(o *ymOperator) uint8 { return o.tl })
	opU8("op.rs", func(o *ymOperator) uint8 { return o.rs })
	opU8("op.ar", func(o *ymOperator) uint8 { return o.ar })
	opU8("op.d1r", func(o *ymOperator) uint8 { return o.d1r })
	opU8("op.d2r", func(o *ymOperator) uint8 { return o.d2r })
	opU8("op.d1l", func(o *ymOperator) uint8 { return o.d1l })
	opU8("op.rr", func(o *ymOperator) uint8 { return o.rr })
	opFlag("op.am", func(o *ymOperator) bool { return o.am })
	opU8("op.ssgEG", func(o *ymOperator) uint8 { return o.ssgEG })
	opFlag("op.ssgInverted", func(o *ymOperator) bool { return o.ssgInverted })
	for i := range u32 {
		u32[i] = y.ch[i/4].op[i%4].phaseCounter
	}
	w.u32s("op.phaseCounter", u32[:])
	for i := range u32 {
		u32[i] = y.ch[i/4].op[i%4].phaseInc
	}
	w.u32s("op.phaseInc", u32[:])
	opU8("op.egState", func(o *ymOperator) uint8 { return o.egState })
	for i := range u16 {
		u16[i] = y.ch[i/4].op[i%4].egLevel
	}
	w.u16s("op.egLevel", u16[:])
	opFlag("op.keyOn", func(o *ymOperator) bool { return o.keyOn })
	var prev [ymOperators * 2]int16
	for i := 0; i < ymOperators; i++ {
		prev[i*2] = y.ch[i/4].op[i%4].prevOut[0]
		prev[i*2+1] = y.ch[i/4].op[i%4].prevOut[1]
	}
	w.i16s("op.prevOut", prev[:])
	opU8("op.keyCode", func(o *ymOperator) uint8 { return o.keyCode })

	var chU8 [6]uint8
	var chFl [6]bool
	var chU16 [6]uint16
	chByte := func(name string, get func(*ymChannel) uint8) {
		for i := range chU8 {
			chU8[i] = get(&y.ch[i])
		}
		w.raw(name, chU8[:])
	}
	chFlag := func(name string, get func(*ymChannel) bool) {
		for i := range chFl {
			chFl[i] = get(&y.ch[i])
		}
		w.flags(name, chFl[:])
	}
	for i := range chU16 {
		chU16[i] = y.ch[i].fNum
	}
	w.u16s("ch.fNum", chU16[:])
	chByte("ch.block", func(c *ymChannel) uint8 { return c.block })
	chByte("ch.algorithm", func(c *ymChannel) uint8 { return c.algorithm })
	chByte("ch.feedback", func(c *ymChannel) uint8 { return c.feedback })
	chFlag("ch.panL", func(c *ymChannel) bool { return c.panL })
	chFlag("ch.panR", func(c *ymChannel) bool { return c.panR })
	chByte("ch.ams", func(c *ymChannel) uint8 { return c.ams })
	chByte("ch.fms", func(c *ymChannel) uint8 { return c.fms })

	w.raw("addrLatch", y.addrLatch[:])
	w.flag("dacEnable", y.dacEnable)
	w.u8("dacSample", y.dacSample)
	w.flag("lfoEnable", y.lfoEnable)
	w.u8("lfoFreq", y.lfoFreq)

	w.u16("timerA.period", y.timerA.period)
	w.u16("timerA.counter", y.timerA.counter)
	w.u16("timerB.period", y.timerB.period)
	w.u16("timerB.counter", y.timerB.counter)
	w.flag("timerALoad", y.timerALoad)
	w.flag("timerBLoad", y.timerBLoad)
	w.flag("timerAEnable", y.timerAEnable)
	w.flag("timerBEnable", y.timerBEnable)
	w.flag("timerAOver", y.timerAOver)
	w.flag("timerBOver", y.timerBOver)
	w.u8("timerBSubCount", y.timerBSubCount)

	w.u8("ch3Mode", y.ch3Mode)
	w.flag("csmKeyOn", y.csmKeyOn)
	w.u16s("ch3Freq", y.ch3Freq[:])
	w.raw("ch3Block", y.ch3Block[:])

	w.u16("egCounter", y.egCounter)
	w.u8("egClock", y.egClock)
	w.u16("lfoCnt", y.lfoCnt)
	w.u8("lfoStep", y.lfoStep)
	w.u8("lfoAMOut", y.lfoAMOut)

	w.i64("cycleAccum", int64(y.cycleAccum))
	w.i64("resampAccum", int64(y.resampAccum))
	w.u64("nativeSampleCount", y.nativeSampleCount)
	w.u64("busyUntilCycle", y.busyUntil)
	w.u8("lastStatus", y.lastStatus)
	w.u64("lastStatusSample", y.lastStatusSample)
}

// decodeState reads the YM2612 fields and returns a function that
// applies them. Every value that indexes a table or is limited by its
// register width is range checked. Nothing is changed until the returned
// function runs.
func (y *YM2612) decodeState(r *fieldReader) func() {
	dt := r.u8s("op.dt", ymOperators, 0x07)
	mul := r.u8s("op.mul", ymOperators, 0x0F)
	tl := r.u8s("op.tl", ymOperators, 0x7F)
	rs := r.u8s("op.rs", ymOperators, 0x03)
	ar := r.u8s("op.ar", ymOperators, 0x1F)
	d1r := r.u8s("op.d1r", ymOperators, 0x1F)
	d2r := r.u8s("op.d2r", ymOperators, 0x1F)
	d1l := r.u8s("op.d1l", ymOperators, 0x0F)
	rr := r.u8s("op.rr", ymOperators, 0x0F)
	am := r.flagsN("op.am", ymOperators)
	ssgEG := r.u8s("op.ssgEG", ymOperators, 0x0F)
	ssgInverted := r.flagsN("op.ssgInverted", ymOperators)
	phaseCounter := r.u32s("op.phaseCounter", ymOperators, 0xFFFFF)
	phaseInc := r.u32s("op.phaseInc", ymOperators, 0xFFFFF)
	egState := r.u8s("op.egState", ymOperators, egRelease)
	egLevel := r.u16s("op.egLevel", ymOperators, 0x3FF)
	keyOn := r.flagsN("op.keyOn", ymOperators)
	prevOut := r.i16s("op.prevOut", ymOperators*2)
	keyCode := r.u8s("op.keyCode", ymOperators, 0x1F)

	fNum := r.u16s("ch.fNum", 6, 0x7FF)
	block := r.u8s("ch.block", 6, 0x07)
	algorithm := r.u8s("ch.algorithm", 6, 0x07)
	feedback := r.u8s("ch.feedback", 6, 0x07)
	panL := r.flagsN("ch.panL", 6)
	panR := r.flagsN("ch.panR", 6)
	ams := r.u8s("ch.ams", 6, 0x03)
	fms := r.u8s("ch.fms", 6, 0x07)

	addrLatch := r.take("addrLatch", len(y.addrLatch))
	dacEnable := r.flag("dacEnable")
	dacSample := r.u8("dacSample")
	lfoEnable := r.flag("lfoEnable")
	lfoFreq := r.u8max("lfoFreq", 0x07)

	timerAPeriod := r.u16max("timerA.period", 0x3FF)
	timerACounter := r.u16("timerA.counter")
	timerBPeriod := r.u16max("timerB.period", 0xFF)
	timerBCounter := r.u16("timerB.counter")
	timerALoad := r.flag("timerALoad")
	timerBLoad := r.flag("timerBLoad")
	timerAEnable := r.flag("timerAEnable")
	timerBEnable := r.flag("timerBEnable")
	timerAOver := r.flag("timerAOver")
	timerBOver := r.flag("timerBOver")
	timerBSubCount := r.u8max("timerBSubCount", 15)

	ch3Mode := r.u8max("ch3Mode", 0x03)
	csmKeyOn := r.flag("csmKeyOn")
	ch3Freq := r.u16s("ch3Freq", len(y.ch3Freq), 0x7FF)
	ch3Block := r.u8s("ch3Block", len(y.ch3Block), 0x07)

	egCounter := r.u16max("egCounter", 0xFFF)
	egClock := r.u8max("egClock", 2)
	lfoCnt := r.u16("lfoCnt")
	lfoStep := r.u8max("lfoStep", 0x7F)
	lfoAMOut := r.u8("lfoAMOut")

	cycleAccum := r.i64range("cycleAccum", 0, 143)
	resampAccum := r.i64range("resampAccum", 0, int64(y.nativeClock)-1)
	nativeSampleCount := r.u64("nativeSampleCount")
	busyUntil := r.u64("busyUntilCycle")
	lastStatus := r.u8("lastStatus")
	lastStatusSample := r.u64("lastStatusSample")

	return func() {
		for i := 0; i < ymOperators; i++ {
			o := &y.ch[i/4].op[i%4]
			o.dt = dt[i]
			o.mul = mul[i]
			o.tl = tl[i]
			o.rs = rs[i]
			o.ar = ar[i]
			o.d1r = d1r[i]
			o.d2r = d2r[i]
			o.d1l = d1l[i]
			o.rr = rr[i]
			o.am = am[i]
			o.ssgEG = ssgEG[i]
			o.ssgInverted = ssgInverted[i]
			o.phaseCounter = phaseCounter[i]
			o.phaseInc = phaseInc[i]
			o.egState = egState[i]
			o.egLevel = egLevel[i]
			o.keyOn = keyOn[i]
			o.prevOut[0] = prevOut[i*2]
			o.prevOut[1] = prevOut[i*2+1]
			o.keyCode = keyCode[i]
		}
		for i := 0; i < 6; i++ {
			c := &y.ch[i]
			c.fNum = fNum[i]
			c.block = block[i]
			c.algorithm = algorithm[i]
			c.feedback = feedback[i]
			c.panL = panL[i]
			c.panR = panR[i]
			c.ams = ams[i]
			c.fms = fms[i]
		}

		copyOrZero(y.addrLatch[:], addrLatch)
		y.dacEnable = dacEnable
		y.dacSample = dacSample
		y.lfoEnable = lfoEnable
		y.lfoFreq = lfoFreq

		y.timerA.period = timerAPeriod
		y.timerA.counter = timerACounter
		y.timerB.period = timerBPeriod
		y.timerB.counter = timerBCounter
		y.timerALoad = timerALoad
		y.timerBLoad = timerBLoad
		y.timerAEnable = timerAEnable
		y.timerBEnable = timerBEnable
		y.timerAOver = timerAOver
		y.timerBOver = timerBOver
		y.timerBSubCount = timerBSubCount

		y.ch3Mode = ch3Mode
		y.csmKeyOn = csmKeyOn
		copy(y.ch3Freq[:], ch3Freq)
		copy(y.ch3Block[:], ch3Block)

		y.egCounter = egCounter
		y.egClock = egClock
		y.lfoCnt = lfoCnt
		y.lfoStep = lfoStep
		y.lfoAMOut = lfoAMOut

		y.cycleAccum = cycleAccum
		y.resampAccum = resampAccum
		y.nativeSampleCount = nativeSampleCount
		y.busyUntil = busyUntil
		y.lastStatus = lastStatus
		y.lastStatusSample = lastStatusSample
	}
}
