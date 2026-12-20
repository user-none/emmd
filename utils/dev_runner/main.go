// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

// Command dev_runner runs the emmd core in a minimal window for
// development, printing frame rate and frame time statistics to the
// console.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"runtime/pprof"
	"strconv"
	"syscall"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/user-none/eblitui/romloader"
	"github.com/user-none/emmd/adapter"
	"github.com/user-none/emmd/core"
)

// memProfileRate is the bytes allocated per sampled allocation while
// -memprofile is set.
const memProfileRate = 4096

// writeMemProfile writes the allocation profile to path, every
// allocation sampled since start, when path is set.
func writeMemProfile(path string) {
	if path == "" {
		return
	}
	f, err := os.Create(path)
	if err != nil {
		log.Printf("Warning: failed to create memory profile %q: %v", path, err)
		return
	}
	defer f.Close()
	if err := pprof.Lookup("allocs").WriteTo(f, 0); err != nil {
		log.Printf("Warning: failed to write memory profile %q: %v", path, err)
	}
}

func main() {
	romPath := flag.String("rom", "", "Path to ROM file (raw or zip/7z/rar/gz archive).")
	cpuProfile := flag.String("cpuprofile", "", "Write CPU profile to file.")
	memProfile := flag.String("memprofile", "", "Write an allocation profile to file on exit (go tool pprof -sample_index=alloc_space).")
	savePath := flag.String("save", "", "Path to SRAM save file. If a directory, uses <product number>.srm inside it (the ROM header serial). Loaded on start (if it exists) and written on close. Ignored for ROMs without SRAM.")
	loadState := flag.String("load-state", "", "Path to a save state file to load at startup. Requires the same cartridge (by serial) the state was captured with.")
	dumpDir := flag.String("dump-dir", ".", "Directory to write key 8 state dumps into (created if missing).")
	sixButton := flag.Bool("six-button", false, "Enable 6-button controllers.")
	p1Pad := flag.String("p1-pad", "0", "Gamepad index for player 1, or \"none\". Keyboard is always player 1.")
	p2Pad := flag.String("p2-pad", "1", "Gamepad index for player 2, or \"none\".")
	flag.Parse()

	if *romPath == "" {
		fmt.Fprintln(os.Stderr, "Usage: dev_runner -rom <path> [flags]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	p1PadSet, p2PadSet := false, false
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "p1-pad":
			p1PadSet = true
		case "p2-pad":
			p2PadSet = true
		}
	})
	padAssign, padErr := resolvePadAssignment(*p1Pad, *p2Pad, p1PadSet, p2PadSet)
	if padErr != nil {
		log.Fatal(padErr)
	}

	var cpuProfileFile *os.File
	if *cpuProfile != "" {
		f, err := os.Create(*cpuProfile)
		if err != nil {
			log.Fatalf("failed to create CPU profile: %v", err)
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatalf("failed to start CPU profile: %v", err)
		}
		cpuProfileFile = f
	}
	if *memProfile != "" {
		// Sample an allocation per 4 KB allocated rather than the
		// default 512 KB, so the small allocations a frame makes
		// show up in a run of a few minutes.
		runtime.MemProfileRate = memProfileRate
	}

	info := (&adapter.Factory{}).SystemInfo()
	rom, name, err := romloader.Load(*romPath, info.Extensions)
	if err != nil {
		log.Fatalf("failed to load ROM: %v", err)
	}
	if productNumber, ok := core.ProductNumber(rom); ok {
		fmt.Printf("[ROM] %s | %s | %d bytes\n", name, productNumber, len(rom))
	} else {
		fmt.Printf("[ROM] %s | %d bytes\n", name, len(rom))
	}

	emu := core.NewEmulator()
	emu.SetRom(rom)
	emu.SetOption("six_button", strconv.FormatBool(*sixButton))

	resolvedSavePath := ""
	if emu.HasSRAM() {
		resolvedSavePath = resolveSavePath(*savePath, rom)
		if resolvedSavePath != "" {
			loadSaveFile(&emu, resolvedSavePath)
			fmt.Printf("[SAVE] %s\n", resolvedSavePath)
		}
	} else if *savePath != "" {
		fmt.Println("[SAVE] ROM has no SRAM, -save ignored")
	}

	// SIGINT/SIGTERM handler. Flushes the save file (if -save was
	// given) and stops the CPU profile (if -cpuprofile was given)
	// before exiting. Without this, CTRL-C would skip both - the normal
	// close path only runs when ebiten exits cleanly.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		if resolvedSavePath != "" {
			writeSaveFile(&emu, resolvedSavePath)
		}
		if cpuProfileFile != nil {
			pprof.StopCPUProfile()
			cpuProfileFile.Close()
		}
		writeMemProfile(*memProfile)
		os.Exit(0)
	}()

	emu.Start()

	// State load happens after Start and before the first RunFrame.
	if *loadState != "" {
		stateData, err := os.ReadFile(*loadState)
		if err != nil {
			log.Fatalf("failed to read save state %q: %v", *loadState, err)
		}
		if err := emu.Deserialize(stateData); err != nil {
			log.Fatalf("failed to load save state %q: %v", *loadState, err)
		}
		fmt.Printf("[STATE] loaded %s\n", *loadState)
	}

	ebiten.SetWindowTitle("emmd dev_runner")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(60)

	ebiten.SetWindowSize(960, 720)
	ebiten.SetWindowSizeLimits(320, 240, -1, -1)

	// Frame rate comes from the core's region (60 NTSC / 50 PAL), read once
	// after the ROM is set so the audio sizing and pacing match the game.
	fps := emu.GetTiming().FPS

	audioPlayer, err := newAudioPlayer(fps)
	if err != nil {
		log.Printf("Warning: audio initialization failed: %v", err)
	}

	g := &game{
		emu:         &emu,
		audioPlayer: audioPlayer,
		fps:         fps,
		sharedInput: &sharedInput{},
		sharedFB:    newSharedFramebuffer(maxFBWidth, maxFBHeight),
		control:     newEmuControl(),
		emuDone:     make(chan struct{}),
		keyMap:      buildKeyMap(),
		padMap:      buildPadMap(),
		padAssign:   padAssign,
		dumpDir:     *dumpDir,
	}

	g.startWatchdog()
	go g.emulationLoop()

	runErr := ebiten.RunGame(g)

	// Always run the close path on any clean exit (Cmd+Q, window-X,
	// ebiten.Termination). On macOS Cmd+Q goes through AppKit and
	// does NOT raise a Unix signal, so the SIGINT goroutine never
	// fires for those paths - the save flush and pprof flush have to
	// happen here.
	g.close()
	if resolvedSavePath != "" {
		writeSaveFile(&emu, resolvedSavePath)
	}
	if cpuProfileFile != nil {
		pprof.StopCPUProfile()
		cpuProfileFile.Close()
	}
	writeMemProfile(*memProfile)

	// ebiten.Termination is the sentinel ebiten returns for a normal
	// window close - not a fatal error. Only escalate other errors.
	if runErr != nil && !errors.Is(runErr, ebiten.Termination) {
		log.Fatal(runErr)
	}
}
