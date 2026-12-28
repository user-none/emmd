# emmd

A Sega Genesis (Mega Drive) emulator written in Go targeting Model 1 hardware.

## Status

The focus is on core emulation accuracy for officially licensed and released
games. The desktop UI provides a full game library with ROM scanning,
artwork, metadata, cheats, save state management, rewind, fast-forward, rumble,
shader effects, RetroAchievements integration, and configurable settings.

## Target Hardware

This emulator targets the **Sega Genesis Model 1** console.

- **Audio path:** Model 1 VA3 motherboard revision
  - First-order RC low-pass filter at ~2840 Hz (20 dB/decade rolloff)
  - YM2612 discrete DAC with ladder effect distortion at zero crossing
- **Video:** VDP 315-5313
- **CPUs:** Motorola 68000 + Zilog Z80

The Model 1 VA3 was chosen because it uses a discrete YM2612 FM chip (as
opposed to the integrated ASIC in later revisions) and produces the audio
characteristics most associated with the Genesis sound.

## Features

- Motorola 68000 and Zilog Z80 CPU emulation, run with the VDP and sound
  chips from a shared system clock
- VDP rendering with background planes, sprites, window layer, shadow and
  highlight, DMA, write FIFO, H/V interrupts, and interlace modes
- YM2612 FM synthesis with all 6 channels, 4 operators, 8 algorithms,
  LFO modulation, SSG-EG envelopes, CSM mode, DAC channel, and ladder
  effect distortion
- SN76489 PSG with 3 tone channels and 1 noise channel
- Stereo audio output at 48 kHz, 16-bit PCM with Model 1 VA3 low-pass filter
- 3-button and 6-button controller support for 2 players
- Battery-backed SRAM and serial EEPROM saves
- Cartridge bank switching for Super Street Fighter II
- Save states and rewind
- NTSC and PAL region support with automatic detection from ROM header
- Bundled game metadata
- Bundled Game Genie and Pro Action Replay cheats, and custom codes in either
  format
- Controller rumble for selected games
- RetroAchievements
- Shader effects
- Per-game settings

## Building

```
make desktop
make macos
make windows
make appimage
```

`desktop` builds a debug build rheas the other's are platform specific release builds.

### Version

The version is stamped at link time with `VERSION`:

```
make desktop VERSION=1.2.0
```

Without `VERSION` a release source archive reports its tag, and any other
build reports `0.0.0`.

## Running

### Launch the full UI

```
emmd
```

### Development runner

`utils/dev_runner` runs a ROM directly without the library UI. See
`utils/README.md`.

### ROM formats

ROM files with the extensions `.md`, `.bin`, and `.gen`, raw or in a zip, 7z,
gzip, or RAR archive.

### Controls

These are the defaults. They can be changed in the input settings. The X, Y,
and Z buttons need the 6-Button Controller option, which is off by default and
can be set globally or per game.

**Keyboard:**

| Action    | Key           |
|-----------|---------------|
| Up        | W             |
| Down      | S             |
| Left      | A             |
| Right     | D             |
| Button A  | J             |
| Button B  | K             |
| Button C  | L             |
| Start     | Enter         |
| Button X  | U             |
| Button Y  | I             |
| Button Z  | O             |

**Gamepad:**

| Action    | Button             |
|-----------|--------------------|
| Up        | D-pad / Left Stick |
| Down      | D-pad / Left Stick |
| Left      | D-pad / Left Stick |
| Right     | D-pad / Left Stick |
| Button A  | Square             |
| Button B  | Cross              |
| Button C  | Circle             |
| Start     | Start              |
| Button X  | L1                 |
| Button Y  | Triangle           |
| Button Z  | R1                 |

**UI shortcuts:**

| Key        | Action                                                 |
|------------|--------------------------------------------------------|
| Escape     | Open / close the pause menu (also Select on a gamepad) |
| Tab        | Toggle the achievement overlay                         |
| ~          | Performance metrics overlay                            |
| R (hold)   | Rewind while held                                      |
| F1         | Save state to the current slot                         |
| F2         | Next save state slot                                   |
| Shift + F2 | Previous save state slot                               |
| F3         | Load state from the current slot                       |
| F4         | Cycle turbo speed (Off, 2x, 3x)                        |
| F11        | Toggle fullscreen                                      |
| F12        | Screenshot                                             |

## Emulated Hardware

### CPUs

| Chip              | Role      | NTSC Clock     | PAL Clock      |
|----------|------|--------|--------|
| Motorola 68000    | Main CPU  | 7.670454 MHz   | 7.600489 MHz   |
| Zilog Z80         | Sound CPU | 3.579545 MHz   | 3.546895 MHz   |

All components are timed in cycles of the system (master) clock. Each scanline
is run in short slices that also end at the interrupt points: the 68000 runs to
the end of the slice, then the Z80, then the sound chips. The Z80 is brought up
to date when the 68000 writes its bus request or reset register.

The 68000 waits during DMA from its bus and while the VDP write FIFO is full.
The Z80 is paused while the 68000 holds its bus, and Z80 accesses to the 68000
bus delay both CPUs. The Z80 V-blank interrupt is a pulse of about 228 Z80
clocks driven by the VDP V-blank output, independent of V-int enable.

### Video Display Processor (VDP 315-5313)

- **Resolution:** 256 (H32) or 320 (H40) pixels wide and 224 (V28) or 240 (V30)
  lines high, with the height doubled in interlace mode 2. Frames are output at
  their native width with the matching pixel aspect ratio
- **Planes:** Plane A, Plane B, Window, and up to 80 sprites per frame
- **VRAM:** 64 KB
- **CRAM:** 128 bytes (64 entries, 512-color palette)
- **VSRAM:** 80 bytes (40 vertical scroll entries)
- **DMA:** Memory to VRAM, CRAM, or VSRAM, fill, and copy operations with CPU
  stall emulation
- **FIFO:** 4-word write FIFO that holds the CPU while it is full
- **Interrupts:** V-blank (level 6) and H-blank (level 4)
- **Features:** H/V counter, shadow and highlight, sprite masking and limits,
  CRAM and VSRAM changes during a frame, interlace mode 2

### Audio

The Genesis audio system consists of two independent sound generators mixed
on the motherboard:

| Chip              | Type                         | Channels               | Output |
|----------|---------------|------------|----|
| YM2612 (OPN2)     | FM synthesizer               | 6 FM (or 5 FM + 1 DAC)| Stereo |
| SN76489 (PSG)     | Programmable sound generator | 3 tone + 1 noise       | Mono   |

#### YM2612 FM Synthesis

- 4-operator FM synthesis with 8 algorithms per channel
- Per-channel stereo panning (left, right, or both)
- LFO with amplitude and frequency modulation
- SSG-EG envelope modes for complex waveform shaping
- CSM mode (Timer A overflow triggers key-on for channel 3 operators)
- DAC channel (channel 6) for 8-bit PCM sample playback
- Ladder effect: discrete DAC resistor-ladder distortion at zero crossing,
  characteristic of the original YM2612 chip
- Timers A and B with overflow flags

#### SN76489 PSG

- 3 square-wave tone channels with 10-bit period registers
- 1 noise channel with white and periodic noise modes
- Integrated inside the VDP; addressed through the VDP PSG port
- Gain-adjusted to match hardware output levels relative to the YM2612

#### Audio Pipeline

1. YM2612 generates stereo samples; PSG generates mono samples
2. FM stereo and PSG mono are summed with 16-bit clamping
3. First-order RC low-pass filter at ~2840 Hz applied post-mix (Model 1 VA3
   motherboard characteristic)
4. Output: 48 kHz, 16-bit stereo PCM
5. Filter state persists across frame boundaries for continuity

### Memory Map (68000 Bus)

| Address Range     | Size  | Description                      |
|----------|----|-----------------|
| $000000-$3FFFFF   | 4 MB  | Cartridge ROM (up to 8 MB through the bank registers on Super Street Fighter II) |
| $200000-$3FFFFF   |       | Battery-backed SRAM (if present, at the address range the cartridge gives) |
| $A00000-$A01FFF   | 8 KB  | Z80 RAM                          |
| $A04000-$A04003   |       | YM2612 ports                     |
| $A10000-$A1001F   |       | I/O ports and version register   |
| $A11100           |       | Z80 bus request                  |
| $A11200           |       | Z80 and YM2612 reset             |
| $A130F1-$A130FF   |       | SRAM control and bank registers  |
| $C00000-$C00003   |       | VDP data port                    |
| $C00004-$C00007   |       | VDP control port                 |
| $C00008-$C0000F   |       | H/V counter                      |
| $C00011           |       | PSG port                         |
| $E00000-$FFFFFF   | 64 KB | Main RAM (work RAM) at $FF0000, mirrored every 64 KB |

### Z80 Memory Map

| Address Range | Description                           |
|--------|--------------------|
| $0000-$1FFF   | Z80 RAM (8 KB, mirrored to $3FFF)     |
| $4000-$5FFF   | YM2612 ports                          |
| $6000-$60FF   | Bank register (68000 bus window)      |
| $7F00-$7F0F   | VDP ports and H/V counter             |
| $7F11         | PSG port                              |
| $8000-$FFFF   | Bank window into 68000 address space  |

### I/O

- **Controllers:** 3-button and 6-button Genesis pads with TH-based state
  machine for 6-button detection and ~1.5 ms timeout (at 7.67 MHz)
- **Players:** 2 controller ports with independent state
- **SRAM:** Battery-backed save RAM parsed from ROM header ($1B0-$1BB), or
  from a table of ROM CRC-32s for games whose header does not declare it
  (for example Starflight, Madden NFL 98, and Sonic & Knuckles + Sonic The
  Hedgehog 3)
- **EEPROM:** Serial EEPROM saves for cartridges identified by ROM CRC-32

### Region Support

| Region | Scanlines | FPS | M68K Clock   | Z80 Clock    |
|----|------|---|-------|-------|
| NTSC   | 262       | 60  | 7.670454 MHz | 3.579545 MHz |
| PAL    | 313       | 50  | 7.600489 MHz | 3.546895 MHz |

Region is auto-detected from the ROM header region field at $1F0. Multi-region
ROMs run as USA when the header lists it, otherwise Japan, otherwise Europe. A
game that does not run in the region its header gives is identified by ROM
CRC-32. There is no manual region setting.

## Architecture

```
version.go             Application name and version
cmd/
  desktop/             Desktop entry point (eblitui desktop UI)
    icon.webp            Application icon
adapter/
  adapter.go           CoreFactory: system info and emulator creation
core/                  Core emulator (platform-independent)
  emulator.go            Main loop: runs the components on the system clock
  timing.go              System clock divisors and fixed times
  cycle_dispenser.go     Scanline width in system cycles
  memory.go              Native bus, flat memory, and ROM access for the UI
  audio.go               FM+PSG mixing and Model 1 VA3 low-pass filter
  ym2612.go              YM2612 FM synthesizer (channels, operators, algorithms)
  ym2612_operator.go     Operator phase/amplitude computation, ladder effect
  ym2612_envelope.go     ADSR envelope generator with rate scaling
  ym2612_lfo.go          Low-frequency oscillator (AM/FM modulation)
  ym2612_phase.go        Phase generator
  ym2612_timer.go        Timer A/B management
  vdp.go                 VDP core: control port, registers, DMA, interrupts
  vdp_render.go          Scanline rendering pipeline and layer compositing
  vdp_plane.go           Background plane rendering
  vdp_sprite.go          Sprite rendering
  vdp_window.go          Window layer rendering
  vdp_dma.go             DMA transfer implementation
  vdp_fifo.go            Write FIFO timing
  mem.go                 68000 bus: ROM, RAM, SRAM, I/O, VDP port mapping
  mapper.go              Cartridge bank switching ($A130F3-$A130FF)
  eeprom.go              Serial EEPROM on the cartridge
  rom_layout.go          ROMs in two parts with a gap between them
  cart_games.go          Cartridge features that the ROM header does not tell, by ROM CRC-32
  z80mem.go              Z80 memory: RAM, YM2612 ports, bank switching
  io.go                  Controller ports, version register, I/O control
  region.go              NTSC/PAL timing constants and ROM region detection
  rom.go                 ROM header product number and checksum
  serialize.go           Save state container and shared state
  *_serialize.go         Save state fields of the VDP, YM2612, and I/O
gamedata/              Game data embedded into the binary
  metadata/              Game metadata, one JSON file per title
  cheats/                Cheats, one JSON file per title
  rumbles/               Rumble definitions, one .erumble file per title
utils/
  dev_runner/          Development runner
packaging/
  macos_info.plist       macOS app bundle metadata
  emmd.desktop           Linux desktop entry for the AppImage
  icon-512.png           Linux AppImage icon
docs/                    Technical reference documentation
```

The `core/` package is platform-independent. It implements the
`eblitui/coreif` interfaces:

- **Emulator** - frame execution, framebuffer, audio, input
- **AspectProvider** - pixel aspect ratio of each frame
- **SaveStater** - save and load state with CRC verification
- **BatterySaver** - SRAM and EEPROM get/set for persistent saves
- **GameROM** - ROM access for cheats that change the ROM
- **Memory** - RAM access by native 68000 bus address (main RAM at
  `$FF0000`, Z80 RAM at `$A00000`) and by the flat RetroAchievements
  layout (main RAM at `$000000`, cartridge RAM at `$010000`)

The `adapter/` package bridges between the core and the UI by
implementing `CoreFactory` and `CartridgeIdentifier`. `cmd/desktop` is a thin
entry point that passes the adapter and the game data to the desktop UI.

## Save States

Save states capture the complete emulator state including:

- 68000 and Z80 CPU registers and execution state
- 64 KB main RAM and 8 KB Z80 RAM
- SRAM or EEPROM contents (if present)
- Cartridge bank registers
- Full VDP state (VRAM, CRAM, VSRAM, registers, DMA and FIFO state)
- YM2612 state (all channels, operators, envelopes, timers, DAC)
- SN76489 PSG state
- I/O controller state and 6-button detection counters
- Audio filter state for seamless audio continuity

States hold a CRC-32 of their contents and the product number from the ROM
header. A state that is damaged or from a cartridge with another product number
is rejected. Save states are not available for a cartridge whose header has no
usable product number.

## Testing

```
go test ./... -count=1
```

`make test-compressed-embeds` tests the game data package with the zip archives
that the make targets embed.

The test suite covers:

- VDP rendering, sprites, planes, window, DMA, FIFO, and interlace modes
- YM2612 algorithms, envelope generation, LFO, phase, DAC, timers, CSM
  mode, and SSG-EG
- PSG tone and noise generation
- Audio mixing and low-pass filter behavior
- I/O controller reads for 3-button and 6-button pads
- Memory bus mapping and access
- SRAM, EEPROM, bank switching, and split ROM layouts
- ROM header parsing and checksum validation
- Save state serialization and deserialization round-trips
- Region detection from ROM headers
- Embedded metadata, cheats, and rumble files

## Compatibility

This emulator targets officially licensed and released Genesis games.

**Not supported:**

- Unlicensed or homebrew games
- Prototype or beta ROMs
- Virtua Racing, which needs the SVP coprocessor on its cartridge
- More than two controllers
- Non-controller peripherals (light gun, mouse, multitap, etc.)
- Locking two ROMs together. Sonic & Knuckles lock-on needs a combined ROM

## Dependencies

- [ebiten](https://github.com/hajimehoshi/ebiten) - rendering and input
  (desktop)
- [oto](https://github.com/ebitengine/oto) - audio output (desktop)
- [go-chip-m68k](https://github.com/user-none/go-chip-m68k) - Motorola
  68000 CPU
- [go-chip-z80](https://github.com/user-none/go-chip-z80) - Zilog Z80 CPU
- [go-chip-sn76489](https://github.com/user-none/go-chip-sn76489) -
  SN76489 PSG
- [eblitui](https://github.com/user-none/eblitui) - shared emulator UI
  framework (desktop)

## License

See LICENSE file.
