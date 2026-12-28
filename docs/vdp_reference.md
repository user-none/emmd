# Sega Genesis VDP (315-5313) Technical Reference

Compiled from multiple sources for emulator development reference.

Two of Sega's manuals are compared throughout, with their printed page numbers:

- **Japanese manual:** Mega Drive Software Development Manual (1991-03-17),
  translated in `manuals/Mega Drive Software Development Manual.md`
- **English manual:** Genesis Software Manual (1992-02-24)

Where they disagree, a **Manual conflict** note gives both statements.

---

## 1. Overview

The Video Display Processor (VDP) is the primary graphics chip in the Sega Mega
Drive/Genesis. It handles all video output including tile-based background planes,
sprites, scrolling, color management, and DMA transfers.

### Chip Identification

| Identifier | Description |
|------------|-------------|
| 315-5313 | Sega custom IC part number (initial revision) |
| 315-5313A | Sega custom IC part number (revised, die-shrunk) |
| YM7101 | Yamaha designation (manufactured by Yamaha) |
| FC1001 | Yamaha designation for the die-shrunk 315-5313A variant |

The 315-5313 is a 128-pin QFP package that integrates the video display processor
along with a clone of the TI SN76489 PSG sound chip. Its design descends from the
Sega Master System VDP, which itself derives from the Texas Instruments TMS9918A
family. Mode 5 (the standard Genesis display mode) extends the SMS Mode 4
capabilities significantly.

In later Genesis models, the VDP was integrated into larger ASICs:

| ASIC | Yamaha Name | Integrates | Used In |
|------|-------------|------------|---------|
| 315-5487 | FC1004 | VDP + I/O + YM3438 | Model 1 VA7, early Model 2 VA0 |
| 315-5660 | FC1004 variant | VDP + I/O + YM3438 | Model 2 VA0/VA1/VA3 |
| 315-5700 | FF1004 | VDP + I/O + YM3438 | Nomad, some Model 2 |
| 315-5786 | N/A (Toshiba) | VDP + I/O (NO YM3438) | Model 2 VA2/VA2.3 |
| 315-5960 | FJ3002 (GOAC) | 68000+Z80+Z80RAM+VDP+YM3438+I/O | Model 2 VA4, Model 3 VA1 |
| 315-6123 | FQ8007 (GOAC) | Same + unified RAM | Model 3 VA2 |

### Key Specifications

| Feature | Value |
|---------|-------|
| VRAM | 64 KB |
| CRAM | 128 bytes (64 entries x 2 bytes, 9-bit color) |
| VSRAM | 80 bytes (40 entries x 2 bytes, 11-bit scroll values; 10 bits used outside double-resolution interlace) |
| Registers | 24 programmable registers (0-23) |
| FIFO | 4-level, 16-bit write buffer |
| Scroll planes | 2 (Plane A, Plane B) + Window plane |
| Sprites (H32) | 64 total, 16 per scanline, 256 pixels per scanline |
| Sprites (H40) | 80 total, 20 per scanline, 320 pixels per scanline |
| Color depth | 9-bit (3 bits per R/G/B, 512 total colors) |
| Simultaneous colors | 61 (4 palettes x 16, minus shared transparent entries) |
| Tile size | 8x8 pixels (8x16 in interlace double-res) |
| Tile data | 4 bits per pixel (32 bytes/tile, 64 in interlace double-res) |

### Display Modes

**Horizontal resolution:**

| Mode | Cells | Pixels |
|------|-------|--------|
| H32 | 32 | 256 |
| H40 | 40 | 320 |

**Vertical resolution:**

| Mode | Cells | Lines | Notes |
|------|-------|-------|-------|
| V28 | 28 | 224 | Standard for NTSC and PAL |
| V30 | 30 | 240 | PAL only; causes image roll on NTSC |

**Interlace modes (Register $0C bits 2:1):**

| Value | Mode |
|-------|------|
| 00 | No interlace (progressive) |
| 01 | Standard interlace (fields alternate, same resolution) |
| 10 | Invalid |
| 11 | Double-resolution interlace (448 or 480 lines effective) |

### Clock and Timing

**Master clock (MCLK):**
- NTSC: 53.693175 MHz
- PAL: 53.203424 MHz

**Clock dividers from MCLK:**

| Component | Divider | NTSC Frequency |
|-----------|---------|----------------|
| M68000 CPU | /7 | 7,670,454 Hz |
| Z80 CPU | /15 | 3,579,545 Hz |
| VDP (H40 active) | /4 | ~13.42 MHz |
| VDP (H32 / H40 HBlank) | /5 | ~10.74 MHz |

**Scanline timing:**

Every scanline takes exactly 3420 master clocks, regardless of H32 or H40 mode.

- H32: 342 pixels per scanline, each 10 MCLK
- H40: 420 pixels per scanline. 390 pixels at 8 MCLK + 30 pixels at 10 MCLK
  (HBlank uses /5 divisor) = 3420 MCLK total

The 3420 master clocks per line match Sega's 63.7 us line (Addendum #3). The
per-pixel clocks and pixel counts above are not given in the Genesis Software
Manual, its Complement, the Sega Technical Overview or the Japanese manuals,
and need validation; where the 30 slower H40 pixels fall is assumed to be in
H-blank.

**Frame timing:**

| Parameter | NTSC | PAL |
|-----------|------|-----|
| Total scanlines | 262 | 313 |
| Frame rate | ~60 Hz | ~50 Hz |
| M68K cycles/frame | ~128,006 | ~152,923 |
| M68K cycles/scanline | ~488.57 | ~488.57 |

See `genesis_system_reference.md` section 10.3 for the PAL line count printed in
Sega's manual (312) and why 313 is used here.

---

## 2. Bus Interface

### Memory Map (68000 Addresses)

The VDP occupies `$C00000-$DFFFFF`. Addresses mirror every 32 bytes throughout
this 2 MB region.

| Address | Port | Access | Function |
|---------|------|--------|----------|
| $C00000 | Data | R/W | Read/write VRAM, CRAM, or VSRAM data |
| $C00002 | Data | R/W | Mirror of $C00000 |
| $C00004 | Control | R/W | Write: register set / command. Read: status |
| $C00006 | Control | R/W | Mirror of $C00004 |
| $C00008 | HV Counter | R | Read H/V counter value |
| $C0000A | HV Counter | R | Mirror of $C00008 |
| $C00011 | PSG | W | SN76489 PSG write port |
| $C0001C | Debug | R/W | Undocumented test/debug register |

Sega's port table documents $C00000 to $C00008 and $C00011. $C00002 and $C00006
can be used like $C00000 and $C00004. $C0000A-$C0000E are listed as prohibited
(Japanese manual pages 11 and 12, English manual pages 10 and 11).

**68000 byte reads:** Even address returns high byte; odd address returns low byte
of the 16-bit port value.

**Sega's access rules (Genesis Software Manual, Corrections, Complement,
Technical Bulletins #13 and #15):**
- Data port access to VRAM, CRAM and VSRAM must be word or long word; Sega
  states byte access is not possible.
- Reading the data port while set up for a write leaves the 68000 waiting:
  the VDP does not return DTACK. Writing while set up for a read only
  increments the address. Read-modify-write instructions (such as CLR, NOT,
  BSET, ADDI) cannot be used on the VDP ports, and TAS is not supported.
- VRAM is always read in words; A0 is ignored and no byte swap occurs on a
  read from an odd address.
- In CRAM and VSRAM, A0 is used in the increment but not in the address decode
  (Japanese manual pages 24 and 25).
- After the last VRAM read, wait more than 116 CPU clocks (display and
  H-blank) or more than 12 CPU clocks (V-blank) before the next address set,
  or the data may be read incorrectly. Continuous reads are not affected.

**Manual conflict - byte access to VRAM, CRAM and VSRAM:** The Japanese manual
(page 20) says byte access is not possible. The English manual (pages 19-23)
describes byte writes, with a byte column in its address tables. Sega's
Corrections and the English Complement (page 19) withdraw that text.

**68000 long word access:** Two sequential 16-bit operations. For the control port,
a long word write sends both halves of a two-word command in one instruction.

### CPU Access Timing

The CPU and the VDP share access to VRAM, CRAM and VSRAM. The number of CPU
accesses per line is limited (Japanese manual page 26). An access is a byte for
VRAM and a word for CRAM and VSRAM:

| Period | H32 | H40 |
|--------|-----|-----|
| Display period | 16 | 18 |
| V-blank or display off | 167 | 205 |

When a CPU access meets a VDP access, the CPU waits until the VDP access ends.
The longest wait, in the display period, is about 5.96 us in H32 and 4.77 us in
H40 (both manuals). Writes go through the 4-word FIFO and wait only when it is
full.

**Manual conflict - V-blank access:** The Japanese manual limits V-blank accesses
to 167 or 205 per line. The English manual (page 24) says the CPU has unlimited
access during V-blank and never waits, but its own chart on that page gives 167
and 205. The same chart prints 167 and 205 for the active scan too, which its
text (16 accesses in H32) and its DMA table (page 34) contradict.

### Access Slots

A line is a fixed series of memory accesses of 2 pixels each, 171 in H32 and 210
in H40. Sega gives the number of CPU accesses and the longest wait, but not the
order. The order below is from the Kabuto hardware notes. `~` is a CPU slot, `r`
a refresh, and every other letter an access of the VDP itself (`H` horizontal
scroll, `A` `B` name tables, `a` `b` plane tiles, `S` sprite table and tiles, `s`
sprite tiles):

```
H40: Hssss AsaaBsbb ((A~aaBSbb)*3 AraaBSbb)*5 ~~ s*23 ~ s*11
H32: Hssss AsaaBsbb ((A~aaBSbb)*3 AraaBSbb)*4 ~~ s*13 ~ s*13 ~
```

- On a line that is not displayed the CPU has every slot except the refresh. The
  order then has Sega's 167 and 205 slots, and 16 and 18 on a displayed line. The
  longest gap in the display area is 16 slots, Sega's 5.96 us and 4.77 us. In the
  H40 H-blank the gaps are longer, up to 26 slots.
- The order in H32 agrees with a logic analyser measurement up to the end of the
  cells (VDP VRAM Access Timing thread). The H40 order has no such check slot by
  slot. The number of refresh slots on a line that is not displayed is
  unconfirmed: one measurement has one more in each mode.
- The second CPU slot of a line is at pixel -3 (Kabuto hardware notes, H40), so
  the first slot starts 47 pixels before the first displayed pixel. The same
  position in H32 is an assumption.
- The slots from `~~` on fetch the sprites of the next line, so they follow
  whether that line is displayed. The 17 slots before HSYNC on the last displayed
  line were measured as free (VDP Internals thread).
- In H40 the pixel clock is slower during HSYNC. How the 60 extra master clocks
  of the line are spread over it is an assumption.

### Write FIFO

The FIFO holds four data port writes (Japanese manual page 26), each with its own
address and target. A VRAM word takes two slots, a CRAM or VSRAM word one. A
write to a full FIFO holds the CPU until the oldest word is done. A loop that
writes faster than the slots allow is held to 8 (H32) or 9 (H40) VRAM words per
displayed line.

- A word is written no earlier than about 3 slots after it enters the FIFO. This
  is inferred from the DMA costs in the Kabuto hardware notes, which fit a four
  word FIFO only with this delay; it is not a direct measurement.
- Control port writes do not wait for the FIFO to empty (VDP port access test
  ROM).
- Reads do not use the FIFO, but the VDP does them after the queued writes, so a
  data port read holds the CPU until the FIFO is empty. Setting up a read does not
  wait (VDP Internals thread, from the author of the VDP port access test ROM,
  which expects the empty flag after a read). The slots the read itself takes are
  unknown.
- That a Z80 access waits like one of the 68K is an assumption.
- The exact slot at which the empty and full flags change is unknown.

---

## 3. Control Port Protocol

The control port ($C00004) serves three functions: register writes, address/command
setup, and status reads.

### Register Write (Single Word)

Detected when bits 15:14 = `10`:

```
  15  14  13  12  11  10   9   8   7   6   5   4   3   2   1   0
[  1   0   0  R4  R3  R2  R1  R0  D7  D6  D5  D4  D3  D2  D1  D0 ]
```

- R4-R0: Register number (0-23; values 24+ ignored)
- D7-D0: Data value

Example: Writing `$8F02` sets register $0F (auto-increment) to $02.

**IMPORTANT:** A register write is always recognized, even if a two-word command is
pending (`writePending = true`). It cancels the pending command and clears
`writePending`.

### Two-Word Address/Command Setup

Used to set up VRAM/CRAM/VSRAM reads and writes, and to trigger DMA.

**First word** (when bits 15:14 are not `10`):

```
  15  14  13  12  11  10   9   8   7   6   5   4   3   2   1   0
[ CD1 CD0 A13 A12 A11 A10  A9  A8  A7  A6  A5  A4  A3  A2  A1  A0 ]
```

Sets `writePending = true`. Updates:
- CD bits 1:0 from bits 15:14
- Address bits 13:0 from bits 13:0
- CD bits 5:2 and address bits 15:14 retained from previous state

**Second word** (when `writePending` is true and not a register write):

```
  15  14  13  12  11  10   9   8   7   6   5   4   3   2   1   0
[  .   .   .   .   .   .   .   .  CD5 CD4 CD3 CD2   .   . A15 A14 ]
```

Clears `writePending`. Updates:
- CD bits 5:2 from bits 7:4
- Address bits 15:14 from bits 1:0

### CD Bit Encoding

| CD5 | CD3:CD0 | Operation |
|-----|---------|-----------|
| 0 | 0000 | VRAM read |
| 0 | 0001 | VRAM write |
| 0 | 0011 | CRAM write |
| 0 | 0100 | VSRAM read |
| 0 | 0101 | VSRAM write |
| 0 | 1000 | CRAM read |
| 0 | 1100 | 8-bit VRAM read (undocumented) |
| 1 | xxxx | DMA operation (requires DMA enabled in reg $01) |

For DMA, Sega gives VRAM fill as CD1:0 = 01 (first word) and CD5:2 = 1000
(second word), and VRAM copy as CD1:0 = 00 and CD5:2 = 1100 (CD4 = 1).

### Write-Pending Flag

The `writePending` flag is cleared by:

1. Writing the second word of a command
2. A register write (bits 15:14 = `10`)
3. Reading the control port (status register)
4. Reading or writing the data port

### Pre-Fetch on Read Setup

When a read command is fully set up (both words written, CD0 = 0), the VDP
immediately pre-fetches the value at the current address into an internal read
buffer and increments the address by the auto-increment value. Subsequent data port
reads return the pre-fetched value, then fetch the next.

### Unused Bits in Data Port Reads

CRAM, VSRAM and the 8-bit VRAM read do not supply all 16 bits:

| Read | Bits supplied |
|------|---------------|
| CRAM | `$0EEE` |
| VSRAM | `$07FF` |
| 8-bit VRAM | `$00FF` |

Sega marks the other CRAM bits as undefined (Mega Drive Software Development
Manual page 24), leaves the VSRAM bits blank (page 25) and does not describe the
8-bit read. A VDP port access test ROM expects the unused bits to hold the same
bits of the oldest of the last four data words written. The four words match the
depth of the write FIFO (page 26). Every data port write counts, whatever its
target, and so does every word of a 68K to VDP DMA. The value for a VSRAM read
at $50-$7F is unknown.

---

## 4. Status Register

Reading the control port ($C00004) returns a 16-bit status value:

| Bit | Name | Description |
|-----|------|-------------|
| 15-10 | - | Not used (see below) |
| 9 | FE | FIFO empty: 1 = write FIFO has no pending entries (section 2) |
| 8 | FF | FIFO full: 1 = FIFO full (4 entries), the next data port write waits |
| 7 | VIP | V-interrupt pending: set at VBlank start |
| 6 | SOV | Sprite overflow: too many sprites on a scanline |
| 5 | SCL | Sprite collision: two non-transparent sprite pixels overlap |
| 4 | ODD | Odd frame: 1 = odd field (interlace modes only) |
| 3 | VB | Vertical blanking: 1 = in VBlank |
| 2 | HB | Horizontal blanking: 1 = in HBlank |
| 1 | DMA | DMA busy: 1 = DMA transfer in progress |
| 0 | PAL | Region: 1 = PAL (50 Hz, 313 lines), 0 = NTSC (60 Hz, 262 lines) |

**Bits 15-10:** Both manuals mark these bits "NO USE" (Japanese manual page 12,
English manual page 11). The Japanese manual also calls them undefined (page 30)
and the English one "Not care" (page 29). The VDP does not drive them: a 68K read
returns the same bits of the instruction word the 68K prefetched last, as for the
undriven bits of $A11100 (`genesis_system_reference.md` section 4.1). This is from
two test ROMs, a VDP port access test and a 68000 memory map test, not from Sega.
What a Z80 read returns in these bits is unknown.

**DMA busy during a fill:** Bit 1 is set from the fill command on, before the data
write that starts the fill. This is from the VDP port access test ROM; the manuals
say only that the bit is 1 while DMA is busy.

**Manual conflict - sprite overflow count:** The Japanese manual (page 12) sets
SOV for 17 or more sprites on a line in H32 and 21 or more in H40. The English
manual (page 11) says "Over 17" and "Over 21". Only the Japanese wording fits the
limits of 16 and 20 that both manuals give.

**Side effects of reading status:**
- Clears `writePending`
- Clears VIP (V-interrupt pending)
- Clears SOV (sprite overflow) and SCL (sprite collision) flags

**VIP is not cleared by the interrupt acknowledge.** Only a status read clears
the status bit; taking the V-int does not. Sega's manuals do not say what the
acknowledge does to VIP. Mega-lo-Mania (Europe) takes V-ints with SR = $2504
and its main loop reads the status twice and then waits for bit 7, so the bit
has to survive the acknowledge; if the acknowledge cleared it the game would
wait forever. Cliffhanger polls bit 7 with V-int enabled and the 68K masked
(SR = $2714) in the same way. The V-int request toward the 68K is separate
from this bit (see "V-int enable and pending interaction" under register
$01).

---

## 5. VDP Register Set

### Fixed Bits

Sega gives the bits that software must keep fixed in 40-cell NTSC mode
(Complement page 6, English manual page 87). `.` is a bit that software sets:

| Register | Bits 7-0 | Register | Bits 7-0 |
|----------|----------|----------|----------|
| $00 | `000. 0100` | $0A | `.... ....` |
| $01 | `0... 0100` | $0B | `0000 0...` |
| $02 | `00.. .000` | $0C | `1000 ...1` |
| $03 | `00.. ...0` | $0D | `00.. ....` |
| $04 | `0000 0...` | $0E | `0000 0000` |
| $05 | `0... ....` | $0F | `.... ....` |
| $06 | `0000 0000` | $10 | `00.. 00..` |
| $07 | `00.. ....` | $11 | `.00. ....` |
| $08 | `0000 0000` | $12 | `.00. ....` |
| $09 | `0000 0000` | $13-$17 | `.... ....` |

This is a rule for software, not a description of what the bits do: M3 in
register $00, M2 in register $01 and IE2 in register $0B are fixed to 0 here but
have a function.

**Manual conflict - register $0C bits 6-4:** The Complement, in both languages,
fixes them to 0. The English manual prints `-` for them on page 87.

### Register $00 - Mode Set 1

| Bit | Name | Function |
|-----|------|----------|
| 5 | LCB | Left column blank: blank leftmost 8 pixels with backdrop |
| 4 | IE1 | Horizontal interrupt enable (Level 4 H-int) |
| 1 | M3 | HV counter latch enable |

When bit 1 transitions from 1 to 0, the HV latch is released.

Sega's register map gives register $00 as `0 0 0 IE1 0 1 M3 0`: bit 2 is set
to 1, and bit 5 (LCB) is not documented (shown as 0).

### Register $01 - Mode Set 2

| Bit | Name | Function |
|-----|------|----------|
| 7 | VR | 128 KB VRAM mode (requires hardware mod) |
| 6 | DE | Display enable: 1 = active, 0 = backdrop only |
| 5 | IE0 | Vertical interrupt enable (Level 6 V-int) |
| 4 | M1 | DMA enable |
| 3 | M2 | V30 cell mode: 1 = 240 lines (PAL only) |
| 2 | - | Must be 1 (Mode 5 select) |

Sega's register map gives register $01 as `0 DE IE0 M1 M2 1 0 0`; bit 7 (VR) is
not documented (shown as 0). Registers $0B-$17 cannot be written unless bit 2
is 1 (Addendum #4). All registers are 0 at power-on.

**V-int enable and pending interaction:** The V-int request toward the 68K is
not documented by Sega. The behavior below is derived from retail games and
differs from the common description, in which the interrupt output is
`VIP AND IE0` and setting IE0 while VIP is set (for example after a V-blank
that passed with IE0 = 0) raises the V-int immediately. Games that run on
hardware rule that out:

- Sesame Street Counting Cafe (USA) clears IE0, lets the V-int point on line
  224 pass, and sets IE0 again on line 259 of the same V-blank. If a V-int is
  raised at that write, its handler sets a flag that makes the next DMA
  routine turn the display and IE0 off for good, and the game stays black.
  So a V-blank that passes with IE0 = 0 leaves no V-int request.
- Fatal Rewind (USA, Europe) (Rev 1) and The Killing Game Show (Japan) have
  a V-int request raised with IE0 = 1 while the 68K is masked, then clear
  IE0, and set it again during active display of a later frame before their
  V-int handler pointer is set. If the request is still there the 68K jumps
  through a zero pointer. So a request not taken during its V-blank does not
  last into the next active display.
- Populous (Japan, Europe) copies its World to Conquer screen with DMAs in a
  loop, with the 68K masked during each one, and its DMA routine reads the
  status register. The loop waits for a counter that the V-int handler
  advances. If a status read clears the request nearly every V-int is lost and
  the game stops there. So a status read clears VIP but not the request.

Behavior that fits all of them:

| Event | V-int request |
|-------|---------------|
| V-int point on the VBlank line, IE0 = 1 | Set |
| V-int point on the VBlank line, IE0 = 0 | Not set |
| 68K interrupt acknowledge of level 6 | Cleared |
| Status read | Unchanged |
| Line 0 (end of VBlank) | Cleared |

The 68K sees the request while IE0 = 1, so clearing and setting IE0 inside
the same V-blank, before the 68K takes the interrupt, still raises it. The
"line 0" rule is one of two that fit Fatal Rewind and The Killing Game Show;
"cleared when IE0 is written 0" fits them as well. A hardware test is needed
to tell them apart.

**H-int enable and pending interaction:** The H-int request is set at the H-int
point whatever IE1 is, and stays until its acknowledge. IE1 only masks it toward
the 68K. Addendum #3, Solution A shows this for line 224: IE1 is cleared before
the line 223 H-int handler ends and set again later "in order to make H_INT
valid", and the line 224 H-int is then processed. That the other lines behave the
same is inferred.

**Manual conflict - Solution A:**
- *Register:* The Complement (page 15, both languages) prints register #1 and
  IE0 for this step. The Addendum prints register #0 and IE1, which fits the
  purpose of the step and the start of the same section in the Complement.
- *When to enable H-int again:* The Complement says to accept the V-int and set
  the bit before that ends ("Before the receipt of V_INT is completed" in the
  English version). The Addendum says before the V-int is accepted, but for the
  same step of Solution B "prior to the end of V_INT processing".

### Register $02 - Plane A Nametable Base Address

| Bits | Function |
|------|----------|
| 5:3 | Address bits 15-13 |

**Formula:** `(reg[2] & 0x38) << 10`

Valid addresses: $0000, $2000, $4000, $6000, $8000, $A000, $C000, $E000.

### Register $03 - Window Nametable Base Address

| Bits | Function |
|------|----------|
| 5:1 | Address bits 15-11 |

**H32 formula:** `(reg[3] & 0x3E) << 10` - $800 aligned

**H40 formula:** `(reg[3] & 0x3C) << 10` - $1000 aligned (bit 1 must be 0)

### Register $04 - Plane B Nametable Base Address

| Bits | Function |
|------|----------|
| 2:0 | Address bits 15-13 |

**Formula:** `(reg[4] & 0x07) << 13`

### Register $05 - Sprite Attribute Table Base Address

| Bits | Function |
|------|----------|
| 6:0 | Address bits 15-9 |

**Formula:** `(reg[5] & 0x7F) << 9`

H32: $200 aligned. H40: $400 aligned (bit 0 must be 0).

### Register $06 - Sprite Pattern Generator Base (128 KB mode only)

Only relevant in 128 KB VRAM mode. No effect in standard 64 KB mode. Sega's
manual documents this register as all 0.

### Register $07 - Background Color

| Bits | Function |
|------|----------|
| 5:4 | Palette line (0-3) |
| 3:0 | Color index within palette (0-15) |

The backdrop fills any pixel not covered by a non-transparent plane or sprite.

### Register $0A - Horizontal Interrupt Counter

| Bits | Function |
|------|----------|
| 7:0 | H-interrupt interval (0-255 scanlines) |

The counter is loaded at line 0. It steps at the H-int point, the end of the
display period, on each displayed line and on the first V-blank line. When it
underflows below 0, an H-int is requested and the counter reloads from this
register. On the later V-blank lines it is only reloaded. Value 0 = every line;
value 1 = every 2 lines.

The step point is not in Sega's sources; it is derived from Coach K College
Basketball, whose H-int handler writes $FF during line 223 and must not get an
H-int on line 224. The reload at the end of line 223 has to use the new value.

**Manual conflict - interval:** The English manual (page 9) gives every line for
$00, every other line for $01 and every third line for $02. The Japanese manual
(page 9) prints "every raster" for $00, "every 1 line" for $01 and "every 2
lines" for $02, which read literally makes $00 and $01 the same. The Japanese
wording for the register on page 15 can also mean "with N lines skipped between",
which agrees with the English values.

### Register $0B - Mode Set 3

| Bit | Name | Function |
|-----|------|----------|
| 3 | IE2 | External interrupt enable (Level 2) |
| 2 | VSCR | V-scroll mode: 0 = full screen, 1 = per 2-cell column |
| 1 | HSCR | H-scroll mode, high bit (see below) |
| 0 | LSCR | H-scroll mode, low bit (see below) |

**Horizontal scroll modes:**

| HSCR, LSCR | Mode |
|------------|------|
| 00 | Full screen |
| 01 | Prohibited (first 8 table entries repeated, inferred, see below) |
| 10 | Per-cell (every 8 lines) |
| 11 | Per-line |

**Mode 01 (not confirmed on hardware):** Sega's manuals list this setting as
prohibited and do not say what it does. Retail games use it, and their code points
to the first 8 entries of the H-scroll table being used for every group of 8 lines:

- Populous (Europe) sets mode 01 for its Electronic Arts intro and writes 8 table
  entries per frame. Populous (Japan) has the same routine with mode 11 and writes
  224 entries with the same values. With the 8 entries repeated both versions show
  the same intro. Read as per-cell, only the first 8 lines have an entry that the
  game writes and the logo is cut off. Budokan (Europe) and the unlicensed USA
  release of Zany Golf have the same intro with mode 01.
- Gynoug and Wings of Wor transfer 8 table entries when they set mode 01, and 1
  entry when they go back to mode 00. This is from their code only.

A reading that fits all four modes is that HSCR passes line bits 7:3 to the table
address and LSCR passes line bits 2:0. This is an inference. A hardware test is
needed to confirm it.

### Register $0C - Mode Set 4

| Bit | Name | Function |
|-----|------|----------|
| 7 | RS0 | Analog clock source: 1 = use EDCLK for serial/pixel clock |
| 3 | SHI | Shadow/highlight mode enable |
| 2:1 | LSM | Interlace mode: 00=off, 01=standard, 11=double-res |
| 0 | RS1 | Horizontal cell mode: 1 = H40 (40 cells), 0 = H32 (32 cells) |

RS0 and RS1 control independent VDP subsystems. RS1 (bit 0) controls the digital
cell mode (32 vs 40 cells). RS0 (bit 7) controls the analog clock source, switching
the serial clock (SC) to use the EDCLK signal generated by the bus arbiter. Games
should set both to the same value for correct display, but the cell count is
determined solely by RS1.

Sega's manual describes both RS0 and RS1 as the 32/40 cell select and says to
set them to the same value (32 cells: `0000_XXX0`, 40 cells: `1000_XXX1`); it
does not describe the EDCLK function.

### Register $0D - H-Scroll Data Table Base Address

| Bits | Function |
|------|----------|
| 5:0 | Address bits 15-10 |

**Formula:** `(reg[13] & 0x3F) << 10` - $400 aligned.

### Register $0E - Nametable Pattern Generator Base (128 KB mode only)

Only relevant in 128 KB VRAM mode. Sega's manual documents this register as
all 0.

### Register $0F - Auto-Increment Value

| Bits | Function |
|------|----------|
| 7:0 | Bytes added to address after each VRAM/CRAM/VSRAM access |

Commonly set to 2 for sequential word access. Value 0 = no increment.

### Register $10 - Scroll Plane Size

| Bits | Function |
|------|----------|
| 5:4 | Vertical plane size (VSZ) |
| 1:0 | Horizontal plane size (HSZ) |

**Size encoding (same for H and V):**

| Value | Cells | Pixels |
|-------|-------|--------|
| 00 | 32 | 256 |
| 01 | 64 | 512 |
| 10 | Prohibited | - |
| 11 | 128 | 1024 |

Sega does not say what the prohibited value does. Treating it as 32 cells is an
assumption that needs validation.

Both planes share this size setting. The nametable cannot exceed 8192 bytes,
limiting valid combinations (e.g., 128x128 is invalid).

### Register $11 - Window Horizontal Position

| Bit | Name | Function |
|-----|------|----------|
| 7 | RGHT | 0 = left edge to boundary, 1 = boundary to right edge |
| 4:0 | WHP | Boundary in 2-cell (16-pixel) units: 0-16 in H32, 0-20 in H40 |

**Manual conflict - unit:** The Japanese manual (page 17) moves the boundary by 2
cells per step. The English manual says 1 cell on page 16, but 2 cells on page
46.

### Register $12 - Window Vertical Position

| Bit | Name | Function |
|-----|------|----------|
| 7 | DOWN | 0 = top to boundary, 1 = boundary to bottom |
| 4:0 | WVP | Boundary in 1-cell (8-pixel) units: 0-28 in V28, 0-30 in V30 |

Sega does not say what position values above these ranges do.

### Registers $13-$14 - DMA Length

| Register | Content |
|----------|---------|
| $13 | Length bits 7-0 (low byte) |
| $14 | Length bits 15-8 (high byte) |

16-bit value. **Length of 0 means $10000 (65536).** For 68K transfers, the unit is
words. For VRAM fill and copy, the unit is bytes.

### Registers $15-$17 - DMA Source Address

| Register | Content |
|----------|---------|
| $15 | Source address bits 8-1 (A0 not stored) |
| $16 | Source address bits 16-9 |
| $17 | 68K transfer: bit 7 = 0, source address bits 23-17 in 6:0. Fill and copy: mode in bits 7:6 |

**DMA modes (reg $17 bits 7:6):**

| Bits 7:6 | Mode |
|----------|------|
| 0x | 68K to VDP transfer |
| 10 | VRAM fill |
| 11 | VRAM copy |

For 68K transfers: `source = (reg[23] & 0x7F) << 17 | reg[22] << 9 | reg[21] << 1`

For VRAM copy: registers $15-$16 provide 16-bit VRAM source address (not shifted).

---

## 6. Tile/Pattern Format

Tiles are 8x8 pixel graphics stored in VRAM using 4 bits per pixel (4bpp).

### Storage Layout

- Normal mode: **32 bytes** per tile
- Interlace double-res: **64 bytes** per tile (8x16 pixels)
- Each pixel row is **4 bytes** (8 pixels x 4 bits)
- High nibble (bits 7:4) = left pixel, low nibble (bits 3:0) = right pixel
- Pixel value 0 = transparent; values 1-15 index into a palette line

**Byte layout for one 8-pixel row:**

```
Byte 0: [px0 : px1]
Byte 1: [px2 : px3]
Byte 2: [px4 : px5]
Byte 3: [px6 : px7]
```

**Full tile (32 bytes):**

```
Bytes  0- 3: Row 0
Bytes  4- 7: Row 1
Bytes  8-11: Row 2
Bytes 12-15: Row 3
Bytes 16-19: Row 4
Bytes 20-23: Row 5
Bytes 24-27: Row 6
Bytes 28-31: Row 7
```

The tile VRAM address is `tileIndex * 32` (or `tileIndex * 64` in interlace
double-res). The 11-bit tile index field allows addressing tiles 0-2047.

**Manual conflict - number of tiles:** The Japanese manual (page 6) gives a maximum
of 2048. The English manual (page 6) gives 1300-1800, "depending on general system
configuration". The English figure is taken to be what is left in VRAM beside
the tables, not a hardware limit.

### Nametable Entry Format

Each nametable entry is a **16-bit word** (big-endian in VRAM):

```
  15  14  13  12  11  10   9   8   7   6   5   4   3   2   1   0
[  P  PAL1 PAL0 VF  HF  T10  T9  T8  T7  T6  T5  T4  T3  T2  T1  T0 ]
```

| Field | Bits | Description |
|-------|------|-------------|
| P | 15 | Priority (1 = high, 0 = low) |
| PAL | 14:13 | Palette line (0-3) |
| VF | 12 | Vertical flip |
| HF | 11 | Horizontal flip |
| TILE | 10:0 | Tile index (0-2047) |

---

## 7. Scroll Planes (Plane A and Plane B)

### Nametable Organization

Both planes share the size configured in register $10. Nametable entries are stored
in row-major order: the entry for cell (x, y) is at `base + (y * hCells + x) * 2`.

### Horizontal Scrolling

H-scroll mode is controlled by register $0B bits 1:0.

**H-Scroll Table in VRAM:**

The table base is set by register $0D. It stores 4 bytes per entry:

```
Word 0: Plane A horizontal scroll value (signed 10-bit)
Word 1: Plane B horizontal scroll value (signed 10-bit)
```

**Table offsets by mode:**

| Mode | Offset |
|------|--------|
| Full screen (00) | Always 0 |
| Prohibited (01) | `(line & 7) * 4` (inferred, see register $0B) |
| Per-cell (10) | `(line & ~7) * 4` |
| Per-line (11) | `line * 4` |

The scroll value is a signed 10-bit number. H-scroll is subtracted from the screen
X coordinate: `vramX = (screenX - hScroll) mod planeWidth`.

### Vertical Scrolling

V-scroll mode is controlled by register $0B bit 2.

**VSRAM Layout:**

- **Full screen:** VSRAM[0] = Plane A, VSRAM[2] = Plane B
- **Per-2-cell:** Entries alternate: A0, B0, A1, B1, ...
  - Column N (pixels N\*16 to N\*16+15):
    - Plane A: byte offset `N * 4`
    - Plane B: byte offset `N * 4 + 2`
  - Maximum 20 columns in H40 (320px / 16px = 20)

V-scroll is added to the screen Y coordinate:
`vramY = (screenY + vScroll) mod planeHeight`.

The scroll value is 11 bits (VS10-VS0, $000-$7FF); 10 bits are used in
non-interlace and standard interlace, and all 11 in double-resolution
interlace. Bits 15-11 are undefined. The English manual calls VSRAM entries 10
bits wide on page 6, but 11 bits on page 41.

With per-2-cell vertical scroll and a horizontal scroll that is not a multiple
of 16, the partly visible column at the left edge needs a 21st entry. Sega
states its vertical scroll is unknown.

The H-scroll table entries use bits 9-0; Sega allows software to use bits
15-10 freely.

---

## 8. Window Plane

The Window plane is a fixed (non-scrolling) sub-plane that **replaces Plane A** in
its active region. Screen coordinates map directly to nametable cells.

### Window Nametable

- Width: 32 cells in H32, 64 cells in H40 (always fixed)
- Uses the same nametable entry format as scroll planes

### Window Region

Defined by registers $11 (horizontal) and $12 (vertical):

- If only one boundary is active, it solely determines the window region
- If both are active, the window covers the **union** of both regions
- A boundary value of 0 means that constraint is inactive when RIGT/DOWN is 0.
  Sega defines RIGT = 1 as "window from the H dividing position to the right
  end" (DOWN the same), so a value of 0 with RIGT/DOWN = 1 covers the full
  width or height.

Sega notes that when the window is on the left and Plane A is scrolled
horizontally, the two cells of Plane A to the right of the boundary are
displayed incorrectly. This does not happen when Plane A is only scrolled
vertically, or when the window is on the right (Japanese and English manual page
50). The window nametable is at most 4 KB.

---

## 9. Sprite System

### Sprite Attribute Table (SAT)

Base address set by register $05. Each sprite is **8 bytes**:

```
Bytes 0-1 (Word 0): ------YY YYYYYYYY
  Bits 8:0 = Y position (offset by +128; screen Y = raw - 128)
  Bits 9:0 in double-resolution interlace (offset by +256)

Byte 2 (Word 1 high): ----HHVV
  Bits 3:2 = Horizontal size in cells - 1 (0-3 = 1-4 cells)
  Bits 1:0 = Vertical size in cells - 1 (0-3 = 1-4 cells)

Byte 3 (Word 1 low): -LLLLLLL
  Bits 6:0 = Link to next sprite index (0 = end of list)

Bytes 4-5 (Word 2): PCCVHTTT TTTTTTTT
  Bit 15    = Priority
  Bits 14:13 = Palette line (0-3)
  Bit 12    = Vertical flip
  Bit 11    = Horizontal flip
  Bits 10:0  = Base tile index

Bytes 6-7 (Word 3): -------X XXXXXXXX
  Bits 8:0 = X position (offset by +128; screen X = raw - 128)
```

Sega's ranges: V position $000-$1FF with the display at $080-$15F (V28) or
$080-$16F (V30); in double-resolution interlace $000-$3FF with the display at
$100-$2BF (V28) or $100-$2DF (V30). H position $001-$1FF with the display at
$080-$17F (H32) or $080-$1BF (H40); H position 0 is a special mode (see X=0
Masking). Software can use the unused bits (`-`) freely.

### Link List Traversal

Sprites are NOT rendered in linear SAT order. The VDP starts at sprite 0 and
follows the link field chain. A link value of 0 terminates the list. This allows
reordering sprite priority without moving SAT data. Sega states link values
must be from 0 to the maximum sprite count - 1; other values are not
guaranteed. A link past the last sprite (64 or more in H32, 80 or more in H40)
ends the list.

### Sprite Sizes

Sprites can be 1-4 cells wide and 1-4 cells tall (8x8 to 32x32 pixels). All 16
combinations are valid. In double-resolution interlace a cell is 8x16 pixels, so
the height doubles (up to 32x64). Tiles within multi-cell sprites use
**column-major order**:

```
tileIndex = baseTile + cellCol * vSizeCells + cellRow
```

### Per-Line Limits

| Mode | Max Sprites/Line | Max Pixels/Line | Max Total |
|------|-----------------|-----------------|-----------|
| H32 | 16 | 256 | 64 |
| H40 | 20 | 320 | 80 |

When the sprite-per-line limit is exceeded, the sprite overflow flag (status bit 6)
is set and remaining sprites on that line are not rendered. When the pixel limit
is reached part way through a sprite, that sprite is cut off. Sega's examples
(page 57 of both manuals):

| Sprite width | H32 | H40 |
|--------------|-----|-----|
| 1 cell | 16 | 20 |
| 4 cells | 8 | 10 |
| 3 cells | 11, the 11th for only 16 pixels | 14, the 14th for only 8 pixels |

**Manual conflict - 3-cell-wide sprites:** The values above are from the Japanese
manual and add up to the limits of 256 and 320 pixels. The English manual gives
the H32 value for H40 and has no value for H32.

### X=0 Masking

When a sprite's raw X position is 0 (screen X = -128) and at least one previous
sprite on the same scanline had a non-zero X position, all subsequent sprites on
that scanline are masked. This is commonly used to hide sprites at screen edges
during scrolling.

The previous sprite is not needed when the scanline before reached its pixel
limit (256 in H32, 320 in H40): an X=0 sprite that is first on the line then
masks too. Reaching the limit exactly is enough. Masked sprites are not drawn
but still use up pixels of the line's limit.

The X=0 sprite and the sprite before it count toward the sprites-per-line limit
even when they are off screen (Japanese manual page 54).

**Manual conflict - when an X=0 sprite masks:**
- The English manual (page 54) says that sprites of lower priority on the same
  line are not displayed, with no condition. The Japanese manual has the same
  sentence on page 53.
- The Japanese manual adds an explanation with four examples (pages 54 and 55)
  that is not in the English one. Masking needs two sprites. The first must not
  have H position 0, the second has H position 0, and only the lines where the
  two overlap are masked. If they do not overlap, nothing is masked.
- The figure in both manuals (Japanese page 53, English page 54) disagrees with
  that explanation: the whole height of the X=0 sprite masks, although the sprite
  before it overlaps only the upper half.
- The Japanese text names the sprite directly before the X=0 sprite in link
  order. The rule above accepts any earlier sprite on the line. The four
  examples give the same result either way.

Neither manual mentions the case where the line before reached its pixel limit.

Unconfirmed: that the first line of the screen and a line after one with the
display off count as having no such line before them, and that masked sprites
also count toward the sprites-per-line limit and its overflow flag.

### Sprite Collision

When two non-transparent sprite pixels overlap at the same position, the collision
flag (status bit 5) is set. The first sprite (earlier in link order) takes visual
priority.

---

## 10. Color System

### CRAM Format

128 bytes storing 64 color entries as big-endian 16-bit words.

**Bit layout:**

```
High byte (even addr): 0000 BBB0
Low byte  (odd addr):  GGG0 RRR0
```

Each channel (R, G, B) is 3 bits (values 0-7), giving 9-bit color and 512 possible
colors.

**3-bit to 8-bit conversion:**

```
output = (val << 5) | (val << 2) | (val >> 1)
```

Maps 0 to 0, 7 to 255, with proportional intermediate values.

### Palette Organization

| Palette | CRAM Index | Byte Offset |
|---------|-----------|-------------|
| 0 | 0-15 | $00-$1F |
| 1 | 16-31 | $20-$3F |
| 2 | 32-47 | $40-$5F |
| 3 | 48-63 | $60-$7F |

Color index 0 in each palette line is transparent. The final CRAM index for a pixel
is `palette * 16 + colorIndex`.

---

## 11. Priority and Compositing

### Layer Priority Order

The VDP composites layers in the following order (highest to lowest):

1. High-priority sprite (non-transparent)
2. High-priority Plane A / Window (non-transparent)
3. High-priority Plane B (non-transparent)
4. Low-priority sprite (non-transparent)
5. Low-priority Plane A / Window (non-transparent)
6. Low-priority Plane B (non-transparent)
7. Backdrop color (register $07)

At each pixel position, the first non-transparent result wins. The priority bit in
nametable entries and sprite attributes controls high vs low grouping.

**Left column blank** (register $00 bit 5): When set, the leftmost 8 pixels are
replaced with the backdrop color regardless of layer content.

---

## 12. Shadow/Highlight Mode

Enabled by register $0C bit 3. Provides three brightness levels per pixel,
effectively tripling the visible color palette from 512 to ~1,536 colors.

### Brightness Levels

| Level | Calculation |
|-------|-------------|
| Shadow | R/G/B halved (`value >> 1`) |
| Normal | Standard color |
| Highlight | R/G/B halved plus half of full scale (`(value >> 1) + 128` for 8-bit output) |

Sega's level graphs (Genesis Software Manual page 68) show shadow running
linearly from minimum to mid level and highlight from mid level to maximum
across the 8 intensity values.

### Rules

From the figures of the Japanese and English manuals, pages 63-66:

1. A pixel is in **shadow** where the priority bits of both the Plane A cell
   and the Plane B cell are 0. This does not depend on which layer is visible:
   it applies to plane pixels, low-priority sprite pixels and the backdrop,
   and the priority bit of a cell counts where its pixel is transparent.
2. Where either priority bit is 1, every layer is **normal**, low-priority
   layers included.
3. High-priority sprite pixels are always **normal**.

Sprite colors 0-15 of palettes 0-2 and 0-13 of palette 3 all follow these
rules.

### Palette 3 Special Operators

Sprite pixels of palette 3 with color 14 or 15 are operators, for low- and
high-priority sprites. They are not displayed. They act on the layers below
the sprite in priority, so a low-priority operator has no effect on a visible
high-priority plane pixel.

| Palette 3 Color | Operator | Effect on the pixel below |
|-----------------|----------|---------------------------|
| 14 | **Highlight** | Shadow becomes normal, normal becomes highlight |
| 15 | **Shadow** | Becomes shadow |

Planes have no operators: their palette 3 colors 14 and 15 are ordinary
colors.

**Manual conflict - planes in front of a shadow operator:** For a low-priority
sprite with color 15 and only one high-priority plane, the Japanese manual (page
64) leaves that plane unshaded. The English manual (page 64) shades it. The text
of both manuals says the operator acts on layers of lower priority than the
sprite, and both leave the planes unshaded when Plane A and Plane B are both
high priority, so the Japanese figure is followed.

### Not Covered by Sega's Sources

- The window's part in rule 1. It takes Plane A's place on screen, so its
  cell priority bit is taken to replace Plane A's.
- An operator pixel over another sprite's pixel. Sprite order is resolved
  first (section 9), so the operator is taken to act on the plane or backdrop
  pixel, and the other sprite is hidden.
- Whether operator pixels count for sprite collision.
- The level of the left column blank (register $00 bit 5).

---

## 13. DMA (Direct Memory Access)

### DMA Modes

Selected by register $17 bits 7:6:

| Mode | Bits 7:6 | Description |
|------|----------|-------------|
| 68K to VDP | 0x | Transfer from 68K address space to VRAM/CRAM/VSRAM |
| VRAM Fill | 10 | Fill VRAM with a byte value |
| VRAM Copy | 11 | Copy data within VRAM |

DMA must be globally enabled via register $01 bit 4. DMA is triggered when CD5=1
in the command word. Sega says to set the enable bit only while a DMA is
performed and does not guarantee operation if it is 1 at other times (Japanese
manual pages 29, 30 and 34, English manual page 27). **Manual conflict:** the fill
section of the English manual (page 28) says only that the bit "should be 1 in
the DMA transfer", without the limit to that time.

### 68K to VDP Transfer

Reads word-aligned data from 68K bus and writes to the target VDP memory.

**Process per word:**

1. Read 16-bit word from 68K bus at source address
2. Write to VDP destination at current address register
3. Source address += 2 (internally stored as address >> 1, increments by 1)
4. Destination address += auto-increment value
5. Length counter -= 1
6. Repeat until length = 0

**Bus behavior:** The 68K CPU is halted during the transfer (bus seized by VDP).
The transfer starts when the second command word has been written. In Sega's bus
chart (Complement page 18) the VDP requests the bus during that write: /BR falls
near its start, /BG inside it and /BGACK after it.

**Source register update:** Registers $15 and $16 work as a counter and hold the
final source address after completion. Register $17 is the bank and the mode and
does not change (Japanese manual page 37).

**128KB boundary:** The source address wraps within its 128 KB bank, because only
address bits 16-1 are incremented. Sega's example (Japanese manual page 37): a
transfer of $2000 words from $01E000 reads $01E000-$01FFFF and then
$000000-$001FFF. The English manual does not describe this.

**Sega's rules for 68K to VDP DMA:**
- Sources are $000000-$3FFFFF and $FF0000-$FFFFFF. The DMA registers must select
  only memory that exists; techniques that use images of it are not allowed
  (Complement page 6).
- Request the Z80 bus.
- Access work RAM immediately before the last write that sets up the DMA, or run
  the program from work RAM.
- Make that last write a word write.
- Rewrite the first word of data after the DMA. The first word is sometimes
  corrupted.
- The Z80 keeps running during the DMA unless it accesses the 68K bus.
- For CRAM and VSRAM destinations the per-line throughput figures count words,
  not bytes; one V-blank line can transfer all of CRAM and VSRAM.

**Manual conflict - when these rules apply:**

| Rule | Japanese manual (page 28) | English manual (page 26) | Addendum #4 |
|------|---------------------------|--------------------------|-------------|
| Z80 bus request | Every source | Not mentioned | Every source |
| Work RAM access or program | Every source | ROM sources | Every source |
| Last write is a word | Every source | ROM sources | Not mentioned |
| Rewrite the first word | Every source | Not mentioned | Work RAM sources |

### VRAM Fill

Both manuals say fill works only for VRAM (Japanese manual page 30, English
manual page 28); the result of a fill with a CRAM or VSRAM destination is not
described.

**Manual conflict - fill and copy destinations:** The Japanese manual limits fill
(page 30) and copy (page 34) to VRAM. The English manual says on page 26 that all
three DMA modes work on VRAM, CRAM and VSRAM, contradicts that for fill on page
28, and gives no limit for copy.

Uses a two-step "fill pending" mechanism:

1. **Setup:** Control port command with CD5=1 and mode=10 sets `dmaFillPending`
2. **Trigger:** Next data port write starts the fill

**Fill behavior:**

1. Written word is first stored normally at the current address
2. Address increments by auto-increment
3. For each remaining byte in length:
   - The **high byte** of the written value goes to `vram[address ^ 1]`
   - The XOR with 1 targets the opposite byte within each word-aligned pair
   - Address increments by auto-increment

The 68K CPU is **not** halted during VRAM fill.

Sega's fill examples (Mega Drive Software Development Manual pages 32 and 33)
number the two bytes of a word the other way round from its word write tables
(page 20), which put the high byte at the even address. In the examples a word
fill at an even address writes the low byte to the address, the high byte to
address + 1, and then the high byte at each step of the auto-increment; at an
odd address the high byte goes to address - 1 and the low byte to the address.
With `n` in the examples standing for `vram[n ^ 1]`, they give the rule above.

When the fill data is written as a byte, every filled address gets that byte,
whichever half of the data port it is written to (Japanese manual page 33). Sega
states elsewhere that byte access to the data port is not possible (section 2).

**Manual conflict - fill:**
- *Example 2, auto-increment 2:* The Japanese manual (page 33) writes the high
  byte at each step and leaves the addresses in between blank. The English
  manual (page 31) labels the steps "lower" for an even start address, and
  labels most of the skipped addresses as written. That contradicts its own
  Example 1 (page 30), which writes the upper side at each step.
- *Start address:* The English manual (page 28) says a fill starts at an even
  address. Its own examples include odd ones, and the Japanese manual (page 30)
  has no such limit.
- *Example 1, address + 1:* The Japanese manual (page 32) describes that the VDP
  writes this address twice, first with the high byte of the first word and then
  with the first step. The English manual (page 30) words it as something the
  programmer must do.

### VRAM Copy

Byte-by-byte copy within VRAM:

1. Read byte from `vram[source ^ 1]`
2. Write byte to `vram[destination ^ 1]`
3. Source += 1 (linear)
4. Destination += auto-increment
5. Length -= 1

Source uses registers $15-$16 as a 16-bit VRAM byte address (not shifted). It
wraps from $FFFF to $0000 (Japanese manual page 37).

The XOR with 1 makes no difference when source, destination and length are even
and the auto-increment is 1. In other cases it does: copying 3 bytes from a word
pair `1122 3344` to an even address writes `22`, `11` and `44`, and leaves the
high byte of the second destination word as it was. A VDP port access test ROM
expects these results for odd addresses, odd lengths, auto-increments of 0, 1, 2
and 4, and overlapping areas. Sega's copy example (Mega Drive Software
Development Manual page 34) shows the bytes in plain order; it agrees if it uses
the byte numbering of the fill examples.

The 68K CPU is **not** halted during VRAM copy.

During fill and copy the CPU can access only the PSG, the HV counter and the
status register. Sega states that a copy with overlapping source and
destination may not transfer correctly.

### DMA Throughput

Bytes transferred per scanline:

| DMA Mode | H32 Active | H32 Blank | H40 Active | H40 Blank |
|----------|-----------|-----------|-----------|-----------|
| 68K to VDP | 16 | 167 | 18 | 205 |
| VRAM Fill | 15 | 166 | 17 | 204 |
| VRAM Copy | 8 | 83 | 9 | 102 |

VRAM Copy is roughly half-speed because each byte needs both a read and write slot.

For a 68K to VDP transfer to CRAM or VSRAM the figures count words, because each
access there is a word (Genesis Software Manual page 24, Mega Drive Software
Development Manual pages 26 and 36). The same number of words takes half the time
of a transfer to VRAM.

"Blank" applies to VBlank and when the display is forcibly disabled via register 1
bit 6. When the display is disabled, DMA operates at blanking rates during the
entire frame.

---

## 14. VRAM Addressing

### Odd-Address Byte Swap

When a 16-bit write targets an odd VRAM address:

- The address is forced to even (bit 0 cleared)
- The bytes are **swapped**: low byte goes to even address, high byte to odd

This occurs because VRAM address bit 0 is used internally for byte-lane selection,
not address decode. The same mechanism causes the `address ^ 1` behavior in VRAM
fill, VRAM copy and the 8-bit VRAM read mode.

### Odd-Address Read

A VRAM read (code `0x00`) always returns a whole word. Address bit 0 is ignored
and, unlike a write, the bytes are not swapped: reads from an even address and
from the odd address after it return the same value. Bit 0 is still used when
the auto-increment is added (Mega Drive Software Development Manual page 23,
Sega Technical Overview page 32, Genesis Software Manual page 22).

### 8-Bit VRAM Read

Command code `0x0C` reads a single byte from `vram[address ^ 1]`, returning it in
the low byte of the 16-bit result.

---

## 15. H/V Counters

### H Counter

The H counter is internally 9 bits; the upper 8 bits are externally readable.

The readable value counts once per 2 pixels from the first displayed pixel.

**Ranges (external 8-bit values):**

| Mode | Count before jump | Gap | Count after jump |
|------|--------|-----|--------|
| H32 | $00-$93 | $94-$E8 skipped | $E9-$FF |
| H40 | $00-$B6 | $B7-$E3 skipped | $E4-$FF |

Sega gives the counter range for the displayed area as $00-$7F (H32) and
$00-$9F (H40), and $00-$DF (V28) or $00-$EF (V30) for the V counter (Japanese
manual page 27, English manual page 25, Sega Technical Overview page 36). The
values after the displayed area, including the jump points, are not in Sega's
sources and need validation. The counter jumps inside H-blank, not at its start
(section 16).

**Manual conflict - counter in blanking:** The Japanese manual (page 27) says the
counter has values during blanking that also occur in the active screen, so
software has to use the HB and VB status bits to tell them apart, and that it can
be read at any time. The English manual (page 25) says the value is not valid
during vertical blanking. Addendum #3 labels line 224, after the display, with
counter value $E0, which fits the Japanese text.

### V Counter

The V counter is internally 9 bits with 8 bits externally readable.

**Ranges and jump points:**

| Region/Mode | Count | Jump After | Jump To | Total Lines |
|-------------|-------|-----------|---------|-------------|
| NTSC V28 | $00-$EA | $EA | $E5 | 262 |
| PAL V28 | $00-$FF, $00-$02 | $02 | $CA | 313 |
| PAL V30 | $00-$FF, $00-$0A | $0A | $D2 | 313 |

V30 cannot be used in NTSC mode (Japanese manual page 6), and the values the counter
takes there are unknown.

The V counter advances at the end of the display period, where the H-int occurs
(section 16). A read earlier in a line returns the previous line's value. This
is not stated in Sega's sources; it is derived from games and from Addendum #3,
which labels the H-int of line 224 with V counter $E0:

- Lemmings 2 reads the counter 779-933 master clocks after H counter $00 in its
  H-int handler and needs the previous line's value.
- Krusty's Super Fun House, Bubble and Squeak and Sub-Terrania poll for $E0
  and need to see it before the V-int of line 224 (section 16).

### HV Counter Read Format ($C00008)

**Non-interlace:** `V7:V0 | H8:H1` (V counter high byte, H counter low byte)

**Interlace normal:** `V7:V1:V8 | H8:H1` (V counter bit 8 replaces bit 0)

**Interlace double-res:** `V7:V1:V8 | H8:H1` (counter doubled: V = vCounter*2 + oddField, bit 8 to bit 0)

In interlace, V8 tells the even and odd fields apart (Japanese manual page 27).
The register figure on page 25 of the English manual prints VC0 there; its text
and its page 12 agree with VC8.

With M3 = 0 a read at the moment the counter changes can, very rarely, return an
extremely strange value. Sega suggests reading two or three times (Japanese
manual page 27).

### HV Counter Latching

Controlled by register $00 bit 1 (M3):

- M3 = 1: the trigger signal on the VDP's HL pin latches the counter, and reads
  return the latched value. Setting M3 does not capture a value by itself.
- M3 = 0: the trigger does not latch the counter, and reads return the current
  value. That clearing M3 releases a latched value follows from this.

The HL pin is connected to the interrupt output of the peripheral circuits, so
the trigger comes from the TH pin of a controller port (used by light guns). The
same signal causes the external interrupt (level 2), if it is enabled (Japanese
manual page 10).

**Manual conflict - latch edge:** The Japanese manual latches the counter when HL
goes from high to low (page 14), and its figure on page 10 shows this. The text
of the English manual (page 25) says HL "goes high", but its own figure (page 10)
shows the falling edge too.

---

## 16. V-Blank and H-Blank Timing

### V-Blank

| Event | NTSC V28 | PAL V28 | PAL V30 |
|-------|----------|---------|---------|
| VBlank start | Line 224 | Line 224 | Line 240 |
| VBlank end | Line 0 (next frame) | Line 0 | Line 0 |
| VBlank duration | 38 lines | 89 lines | 73 lines |

The VB and VIP status bits and the odd/even field flag change at the end of the
display period of the VBlank start line, where the V counter advances to that
line. The exact point is unconfirmed: Sega's manuals give no clocks for it, only
that the V-int occurs just after V-blank begins (Genesis Software Manual and Mega
Drive Software Development Manual, page 9), and that the V-int comes 14.7 us
after the H-int of line 224 (section 16, Interrupt Timing). The Overdrive 2
demo waits for VB, sets IE0 and then its handler pointer, which needs the V-int
point less than about 1500 master clocks after VB is set. The start of the line
would put it 3349 master clocks after.

In PAL V28 mode one cell row at the top and the bottom of the 30-row screen is
not displayed; V30 displays the full screen.

### Interrupt Timing (Sega)

- V-int occurs just after vertical retrace starts. H-int occurs just before
  horizontal retrace, at the end of the display period. All of Sega's sources
  agree: the Genesis Software Manual (page 9, interrupt figures), the Sega
  Technical Overview (page 14 display figure, "generate horizontal interrupt"
  at the right edge of the display area and "generate vertical interrupt" at
  the start of the bottom retrace; page 16 interrupt figures) and the Japanese
  Mega Drive Software Development Manual (page 9: H-int "immediately before
  entering the horizontal retrace period", V-int "after entering the vertical
  retrace period"). None gives the H-int point as an H counter value or its
  distance from the start of H-blank. The Japanese manual (page 10) gives the
  lengths of H-blank and of the rest of the line in CPU clocks (see H-Blank
  below).
- Sega's displayed H counter range is $00-$7F (H32) and $00-$9F (H40)
  (section 15), 256 and 320 pixels. With the pixel clocks in section 1 (H32
  10 MCLK per pixel, H40 8 MCLK per display pixel, the 10 MCLK pixels being in
  H-blank) the end of the display area, and so the H-int point, is 2560 master
  clocks after H counter $00 in both modes (about 365.7 68K cycles of the
  488.57 in a line). The pixel clocks are not given in any of the Sega sources
  above, and none says where a line starts relative to H counter $00; the
  2560 value assumes the line starts at $00 and needs hardware validation.
- The VDP loads the display settings for a line, including register values,
  about 36 CPU clocks after the H-int before it. **Manual conflict - what an
  H-int handler can change:**
  - The Genesis Software Manual (page 9) and the Sega Technical Overview
    (page 16) say the CPU can control the display of the next line, but not
    the line on which the interrupt occurs.
  - The Japanese Mega Drive Software Development Manual (pages 9 and 10) says
    that saving the CPU registers already takes longer than the 36 clocks, so
    a handler changes the line after the next one. Pages 8 and 14 say the
    registers are read into the display circuit at the end of horizontal
    retrace.
  - The figure below the text is the same in both manuals (page 9). It shows the
    INT before an H-blank, the settings changed during the display after it, and
    the changed display one line later.
- Games need the first reading: register and vertical scroll writes made by an
  H-int handler, later than 36 clocks after the H-int, have to reach the next
  line. Formula One and Burning Force show stray rows if register writes take
  a line longer, and The Lawnmower Man, Nigel Mansell's World Championship
  Racing and Super Monaco GP lose parts of the picture if full screen vertical
  scroll writes do. The exact load point is unvalidated.
- None of these sources says when VSRAM is read. For full screen vertical
  scroll, one value for the whole line that includes the writes made up to the
  display end is an assumption and needs hardware validation. An H-int that
  waits for a long 68000 instruction puts the handler's write after the start
  of the line (H counter $00). Panorama Cotton, Ayrton Senna's Super Monaco GP
  II and OutRun 2019 show stray rows if such a write misses the line. Burning
  Force shows a stray row at its waterline if it does not.
- With register $0A = 0, an H-int occurs on line 224 (V counter $E0) and V-int
  follows it by 14.7 us (a line is 63.7 us) (Genesis Software Manual Addendum
  #3; Genesis Software Development Manual Complement). The V-int is therefore
  raised near the end of line 224, not at its start: VB reads 1 and the V
  counter reads $E0 from the H-int point, 14.7 us before the V-int. Krusty's
  Super Fun House and Bubble and Squeak poll `cmpi.b #$E0,$C00008` with a
  V-int handler that runs longer than a line, and Sub-Terrania (USA) does the
  same; raising the V-int at the start of line 224
  makes them miss $E0 and wait forever. If the line 224 H-int is still being
  accepted when V-int is due, V-int is cancelled and Sega's "No. 225" H-int
  occurs instead (Addendum #3, Complement page 15). The cancel happens when the
  68K acknowledges the line 224 H-int after the V-int has been raised: the VDP
  takes the acknowledge as the one for the V-int and keeps the H-int request.
  "No. 225" is that kept request. The 68K takes it when the first H-int handler
  returns, so the handler runs twice.
- **Manual conflict - V-int cancel:** The Complement cancels the V-int only if the
  line 224 H-int is accepted after the V-int is due. The text of Addendum #3
  reads as if accepting the line 224 H-int always cancels it, but its example
  (a multiply instruction that delays the acknowledge) is the same as the
  Complement's.

### H-Blank

- **Start:** The end of the display period, just after the H-int point. The H
  counter passes from $7F to $80 (H32) or from $9F to $A0 (H40).
- **End:** The start of the next line's display period (H counter $00)
- **Duration:** 860 of the 3420 master clocks, about 25% of a line, with the
  2560 clock display period above. This differs from Sega's figure:

The Japanese manual (page 10) gives H-blank as 73.7 CPU clocks and the time from
its end to the next H-blank as 413.3, 487.0 in total. That is about 516 and 2893
master clocks, so H-blank is about 15% of a line. The manual does not say which
horizontal mode this is for, or how its H-blank relates to the HB status bit, the
H counter or the borders. The English manual does not have the figure. Which
length the HB bit follows needs hardware validation.

The figure on page 9 of the Genesis Software Manual shows the display period
followed directly by horizontal retrace, with H-int just before it. The manual
defines the HB status bit as "during H blanking".

---

## 17. Interlace Modes

### Mode 0 (No Interlace)

Standard progressive display. Each frame shows all lines.

### Mode 1 (Standard Interlace)

Alternates odd/even fields each frame. The ODD status flag toggles. Resolution is
unchanged; the effect is a slight vertical shimmer on real CRT hardware. Both
fields show the same pattern, so a cell is defined as 8x8 pixels but displayed as
8x16 (page 69 of both manuals).

**Manual conflict - mode name:** For LSM = 01 the Japanese manual (page 69) says
"in interlace mode". The English manual (page 69) says "in the non-interlace
mode", but names the row "Interlace 1" as the Japanese one does. The text below
the table has the opposite slip: the English "interlace mode and Interlace 1"
is "non-interlace mode and interlace 1" in the Japanese manual.

### Mode 3 (Double Resolution Interlace)

- Tiles become 8x16 pixels (64 bytes each instead of 32)
- Effective vertical resolution doubles: 224 becomes 448, 240 becomes 480
- Each field shows its own rows: scanline N shows picture row `N*2 + oddField`,
  so the first field shows rows 0, 2, 4 of a cell and the second rows 1, 3, 5
  (Genesis Software Manual page 70)
- V scroll values and sprite Y positions count picture rows (sections 7 and 9)
- The number of cells on screen is unchanged, so the window V position still
  selects the same cell row
- The odd/even field flag toggles at the start of each VBlank

---

## 18. SMS and Game Gear VDP Comparison

The Genesis VDP descends from the SMS VDP line but adds substantial capabilities.
This section documents the key differences for context.

### SMS VDP (315-5124 / 315-5246)

The SMS VDP derives from the Texas Instruments TMS9918A. It implements "Mode 4"
which provides improved capabilities over TMS9918A modes 0-3.

**Chip revisions:**

| Chip | Notes |
|------|-------|
| 315-5124 | Mark III / SMS1. Supports TMS9918A legacy modes. Has sprite zoom bug. |
| 315-5246 | SMS2. Adds 224/240-line modes. Fixes sprite zoom. Drops some TMS9918A behaviors. |

**Memory:**

- VRAM: 16 KB (external)
- CRAM: 32 bytes (32 entries x 1 byte, write-only from CPU)

**Display:**

- Mode 4 (primary): 256x192 (32x24 tiles)
- 224-line mode (315-5246 only): 256x224, nametable becomes 32x32
- 240-line mode (315-5246 only): 256x240, rarely used

**Color:**

- 64 total colors (6-bit: 2 bits per R/G/B channel)
- CRAM format: 1 byte per entry, `--BBGGRR`
- 32 simultaneous colors (2 palettes of 16)

**Background:**

- Single scrolling plane
- Nametable: 32x28 entries (16-bit each)
- Entry format: 9-bit tile index, H/V flip, palette select, priority
- 512 addressable tiles

**Scrolling:**

- Whole-screen horizontal scroll (register 8, per-line via H-int raster tricks)
- Whole-screen vertical scroll (register 9, latched per frame)
- Scroll inhibit: top 2 rows (horizontal), right 8 columns (vertical)
- No per-tile or per-line hardware scrolling

**Sprites:**

- 64 total, 8 per scanline
- Sizes: 8x8 or 8x16 (global setting)
- 2x zoom magnification available
- SAT: 256 bytes (Y coords, then X + pattern pairs)
- Always use palette 1
- No per-sprite flip
- Hardware collision flag

### Game Gear VDP

Essentially identical to the SMS2 VDP (315-5246) with two modifications:

**Color:**

- 4,096 total colors (12-bit: 4 bits per R/G/B channel)
- CRAM format: 2 bytes per entry, `----BBBBGGGGRRRR`
- 64 bytes CRAM (32 entries x 2 bytes)
- Still 32 simultaneous colors

**Display:**

- Internal rendering: 256x192 (same as SMS)
- LCD viewport: 160x144 (cropped from center, 48px each side, 24px top/bottom)
- Sprites and tiles outside viewport still consume rendering resources

All other capabilities identical to SMS2 (tile format, scrolling, sprites, etc.).

### Genesis Mode 4 (SMS Backwards Compatibility)

The Genesis VDP includes a Mode 4 for SMS compatibility, activated by the M3
hardware pin (cartridge pin B30 active low).

**What works:**

- Standard Mode 4 (256x192). The Japanese manual (page 7) gives 192 display and 70
  blanking lines for NTSC, 262 in total. It prints 130 blanking lines for PAL,
  which does not fit its total of 312.
- Full SMS tile rendering, scrolling, sprites
- SMS 6-bit color palette
- Z80 runs SMS code natively

**What does NOT work:**

- No TMS9918A modes (0-3) - SG-1000 games will not display correctly
- No 224-line or 240-line extended modes
- No sprite zoom/magnification
- Genesis 3 and Nomad have pin B30 disconnected (no Mode 4 without hardware mod)

### Comparison Table

| Feature | SMS VDP | Game Gear VDP | Genesis VDP |
|---------|---------|---------------|-------------|
| VRAM | 16 KB | 16 KB | 64 KB |
| CRAM | 32 bytes (1B/entry) | 64 bytes (2B/entry) | 128 bytes (2B/entry) |
| VSRAM | None | None | 80 bytes |
| Color depth | 6-bit (64 colors) | 12-bit (4,096 colors) | 9-bit (512 colors) |
| On-screen colors | 32 | 32 | 61 |
| Resolution | 256x192 | 160x144 viewport | 320x224 / 256x224 |
| Interlace | No | No | Yes (up to 448/480 lines) |
| Background planes | 1 | 1 | 2 + Window |
| Tile size | 8x8, 4bpp | 8x8, 4bpp | 8x8, 4bpp |
| Max tiles | 512 | 512 | ~2048 |
| Total sprites | 64 | 64 | 80 (H40) / 64 (H32) |
| Sprites/line | 8 | 8 | 20 (H40) / 16 (H32) |
| Sprite sizes | 8x8 or 8x16 (global) | Same as SMS | 1x1 to 4x4 cells (per-sprite) |
| Sprite zoom | 2x magnification | 2x magnification | None (variable size instead) |
| Per-sprite flip | No | No | Yes (H and V) |
| Per-sprite palette | No (palette 1 only) | No | Yes (any of 4 palettes) |
| H-scroll modes | Whole-screen only | Same as SMS | Full-screen, per-8-line, per-line |
| V-scroll modes | Whole-screen (latched) | Same as SMS | Full-screen, per-2-column |
| Shadow/Highlight | No | No | Yes |
| DMA | No | No | Yes (3 modes) |
| Registers | 11 | 11 | 24 |

---

## Sources

- Genesis Software Manual (Sega, 1992), Addendum, Corrections, Software
  Development Manual Complement and Technical Bulletins, in `manuals/`
- Mega Drive Software Development Manual and its Complement (Sega, 1991, in
  Japanese), English translations in `manuals/`
- [SMS Power - YM2612 / VDP Technical Manual](https://www.smspower.org/maxim/Documents/YM2612)
- [Plutiedev - VDP Registers](https://www.plutiedev.com/vdp-registers)
- [Plutiedev - SEGA Mega Drive / Genesis Hardware Notes (Kabuto)](https://plutiedev.com/mirror/kabuto-hardware-notes)
- [MegaDrive Wiki - VDP](https://md.railgun.works/index.php?title=VDP)
- [MegaDrive Development Wiki - VDP Registers](https://wiki.megadrive.org/index.php?title=VDP_Registers)
- [MegaDrive Development Wiki - VDP Ports](https://wiki.megadrive.org/index.php?title=VDP_Ports)
- [MegaDrive Development Wiki - VDP DMA](https://wiki.megadrive.org/index.php?title=VDP_DMA)
- [MegaDrive Development Wiki - VDP Sprites](https://wiki.megadrive.org/index.php?title=VDP_Sprites)
- [Charles MacDonald - Sega Genesis VDP Documentation (genvdp.txt v1.5f)](https://www.neperos.com/article/picoxo1fc33c8979)
- [Sega Technical Overview (Official PDF)](https://segaretro.org/images/1/18/GenesisTechnicalOverview.pdf)
- [Mega Cat Studios - VDP Graphics Guide](https://megacatstudios.com/blogs/retro-development/sega-genesis-mega-drive-vdp-graphics-guide-v1-2a-03-14-17)
- [Raster Scroll - Overview of the VDP](https://rasterscroll.com/mdgraphics/vdp-overview/)
- [Raster Scroll - Shadow and Highlight](https://rasterscroll.com/mdgraphics/graphical-effects/shadow-and-highlight/)
- [RadDad772 - Genesis VDP Internals (Parts 1-3)](https://raddad772.github.io/2024/07/18/genesis-vdp-pt-1.html)
- [Copetti - Mega Drive / Genesis Architecture](https://www.copetti.org/writings/consoles/mega-drive-genesis/)
- [SpritesMind Forums - VDP Hardware Research](https://gendev.spritesmind.net/forum/viewtopic.php?t=768)
- [SpritesMind Forums - VDP VRAM Access Timing (RS0/RS1 analysis)](https://gendev.spritesmind.net/forum/viewtopic.php?t=851)
- [SpritesMind Forums - VDP Internals](https://gendev.spritesmind.net/forum/viewtopic.php?t=1291)
- [SpritesMind Forums - Enable/Disable V-int in Mode Register 2 (hardware test)](https://gendev.spritesmind.net/forum/viewtopic.php?t=3337)
- [Console5 TechWiki - 315-5313](https://wiki.console5.com/wiki/315-5313)
- [ConsoleMods Wiki - Genesis ASIC Information](https://consolemods.org/wiki/Genesis:ASIC_Information)
- [SMS Power - SMS VDP Documentation (Charles MacDonald)](https://www.smspower.org/uploads/Development/msvdp-20021112.txt)
- [SMS Power - VDP Registers](https://www.smspower.org/Development/VDPRegisters)
- [SMS Power - SMS1/SMS2 VDPs](https://www.smspower.org/Development/SMS1SMS2VDPs)
- [SMS Power - Sprites](https://www.smspower.org/Development/Sprites)
- [SMS Power - Palette](https://www.smspower.org/Development/Palette)
- [SMS Power - GG VDP](https://www.smspower.org/Development/GGVDP)
- [Plutiedev - Changing Screen Resolution](https://plutiedev.com/screen-resolution)
- [Hugues Johnson - Sega Genesis Programming: Palettes](https://huguesjohnson.com/programming/genesis/palettes/)
