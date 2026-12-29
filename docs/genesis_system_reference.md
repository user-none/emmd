# Sega Genesis / Mega Drive System Reference

Technical reference for the overall Genesis hardware architecture, memory map,
controller I/O, cartridge format, interrupt system, bus arbitration, and boot
sequence.

For details on the VDP (video display processor), see `vdp_reference.md`.
For details on the YM2612 FM synthesizer, see `ym2612_reference.md`.
For details on audio system integration, mixing, and Z80 sound driver
communication, see `genesis_sound_integration.md`.

This document does not cover the Motorola 68000 or Zilog Z80 CPU internals, nor
the TI SN76489 PSG internals, as those are documented in their respective module
source trees.

Sega's manuals are compared throughout, with their printed page numbers:

- **Japanese manual:** Mega Drive Software Development Manual (1991-03-17)
- **English manual:** Genesis Software Manual (1992-02-24)
- **Complement:** the Complement to the Software Development Manual, in Japanese
  (1991-03-17) and English (1991-07-09). Its Japanese edition also contains a
  sound manual with its own page numbers, called the Japanese sound manual here
- **English sound manual:** Genesis Sound Software Manual (1992-02-21)

Where they disagree, a **Manual conflict** note gives both statements.

---

## 1. System Overview

The Sega Genesis (known as Mega Drive outside North America) is a 16-bit home
console built around a dual-CPU architecture with dedicated video and audio
hardware.

### 1.1 Major Components (Discrete Model 1, VA0-VA5)

| Component | Part Number | Function |
|-----------|-------------|----------|
| Main CPU | Motorola 68000 (MC68000P8/P10) | 16/32-bit main processor |
| Co-processor | Zilog Z80 (Z84C0008PEC or equiv.) | 8-bit sound CPU |
| VDP | Sega 315-5313 (Yamaha YM7101) | Video display processor + embedded SN76489 PSG |
| FM Synth | Yamaha YM2612 | 6-channel FM synthesis |
| I/O Controller | Sega 315-5309 | Controller ports, serial, version register |
| Bus Arbiter | Sega 315-5308 | 68K/Z80 bus arbitration |
| Work RAM | 64 KB DRAM | 68000 main memory |
| VRAM | 64 KB DRAM | Video RAM (VDP-local) |
| Z80 RAM | 8 KB SRAM | Z80 program and data RAM |

### 1.2 Bus Architecture

The system uses two distinct buses mediated by a bus arbiter:

**68000 Bus** (24-bit address, 16-bit data):
- Cartridge ROM (directly mapped at $000000)
- 64 KB work RAM ($FF0000, mirrored through $E00000-$FFFFFF)
- VDP ports ($C00000-$C0001F, mirrored through $C00000-$DFFFFF)
- I/O controller registers ($A10000-$A1001F)
- Z80 address space window ($A00000-$A0FFFF, accessible when 68K holds Z80 bus)

**Z80 Bus** (16-bit address, 8-bit data):
- 8 KB Z80 RAM ($0000-$1FFF)
- YM2612 FM synthesizer ($4000-$5FFF)
- PSG (SN76489) write port ($7F11)
- 32 KB banked window into 68K address space ($8000-$FFFF)

The bus arbiter mediates access between the two buses. The 68K can request the
Z80 bus (pausing the Z80), and the Z80 can access 68K memory through its bank
window (which stalls the 68K during the access). The PSG is physically inside the
VDP but is accessible from both CPUs. The YM2612 is on the Z80 bus; the 68K
accesses it at $A04000-$A04003 when it holds the Z80 bus.

---

## 2. 68000 Memory Map

The 68000 has a 24-bit address bus, providing a 16 MB address space. The upper
8 bits of any 32-bit address are ignored.

| Address Range | Size | Description |
|---------------|------|-------------|
| $000000-$3FFFFF | 4 MB | Cartridge ROM (read-only; directly mapped, or through the bank registers, section 2.2) |
| $400000-$7FFFFF | 4 MB | Unused (reads return open-bus values; writes ignored) |
| $800000-$9FFFFF | 2 MB | Reserved (32X maps here; accessing without 32X may lock system) |
| $A00000-$A0FFFF | 64 KB | Z80 address space window (only accessible when 68K holds Z80 bus) |
| $A10000-$A1001F | 32 bytes | I/O registers (version, controller data/ctrl, serial) |
| $A11100-$A11101 | 2 bytes | Z80 BUSREQ register |
| $A11200-$A11201 | 2 bytes | Z80 RESET register |
| $A14000-$A14003 | 4 bytes | TMSS VDP unlock register |
| $A14101 | 1 byte | TMSS ROM/cartridge bus select |
| $A130F0-$A130FF | 16 bytes | Cartridge bank-switching / SRAM control |
| $C00000-$DFFFFF | 2 MB | VDP ports (mirrored every 32 bytes; see `vdp_reference.md`) |
| $E00000-$FFFFFF | 2 MB | 68K work RAM (64 KB physical, mirrored every $10000) |

The table describes how the hardware decodes addresses. Sega's memory maps
(pages 1-4 of the Japanese and English manuals) document less and mark the rest
for software:

- **Reserved:** $400000-$9FFFFF, $A12000-$AFFFFF and $B00000-$BFFFFF
- **Access prohibited:** $A10020-$A10FFF, $A11002-$A110FF, $A11102-$A111FF,
  $A11202-$A11FFF, $C00012-$DFFFFF and $E00000-$FEFFFF

Work RAM is documented only at $FF0000-$FFFFFF. The Japanese map labels
$E00000-$FEFFFF "RAM IMAGE", so it shows the mirroring; the English map does not.
Page 3 of both manuals prints $A1FFFF as the end of the I/O area and of the
control area, while the map on page 1 ends them at $A11000 and $A12000.

Technical Bulletin #15 warns that an access to an illegal area may not return
DTACK and can hang the console. The official maps also do not show $A130F0 or
$A14000.

$A11000 is the memory mode register: only D8 is used, write-only, 0 = ROM mode,
1 = D-RAM mode (development hardware). It is in ROM mode at power-on (Japanese
manual page 76). Byte access is allowed.

### 2.1 VDP Port Mirroring ($C00000-$DFFFFF)

The VDP address decode uses bits A1-A4 for port selection. Higher address bits
within the $C00000-$DFFFFF range are ignored, creating extensive mirroring.

| Base Address | Port | Access |
|-------------|------|--------|
| $C00000 | VDP data port | 8/16-bit R/W |
| $C00002 | VDP data port (mirror) | 8/16-bit R/W |
| $C00004 | VDP control / status port | 16-bit R/W (read = status) |
| $C00006 | VDP control (mirror) | 16-bit R/W |
| $C00008-$C0000E | HV counter (mirrored) | 8/16-bit read-only |
| $C00011 | SN76489 PSG write | 8-bit write-only (odd byte) |
| $C00013-$C00017 | PSG (mirrors) | 8-bit write-only |

The access sizes in the table are what the port decodes. For software, Sega
allows only word and long word access to VRAM, CRAM and VSRAM through the data
port (`vdp_reference.md` section 2).

Sega's port table documents $C00000 to $C00008 and $C00011, with $C00002 and
$C00006 usable like $C00000 and $C00004. It lists $C0000A-$C0000E and the upper
byte of $C00010 as prohibited.

### 2.2 Bank-Switching / SRAM Registers ($A130F0-$A130FF)

Used by cartridges larger than 4 MB (e.g., Super Street Fighter II) and
cartridges with battery-backed SRAM (Genesis Technical Bulletin #20,
"Regarding MEGA DRIVE Bank Switching").

ROM is divided into 4 Mbit (512 KB) banks, bank 0 to bank 63 (256 Mbit
maximum). The cartridge area $000000-$3FFFFF is divided into eight 512 KB
areas. Area 0 holds the vectors and is fixed to bank 0; any bank can be
assigned to areas 1-7. The registers are at the odd addresses:

| Register | Address | Function |
|----------|---------|----------|
| REG 0 | $A130F1 | D1: write protect (0 write, 1 protect); D0: ROM (0) or RAM (1) at $200000-$3FFFFF; D7-D2: 0 |
| REG 1 | $A130F3 | Bank for area 1, $080000-$0FFFFF |
| REG 2 | $A130F5 | Bank for area 2, $100000-$17FFFF |
| REG 3 | $A130F7 | Bank for area 3, $180000-$1FFFFF |
| REG 4 | $A130F9 | Bank for area 4, $200000-$27FFFF |
| REG 5 | $A130FB | Bank for area 5, $280000-$2FFFFF |
| REG 6 | $A130FD | Bank for area 6, $300000-$37FFFF |
| REG 7 | $A130FF | Bank for area 7, $380000-$3FFFFF |

REG 1-7 hold the bank number in D5-D0 (BN5-BN0); D7-D6 are 0. Areas 4-7
are ROM or RAM as selected by REG 0 D0 (section 8.1). At reset the write
protect is off and "the cartridge area becomes 32 Mbit ROM space": areas 0-7
show banks 0-7.

The bank registers are on the cartridge, not in the console, and the header
does not show whether a cartridge has them. Super Street Fighter II gives
$3FFFFF as its ROM end in the header although the ROM is 5 MB. The game
writes the registers with byte writes only and keeps its own copy of them in
work RAM.

Not documented: what a read of a bank register returns, what a word write
to the range does (a word write to $A130F2 also drives $A130F3), and what a
bank number past the end of the ROM reads.

**ROM with a gap:** The cartridge decides which addresses its ROM answers, and
some cartridges have two parts with a gap between them. A ROM file holds the
parts one after the other, without the gap:

| Cartridge | First part | Second part |
|-----------|------------|-------------|
| Triple Play 96, Triple Play - Gold Edition | $000000-$1FFFFF | $300000-$3FFFFF |
| QuackShot (World) (Rev A) | $000000-$03FFFF | $100000-$13FFFF |

This is derived from the games, not from a document: their code calls addresses
in the second part, the header's ROM end address is the end of the second part,
and QuackShot's header checksum, which the game computes up to that address,
matches with the gap in place. What a read of the gap returns is unknown;
QuackShot's checksum fits both $00 and $FF.

---

## 3. Z80 Memory Map

The Z80 has a 16-bit address bus. All peripherals are memory-mapped; the Z80 I/O
port space is unused on the Genesis.

| Address Range | Size | Description |
|---------------|------|-------------|
| $0000-$1FFF | 8 KB | Z80 RAM (program and data) |
| $2000-$3FFF | 8 KB | Z80 RAM mirror |
| $4000-$5FFF | 8 KB | YM2612 ports (4 registers, heavily mirrored) |
| $6000-$60FF | 256 bytes | Bank address register, mirrored (write-only; reads return $FF) |
| $6100-$7EFF | | Unused (reads return $FF) |
| $7F00-$7F1F | 32 bytes | VDP ports (same layout as 68K $C00000-$C0001F) |
| $7F20-$7FFF | | Reserved (accessing can lock the system) |
| $8000-$FFFF | 32 KB | 68K address space bank window |

Sega's Z80 map documents only Z80 RAM ($0000-$1FFF), the YM2612 at
$4000-$4003, the bank register at $6000, the PSG at $7F11 and the bank window.
It marks $2000-$3FFF as reserved and $4004-$5FFF and the rest of $6000-$7FFF
as access prohibited. The VDP ports at $7F00-$7F1F other than the PSG are not
documented by Sega.

**Manual conflict - PSG address:** Page 78 of the English manual starts the VDP
area of its Z80 map at $7FF0. The Japanese manual has $7F11 there, as do page 2 of
both manuals and both sound manuals.

From the 68K side, Sega marks $A04004-$A05FFF, $A06002-$A07FFF and
$A08000-$A0FFFF as prohibited, and states that the 68K must not access the Z80
bank area. $A02000-$A03FFF is "SEGA RESERVED" on page 2 and prohibited on page 77
of both manuals.

### 3.1 YM2612 Ports

Only 2 address lines (A0, A1) are decoded; the remaining bits mirror:

| Z80 Address | 68K Address | Function |
|-------------|-------------|----------|
| $4000 | $A04000 | Part I address register (also status read port) |
| $4001 | $A04001 | Part I data register |
| $4002 | $A04002 | Part II address register |
| $4003 | $A04003 | Part II data register |

See `ym2612_reference.md` for register details.

### 3.2 Bank Register ($6000)

The bank register selects which 32 KB page of the 68K address space is visible
at Z80 addresses $8000-$FFFF. The lower 15 bits of the 68K address come from the
Z80 address lines. The upper 9 bits (bits 15-23) are set via the bank register.

**Programming**: Write 9 times to bit 0 of address $6000, LSB first (bit 15
first, bit 23 last). The bank register must be written by the Z80. The value
cannot be read back. Each write shifts in one bit:

```
bank_register = (bank_register >> 1) | ((written_value & 1) << 8)
```

**Manual conflict - write order:** Both sound manuals write A15 first (Japanese
sound manual pages 1 and 2, English sound manual page 1). The Japanese one has a
worked example: for $C00000 the bits are 0, 0, 0, 0, 0, 0, 0, 1, 1. The table on
page 78 of both the Japanese and the English manual has the opposite order, A23
for the first write and A15 for the ninth.

**Manual conflict - setting it from the 68K:** The Japanese manual (page 77) and
the Japanese sound manual (page 1) say this is not possible. The English manual
(page 77) says it is. Sega's Corrections and Technical Bulletin #13 withdraw the
English statement.

The register is mirrored above $6000. Sega documents only $6000 and tells
programs not to use the addresses after it, but software exists that makes the
nine writes to $6000-$6008. The end of the mirror at $60FF is unconfirmed.
Sega's emulator setup in the Complement (page 7) assigns $6000-$63FF to the bank
register, but the same list also uses $400 blocks for the YM2612 and the PSG, so
it probably does not show the address decode.

After reset, the bank register defaults to $000 (all zero), mapping $8000-$FFFF
to 68K addresses $000000-$007FFF (beginning of cartridge ROM).

### 3.3 Z80 Access to 68K Address Space

When the Z80 reads or writes to $8000-$FFFF, the bus arbiter pauses the 68K,
performs the access on the 68K bus, then resumes the 68K. Bus conflicts
between the two CPUs are resolved first come, first served (Sound
Development Manual, BANK area).

The access delays both CPUs (Kabuto hardware notes, measured). Reads and
writes behave the same. In 68K cycles the access is made of:

| Part | 68K cycles |
|------|-----------|
| 68K releases the bus: it first finishes an access in progress or due within 2 cycles (`a`) | 1-6 (typically 1-4; up to 6 when that access is delayed by refresh) |
| Bus grant | 3 |
| Refresh delay of the Z80 access (`b`) | 0-2 |
| The access | 2 |

With `readdelay = a + 3 + b + 2` and `subcycle` the alignment of the 68K and
Z80 clocks, the notes give:

```
Z80 delay = (readdelay * 7 + 4 - subcycle) / 15     (Z80 cycles)
68K delay = (Z80 delay * 15 + subcycle + 46) / 7 - a (68K cycles)
```

The Z80 delay is 2-5 Z80 cycles, about 3.3 on average; the 68K delay is
about 11 68K cycles on average and includes the refresh delay of the Z80's
access. The parts run asynchronously, so a single access is not
predictable, and consoles differ (slightly under 3 Z80 cycles on average
measured on a Mega Drive 3).

Separately, 68K bus refresh takes 2 of every 128 68K cycles; a Z80 access
that meets it is delayed as well (Kabuto hardware notes).

**Manual conflict - work RAM through the bank window:** The Japanese sound manual
(page 1) says the 68K work RAM ($FF0000-$FFFFFF) can only be written, not read.
The English sound manual (page 1) says the Z80 can access all of 68K memory, and
page 78 of the Japanese and the English manual gives no exception either.

---

## 4. Z80 Bus Arbitration

### 4.1 BUSREQ Register ($A11100)

The 68K requests and releases the Z80 bus through this register.

**Writing:**

| Operation | Value (word) | Value (byte to $A11100) | Effect |
|-----------|-------------|------------------------|--------|
| Request bus | $0100 | $01 | Pause Z80, grant bus to 68K |
| Release bus | $0000 | $00 | Resume Z80 execution |

**Reading:**

| Bit 0 value | Meaning |
|-------------|---------|
| 0 | Bus granted to 68K (Z80 halted; safe to access Z80 address space) |
| 1 | Z80 still running / bus not yet granted |

**Manual conflict - bit 0 polarity:** The table follows page 76 of the Japanese
and the English manual, and the Japanese sound manual (page 4). The English sound
manual (page 2) prints the opposite: "0 - Z-80 is using", "1 - 68K can access".

After writing $0100, the Z80 gives up the bus at the end of its current
machine cycle, not its current instruction: it samples BUSREQ on the last
clock of every machine cycle and floats its buses on the next clock, so the
longest response is one machine cycle (Z80 CPU User Manual, Bus
Request/Acknowledge Cycle). The Z80 can therefore be stopped in the middle
of an instruction, for example between the two bytes of a 16-bit access
(Plutiedev, Using the Z80). The 68K must poll the register until bit 0
reads 0.

**Other bits:** Sega documents only bit 0 (bit 8 of a word read). The other
bits are not driven by the register and are not documented. Software is
expected to test only bit 0, but some retail code tests the whole byte:
Double Dragon (USA, Europe) and Super Off Road (USA, Europe) (Accolade) poll
with `tst.b $A11100` / `beq`, which loops while the byte is 0. If the other
bits read 0 these games never leave the loop once the bus is granted; they
run on hardware, so those bits are not 0 there. The undriven lines hold the
last value on the data bus, which for these loops is the instruction word
the 68K prefetched after the `tst`. Reads therefore return that word (the
word at the address after the current instruction) with bit 0 (bit 8 of the
word) replaced by the bus grant state.

### 4.2 RESET Register ($A11200)

| Operation | Value (word) | Value (byte to $A11200) | Effect |
|-----------|-------------|------------------------|--------|
| Assert reset | $0000 | $00 | Hold Z80 in reset state |
| Deassert reset | $0100 | $01 | Release Z80 from reset |

Asserting reset clears the Z80's program counter and registers and stops it.
Releasing reset starts it running from $0000.

The Z80 /RESET line must be held low for a minimum of 3 Z80 clock cycles
(~838 ns) for the reset to take effect.

**IMPORTANT**: The YM2612 shares the Z80 reset line. Resetting the Z80 also
resets the YM2612, whose manual gives a reset pulse of 192 of its master clock
cycles, 24 us at 8 MHz. The YM2612 master clock is the 68K clock, so software
waits at least 192 68K cycles (about 25 us).

A shorter pulse resets the YM2612 too. Many games hold the reset for only 16 to 40
68K cycles. Mega Games 3 (Europe, Asia) holds it for 36 while the YM2612's DAC is
still on, does not turn the DAC off, and then plays music on channel 6, which the
DAC would mute. The shortest pulse that works is not known.

**Manual conflict - YM2612 reset time:** The 192 cycles are from the YM2612 part of
the Japanese Complement (its page 36), as a standard value without a minimum. Both
sound manuals print 26 ms (Japanese page 3, English page 2), about 1000 times as
long. "26 us" is probably meant, which is close to 192 cycles.

### 4.3 Standard Z80 Initialization Sequence

This follows the order in Sega's Mega Drive Sound Development Manual, with
the bus grant poll and the reset hold time added:

1. Request Z80 bus: write $0100 to $A11100
2. Deassert Z80 reset: write $0100 to $A11200
3. Poll $A11100 until bit 0 reads 0 (bus granted)
4. Load Z80 program to $A00000-$A01FFF using byte writes
5. Assert Z80 reset: write $0000 to $A11200
6. Release bus: write $0000 to $A11100
7. Wait at least 192 68K cycles from step 5
8. Deassert reset: write $0100 to $A11200

The Z80 now executes from address $0000 in its RAM.

### 4.4 Mid-Operation Bus Access

To access Z80 bus devices (YM2612, Z80 RAM) from the 68K during normal
operation:

1. Write $0100 to $A11100 (request bus)
2. Poll $A11100 until bit 0 reads 0 (bus granted)
3. Perform accesses (write YM2612 at $A04000-$A04003, read/write Z80 RAM, etc.)
4. Write $0000 to $A11100 (release bus)

### 4.5 Access Constraints

- Z80 address space ($A00000-$A07FFF, including the YM2612 ports) can only be
  accessed by the 68K when the 68K holds the bus (BUSREQ granted) and the Z80
  is not in reset
- The Z80 data bus is 8 bits wide: only byte accesses (reads and writes) to
  the Z80 area transfer correct data
- For every DMA from 68K memory (all DMA except fill and copy), Sega requires a
  Z80 bus request first. The other rules, and where the manuals differ on them,
  are in `vdp_reference.md` section 13. The 68K is stopped during a memory to
  VRAM/CRAM/VSRAM DMA; the Z80 keeps running unless it accesses the 68K bus.
- If the 68K accesses $A100xx just before a Z80 bus cycle on the 68K bus, the
  Z80 cycle is shortened. Sega's remedy is to request the Z80 bus before the
  $A100xx access and release it afterwards. Reading $A10000-$A100FF without a Z80
  bus request changes the Z80's wait state from 250 ns to 110 ns (Technical
  Bulletin #4).
- At power-on both the bus request and the reset are applied to the Z80 (Japanese
  manual page 76). The English manual (page 76) says that the 68K has access to
  the Z80 bus and that the Z80 is reset automatically.

**Manual conflict - Z80 cycle after $A100xx:** The Complement (page 14) says the
Z80 sometimes cannot read or write correct data; the English version says the
cycle may become too short. Addendum #3 first says "there are times when", then
that the Z80 cannot do it.

---

## 5. Interrupt System

### 5.1 68000 Interrupt Levels

The 68000 supports 7 hardware interrupt priority levels. The Genesis uses three:

| Level | Vector # | Vector Address | Source | Description |
|-------|----------|----------------|--------|-------------|
| 2 | 26 | $068 | External / TH pin | Controller TH-pin interrupt (when enabled via I/O control register bit 7), signaled to the VDP by a falling edge on its HL pin |
| 4 | 28 | $070 | HBlank (VDP) | Horizontal blank interrupt, configurable via VDP register $0A |
| 6 | 30 | $078 | VBlank (VDP) | Vertical blank interrupt, once per frame at start of vertical blanking |

### 5.2 Interrupt Masking

The 68000 status register contains a 3-bit interrupt priority mask (bits 8-10).
Only interrupts with a priority level **strictly greater** than the current mask
value are accepted. Level 7 is non-maskable but is not used by the Genesis in
normal operation.

The 68000 interrupt inputs are **level-triggered**, not edge-triggered. If an
interrupt is asserted while the mask blocks it, and the mask is later lowered,
the interrupt fires immediately if the signal is still asserted.

### 5.3 VDP Interrupt Enable Bits

The VDP has independent enable bits controlling whether interrupt signals are
generated at all. Both the VDP enable bit and the 68000 SR mask must allow the
interrupt for a handler to execute.

| VDP Register | Bit | Name | Function |
|-------------|-----|------|----------|
| $00 | 4 | IE1 | HBlank interrupt enable (1 = generate Level 4 interrupt) |
| $01 | 5 | IE0 | VBlank interrupt enable (1 = generate Level 6 interrupt) |
| $0B | 3 | IE2 | External interrupt enable (1 = generate Level 2 interrupt) |

### 5.4 HBlank Interrupt Counter (VDP Register $0A)

The VDP maintains an internal counter loaded with the value in register $0A at
line 0. The counter decrements at the end of the display period of each
displayed line and of the first V-blank line. When it expires:

- A Level 4 interrupt is requested; the 68K sees it while IE1 is set
- The counter is reloaded from register $0A

Register $0A = $00 generates an interrupt every scanline, $01 every other
scanline, $02 every third scanline, etc. This is the English manual's list; the
Japanese one differs (`vdp_reference.md`, register $0A).

On the later V-blank lines the counter is only reloaded from register $0A.

### 5.5 Z80 Interrupt

The Z80 operates in Interrupt Mode 1 (IM 1). When the maskable interrupt (/INT)
is asserted and interrupts are enabled (EI), the Z80 executes RST $38 (push PC,
jump to $0038).

The Z80 /INT line is tied to the VDP VBlank signal. It fires once per frame at
the start of VBlank and is held low for approximately 228 Z80 clock cycles
(~63.7 us at NTSC speed). If the interrupt handler completes within that window
and re-enables interrupts (EI), it will re-trigger. Games typically include
delay loops to avoid this.

If interrupts are disabled (DI) when /INT is asserted, the interrupt is lost for
that frame. The Z80 has no NMI connection in normal Genesis operation.

The VBlank interrupt is the only Z80 interrupt source. The YM2612 timer
interrupts are not connected.

**Manual conflict - interrupt length:** The Japanese sound manual (page 2) gives
one line, about 64 us, from the start of V-blank. The English sound manual (page
1) prints a 16 ms period and a "64ms length", which does not fit in the period.

### 5.6 Interrupt During Serial Reception

When a serial receive interrupt (level 2) overlaps with an H-int or V-int, the
VDP can take the acknowledge of one for the other, as it does between H-int and
V-int (`vdp_reference.md` section 16). An H-int can then turn into a second
receive interrupt. The receive flag tells the two apart: it is set together with
a real receive interrupt and is clear in the false one. For V-int, Sega suggests
turning V-int off and polling the VB status bit instead (Complement page 16,
Addendum #3).

---

## 6. Controller I/O

### 6.1 DB-9 Connector Pinout

The Genesis controller port uses a standard male DB-9 connector on the console.

```
  DB-9 Male (console front)
  -------------------------
  \  1   2   3   4   5  /
   \  6   7   8   9  /
    -----------------
```

| Pin | Signal | Direction | Function |
|-----|--------|-----------|----------|
| 1 | D0 | Controller to Console | Up |
| 2 | D1 | Controller to Console | Down |
| 3 | D2 | Controller to Console | Left / GND when TH=0 |
| 4 | D3 | Controller to Console | Right / GND when TH=0 |
| 5 | VCC | Console to Controller | +5V power |
| 6 | TL | Controller to Console | Button B (TH=1) / Button A (TH=0) |
| 7 | TH | Console to Controller | Select line (active output) |
| 8 | GND | - | Ground |
| 9 | TR | Controller to Console | Button C (TH=1) / Start (TH=0) |

All button signals use **active-low** signaling: 0 = pressed, 1 = released.

The 3-button controller uses a 74HC157 quad 2-input multiplexer. The TH (select)
line switches which set of inputs is routed to the output pins. All pins have
internal pull-up resistors.

### 6.2 I/O Register Map ($A10001-$A1001F)

All I/O registers are byte-wide at odd addresses.

#### 6.2.1 Version Register ($A10001, Read-Only)

| Bit | Name | Description |
|-----|------|-------------|
| 7 | MODE | 0 = Domestic (Japan), 1 = Overseas (US/Europe) |
| 6 | VMOD | 0 = NTSC (60 Hz), 1 = PAL (50 Hz) |
| 5 | DISK | 0 = Expansion unit connected, 1 = not connected (Sega's manual names it the FDD unit; the Mega CD uses it) |
| 4 | - | Reserved |
| 3-0 | VER | Hardware version ($0 = no TMSS, $1+ = TMSS present) |

Common composite values (no expansion unit):

| Value | Region |
|-------|--------|
| $20 | Japan NTSC (Mega Drive) |
| $60 | Japan PAL |
| $A0 | USA NTSC (Genesis) |
| $E0 | Europe PAL (Mega Drive) |

The I/O registers accept byte and word access; on a word access only the lower
byte is meaningful. A word read returns the register in both bytes, so the even
address before each register reads the same value.

#### 6.2.2 Data Registers ($A10003, $A10005, $A10007)

| Address | Port |
|---------|------|
| $A10003 | Port 1 (player 1 controller) |
| $A10005 | Port 2 (player 2 controller) |
| $A10007 | Port 3 (expansion / modem) |

Default state: $7F.

Bit layout:

| Bit 7 | Bit 6 | Bit 5 | Bit 4 | Bit 3 | Bit 2 | Bit 1 | Bit 0 |
|-------|-------|-------|-------|-------|-------|-------|-------|
| - | TH | TR | TL | D3 (Right) | D2 (Left) | D1 (Down) | D0 (Up) |

- **Bit 7**: Not connected to the connector; latches any value written to it
- **Bit 6 (TH)**: DB-9 pin 7, select line for controllers
- **Bit 5 (TR)**: DB-9 pin 9, Button C/Start
- **Bit 4 (TL)**: DB-9 pin 6, Button B/A
- **Bits 3-0 (D3-D0)**: DB-9 pins 4-1, direction/button data

Writing to the data port sets the value of pins configured as outputs. Reading
returns the current state: external values for input pins, last written values
for output pins.

#### 6.2.3 Control Registers ($A10009, $A1000B, $A1000D)

| Address | Port |
|---------|------|
| $A10009 | Port 1 |
| $A1000B | Port 2 |
| $A1000D | Port 3 |

Default state: $00 (all inputs).

Bit layout:

| Bit 7 | Bit 6 | Bit 5 | Bit 4 | Bit 3 | Bit 2 | Bit 1 | Bit 0 |
|-------|-------|-------|-------|-------|-------|-------|-------|
| INT | PC6 | PC5 | PC4 | PC3 | PC2 | PC1 | PC0 |

- **Bit 7 (INT)**: TH-interrupt enable. 1 = TH transition triggers Level 2
  interrupt
- **Bits 6-0**: Pin direction. 0 = input (from peripheral), 1 = output (to
  peripheral)

For standard gamepad operation, write **$40** to configure TH as output while
bits 5-0 remain inputs.

#### 6.2.4 Serial Communication Registers

Each port has three serial registers:

| Address | Register | Port | Access |
|---------|----------|------|--------|
| $A1000F | TxData1 | 1 | R/W |
| $A10011 | RxData1 | 1 | Read |
| $A10013 | S-Ctrl1 | 1 | R/W |
| $A10015 | TxData2 | 2 | R/W |
| $A10017 | RxData2 | 2 | Read |
| $A10019 | S-Ctrl2 | 2 | R/W |
| $A1001B | TxData3 | 3 | R/W |
| $A1001D | RxData3 | 3 | Read |
| $A1001F | S-Ctrl3 | 3 | R/W |

**S-Ctrl bit layout:**

| Bit 7-6 | Bit 5 | Bit 4 | Bit 3 | Bit 2 | Bit 1 | Bit 0 |
|---------|-------|-------|-------|-------|-------|-------|
| BPS (baud rate) | SIN | SOUT | RINT | RERR | RRDY | TFUL |

Baud rate select (bits 7-6): 00 = 4800, 01 = 2400, 10 = 1200, 11 = 300 bps.

BPS, SIN, SOUT and RINT are read/write; RERR, RRDY and TFUL are read-only.
RINT = 1 allows an interrupt when receive data is ready.

SIN/SOUT enable serial mode on the TR/TL pins respectively. In serial mode, TL
becomes serial data out and TR becomes serial data in.

**Manual conflict - receive pin:** The port diagram of the English manual (page
73) draws the receive line to TL. The Japanese diagram (page 73) draws it to TR,
which fits the SIN and SOUT bits in both manuals (page 75).

### 6.3 Three-Button Controller Protocol

#### 6.3.1 Setup

Write $40 to the control register to configure TH as output and all other pins
as inputs.

#### 6.3.2 Reading Buttons

The TH line (bit 6 of the data register) is toggled to select which set of
buttons appears on the data pins.

**TH = 1** (write $40 to data port, then read):

```
Bit:    7    6    5    4    3      2     1     0
        x    1    C    B    Right  Left  Down  Up
```

**TH = 0** (write $00 to data port, then read):

```
Bit:    7    6    5    4    3      2     1     0
        x    0    Start A   0      0     Down  Up
```

All button bits are active-low: 0 = pressed, 1 = released.

When TH=0, bits 3 and 2 (normally Left and Right) are forced to 0 by the
controller hardware. This serves as a controller-connected detection mechanism:
if both bits read low when TH is low, a controller is present.

The pad circuit drawing in the Complement (page 13, both languages) has B and C
the other way round. Its bit tables and sample program (pages 11 and 12) agree
with the layout above.

**Manual conflict - opposite directions:** Up and down, or left and right, can in
rare cases be pressed together. The Japanese Complement (page 19) and the
Corrections say software has to be able to process this input. The English
Complement (page 19) says to design software not to accept it.

### 6.4 Six-Button Controller Protocol

#### 6.4.1 Overview

The 6-button controller (model MK-1653) adds X, Y, Z, and Mode buttons while
maintaining full backward compatibility. It contains an internal state machine
that tracks TH transitions.

#### 6.4.2 State Machine and Timeout

The controller maintains an internal counter (states 0-7). Each TH transition
increments the counter by 1. The counter resets to 0 when TH stops changing
(implemented via an internal RC circuit); the measured idle time is
approximately 1.5 ms.

Sega's product specification sets the limits software must follow:

- A full read sequence finishes within 2 ms of its first TH change
- The next read sequence starts more than 10 ms later
- TH is left high (1) when a read sequence ends

Sega's technical bulletins require the pad to be read once per V-INT, from
within the V-INT routine (about 16 ms apart on NTSC, 20 ms on PAL). Reading the
pad more than once in V-INT can cause malfunctions.

#### 6.4.3 TH Cycle State Table

| State | TH | Data Returned | Description |
|-------|----|---------------|-------------|
| 0 | 1 | `x1CBRLDU` | Standard: C, B, Right, Left, Down, Up |
| 1 | 0 | `x0SA00DU` | Standard: Start, A, 0, 0, Down, Up |
| 2 | 1 | `x1CBRLDU` | Repeat of state 0 |
| 3 | 0 | `x0SA00DU` | Repeat of state 1 |
| 4 | 1 | `x1CBRLDU` | Repeat of state 0 |
| 5 | 0 | `x0SA0000` | **Detection**: bits 3-0 all zero (6-button ID) |
| 6 | 1 | `x1CBMXYZ` | **Extra buttons**: Mode, X, Y, Z |
| 7 | 0 | `x0SA1111` | End marker: bits 3-0 all one |

- **States 0-3**: Identical to a 3-button controller. Games that only toggle TH
  twice per frame see normal 3-button behavior.
- **State 5**: If bits 3-0 are NOT all zero, the device is a 3-button controller
  and the sequence should stop.
- **State 6**: Bits 3-0 contain Mode (3), X (2), Y (1), Z (0). All active-low.
- **State 7**: Bits 3-0 all one, distinguishing end of sequence.
- Data after state 7 (the 9th TH step onward) is not guaranteed.

#### 6.4.4 Recommended Read Sequence

1. Write $40 (TH=1) -> Read: C, B, Right, Left, Down, Up
2. Write $00 (TH=0) -> Read: Start, A, 0, 0, Down, Up
3. Write $40 (TH=1) -> Read: C, B, Right, Left, Down, Up
4. Write $00 (TH=0) -> Read: Start, A, 0, 0, Down, Up
5. Write $40 (TH=1) -> Read: C, B, Right, Left, Down, Up
6. Write $00 (TH=0) -> Read: Start, A, 0, 0, 0, 0 (check bits 3-0)
7. Write $40 (TH=1) -> Read: C, B, Mode, X, Y, Z (extra buttons)

Pad data is valid 2 us after TH changes, for both the 3-button and 6-button
pads. Wait at least 4 NOP instructions (2 us at the 68000 clock, including
prefetch) after each write before reading; data read earlier is not
guaranteed.

The older Complement (page 11) gives about 1 us, the time of 2 NOPs, for the
3-button pad, with undefined data until then. Software written to it reads after
2 NOPs.

#### 6.4.5 Backward Compatibility

Games that only toggle TH twice per frame interact with states 0-1, which
behave identically to a 3-button controller. However, some games toggle TH
more frequently, causing the state counter to advance past state 3 and
producing unexpected values. The 6-button controller's Mode button forces
3-button compatibility mode when held during power-on. Software cannot select
this mode, and holding Mode while pressing the reset button does not select it.

### 6.5 Controller Detection

**3-button controller present**: When TH=0, bits 3 and 2 both read 0 (grounded
by the controller). If these float high, nothing is connected.

**6-button controller**: At state 5 (TH=0), all four lower bits (D0-D3) read 0.
A 3-button controller would still show Up and Down state in D0-D1 at this point.

**Peripheral ID**: Sega's peripheral ID (Genesis Software Manual Addendum #1)
is built from two reads of the data port:

```
ID3 = (TH=1) and (D3 or D2)    ID2 = (TH=1) and (D1 or D0)
ID1 = (TH=0) and (D3 or D2)    ID0 = (TH=0) and (D1 or D0)
```

| ID | Device |
|----|--------|
| $D | 3-button pad (Addendum #1); also the 6-button pad (Technical Bulletin #27) |
| $F | Master System pad, or nothing connected |
| $3 | Mouse (Technical Bulletin #27) |
| $7 | Team Player (Technical Bulletin #27) |
| $0 | Modem (Technical Bulletin #4) |
| $E | RAM disk (Technical Bulletin #4) |

Addendum #1 lists $0, $3, $7 and $E as reserved or undefined; the later
bulletins assign them. The TH sequence above distinguishes the 3-button and
6-button pads.

---

## 7. ROM Cartridge Format

### 7.1 ROM Layout Overview

The first 512 bytes ($000-$1FF) contain:

- **$000-$0FF**: Motorola 68000 exception vector table (256 bytes)
- **$100-$1FF**: Cartridge information header (256 bytes)

Game code and data begin at $200.

### 7.2 Exception Vector Table ($000-$0FF)

Each entry is a 32-bit big-endian longword (64 entries total).

| Vector # | Address | Description |
|-----------|---------|-------------|
| 0 | $000-$003 | Initial Stack Pointer (SSP) |
| 1 | $004-$007 | Initial Program Counter (entry point) |
| 2 | $008-$00B | Bus Error |
| 3 | $00C-$00F | Address Error |
| 4 | $010-$013 | Illegal Instruction |
| 5 | $014-$017 | Division by Zero |
| 6 | $018-$01B | CHK Instruction |
| 7 | $01C-$01F | TRAPV Instruction |
| 8 | $020-$023 | Privilege Violation |
| 9 | $024-$027 | Trace |
| 10 | $028-$02B | Line-A Emulator |
| 11 | $02C-$02F | Line-F Emulator |
| 12-23 | $030-$05F | Reserved |
| 24 | $060-$063 | Spurious Interrupt |
| 25 | $064-$067 | Level 1 Interrupt (unused) |
| 26 | $068-$06B | Level 2 Interrupt (external / TH pin) |
| 27 | $06C-$06F | Level 3 Interrupt (unused) |
| 28 | $070-$073 | Level 4 Interrupt (HBlank) |
| 29 | $074-$077 | Level 5 Interrupt (unused) |
| 30 | $078-$07B | Level 6 Interrupt (VBlank) |
| 31 | $07C-$07F | Level 7 Interrupt (unused on Genesis) |
| 32-47 | $080-$0BF | TRAP #0 through TRAP #15 |
| 48-63 | $0C0-$0FF | Reserved |

**Key entries**:
- Vector 0: Initial SSP, typically $00FFFE00 or similar (top of 64 KB work RAM)
- Vector 1: Entry point, typically $00000200 (immediately after header)

### 7.3 Cartridge Information Header ($100-$1FF)

All text fields are ASCII, space-padded to their full length.

| Offset | Size | Field |
|--------|------|-------|
| $100-$10F | 16 bytes | System type |
| $110-$11F | 16 bytes | Copyright / release date |
| $120-$14F | 48 bytes | Domestic title |
| $150-$17F | 48 bytes | Overseas title |
| $180-$18D | 14 bytes | Serial number / version |
| $18E-$18F | 2 bytes | Checksum |
| $190-$19F | 16 bytes | I/O device support |
| $1A0-$1A3 | 4 bytes | ROM start address |
| $1A4-$1A7 | 4 bytes | ROM end address |
| $1A8-$1AB | 4 bytes | RAM start address |
| $1AC-$1AF | 4 bytes | RAM end address |
| $1B0-$1BB | 12 bytes | External memory (SRAM) info |
| $1BC-$1C7 | 12 bytes | Modem support |
| $1C8-$1EF | 40 bytes | Memo / reserved |
| $1F0-$1FF | 16 bytes | Region codes |

**Manual conflict - $1C8:** The English manual (page 83) calls this field "Memo".
The Complement (page 1, both languages) prohibits its use and has it filled with
spaces.

**Manual conflict - modem field $1BC:** The Complement (page 4, both languages)
gives `'MO'`, company, `'xx,y'` (game number and version) and `'zz'` (region and
microphone). The English manual (page 84) gives `'MO'`, company and `'yy.z'`
(modem number and version), without the last part.

#### 7.3.1 System Type ($100-$10F)

16-byte ASCII string identifying the platform:

- `"SEGA MEGA DRIVE "` - Standard for Japanese and European releases
- `"SEGA GENESIS    "` - Used by some North American releases

The TMSS firmware validates only that the first 4 bytes are `"SEGA"`.

#### 7.3.2 Copyright / Release Date ($110-$11F)

Format: `"(C)XXXX YYYY.ZZZ"` where XXXX is a 4-character publisher code, YYYY
is the year, and ZZZ is a 3-letter month abbreviation.

Example: `"(C)SEGA 1991.DEC"`

#### 7.3.3 Domestic and Overseas Titles ($120-$17F)

48 bytes each, ASCII or Shift-JIS for Japanese titles, space-padded.

#### 7.3.4 Serial Number / Version ($180-$18D)

Format: `"TT SSSSSSSS-VV"` where:
- TT = product type (GM = game, AI/AL = educational, OS = TMSS boot ROM)
- SSSSSSSS = serial number
- VV = revision (00 = first release)

#### 7.3.5 Checksum ($18E-$18F)

16-bit big-endian checksum. Sega's checksum program (Genesis Software Manual)
sums the big-endian 16-bit words from $200 through the ROM end address in the
header ($1A4-$1A7), allowing natural 16-bit overflow:

```
checksum = 0
for offset = $200 to header_rom_end, step 2:
    word = (ROM[offset] << 8) | ROM[offset + 1]
    checksum = (checksum + word) & $FFFF
```

Sega requires unused ROM space to be filled with $FF before the checksum is
computed. When the image is shorter than the header range or has an odd
trailing byte, the missing bytes are not defined by Sega.

#### 7.3.6 I/O Device Support ($190-$19F)

16 bytes of single-character codes for supported peripherals, space-padded:

| Code | Device |
|------|--------|
| J | 3-button joypad |
| 6 | 6-button joypad |
| 0 | Master System joypad |
| A | Analog joystick |
| 4 | Team Player (multitap) |
| G | Light gun |
| L | Activator |
| M | Mouse |
| B | Trackball |
| T | Tablet |
| V | Paddle controller |
| K | Keyboard / keypad |
| R | RS-232 serial / modem |
| P | Printer |
| F | Floppy disk drive |
| C | CD-ROM (Mega CD) |

Most cartridge games specify `"J"` or `"J6"`. Sega's lists do not include `G`
or `L`. Technical Bulletin #28 says to use `6` only when the X, Y and Z buttons
are used, otherwise `J`.

**Manual conflict - Master System joypad code:** The English manual (page 83)
prints the digit 0. The Complement (page 1, both languages) prints what looks like
the letter O. The manuals do not settle which is right.

#### 7.3.7 ROM and RAM Address Ranges ($1A0-$1AF)

- $1A0-$1A3: ROM start (always $00000000)
- $1A4-$1A7: ROM end (ROM size - 1, e.g., $001FFFFF for 2 MB)
- $1A8-$1AB: RAM start (always $00FF0000)
- $1AC-$1AF: RAM end (always $00FFFFFF)

#### 7.3.8 External Memory / SRAM ($1B0-$1BB)

12 bytes describing battery-backed SRAM or EEPROM. Filled with spaces if no
external memory is present.

| Offset | Size | Description |
|--------|------|-------------|
| $1B0-$1B1 | 2 bytes | Signature: ASCII `"RA"` |
| $1B2 | 1 byte | Type/flags byte |
| $1B3 | 1 byte | Second byte ($20 for SRAM, $40 for EEPROM) |
| $1B4-$1B7 | 4 bytes | Start address (big-endian) |
| $1B8-$1BB | 4 bytes | End address (big-endian) |

Type byte ($1B2) bit layout:

| Bits | Meaning |
|------|---------|
| 7 | Always 1 |
| 6 | 1 = non-volatile (battery-backed), 0 = volatile |
| 5 | Always 1 |
| 4-3 | Address mode: 00 = word-wide, 10 = even addresses, 11 = odd addresses, 01 = other (serially accessed EEPROM, RAM with a 4-bit data bus, etc.) |
| 2-0 | Always 0 |

Second byte ($1B3): bits 7-5 are the device type (001 = SRAM, 010 = EEPROM),
bits 4-0 are 0.

Common type byte values: $F8 = non-volatile, odd byte access (most common for
battery-backed SRAM).

Serial EEPROM cartridges, their protocol and wiring are covered in
`eeprom_reference.md`.

#### 7.3.9 Region Codes ($1F0-$1FF)

16 bytes; first 3 bytes contain active codes, remainder space-padded.

**Character format** (used by most games):

| Code | Region | Video |
|------|--------|-------|
| J | Japan / Asia | NTSC (60 Hz) |
| U | Americas | NTSC (60 Hz) |
| E | Europe | PAL (50 Hz) |

Multi-region ROMs combine codes: `"JUE"` for worldwide, `"JU "` for Japan +
Americas.

A few headers have a word instead of codes:

| Word | Same as | Seen in |
|------|---------|---------|
| `EUROPE` | E | Superman - The Man of Steel (Europe), Another World (Europe) |
| `JAPAN` | J | Daikoukai Jidai, Royal Blood, Sangokushi II and others |

The `U` in `EUROPE` is not the code for the Americas: Superman runs only on a
PAL console.

The field can be wrong. Back to the Future Part III (Europe) has `JUE`, but it
tests bit 6 (PAL) of the version register ($A10001) at startup and stops with a
black screen on an NTSC console.

**Hex digit format** (Technical Bulletin #31, later games): a single ASCII hex
character at $1F0, with $1F1-$1FF filled with spaces. Each bit enables one
hardware type: bit 0 = Japan NTSC, bit 1 = Japan PAL, bit 2 = Overseas NTSC
(North America, Brazil), bit 3 = Overseas PAL (Europe, Hong Kong). Example:
`"F"` = all regions.

---

## 8. SRAM / Battery Backup

### 8.1 SRAM Control Register ($A130F1)

| Bit | Name | Description |
|-----|------|-------------|
| 7-2 | - | Reserved |
| 1 | W | Write protect: 0 = SRAM is writable, 1 = write-protected |
| 0 | E | SRAM enable: 1 = SRAM visible, 0 = ROM visible |

Combined states:

| Value | Effect |
|-------|--------|
| $00 | SRAM hidden; ROM visible at $200000-$3FFFFF |
| $01 | SRAM visible, writable |
| $03 | SRAM visible, write-protected |

Bit 1 is "0: WRITE, 1: PROTECT" in Technical Bulletin #20, which matches the
Genesis Software Manual's RAM card procedure (write 1 for read/write, 3 for
write protect). At reset the write protect is off and the cartridge area is ROM.
The RAM card procedure (page 86) names the address $A130F0; a word write there
also drives $A130F1.

The register is needed only on cartridges whose ROM and SRAM share addresses. On
a cartridge of up to 16 Mbit (2 MB) ROM, backup RAM sits at $200000-$20FFFF and
is accessed the same way as work RAM, without writing $A130F1 (Genesis Software
Development Manual Complement; Technical Bulletin #20).

Some games with more than 2 MB of ROM have their SRAM at addresses without ROM,
and access it without writing $A130F1:

| Game | ROM | SRAM |
|------|-----|------|
| Triple Play 96, Triple Play - Gold Edition | $000000-$1FFFFF, $300000-$3FFFFF (section 2.2) | $200001-$20FFFF |
| HardBall '95 | $000000-$2FFFFF | $300001-$30FFFF |
| NBA Hang Time | $000000-$2FFFFF | $300001-$303FFF |
| Legend of Wukong | $000000-$21FFFF | $3C0001-$3C3FFF |

That such SRAM is always mapped is inferred from these games; the Sega documents
describe only SRAM at $200000.

### 8.2 Address Mapping

When SRAM is enabled, it appears in the $200000-$3FFFFF range, overlaying the
ROM that would otherwise be visible at those addresses. The exact sub-range is
defined by the start and end addresses in the ROM header ($1B4-$1BB).

Most games with battery-backed SRAM use odd-byte addressing in the range
$200001-$20FFFF (32 KB effective, appearing at odd addresses only).

SRAM that starts at $200001 is also reached by a word access at $200000, since the
68K addresses a word and the SRAM takes its low byte. NBA Live 95 writes its save
data this way and reads it back with word reads, of which it uses only the low
byte. What the high byte reads as is unknown.

The SRAM and the logic that answers $A130F1 are on the cartridge; the console
does not read the header. A header can therefore leave out SRAM the cartridge
has. With Sonic & Knuckles locked on to Sonic The Hedgehog 3, the header at $1B0
is the Sonic & Knuckles header, which declares no SRAM. The SRAM is on the
Sonic The Hedgehog 3 cartridge, whose header, at $2001B0 in the combined
address space, gives $200001-$2003FF. The game writes $01 to $A130F1, accesses
the SRAM with MOVEP at odd addresses from $200011, and writes $00 afterwards.

Some cartridges sold with SRAM also have an empty external memory entry, for
example Starflight, PGA Tour Golf, FIFA Soccer 97, NHL 98 and Madden NFL 98.
Other releases of the same game can declare it: the Super Hydlide header is empty
in the Japan release and gives $200001-$203FFF in the USA and Europe releases.

### 8.3 Typical Access Pattern

For a cartridge whose ROM and SRAM share addresses:

1. Write $01 to $A130F1 (enable SRAM, writable) or $03 (write-protected)
2. Read/write SRAM at header-specified address range
3. Write $00 to $A130F1 (disable SRAM, restore ROM visibility)

Backup RAM contents are not formatted at shipment; they are usually $FF but
this is not guaranteed. Sega notes that the first and last words are the most
prone to corruption.

---

## 9. TMSS (Trademark Security System)

### 9.1 Background

Introduced on Model 1 VA6 boards (late 1991) and present on all subsequent
hardware. The version register ($A10001) bits 3-0 are non-zero on TMSS-equipped
consoles.

### 9.2 Boot ROM Behavior

TMSS hardware includes a small boot ROM in the I/O controller. At power-on:

1. The TMSS ROM is mapped at $000000 (replacing the cartridge)
2. It reads $100 from the cartridge and checks for `"SEGA"` or `" SEGA"`
3. If found, it displays the trademark splash screen (~2.5 seconds)
4. It switches the cartridge back onto the bus and transfers control to the game
5. If not found, the console displays an error screen

### 9.3 VDP Unlock Register ($A14000)

Games must write the ASCII longword `"SEGA"` ($53454741) to $A14000 before
accessing the VDP. Without this write, VDP access locks the system.

### 9.4 Bus Select Register ($A14101)

| Bit 0 | Effect |
|-------|--------|
| 0 | TMSS ROM on the bus |
| 1 | Cartridge ROM on the bus |

Used by the TMSS boot ROM during startup. Games do not normally write this
register.

### 9.5 Standard Initialization Code

```
    move.b  ($A10001), d0       ; Read version register
    andi.b  #$0F, d0            ; Isolate hardware version
    beq.s   skip_tmss           ; If version 0, skip TMSS write
    move.l  #$53454741, ($A14000) ; Write "SEGA" to unlock VDP
skip_tmss:
```

---

## 10. Region and Timing

### 10.1 Master Oscillator

| Region | Master Clock | Derivation |
|--------|-------------|------------|
| NTSC | 53.693175 MHz | NTSC color subcarrier x 15 (3.579545 MHz x 15) |
| PAL | 53.203424 MHz | PAL color subcarrier x 15 (3.546895 MHz x 15) |

### 10.2 Clock Division

| Component | Divisor | NTSC Frequency | PAL Frequency |
|-----------|---------|----------------|---------------|
| 68000 CPU | /7 | 7.670454 MHz | 7.600489 MHz |
| Z80 CPU | /15 | 3.579545 MHz | 3.546895 MHz |
| YM2612 FM | /7 | 7.670454 MHz | 7.600489 MHz |
| SN76489 PSG | /15 | 3.579545 MHz | 3.546895 MHz |
| VDP pixel clock (H40) | /8 | ~6.712 MHz | ~6.650 MHz |
| VDP pixel clock (H32) | /10 | ~5.369 MHz | ~5.320 MHz |

The Z80 clock equals the NTSC color subcarrier frequency. The 68K clock is
master / 7 because the MC68000P8 is rated for 8 MHz maximum, and dividing by 7
stays under that limit.

The VDP pixel clock rows are not given in Sega's manuals (Genesis Software
Manual, Complement, Sega Technical Overview, Japanese manuals) and need
validation; see `vdp_reference.md` section 1.

### 10.3 Scanline and Frame Timing

| Parameter | NTSC | PAL |
|-----------|------|-----|
| Total scanlines per frame | 262 | 313 |
| Active display lines | 224 | 224 (or 240 in V30 mode) |
| VBlank lines | 38 | 89 (73 in V30 mode) |
| Frame rate | ~59.923 Hz | ~49.701 Hz |
| Master clocks per scanline | 3420 | 3420 |
| 68K cycles per scanline | ~488.57 (3420 / 7) | ~488.57 (3420 / 7) |
| Z80 cycles per scanline | 228 (3420 / 15) | 228 (3420 / 15) |

Each scanline is exactly 3420 master clock cycles in both regions. The frame
rate difference comes solely from the different number of scanlines per frame.

V30 mode is for PAL only; Sega's manual states the V30 bit is always 0 in NTSC
mode. The Japanese and the English manual print the same line counts, and both are
inconsistent in themselves:

| Mode | Lines per frame | Blanking lines, raster table (page 7) | Blanking lines, DMA section (Japanese page 36, English page 34) |
|------|-----------------|------------------------------|----------------------------|
| NTSC V28 | 262 | 38 | 36 |
| PAL V28 | 312 | 98 | 87 |
| PAL V30 | 312 | 82 | 71 |

The PAL display and blanking lines of the raster table add up to 322, not 312. The
Complement gives PAL V-blank periods of about 5.6 ms and 4.6 ms. The 313-line
total above matches the PAL frame rate, and the 38 lines for NTSC follow the
raster table and the 262-line total.

On PAL, a color change made at the start of the V-int shows at the bottom of the
screen, so software waits about 3 ms first (Complement page 20). The Japanese
version makes this a minimum ("about 3 msec or more"); the English one says "about
3msec".

### 10.4 Region Detection

The version register ($A10001) provides hardware region identification:
- Bit 7 (MODE): 0 = domestic (Japan), 1 = overseas
- Bit 6 (VMOD): 0 = NTSC, 1 = PAL

Software-side region detection uses the ROM header region codes at $1F0-$1FF
(see Section 7.3.9). Multi-region ROMs prefer NTSC when both NTSC and PAL
regions are specified.

---

## 11. Boot Sequence

### 11.1 Hardware Reset

1. 68000 reads initial SSP from ROM $000-$003
2. 68000 reads initial PC from ROM $004-$007
3. Execution begins at the initial PC address

The console has separate power-on and reset button lines (Maintenance Manual,
schematics of the VA4 board, which has the same 315-5364 bus arbiter as VA3):

| Line | Driven by | Goes to |
|------|-----------|---------|
| /SRES | Power-on circuit | Bus arbiter, I/O chip, VDP |
| /WRES | Reset button | Bus arbiter |
| /VRES | Bus arbiter | 68000 /RESET, cartridge connector |
| /ZRES | Bus arbiter | Z80 /RESET, YM2612 /IC |

The reset button therefore resets the 68000 and the cartridge's registers
(sections 2.2 and 8.1). It does not reset the I/O chip or the VDP with its PSG,
and work RAM, Z80 RAM and video memory keep their contents. Whether the button
also makes the bus arbiter assert /ZRES and change the Z80 bus request is not
documented and needs hardware validation.

Software uses this to tell a reset from power-on. Sega's initialization code
reads the control registers at $A10008 and $A1000C and skips its setup, which
includes clearing work RAM, when they are not 0. X-Men (USA, Europe) needs the
reset button to be finished: it writes "WBUT" to $FF0800, asks the player to
reset, and continues from there when it finds the value at boot.

The VDP is not reset (Technical Bulletin #12). A DMA in progress continues after
reset, and VDP accesses made while it runs have no effect, so software checks the
DMA busy flag in the VDP status register before accessing the VDP after reset. A
reset between the CPU setting the DMA parameters and the DMA starting also causes
trouble (Complement page 18, Corrections). The chart there marks the time from the
end of the register $17 write until /BG falls, during the write of the second
command word. VDP registers are 0 at power-on (Addendum #4).

### 11.2 Typical Software Initialization

1. Set status register to $2700 (supervisor mode, all interrupts masked)
2. Read version register at $A10001, check bits 3-0
3. If TMSS present (version != 0): write $53454741 to $A14000
4. Initialize VDP registers via control port $C00004
5. Clear 68K work RAM ($FF0000-$FFFFFF)
6. Clear VRAM, CRAM, VSRAM via VDP writes
7. Configure controller ports: write $40 to $A10009 and $A1000B
8. Load and start the Z80 sound driver (if applicable) with the sequence in
   section 4.3
9. Enable interrupts by lowering SR mask
10. Enter game main loop

---

## 12. Hardware Revisions

For audio-related hardware differences (YM2612 vs YM3438 variants, analog
mixing circuits, low-pass filter characteristics), see `ym2612_reference.md`
Appendix B-C and `genesis_sound_integration.md` Section 9.

### 12.1 Model 1 (1988-1993)

| Revision | Key Characteristics |
|----------|-------------------|
| VA0 | Discrete 68K, Z80, YM2612, VDP, I/O, bus arbiter. Daughterboard for EDCLK fix. |
| VA1 | Daughterboard consolidated into 315-5339. |
| VA2 | 315-5345 EDCLK generator. First North American boards. |
| VA3 | Bus arbiter + EDCLK combined into 315-5364. Generally considered best audio quality. |
| VA4 | Nearly identical to VA3; video encoder repositioned. |
| VA5 | I/O + bus arbiter combined into 315-5402 gate array. |
| VA6 | **Introduced TMSS** via 315-5433 I/O chip. Last revision with EXT port in most markets. |
| VA6.5 | Same as VA6, EXT port removed. |
| VA6.8 | Surface-mount video encoder. Final PAL Model 1. |
| VA7 | **First FC1004 ASIC** (VDP + I/O + YM3438 integrated). Most significant Model 1 revision. |

### 12.2 Model 2 (1993-1998)

| Revision | Key Characteristics |
|----------|-------------------|
| VA0 | Cost-reduced redesign. FC1004 ASIC. |
| VA1 | Consolidated RAM chips. |
| VA1.8 | Minor VA1 variant. |
| VA2 | **Uses discrete YM2612** (Toshiba 315-5786 ASIC lacks YM3438). |
| VA2.3 | Revised VA2 layout. |
| VA3 | FC1004 variant with 315-5684 amplifier. |
| VA4 | **First GOAC (315-5960)**: 68K + Z80 + VDP + YM3438 + I/O + Z80 RAM in single chip. |

Model 2 removed: headphone jack, EXT port.

### 12.3 Model 3 / Genesis 3 (1998-1999, Majesco)

| Revision | Key Characteristics |
|----------|-------------------|
| VA1 | Uses same 315-5960 GOAC as Model 2 VA4. No expansion port. |
| VA2 | 315-6123 GOAC. Combined work RAM + VRAM into single 128 KB SDRAM. Fixed TAS instruction (breaks Gargoyles). |

### 12.4 Sega Nomad (1995)

Portable Genesis using 315-5700 (FF1004) ASIC variant. Functionally identical
to Model 2 with FC1004.

### 12.5 ASIC Summary

| Part Number | Components Integrated | Found In |
|-------------|----------------------|----------|
| 315-5313 (YM7101) | VDP + SN76489 PSG | Model 1 VA0-VA6 |
| 315-5309 | I/O controller | Model 1 VA0-VA4 |
| 315-5308 | Bus arbiter | Model 1 VA0-VA4 |
| 315-5433 | I/O + bus arbiter + TMSS | Model 1 VA6-VA6.8 |
| 315-5487 (FC1004) | VDP + I/O + YM3438 | Model 1 VA7, Model 2 VA0-VA1 |
| 315-5660 (FC1004) | VDP + I/O + YM3438 | Model 2 VA1.8/VA3 |
| 315-5700 (FF1004) | VDP + I/O + YM3438 | Nomad |
| 315-5786 (Toshiba) | VDP + I/O (no YM3438) | Model 2 VA2 |
| 315-5960 (FJ3002 GOAC) | 68K + Z80 + VDP + YM3438 + I/O + Z80 RAM | Model 2 VA4, Model 3 VA1 |
| 315-6123 (FQ8007 GOAC) | Same + unified RAM | Model 3 VA2 |

### 12.6 Emulation-Relevant Differences

1. **YM2612 vs YM3438**: The original YM2612 has a DAC ladder effect distortion
   producing a characteristic warm sound. The YM3438 in ASICs has a cleaner DAC.
   See `ym2612_reference.md` for details.

2. **TMSS**: Version register bits 0-3 = 0 means no TMSS. Non-zero requires
   $A14000 write before VDP access.

3. **TAS instruction**: Sega does not support TAS on the console. The test
   completes, but the write of the set bit is ignored (Complement page 8). The
   315-6123 GOAC (Model 3 VA2) fixed TAS to properly
   assert /UDS and /LDS, which broke Gargoyles (which relied on the original
   bug).

4. **VDP timing**: Toshiba ASICs (315-5786) had issues with shadow/highlight
   mode and certain raster effects.

---

## Sources

- Product Specification - 6 Button Control Pad (MK-1653-50), 2nd edition
  (Sega), `manuals/` - 6-button read sequence, timing limits, 3-button mode
  selection
- Genesis Software Manual (Sega, 1992), Addendum, Corrections and Software
  Development Manual Complement, `manuals/` - memory maps, I/O registers,
  cartridge header, checksum, backup RAM, DMA and reset rules
- Genesis Technical Bulletins (Sega), `manuals/` - pad read timing and
  frequency, peripheral ID, region code, bank-switching and SRAM register,
  reset behavior
- Mega Drive Maintenance Manual PAL-G (Sega, 1992) - board schematics, reset
  lines
- Mega Drive Software Development Manual and its Complement (Sega, 1991, in
  Japanese), English translations in `manuals/` - memory maps, I/O registers, Z80
  control, cartridge header, pad timing; the Complement also has the sound manual
  with the Z80 map, bus request and reset, byte access rule and Z80 interrupt
- Genesis Sound Software Manual (Sega, 1992), `manuals/` - Z80 map, bus request
  and reset, Z80 interrupt
- Mega Drive Sound Development Manual (Sega), older edition of the sound manual
  in the Complement, English translation in
  `manuals/Mega Drive Sound Development Manual.md`
- Z80 CPU User Manual (Zilog, UM0080), `go-chip-z80/docs/` - bus
  request/acknowledge timing
- [Sega Genesis Technical Overview v1.00 (Sega, 1991)](https://segaretro.org/images/1/18/GenesisTechnicalOverview.pdf) - Official Sega hardware documentation
- [Charles MacDonald - Genesis Hardware Notes (gen-hw.txt)](https://gendev.spritesmind.net/mirrors/cmd/gen-hw.txt) - Comprehensive hardware reference including controller protocol
- [Plutiedev - Controllers](https://plutiedev.com/controllers) - Controller reading protocol and 6-button state machine
- [Plutiedev - I/O Ports](https://plutiedev.com/io-ports) - I/O register details and serial communication
- [Plutiedev - ROM Header Reference](https://plutiedev.com/rom-header) - ROM header field-by-field breakdown
- [Plutiedev - Saving with SRAM](https://plutiedev.com/saving-sram) - SRAM control register and memory mapping
- [Plutiedev - Using the Z80](https://plutiedev.com/using-the-z80) - Z80 bus arbitration and bank register
- [Plutiedev - Kabuto Hardware Notes](https://plutiedev.com/mirror/kabuto-hardware-notes) - Detailed hardware measurements
- [MegaDrive Development Wiki - IO Registers](https://wiki.megadrive.org/index.php?title=IO_Registers) - I/O register map
- [MegaDrive Development Wiki - MD Rom Header](https://wiki.megadrive.org/index.php?title=MD_Rom_Header) - ROM header specification
- [MegaDrive Development Wiki - TMSS](https://wiki.megadrive.org/index.php?title=TMSS) - TMSS register details
- [Sega Retro - TradeMark Security System](https://segaretro.org/TMSS) - TMSS hardware history
- [Copetti - Mega Drive / Genesis Architecture](https://www.copetti.org/writings/consoles/mega-drive-genesis/) - System architecture overview
- [ConsoleMods Wiki - Genesis ASIC Information](https://consolemods.org/wiki/Genesis:ASIC_Information) - ASIC part numbers and integration details
- [ConsoleMods Wiki - Genesis Motherboard Differences](https://consolemods.org/wiki/Genesis:Motherboard_Differences) - Board revision differences
- [Hugues Johnson - 6 Button Controllers](https://huguesjohnson.com/programming/genesis/6button/) - 6-button controller programming guide
- [Jon Thysell - How To Read Sega Controllers](https://github.com/jonthysell/SegaController/wiki/How-To-Read-Sega-Controllers) - Controller hardware protocol
- [Bumbershoot Software - Sega Genesis Startup Code](https://bumbershootsoft.wordpress.com/2018/03/02/the-sega-genesis-startup-code/) - Boot sequence and TMSS initialization
- [Nicole Express - Trademarks and Region Locks](https://nicole.express/2020/trademarks-and-region-locks.html) - TMSS validation mechanism
- [SpritesMind Forums - Hardware Research](https://gendev.spritesmind.net/forum/) - Community hardware measurements and analysis
- [Jabberwocky - Emulating the Sega Genesis](https://jabberwocky.ca/posts/2022-01-emulating_the_sega_genesis_part1.html) - Memory map and bus architecture reference
