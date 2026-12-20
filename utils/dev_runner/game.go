// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"os"
	"sync/atomic"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/user-none/emmd/core"
)

type game struct {
	emu         *core.Emulator
	audioPlayer *audioPlayer
	fps         int // core frame rate (60 NTSC / 50 PAL), for pacing
	sharedInput *sharedInput
	sharedFB    *sharedFramebuffer
	control     *emuControl
	emuDone     chan struct{}
	keyMap      map[int]ebiten.Key
	padMap      map[int]ebiten.StandardGamepadButton
	offscreen   *ebiten.Image

	// padAssign maps players to gamepad indexes (from -p1-pad/-p2-pad).
	// lastPadLog holds the last printed pad-to-player mapping so
	// changes are logged once. Both are owned by the ebiten goroutine.
	padAssign  padAssignment
	lastPadLog string

	// paused, when true, makes emulationLoop skip RunFrame and queue
	// one frame of silence so the audio ring stays fed and oto does not
	// underrun.
	paused atomic.Bool

	// turbo is toggled from Update (ebiten goroutine) on key 7 and read
	// by the emulation loop, which then skips its pacing sleep and runs
	// frames as fast as the host manages. Emulated timing is untouched:
	// only wall-clock time compresses.
	turbo atomic.Bool

	// frameTick advances on every emulationLoop iteration. The watchdog
	// goroutine reads it to detect a stalled emulation loop and dump
	// goroutine stacks so we can see exactly what is blocked.
	frameTick atomic.Uint64
	// stage tags the most recent point reached inside one iteration of
	// emulationLoop, so the watchdog can report which stage hung when
	// frameTick stops advancing (see stageName).
	stage atomic.Int32

	// traceReq is set from Update (ebiten goroutine) on key 6 and
	// consumed in emulationLoop between frames, toggling a runtime
	// execution trace (see trace.go). traceActive and traceFile are
	// owned solely by the emulation goroutine.
	traceReq    atomic.Bool
	traceActive bool
	traceFile   *os.File

	// dumpReq is set from Update (ebiten goroutine) on key 8 and
	// consumed in emulationLoop between frames, writing the save state
	// and its exploded fields to a timestamped subdirectory of dumpDir
	// (see dump.go).
	dumpReq atomic.Bool
	dumpDir string
}

func (g *game) Update() error {
	g.pollInputToShared()

	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyDigit0) {
		g.paused.Store(!g.paused.Load())
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyDigit7) {
		on := !g.turbo.Load()
		g.turbo.Store(on)
		state := "disabled"
		if on {
			state = "enabled"
		}
		fmt.Printf("[TURBO] %s\n", state)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyDigit6) {
		g.traceReq.Store(true)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyDigit8) {
		g.dumpReq.Store(true)
	}

	return nil
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	m := ebiten.Monitor()
	s := 1.0
	if m != nil {
		s = m.DeviceScaleFactor()
	}
	return int(float64(outsideWidth) * s), int(float64(outsideHeight) * s)
}

func (g *game) close() {
	g.control.stop()

	// Close the audio player before waiting on emuDone so a writer blocked
	// inside ringBuffer.Write wakes up and the emulation goroutine can exit.
	if g.audioPlayer != nil {
		g.audioPlayer.close()
	}

	<-g.emuDone
	g.emu.Close()
}
