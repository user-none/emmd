# utils

Command-line tools for development. Each tool is a self-contained `main`
package in its own subdirectory. Run them with `go run ./utils/<tool>` or
build with `go build ./utils/<tool>`.

## dev_runner

A game runner that should be used for development. It is decoupled from
the UI and outputs additional information to the console: the frame rate
and the min/max/average `RunFrame` time once per emulated second.

```
frame 60  fps 60.00 | fmin 1.200, fmax 2.750, favg 1.425 ms
```

It also includes a stall watchdog that detects when the emulation loop
stops advancing (such as an infinite loop). It prints the stage the loop
was in and dumps every goroutine's stack to stderr.

Usage:

```
go run ./utils/dev_runner -rom game.md
```

Flags:

| Flag | Default | Meaning |
|------|---------|---------|
| `-rom` | (required) | ROM file, raw or in a zip/7z/rar/gz archive |
| `-save` | (none) | SRAM save file. A directory uses `<product number>.srm` inside it, the ROM header serial the desktop UI uses as the game ID; a ROM without a usable product number needs a file path. Loaded on start if it exists and written on close. Ignored for ROMs without SRAM. |
| `-load-state` | (none) | Save state to load at startup; it must come from the same cartridge (by serial) |
| `-dump-dir` | `.` | Directory key 8 state dumps are written into, created if missing |
| `-six-button` | `false` | Enable 6-button controllers |
| `-p1-pad` | `0` | Gamepad index for player 1, or `none`. The keyboard is always player 1. |
| `-p2-pad` | `1` | Gamepad index for player 2, or `none` |
| `-cpuprofile` | (none) | Write a CPU profile to the file |
| `-memprofile` | (none) | Write an allocation profile to the file on exit (`go tool pprof -sample_index=alloc_space`) |

Movement keys are:

- W (up)
- S (down)
- A (left)
- D (right)
- J (A)
- K (B)
- L (C)
- U (X)
- I (Y)
- O (Z)
- M (Mode)

Additional keys:

- Enter (start)
- 0 (pause emulation)
- 7 (toggle turbo: frames run unpaced until toggled off)
- 6 (toggle a Go runtime execution trace: the first press starts
  recording into a timestamped file in the working directory, the next
  stops it; traces grow by several MB per second, so keep captures short)
- 8 (dump the machine state: writes a `dump-<timestamp>` directory under
  `-dump-dir` holding `save.state`, loadable with `-load-state`, plus
  `header.txt` with the decoded state header and one `<field>.bin` per
  field under a directory per chunk tag)
- F11 (toggle fullscreen)
