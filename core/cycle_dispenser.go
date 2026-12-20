// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

// cycleDispenser divides a clock over (fps * scanlines) scanlines. Called
// once per frame, Next returns the width of every scanline of that frame;
// the remainder is carried across frames in accum. A whole number of
// equal lines cannot always make up exactly clockHz / fps, so a frame can
// be up to one width unit per line short; the carry makes it up in later
// frames, and over any run the total stays less than scanlines below
// clockHz times the seconds run, without drift.
type cycleDispenser struct {
	clockHz int
	divisor int
	accum   int
}

func newCycleDispenser(clockHz, fps, scanlines int) cycleDispenser {
	return cycleDispenser{clockHz: clockHz, divisor: fps * scanlines}
}

// Next returns the scanline width for the next frame.
func (c *cycleDispenser) Next() int {
	c.accum += c.clockHz
	n := c.accum / c.divisor
	c.accum -= n * c.divisor
	return n
}
