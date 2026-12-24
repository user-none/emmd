# Mega Drive Software Development Manual (English translation)

English translation of the Japanese "Mega Drive Software Development Manual",
Ver 2.0 (1991-03-17), all 88 pages of the scan
`MegaDriveSoftwareDevelopmentManual_JP_1991-03-17.pdf`.

Each page starts with a `<!-- page N -->` marker matching the PDF page number,
followed by the printed page number if there is one, so any statement can be
checked against the scan. Values are transcribed as printed, including
misprints. Values that could not be read with certainty are marked `[unclear]`
or `[illegible]`, handwritten additions `[Handwritten: ...]`, and translator
notes, including text that is not printed in the original, `[TN: ...]`.

<!-- page 1 -->

# MEGA DRIVE SOFTWARE DEVELOPMENT MANUAL

17. MAR 1991 REVISION

SEGA ENTERPRISES, LTD.

<!-- page 2 -->

[Blank page]

<!-- page 3 -->

## Table of Contents

| No. | Title | Page |
|---|---|---|
| 1. | Memory Map | 1 |
| Section 1 | Mega Drive Mode | 1 |
| | 68000 Memory Map | 1 |
| | Z80 Memory Map (Z80 Side) | 2 |
| | Z80 Area (68000 Side) | 2 |
| | I/O Area | 3 |
| | CONTROL Area | 3 |
| | VDP Area | 4 |
| 2. | VDP (VIDEO DISPLAY PROCESSER) [TN: spelled "PROCESSER" as printed.] | 5 |
| Section 1 | Display Modes | 6 |
| Section 2 | Configuration of the VDP | 8 |
| Section 3 | Interrupts | 9 |
| | Vertical Blanking Interrupt (V-INT) | 9 |
| | Horizontal Blanking Interrupt (H-INT) | 9 |
| | External Interrupt (EX-INT) | 10 |
| Section 4 | VDP Ports | 11 |
| | $C00000 (Data Port) | 11 |
| | $C00004 (Control Port) | 12 |
| | $C00008 (HV Counter) | 13 |
| Section 5 | VDP Registers | 14 |
| | Mode Set Register NO.1 (REG.#0) | 14 |
| | Mode Set Register NO.2 (REG.#1) | 14 |
| | Scroll A Pattern Name Table Base Address (REG.#2) | 14 |
| | Window Pattern Name Table Base Address (REG.#3) | 14 |
| | Scroll B Pattern Name Table Base Address (REG.#4) | 15 |
| | Sprite Attribute Table Base Address (REG.#5,6) | 15 |
| | Background Color (REG.#7,8,9) | 15 |
| | H Blank Interrupt Register (REG.#10) | 15 |
| | Mode Set Register NO.3 (REG.#11) | 16 |
| | Mode Set Register NO.4 (REG.#12) | 16 |
| | H Scroll Data Table Base Address (REG.#13,14) | 16 |
| | Increment Data (REG.#15) | 17 |
| | Scroll Size (REG.#16) | 17 |
| | Window H Position (REG.#17) | 17 |
| | Window V Position (REG.#18) | 17 |
| | DMA Length Counter Low (REG.#19) | 18 |
| | DMA Length Counter High (REG.#20) | 18 |
| | DMA Source Address Low (REG.#21) | 18 |
| | DMA Source Address Mid (REG.#22) | 18 |
| | DMA Source Address High (REG.#23) | 18 |
| Section 6 | Access to the VDP-Side RAM | 19 |
| | RAM Address Set | 19 |
| | VRAM Access | 20 |
| | CRAM Access | 24 |
| | VSRAM Access | 25 |
| | Access Timing | 26 |
| | HV Counter | 27 |

<!-- page 4 -->

[Blank page]

<!-- page 5 -->

| No. | Title | Page |
|---|---|---|
| Section 7 | DMA Transfer | 28 |
| | MEMORY TO VRAM | 28 |
| | VRAM FILL | 30 |
| | VRAM COPY | 34 |
| | DMA Transfer Capacity | 36 |
| | Supplement on VDP Register #23 | 37 |
| Section 8 | Scroll Planes | 38 |
| | Scroll Plane Size | 39 |
| | Horizontal Scroll | 40 |
| | Vertical Scroll | 42 |
| | Scroll Pattern Name | 44 |
| | Pattern Generator | 45 |
| Section 9 | Window | 47 |
| | Display Position | 47 |
| | Window Priority | 50 |
| | Window Pattern Name | 50 |
| Section 10 | Sprites | 52 |
| | Display Coordinates | 52 |
| | Sprite Attributes | 56 |
| | Sprite Size | 57 |
| | Sprite Display Capacity | 57 |
| | Priority Between Sprites | 58 |
| | Sprite Pattern Generator | 60 |
| Section 11 | Priority | 61 |
| Section 12 | Color Palette | 67 |
| Section 13 | Interlace Mode | 69 |
| 3. | Compatibility of the Compatible Mode | 71 |
| | MARK III (MS-JAPAN) | 71 |
| | MS | 71 |
| | RAM Board | 71 |
| 4. | System I/O | 72 |
| Section 1 | VERSION NO. | 72 |
| Section 2 | I/O Ports | 72 |
| Section 3 | MEMORY MODE | 76 |
| Section 4 | Z80 Control | 76 |
| | Z80 BUSREQ | 76 |
| | Z80 RESET | 76 |
| Section 5 | Z80 Area | 77 |
| 5. | VRAM Mapping | 79 |
| | 1. Horizontal 32 Cell Mode | 80 |
| | 2. Horizontal 40 Cell Mode | 81 |

<!-- page 6 -->

[Blank page]

<!-- page 7 -->
<!-- printed page 1 -->

## 1. Memory Map

### Section 1: Mega Drive Mode

#### 68000 Memory Map

[Figure: memory map drawn as a vertical bar with the addresses on its left. Two parts of the bar are expanded in smaller bars on the right.]

[TN: the addresses of the two smaller bars are printed on their right. The remarks in parentheses in the tables below describe the drawing and are not printed. Where an address has no dividing line, the name of the area it lies in is repeated.]

Main bar:

| Address | Area |
|---|---|
| $000000 | ROM cartridge |
| $200000 | ROM cartridge (address label only, no dividing line) |
| $400000 | SEGA RESERVED |
| $600000 | SEGA RESERVED (address label only, no dividing line) |
| $800000 | SEGA RESERVED (the bar is drawn with a break in this area) |
| $900000 | SEGA RESERVED (address label only, no dividing line) |
| $A00000 | SYSTEM I/O (expanded below) |
| $B00000 | SEGA RESERVED |
| $C00000 | VDP |
| $D00000 | VDP (address label only, no dividing line) |
| $E00000 | WORK RAM (expanded below) |
| $F00000 | WORK RAM (address label only, no dividing line) |

Expansion of SYSTEM I/O ($A00000 up to $B00000):

| Address | Area |
|---|---|
| $A00000 | Z80 |
| $A10000 | I/O |
| $A11000 | CONTROL (the bar is drawn with a break in this area) |
| $A12000 | SEGA RESERVED |

Expansion of WORK RAM ($E00000 to $FFFFFF):

| Address | Area |
|---|---|
| $E00000 | RAM IMAGE - use prohibited |
| $FF0000 | WORK RAM |
| $FFFFFF | (end of the bar) |

<!-- page 8 -->
<!-- printed page 2 -->

#### Z80 Memory Map (Z80 Side)

[Figure: memory map drawn as a vertical bar with the addresses on its left. A second bar on the right expands the areas from 4000H; a line joins the 06000H boundary of the main bar to the 6000H boundary of the second bar.]

Main bar:

| Address | Area |
|---|---|
| 00000H | SOUND RAM |
| 02000H | SEGA RESERVED |
| 04000H | SOUND CHIP (YM2612) |
| 06000H | BANK register |
| 08000H | 68000 bank |
| 0FFFFH | (end of the bar) |

Expanded bar (its lower end has no address):

| Address | Area |
|---|---|
| 4000H | YM2612 A0 |
| 4001H | D0 |
| 4002H | A1 |
| 4003H | D1 |
| 4004H | Use prohibited |
| 6000H | BANK register |
| 6001H | Use prohibited |
| 7F11H | PSG |
| 7F12H | Use prohibited |

[TN: "YM2612" is printed only in the 4000H row; D0, A1 and D1 are aligned under A0.]

#### Z80 Area (68000 Side)

[Figure: memory map drawn as a vertical bar with the addresses on its left. A second bar on the right expands the areas from $A04000; a line joins the $A06000 boundary of the main bar to the $A06000 boundary of the second bar.]

Main bar:

| Address | Area |
|---|---|
| $A00000 | SOUND RAM |
| $A02000 | SEGA RESERVED |
| $A04000 | SOUND CHIP (YM2612) |
| $A06000 | BANK register |
| $A08000 | Use prohibited |
| $A0FFFF | (end of the bar) |

Expanded bar (its lower end has no address). Some rows are split into a left
and a right half:

| Address | Left half | Right half |
|---|---|---|
| $A04000 | YM A0 | D0 |
| $A04002 | A1 | D1 |
| $A04004 | Use prohibited | Use prohibited |
| $A06000 | BANK | |
| $A06002 | Use prohibited | Use prohibited |

<!-- page 9 -->
<!-- printed page 3 -->

#### I/O Area

[Figure: memory map drawn as a vertical bar split into a left and a right half, with the addresses on its left.]

| Address | Left half | Right half |
|---|---|---|
| $A10000 | | Version No. |
| $A10002 | | DATA (CTRL1)<br>DATA (CTRL2)<br>DATA (EXP) |
| $A10008 | | CONTROL (1)<br>CONTROL (2)<br>CONTROL (E) |
| $A1000E | | TxDATA (1)<br>RxDATA (1)<br>S-MODE (1) |
| $A10014 | | TxDATA (2)<br>RxDATA (2)<br>S-MODE (2) |
| $A1001A | | TxDATA (E)<br>RxDATA (E)<br>S-MODE (E) |
| $A10020 | Use prohibited | Use prohibited |
| $A1FFFF | (end of the bar) | (end of the bar) |

[TN: "(1)", "(2)" and "(E)" are printed once for each group of TxDATA, RxDATA and S-MODE. The end address is printed as $A1FFFF; the memory map on printed page 1 has the I/O area end where CONTROL starts, at $A11000.]

#### CONTROL Area

[Figure: memory map drawn as a vertical bar with the addresses on its left.]

| Address | Area |
|---|---|
| $A11000 | MEMORY MODE |
| $A11002 | Use prohibited |
| $A11100 | Z80 BUSREQ |
| $A11102 | Use prohibited |
| $A11200 | Z80 RESET |
| $A11202 | Use prohibited |
| $A1FFFF | (end of the bar) |

[TN: the end address is printed as $A1FFFF; the memory map on printed page 1 has the CONTROL area end where SEGA RESERVED starts, at $A12000.]

<!-- page 10 -->
<!-- printed page 4 -->

#### VDP Area

[Figure: memory map drawn as a vertical bar with the addresses on its left. The row at $C00010 is split into a left and a right half.]

| Address | Left half | Right half |
|---|---|---|
| $C00000 | DATA | DATA |
| $C00004 | CONTROL | CONTROL |
| $C00008 | HV COUNTER | HV COUNTER |
| $C0000A | Use prohibited | Use prohibited |
| $C00010 | Use prohibited | PSG |
| $C00012 | Use prohibited | Use prohibited |
| $DFFFFF | (end of the bar) | (end of the bar) |

<!-- page 11 -->
<!-- printed page 5 -->

## 2. VDP (VIDEO DISPLAY PROCESSER)

[TN: spelled "PROCESSER" as printed.]

The VDP controls the display on a color display. As the screens it controls, it
has the sprite plane, the scroll A plane and window plane, the scroll B plane
and the background plane. The picture on the display is made by combining these
planes according to the priority of each.

The VDP has two operating modes, Graphic IV and Graphic V. Graphic IV is used in
the MARK III & MasterSystem compatible mode, and Graphic V is used in Mega Drive
mode.

**Graphic IV (MARK III & MasterSystem)**

[Figure: block diagram. Two overlapping planes, "Scroll" (behind) and "Sprite" (in front), each have a line to a "Priority" box. The Priority box has one line to the "Display screen", a rectangle that is surrounded by a larger frame labeled "BG".]

```
Scroll --------> +----------+      +-- BG -------------+
                 | Priority |----->|  Display screen   |
Sprite --------> +----------+      +-------------------+
```

**Graphic V (Mega Drive)**

[Figure: block diagram. Four overlapping planes, from back to front "Scroll B", "Scroll A", "Window" and "Sprite". Scroll B has a line directly to the "Priority" box. Scroll A and Window each have a line to a small unlabeled box, which has one line to the Priority box. Sprite has a line directly to the Priority box. The Priority box has one line to the "Display screen", a rectangle that is surrounded by a larger frame labeled "BG".]

```
Scroll B ----------------> +----------+
                           |          |
Scroll A ---> +---+        |          |      +-- BG -------------+
              |   |------> | Priority |----->|  Display screen   |
Window -----> +---+        |          |      +-------------------+
                           |          |
Sprite ------------------> +----------+
```

**Introduction**

When the display screen is described by coordinates, the expression "dot" (Dot)
is used.
For the smallest unit of display, "pixel" (Pixell) is used. [TN: spelled "Pixell" as printed.]
A cell (CELL) is a group of 8*8 pixels, and is close to what is called a
character or PCG.
For the scroll planes, the pattern name table corresponds to TEXT, ATR-RAM, and
the pattern generator corresponds to CG-ROM, PCG.
Unless stated otherwise, in Mega Drive mode "CPU" means the 68000.

Unless V-RAM is basically accessed with EVEN addresses, EVEN increments and word
access, the operation of the VDP is hard to understand.

References:

| Title | Publisher |
|---|---|
| "Video Display Processor System Design Handbook" | Kyoritsu Shuppan Co., Ltd. |
| "V9938 MSX-VIDEO Technical Data Book" | ASCII Corporation |
| "X68000 Technical Data Book" | ASCII Corporation |

<!-- page 12 -->
<!-- printed page 6 -->

### Section 1: Display Modes

Graphic 4 and Graphic 5 differ in their functions, such as the resolution and
the kinds of patterns that can be handled.
Both modes can also produce video output for the NTSC system (Japan, USA) and
the PAL system (Western Europe).

**Outline of the display specifications (comparison with Graphic IV)**

| Item | Mode | Specification |
|---|---|---|
| Display screen size | Graphic IV | 32*24 cells (256*192 pixels) |
| Display screen size | Graphic V | 32*28 cells (256*224 pixels)<br>40*28 cells (320*224 pixels)<br>The horizontal resolution can be selected as 32 or 40 cells |
| Pattern generator | Graphic IV | 8*8 pixels, maximum 448 |
| Pattern generator | Graphic V | 8*8 pixels, maximum 2048 |
| Scroll plane | Graphic IV | 32*24 cells, 1 screen (1 cell is 8*8 pixels) |
| Scroll plane | Graphic V | Scroll A, B: 2 screens<br>The size of the scroll planes can be selected in units of 32 cells<br>32*32, 32*64, 32*128<br>64*32, 64*64<br>128*32 |
| Sprites | Graphic IV | 8*8 or 8*16 pixels<br>64 per screen<br>Maximum number of definitions: 256 |
| Sprites | Graphic V | The pixel size can be selected for each sprite<br>8*8, 8*16, 8*24, 8*32<br>16*8, 16*16, 16*24, 16*32<br>24*8, 24*16, 24*24, 24*32<br>32*8, 32*16, 32*24, 32*32<br>64 per screen (horizontal 32 cell mode)<br>80 per screen (horizontal 40 cell mode)<br>Maximum number of definitions: 2048 with 8*8 pixels |
| Window | Graphic IV | - - - |
| Window | Graphic V | 1 screen |
| Display colors | Graphic IV | 16 colors out of 64 per pixel |
| Display colors | Graphic V | 16 colors out of 512 per pixel |

In Graphic V, in PAL mode, the vertical size of the display screen can be set to
30 cells, giving a screen size of 32*30 or 40*30 cells. The vertical 30 cell mode
cannot be used in NTSC mode.

<!-- page 13 -->
<!-- printed page 7 -->

The VDP outputs the image signal with timing that conforms to the NTSC and PAL
systems.
A raster consists of the horizontal display period (the display of one line) +
the horizontal blanking period.
One screen is expressed as a group of rasters, and consists of the vertical
display period and the vertical blanking period.

[Figure: one screen drawn as a rectangle divided into 3 columns and 3 rows. The dividing lines are dotted, except around the center cell, which has a solid frame and is labeled "Display screen". An arrow labeled "Raster" runs from left to right across all three columns in the top row.]

| | Horizontal blanking period | Horizontal display period | Horizontal blanking period |
|---|---|---|---|
| Vertical blanking period | | | |
| Vertical display period | | Display screen | |
| Vertical blanking period | | | |

Markers in the figure:

- "Register settings latched" - a downward triangle at the left edge of the
  rectangle, which is the start of the left horizontal blanking period.
- "H-INT occurs" - a downward triangle just to the left of the line between the
  horizontal display period and the right horizontal blanking period. (A stamp
  partly covers this marker.)
- "V-INT occurs >" - points from the left at the line between the vertical
  display period and the lower vertical blanking period.

The number of rasters in the display period and the vertical blanking period per
screen, for NTSC and PAL, is as follows.

| | Rasters / screen | Mode | Vertical cells | Vertical display period | Vertical blanking period |
|---|---|---|---|---|---|
| NTSC | 262 | Graphic IV | 24 | 192 rasters | 70 rasters |
| NTSC | 262 | Graphic V | 28 | 224 rasters | 38 rasters |
| PAL | 312 | Graphic IV | 24 | 192 rasters | 130 rasters |
| PAL | 312 | Graphic V | 28 | 224 rasters | 98 rasters |
| PAL | 312 | Graphic V | 30 | 240 rasters | 82 rasters |

[TN: values as printed. In each of the three PAL rows the display and blanking periods add up to 322, not to the printed 312. The NTSC rows add up to 262.]

<!-- page 14 -->
<!-- printed page 8 -->

### Section 2: Configuration of the VDP

To the CPU, the VDP is an I/O device.
The VDP can be broadly divided into three blocks: display, interrupts and PSG.
The PSG is equivalent to the SN76489.
The display block can be broadly divided as follows.

**CTRL**

Controls access to the registers, VRAM, CRAM and VSRAM, DMA, display functions,
and various other things.
The register settings are read into the display circuit inside the VDP every time
horizontal blanking ends.

**VRAM**

Holds the tables of the scroll planes, data such as the pattern generator, and
various other things.

**CRAM**

The RAM block for specifying the display colors.

**VSRAM**

The RAM block for setting the amount of movement of the vertical scroll.

**DMA**

In place of the CPU, acts as bus master and transfers from the memory on the CPU
side to VRAM, CRAM and VSRAM. The transfer amount for transfers to CRAM and VSRAM
differs from that for transfers to VRAM, because of the bus size conversion.
The VDP side can also perform COPY and FILL of the VRAM regardless of the
operation of the CPU.
The DMA function is used in Graphic V.

[Figure: block diagram. From left to right: "CPU" (only its right edge is drawn), the "VDP" frame, and "VRAM". The VDP frame contains the boxes "DMA", "CTRL", "CRAM", "VSRAM" and "8/16 conversion".]

Connections in the figure (plain lines without arrowheads; no direction is
shown):

| One end | Other end | Label |
|---|---|---|
| CPU | CTRL (left side) | ADDR |
| CTRL (right side) | VRAM | |
| CPU | 8/16 conversion (left side) | 16 DATA |
| 8/16 conversion (right side) | VRAM | 8 |
| DMA (left side, upper line) | DATA line, between CPU and 8/16 conversion | |
| DMA (left side, lower line) | ADDR line, between CPU and CTRL | |
| DMA (right side) | line between CTRL and VRAM | |
| DMA (bottom) | CTRL (top) | |
| CTRL (bottom, left line) | CRAM | |
| CTRL (bottom, middle line) | DATA line | |
| CTRL (bottom, right line) | VSRAM | |
| DATA line | CRAM | |
| DATA line | VSRAM | |

<!-- page 15 -->
<!-- printed page 9 -->

### Section 3: Interrupts

Three kinds of interrupt can be generated: during vertical blanking, during
horizontal blanking, and external. Each interrupt can be enabled/disabled
individually by setting the bits IE0, IE1 and IE2. The interrupts use the
AUTO-VECTOR of the 68000, and the order of priority is IE0 > IE1 > IE2.

| Bit | Interrupt | Level |
|---|---|---|
| IE0 | Vertical blanking interrupt | (LEVEL6) |
| IE1 | Horizontal blanking interrupt | (LEVEL4) |
| IE2 | External interrupt | (LEVEL2) |

- 1: Enable
- 0: Disable

#### Vertical Blanking Interrupt (V-INT)

Occurs after the vertical blanking period has been entered.

[Figure: timing chart with one signal. High during the "Display period", low during the "Vertical blanking period", then high again. An open triangle labeled "Interrupt occurs" is a short distance after the falling edge, inside the vertical blanking period.]

```
 Display period
----------------+                                  +--------
                |    Vertical blanking period      |
                +----------------------------------+
                  ^
                  Interrupt occurs
```

#### Horizontal Blanking Interrupt (H-INT)

Occurs immediately before the horizontal blanking period is entered.

[Figure: timing chart with one signal. High during the "Display period", low during the "Horizontal blanking period", then high again. An open triangle labeled "Interrupt occurs" is before the falling edge, inside the display period. A filled triangle labeled "VDP latches settings" is inside the horizontal blanking period, before the rising edge. The distance between the two triangles is marked "36 CPU CLOCK".]

```
 Display period
----------------+                                       +--------
                |     Horizontal blanking period        |
                +---------------------------------------+
             ^<------- 36 CPU CLOCK ------->^
             Interrupt occurs               VDP latches settings
```

However, the time from when the interrupt occurs until the VDP latches the
settings is 36 CPU CLOCK. In terms of time, if the CPU registers are saved and so
on, the time in which the settings can be made is exceeded. The interrupt
therefore changes the settings of the display line after next, not the settings
of the next display line.

[Figure: timing chart titled "Horizontal sync signal". Two signals.]

- Upper signal: low in each "Horizontal blanking", high in each "Horizontal
  display". The order is: horizontal blanking, horizontal display, horizontal
  blanking, horizontal display, horizontal blanking, horizontal display.
- Events with an open triangle: "INT" just before the first horizontal blanking;
  "Settings changed" during the first horizontal display; the open triangle at
  the second "Horizontal display" marks the display in which this change takes
  effect.
- Events with a filled triangle: "INT" just before the second horizontal
  blanking; "Settings changed" during the second horizontal display; the filled
  triangle at the third "Horizontal display" marks the display in which this
  change takes effect.
- Lower line: from each "Settings changed" a line runs to the right, drops before
  the next horizontal blanking starts, stays low through that blanking, and rises
  just after the start of the horizontal display with the same triangle.

[TN: the figure has only the triangles and lines; the words "takes effect" are not printed.]

```
--+          +--------------+          +--------------+          +-----------
  | H blank  |  H display   | H blank  |  H display   | H blank  |  H display
  +----------+              +----------+  (open)      +----------+  (filled)

^               ^         ^                ^
INT             Settings  INT              Settings
(open)          changed   (filled)         changed
                (open)                     (filled)
```

When the horizontal blanking interrupt is used, the interval at which it occurs
is set in register #10.

Example:

| Set in register #10 | Occurs |
|---|---|
| 00H | Every raster |
| 01H | Every 1 line |
| 02H | Every 2 lines |

[TN: as printed. The second and third rows use ditto marks for "set" and for "every ... occurs". Taken literally, 00H and 01H would give the same interval; the description of register #10 on printed page 15 uses a different expression, "at intervals of the specified number of lines".]

<!-- page 16 -->
<!-- printed page 10 -->

**How to use H-INT**

The period of one raster in the horizontal direction consists of H-BLANK
(horizontal blanking period) + H-DISPLAY (horizontal display period).
The VDP processes the image DATA of one raster in H-BALNK and the H-DISPLAY that
follows it. [TN: "H-BALNK" as printed, a misprint of H-BLANK.]
H-INT occurs immediately before H-BLANK and gives the 68000 the timing.
From H-INT the 68000 knows that processing of the image DATA that is to be
displayed now has started. The 68000 therefore only has to rewrite, within that
one raster period, the image DATA of the raster that is displayed next. (In the
figure below, "clock" means the CPU clock of the 68000.)

[Figure: timing chart with two lines.]

- Upper line: flat, with a filled triangle labeled "H-INT" just before the start
  of each H-BLANK.
- Lower line: low during "H-BLANK", high between. Filled triangles mark the start
  and the end of each H-BLANK. The first H-BLANK is marked "73.7 clock", and the
  time from its end to the start of the next H-BLANK is marked "413.3 clock".
- Below: an open triangle at the position of each H-INT and an open triangle
  labeled "Settings latched" inside each H-BLANK, before its end. The distance
  between the two is marked "36 clock".

```
 v H-INT                                                 v H-INT
-----------------------------------------------------------------------------

   v   73.7 clock   v            413.3 clock               v              v
---+                +--------------------------------------+              +---
   |    H-BLANK     |                                      |   H-BLANK    |
   +----------------+                                      +--------------+
 ^    36 clock    ^                                      ^   36 clock   ^
                  Settings latched                                      Settings latched
```

#### External Interrupt (EX-INT)

The external interrupt uses the input of the HL pin. This pin is also used as the
latch signal of the HV counter.

[Figure: timing chart with one signal, "HL pin input". High, then a falling edge, then low. An open triangle at the falling edge is labeled "Interrupt occurs (counter latch)".]

```
 HL pin input
----------------+
                |
                +------------------------------
                ^
                Interrupt occurs (counter latch)
```

For the HV counter, refer to the corresponding item.
The HL pin is connected to the INT output of the peripheral circuits, so for how
to set the interrupt source refer to the System I/O item.

<!-- page 17 -->
<!-- printed page 11 -->

### Section 4: VDP Ports

The VDP is mapped from $C00000 in the 68000 address space.

| Address | Upper | Lower |
|---|---|---|
| $C00000 | DATA PORT | DATA PORT |
| $C00002 | DATA PORT (ditto mark) | DATA PORT (ditto mark) |
| $C00004 | CONTROL PORT | CONTROL PORT |
| $C00006 | CONTROL PORT (ditto mark) | CONTROL PORT (ditto mark) |
| $C00008 | HV counter | HV counter |
| $C0000A | Use prohibited | Use prohibited |
| $C0000C | Use prohibited | Use prohibited |
| $C0000E | Use prohibited | Use prohibited |
| $C00010 | Use prohibited | PSG |

#### $C00000 (Data Port)

**Read/Write: VRAM, VSRAM, CRAM**

[TN: in this section the bit layouts are printed without a bit number above each cell. Only the ranges "( D15 - D8 )" and "( D7 - D0 )" are printed to the right of the two rows; the single bit numbers in the table headings are expanded from them.]

$C00000 (D15 - D8):

| D15 | D14 | D13 | D12 | D11 | D10 | D9 | D8 |
|---|---|---|---|---|---|---|---|
| DT15 | DT14 | DT13 | DT12 | DT11 | DT10 | DT9 | DT8 |

$C00000 (D7 - D0):

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| DT7 | DT6 | DT5 | DT4 | DT3 | DT2 | DT1 | DT0 |

Note: Address $C00002 can be used in the same way.

<!-- page 18 -->
<!-- printed page 12 -->

#### $C00004 (Control Port)

**Read: Status register**

$C00004 (D15 - D8):

| D15 | D14 | D13 | D12 | D11 | D10 | D9 | D8 |
|---|---|---|---|---|---|---|---|
| \* | \* | \* | \* | \* | \* | EMPT | FULL |

$C00004 (D7 - D0):

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| F | SOVR | C | ODD | VB | HB | DMA | PAL |

`*`: NO USE

| Bit | Value | Meaning |
|---|---|---|
| EMPT | 1 | WRITE FIFO EMPTY |
| EMPT | 0 | |
| FULL | 1 | WRITE FIFO FULL |
| FULL | 0 | |
| F | 1 | A V blank interrupt has occurred |
| SOVR | 1 | More sprites than the display limit are lined up in one line<br>17 or more in horizontal 32 cell mode<br>21 or more in horizontal 40 cell mode |
| C | 1 | A collision between sprites has occurred |
| C | 0 | |
| ODD | 1 | In interlace mode, odd frame |
| ODD | 0 | In interlace mode (ditto mark), even frame |
| VB | 1 | During V blank |
| VB | 0 | |
| HB | 1 | During H blank |
| HB | 0 | |
| DMA | 1 | DMA BUSY |
| DMA | 0 | |
| PAL | 1 | PAL mode |
| PAL | 0 | NTSC mode |

[TN: no "0" line is printed for F and SOVR. Where the meaning of 0 is empty, "0:" is printed without text.]

**Write 1: Register set**

$C00004 (D15 - D8):

| D15 | D14 | D13 | D12 | D11 | D10 | D9 | D8 |
|---|---|---|---|---|---|---|---|
| 1 | 0 | 0 | RS4 | RS3 | RS2 | RS1 | RS0 |

$C00004 (D7 - D0):

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |

Note: Address $C00006 can be used in the same way.

- RS4 - RS0: Register number
- D7 - D0: Data to set

Note: Always perform a register set with a word or a longword. When it is done
with a longword, D31 - D16 are the 1st set and D15 - D0 are the 2nd set.

<!-- page 19 -->
<!-- printed page 13 -->

**Write 2: Address set**

1st, $C00004 (D15 - D8):

| D15 | D14 | D13 | D12 | D11 | D10 | D9 | D8 |
|---|---|---|---|---|---|---|---|
| CD1 | CD0 | A13 | A12 | A11 | A10 | A9 | A8 |

1st, $C00004 (D7 - D0):

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| A7 | A6 | A5 | A4 | A3 | A2 | A1 | A0 |

2nd, $C00004 (D15 - D8):

| D15 | D14 | D13 | D12 | D11 | D10 | D9 | D8 |
|---|---|---|---|---|---|---|---|
| 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

2nd, $C00004 (D7 - D0):

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| CD5 | CD4 | CD3 | CD2 | 0 | 0 | A15 | A14 |

- CD5 - CD0: Identification code
- A15 - A0: Destination RAM address

| Access mode | CD5 | CD4 | CD3 | CD2 | CD1 | CD0 |
|---|---|---|---|---|---|---|
| VRAM WRITE | 0 | 0 | 0 | 0 | 0 | 1 |
| CRAM WRITE | 0 | 0 | 0 | 0 | 1 | 1 |
| VSRAM WRITE | 0 | 0 | 0 | 1 | 0 | 1 |
| VRAM READ | 0 | 0 | 0 | 0 | 0 | 0 |
| CRAM READ | 0 | 0 | 1 | 0 | 0 | 0 |
| VSRAM READ | 0 | 0 | 0 | 1 | 0 | 0 |

Note: Always perform an address set with a word or a longword.

#### $C00008 (HV Counter)

**When LSM0=0 (non-interlace)**

$C00008 (D15 - D8):

| D15 | D14 | D13 | D12 | D11 | D10 | D9 | D8 |
|---|---|---|---|---|---|---|---|
| VC7 | VC6 | VC5 | VC4 | VC3 | VC2 | VC1 | VC0 |

$C00008 (D7 - D0):

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| HC8 | HC7 | HC6 | HC5 | HC4 | HC3 | HC2 | HC1 |

**When LSM0=1 (interlace)**

$C00008 (D15 - D8):

| D15 | D14 | D13 | D12 | D11 | D10 | D9 | D8 |
|---|---|---|---|---|---|---|---|
| VC7 | VC6 | VC5 | VC4 | VC3 | VC2 | VC1 | VC8 |

$C00008 (D7 - D0):

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| HC8 | HC7 | HC6 | HC5 | HC4 | HC3 | HC2 | HC1 |

- HC8 - HC1: H counter
- VC8 - VC0: V counter

<!-- page 20 -->
<!-- printed page 14 -->

### Section 5: VDP Registers

There are 25 VDP registers in total: registers #0 - #23 (write only) and the
status register (read only). The register settings differ between Graphic IV mode
and Graphic V mode. Graphic V mode is shown here. For Graphic IV mode, refer to
the MARK III item.
The registers are read into the display circuit of the VDP when horizontal
blanking ends, so a wide variety of effects is possible by setting the registers
again any number of times during one screen.

[TN: in this section the bit layouts are printed with only "MSB" above the leftmost bit and "LSB" above the rightmost bit, without bit numbers.]

#### Mode Set Register No. 1 (REG.#0)

Register #0:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| 0 | 0 | 0 | IE1 | 0 | 1 | M3 | 0 |

| Bit | Value | Meaning |
|---|---|---|
| IE1 | 1 | H blank interrupt enabled (68000 LEVEL4) |
| IE1 | 0 | H blank interrupt disabled (refer to REG#10) |
| M3 | 1 | Holds the value the H, V counters had when the HL pin went from high to low. |
| M3 | 0 | The value of the H, V counters at that point in time can be read. |

#### Mode Set Register No. 2 (REG.#1)

Register #1:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| 0 | DISP | IE0 | M1 | M2 | 1 | 0 | 0 |

| Bit | Value | Meaning |
|---|---|---|
| DISP | 1 | Shown on the display |
| DISP | 0 | Not shown on the display |
| IE0 | 1 | V blank interrupt enabled (68000 LEVEL6) |
| IE0 | 0 | V blank interrupt disabled |
| M1 | 1 | DMA can be used |
| M1 | 0 | DMA cannot be used |
| M2 | 1 | Vertical 30 cell display in PAL |
| M2 | 0 | Vertical 28 cell display in PAL (always 0 for NTSC) |

#### Scroll A Pattern Name Table Base Address (REG.#2)

Register #2:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| 0 | 0 | SA15 | SA14 | SA13 | 0 | 0 | 0 |

VRAM ADDR %XXX0_0000_0000_0000

#### Window Pattern Name Table Base Address (REG.#3)

Register #3:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| 0 | 0 | WD15 | WD14 | WD13 | WD12 | WD11 | 0 |

In horizontal 40 cell mode, WD11 is 0.

VRAM ADDR %XXXX_X000_0000_0000 (horizontal 32 cell mode)

VRAM ADDR %XXXX_0000_0000_0000 (horizontal 40 cell mode)

<!-- page 21 -->
<!-- printed page 15 -->

#### Scroll B Pattern Name Table Base Address (REG.#4)

Register #4:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| 0 | 0 | 0 | 0 | 0 | SB15 | SB14 | SB13 |

VRAM ADDR %XXX0_0000_0000_0000

#### Sprite Attribute Table Base Address (REG.#5,6)

Register #5:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| 0 | AT15 | AT14 | AT13 | AT12 | AT11 | AT10 | AT9 |

In horizontal 40 cell mode, AT9 is 0.

VRAM ADDR %XXXX_XXX0_0000_0000 (32 cells)

VRAM ADDR %XXXX_XX00_0000_0000 (40 cells)

Register #6:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

#### Background Color (REG.#7,8,9)

Register #7:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| 0 | 0 | CPT1 | CPT0 | COL3 | COL2 | COL1 | COL0 |

- CPT1, 0: Color palette
- COL3 - 0: Color code

Register #8:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

Register #9:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

#### H Blank Interrupt Register (REG.#10)

Register #10:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| HIT7 | HIT6 | HIT5 | HIT4 | HIT3 | HIT2 | HIT1 | HIT0 |

Generates the H blank interrupt at intervals of the specified number of lines.
The interrupt is enabled with IE1=1.

[TN: the Japanese "hon-suu oki ni" can mean either "every N lines" or "with N lines skipped between".]

<!-- page 22 -->
<!-- printed page 16 -->

#### Mode Set Register No. 3 (REG.#11)

Register #11:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| 0 | 0 | 0 | 0 | IE2 | VSCR | HSCR | LSCR |

| Bit | Value | Meaning |
|---|---|---|
| IE2 | 1 | External interrupt enabled (68000 LEVEL2) |
| IE2 | 0 | External interrupt disabled |

Note: For the external interrupt, refer to Interrupts and System I/O.

VSCR: V scroll mode

| VSCR | Function |
|---|---|
| 0 | Whole-screen scroll |
| 1 | Scroll in units of 2 cells |

HSCR, LSCR: H scroll mode

| HSCR | LSCR | Function |
|---|---|---|
| 0 | 0 | Whole-screen scroll |
| 0 | 1 | Setting prohibited |
| 1 | 0 | Scroll in units of 1 cell |
| 1 | 1 | Scroll in units of 1 line |

Note: Common to the scroll A plane and the B plane.

#### Mode Set Register No. 4 (REG.#12)

Register #12:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| RS0 | 0 | 0 | 0 | S/TE | LSM1 | LSM0 | RS1 |

| Bit | Value | Meaning |
|---|---|---|
| RS0 | 0 | The screen mode is horizontal 32 cell mode |
| RS0 | 1 | Horizontal 40 cell mode |
| RS1 | 0 | The screen mode is horizontal 32 cell mode |
| RS1 | 1 | Horizontal 40 cell mode |
| S/TE | 1 | SHADOW, HILIGHT enabled |
| S/TE | 0 | |

Note: RS0 and RS1 must both be set to the same value.

- For 32 cells: 0000_XXX0
- For 40 cells: 1000_XXX1

LSM1, LSM0: Interlace mode

| LSM1 | LSM0 | Function |
|---|---|---|
| 0 | 0 | Non-interlace |
| 0 | 1 | Interlace |
| 1 | 0 | Setting prohibited |
| 1 | 1 | Interlace (double density) |

#### H Scroll Data Table Base Address (REG.#13,14)

Register #13:

| MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|
| 0 | 0 | HS15 | HS14 | HS13 | HS12 | HS11 | HS10 |

VRAM ADDR %XXXX_XX00_0000_0000

<!-- page 23 -->
<!-- printed page 17 -->

| | MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|---|
| Register #14 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

### Increment Data (REG.#15)

| | MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|---|
| Register #15 | INC7 | INC6 | INC5 | INC4 | INC3 | INC2 | INC1 | INC0 |

INC7-0: Post-increment amount. The increment value is $0-$FF.
After the address is set, it is added to the address at every data access.

### Scroll Size (REG.#16)

| | MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|---|
| Register #16 | 0 | 0 | VSZ1 | VSZ0 | 0 | 0 | HSZ1 | HSZ0 |

VSZ1, 0: V size

| VSZ1 | VSZ0 | Function |
|---|---|---|
| 0 | 0 | Vertical 32 cells |
| 0 | 1 | Vertical 64 cells |
| 1 | 0 | Setting prohibited |
| 1 | 1 | Vertical 128 cells |

HSZ1, 0: H size

| HSZ1 | HSZ0 | Function |
|---|---|---|
| 0 | 0 | Horizontal 32 cells |
| 0 | 1 | Horizontal 64 cells |
| 1 | 0 | Setting prohibited |
| 1 | 1 | Horizontal 128 cells |

Note: Common to scroll planes A and B.

### Window H Position (REG.#17)

| | MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|---|
| Register #17 | RIGT | 0 | 0 | WHP5 | WHP4 | WHP3 | WHP2 | WHP1 |

RIGT:

- 0: The window is on the left side of the reference point of the screen
- 1: The window is on the right side of the reference point of the screen

WHP5-1:

- At 0, the left edge of the screen is the reference point
- For each +1, the reference point is the position +2 cells further to the right

### Window V Position (REG.#18)

| | MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|---|
| Register #18 | DOWN | 0 | 0 | WVP4 | WVP3 | WVP2 | WVP1 | WVP0 |

DOWN:

- 0: The window is on the upper side of the reference point of the screen
- 1: The window is on the lower side of the reference point of the screen

WVP4-0:

- At 0, the very top of the screen is the reference point
- For each +1, the reference point is the position +1 cell further down

<!-- page 24 -->
<!-- printed page 18 -->

### DMA Length Counter, Low (REG.#19)

| | MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|---|
| Register #19 | LG7 | LG6 | LG5 | LG4 | LG3 | LG2 | LG1 | LG0 |

### DMA Length Counter, High (REG.#20)

| | MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|---|
| Register #20 | LG15 | LG14 | LG13 | LG12 | LG11 | LG10 | LG9 | LG8 |

LG15-0: DMA transfer length counter

### DMA Source Address, Low (REG.#21)

| | MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|---|
| Register #21 | SA8 | SA7 | SA6 | SA5 | SA4 | SA3 | SA2 | SA1 |

### DMA Source Address, Middle (REG.#22)

| | MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|---|
| Register #22 | SA16 | SA15 | SA14 | SA13 | SA12 | SA11 | SA10 | SA9 |

### DMA Source Address, High (REG.#23)

| | MSB | | | | | | | LSB |
|---|---|---|---|---|---|---|---|---|
| Register #23 | DMD1 | DMD0 | SA22 | SA21 | SA20 | SA19 | SA18 | SA17 |

SA22-1: DMA source address

DMD1, 0: DMA mode

| DMD1 | DMD0 | Function |
|---|---|---|
| 0 | SA23 | MEMORY TO VRAM |
| 1 | 0 | VRAM FILL |
| 1 | 1 | VRAM COPY |

<!-- page 25 -->
<!-- printed page 19 -->

## Section 6 Accessing the RAM on the VDP Side

### RAM Address Set

To access VRAM, CRAM or VSRAM, set the address in $C00004 or $C00006 in the order 1st, 2nd, and then access the data.
The address is set in words or a long word. When it is done in a long word, it is written in the order D31-D16 as the 1st and D15-D0 as the 2nd.

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| 1st $C00004 | CD1 | CD0 | A13 | A12 | A11 | A10 | A9 | A8 | (D15-D8) |
| 1st $C00004 | A7 | A6 | A5 | A4 | A3 | A2 | A1 | A0 | (D7-D0) |
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 2nd $C00004 | CD5 | CD4 | CD3 | CD2 | 0 | 0 | A15 | A14 | (D7-D0) |

[TN: In this and the following port layouts, the column heading "Bits" is not printed, and the port label is printed only once for each pair of rows.]

- CD5-CD0: Identification code
- A15-A0: Destination RAM address

| Access mode | CD5 | CD4 | CD3 | CD2 | CD1 | CD0 |
|---|---|---|---|---|---|---|
| VRAM WRITE | 0 | 0 | 0 | 0 | 0 | 1 |
| CRAM WRITE | 0 | 0 | 0 | 0 | 1 | 1 |
| VSRAM WRITE | 0 | 0 | 0 | 1 | 0 | 1 |
| VRAM READ | 0 | 0 | 0 | 0 | 0 | 0 |
| CRAM READ | 0 | 0 | 1 | 0 | 0 | 0 |
| VSRAM READ | 0 | 0 | 0 | 1 | 0 | 0 |

<!-- page 26 -->
<!-- printed page 20 -->

### VRAM Access

VRAM has an area of 64K bytes, 00000H-0FFFFH.
The address set for accessing VRAM in write mode is as follows.

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| 1st $C00004 | 0 | 1 | A13 | A12 | A11 | A10 | A9 | A8 | (D15-D8) |
| 1st $C00004 | A7 | A6 | A5 | A4 | A3 | A2 | A1 | A0 | (D7-D0) |
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | A15 | A14 | (D7-D0) |

- A15-A0: VRAM address

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| Data $C00000 | D15 | D14 | D13 | D12 | D11 | D10 | D9 | D8 | (D15-D8) |
| Data $C00000 | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 | (D7-D0) |

- D15-D0: VRAM data

When the data is set in a word, D15 through D0 are set.
A long word becomes two word accesses: D31-D16 is the access of the 1st word and D15-D0 the access of the 2nd word.

The VRAM address is post-incremented by the value of register #15 at every access, regardless of the data size.
A0 of the VRAM address is used when the address increment is calculated, and is ignored when the address is decoded.

The VRAM address and the data are related as follows.
The VRAM address is decoded with A15-A1, and A0 indicates how the data is written.
Because write data cannot straddle a word boundary, the upper and lower bytes are written swapped when A0=1.

*Caution* Byte access is not possible.

[Figure: memory maps showing which data bits go to the even and odd addresses, for A0=0 and A0=1. In each map the columns are word access and long word access; each box holds one even/odd address pair. The second pair is empty for word access.]

A0=0

| Address | Word | Long word |
|---|---|---|
| Even | D15-D8 | D31-D24 |
| Odd | D7-D0 | D23-D16 |
| Even | | D15-D8 |
| Odd | | D7-D0 |

A0=1

| Address | Word | Long word |
|---|---|---|
| Even | D7-D0 | D23-D16 |
| Odd | D15-D8 | D31-D24 |
| Even | | D7-D0 |
| Odd | | D15-D8 |

<!-- page 27 -->
<!-- printed page 21 -->

(Example)

[Figure: two memory maps, each with a word access column and a long word access column. Each box holds one pair of addresses and is labelled with 1st, 2nd, ... The figure prints only the headings "Word" and "Long word"; the column headings "access" and "data" are not printed. TN: 1st, 2nd, ... is taken to be the number of the access that wrote the box.]

#### Start address: 0, register #15=2

| Address | Word: access | Word: data | Long word: access | Long word: data |
|---|---|---|---|---|
| 0 | 1st | D15-D8 | 1st | D31-D24 |
| 1 | 1st | D7-D0 | 1st | D23-D16 |
| 2 | 2nd | D15-D8 | 1st | D15-D8 |
| 3 | 2nd | D7-D0 | 1st | D7-D0 |
| 4 | 3rd | D15-D8 | 2nd | D31-D24 |
| 5 | 3rd | D7-D0 | 2nd | D23-D16 |
| 6 | 4th | D15-D8 | 2nd | D15-D8 |
| 7 | 4th | D7-D0 | 2nd | D7-D0 |
| 8 | 5th | D15-D8 | 3rd | D31-D24 |
| 9 | 5th | D7-D0 | 3rd | D23-D16 |

#### Start address: 0, register #15=1

| Address | Word: access | Word: data | Long word: access | Long word: data |
|---|---|---|---|---|
| 0 | 2nd | D7-D0 | 1st | D7-D0 |
| 1 | 2nd | D15-D8 | 1st | D15-D8 |
| 2 | 4th | D7-D0 | 2nd | D7-D0 |
| 3 | 4th | D15-D8 | 2nd | D15-D8 |
| 4 | 6th | D7-D0 | 3rd | D7-D0 |
| 5 | 6th | D15-D8 | 3rd | D15-D8 |
| 6 | 8th | D7-D0 | 4th | D7-D0 |
| 7 | 8th | D15-D8 | 4th | D15-D8 |
| 8 | 10th | D7-D0 | 5th | D7-D0 |
| 9 | 10th | D15-D8 | 5th | D15-D8 |

<!-- page 28 -->
<!-- printed page 22 -->

[Figure: two more memory maps in the same form as on the previous page.]

#### Start address: 1, register #15=2

| Address | Word: access | Word: data | Long word: access | Long word: data |
|---|---|---|---|---|
| 0 | 1st | D7-D0 | 1st | D23-D16 |
| 1 | 1st | D15-D8 | 1st | D31-D24 |
| 2 | 2nd | D7-D0 | 1st | D23-D16 |
| 3 | 2nd | D15-D8 | 1st | D31-D24 |
| 4 | 3rd | D7-D0 | 2nd | D23-D16 |
| 5 | 3rd | D15-D8 | 2nd | D31-D24 |
| 6 | 4th | D7-D0 | 2nd | D23-D16 |
| 7 | 4th | D15-D8 | 2nd | D31-D24 |
| 8 | 5th | D7-D0 | 3rd | D23-D16 |
| 9 | 5th | D15-D8 | 3rd | D31-D24 |

[TN: The long word data at addresses 2-3 and 6-7 is transcribed as printed. It looks like a misprint: by the A0=1 figure on PDF page 26, the second word of a long word would be D7-D0 at the even address and D15-D8 at the odd address.]

#### Start address: 1, register #15=1

| Address | Word: access | Word: data | Long word: access | Long word: data |
|---|---|---|---|---|
| 0 | 1st | D7-D0 | 1st | D23-D16 |
| 1 | 1st | D15-D8 | 1st | D31-D24 |
| 2 | 3rd | D7-D0 | 2nd | D23-D16 |
| 3 | 3rd | D15-D8 | 2nd | D31-D24 |
| 4 | 5th | D7-D0 | 3rd | D23-D16 |
| 5 | 5th | D15-D8 | 3rd | D31-D24 |
| 6 | 7th | D7-D0 | 4th | D23-D16 |
| 7 | 7th | D15-D8 | 4th | D31-D24 |
| 8 | 9th | D7-D0 | 5th | D23-D16 |
| 9 | 9th | D15-D8 | 5th | D31-D24 |

<!-- page 29 -->
<!-- printed page 23 -->

The address set for accessing VRAM in read mode is as follows.

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| 1st $C00004 | 0 | 0 | A13 | A12 | A11 | A10 | A9 | A8 | (D15-D8) |
| 1st $C00004 | A7 | A6 | A5 | A4 | A3 | A2 | A1 | A0 | (D7-D0) |
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | A15 | A14 | (D7-D0) |

- A15-A0: VRAM address

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| Data $C00000 | D15 | D14 | D13 | D12 | D11 | D10 | D9 | D8 | (D15-D8) |
| Data $C00000 | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 | (D7-D0) |

- D15-D0: VRAM data

Read data is always read out in words. In this case, unlike a write, the data is not swapped by A0.
The VRAM address is post-incremented by the value of register #15 at every access, regardless of the data size.

A0 of the VRAM address is used when the address increment is calculated, and is ignored when the address is decoded.

<!-- page 30 -->
<!-- printed page 24 -->

### CRAM Access

CRAM has an area of 128 bytes, 000H-07FH.
The address set for accessing CRAM in write mode is as follows.

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| 1st $C00004 | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 1st $C00004 | 0 | A6 | A5 | A4 | A3 | A2 | A1 | A0 | (D7-D0) |
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D7-D0) |

- A6-A0: CRAM address

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| Data $C00000 | 0 | 0 | 0 | 0 | B2 | B1 | B0 | 0 | (D15-D8) |
| Data $C00000 | G2 | G1 | G0 | 0 | R2 | R1 | R0 | 0 | (D7-D0) |

When the data is set in a word, D15 through D0 are set.
A long word becomes two word accesses: D31-D16 is the access of the 1st word and D15-D0 the access of the 2nd word.

The CRAM address is post-incremented by the value of register #15 at every access, regardless of the data size.

A0 of the CRAM address is used when the address increment is calculated, and is ignored when the address is decoded.

The address set for accessing CRAM in read mode is as follows.

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| 1st $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 1st $C00004 | 0 | A6 | A5 | A4 | A3 | A2 | A1 | A0 | (D7-D0) |
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 2nd $C00004 | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | (D7-D0) |

- A6-A0: CRAM address

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| Data $C00000 | * | * | * | * | B2 | B1 | B0 | * | (D15-D8) |
| Data $C00000 | G2 | G1 | G0 | * | R2 | R1 | R0 | * | (D7-D0) |

\* Undefined

The CRAM address is post-incremented by the value of register #15 at every access, regardless of the data size.
A0 of the CRAM address is used when the address increment is calculated, and is ignored when the address is decoded.

[TN: The word "increment" in the last sentence is printed with a stray kanji in the middle, a typesetting error that does not change the meaning.]

<!-- page 31 -->
<!-- printed page 25 -->

### VSRAM Access

VSRAM has an area of 80 bytes, 000H-04FH.
The address set for accessing VSRAM in write mode is as follows.

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| 1st $C00004 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 1st $C00004 | 0 | A6 | A5 | A4 | A3 | A2 | A1 | A0 | (D7-D0) |
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 2nd $C00004 | 0 | 0 | 0 | 1 | 0 | 0 | 0 | 0 | (D7-D0) |

- A6-A0: VSRAM address

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| Data $C00000 | | | | | | VS10 | VS9 | VS8 | (D15-D8) |
| Data $C00000 | VS7 | VS6 | VS5 | VS4 | VS3 | VS2 | VS1 | VS0 | (D7-D0) |

- VS10-VS0: V scroll amount

When the data is set in a word, D15 through D0 are set.
A long word becomes two word accesses: D31-D16 is the access of the 1st word and D15-D0 the access of the 2nd word.

The VSRAM address is post-incremented by the value of register #15 at every access, regardless of the data size.
A0 of the VSRAM address is used when the address increment is calculated, and is ignored when the address is decoded.

The address set for accessing VSRAM in read mode is as follows.

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| 1st $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 1st $C00004 | 0 | A6 | A5 | A4 | A3 | A2 | A1 | A0 | (D7-D0) |
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 2nd $C00004 | 0 | 0 | 0 | 1 | 0 | 0 | 0 | 0 | (D7-D0) |

- A6-A0: VSRAM address

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| Data $C00000 | | | | | | VS10 | VS9 | VS8 | (D15-D8) |
| Data $C00000 | VS7 | VS6 | VS5 | VS4 | VS3 | VS2 | VS1 | VS0 | (D7-D0) |

- VS10-VS0: V scroll amount

The VSRAM address is post-incremented by the value of register #15 at every access, regardless of the data size.
A0 of the VSRAM address is used when the address increment is calculated, and is ignored when the address is decoded.

<!-- page 32 -->
<!-- printed page 26 -->

### Access Timing

VRAM, CRAM and VSRAM are accessed by the CPU and the VDP by time division.
During the display period of the display, the VDP accesses each RAM to fetch the display data, so the number of accesses the CPU can make becomes small. During the vertical blanking period and while the display is OFF (see register #1), accesses from the VDP decrease, so that share of the VDP accesses is given to accesses from the CPU.

The number of accesses from the CPU to each RAM, per raster, is as follows.
Because of the structure of the VDP, the unit here is a byte for VRAM, and a word for CRAM and VSRAM.
For the number of rasters in the display period and the vertical blanking period in one screen, see the item on screen modes.

[Figure: two timing charts, one for the display period and one for the vertical blanking period. In both, a signal line is low during the horizontal blanking period and high during the horizontal display period. One raster is marked with arrows from a point a little past the middle of one horizontal blanking period to about the same point in the next one (both at roughly 60-65% of the drawn width of the blanking period, measured on the scan; no position is printed). The number of accesses per raster is written below the arrows.]

```
Display period
-----+                   +-----------------------------+                   +-----
     | Horizontal        |  Horizontal display period  | Horizontal        |
     | blanking period   |                             | blanking period   |
     +-------------------+                             +-------------------+
----------------> <------------------ 1 raster --------------------> <-----------
                          Horizontal 32 cells   16 times
                          Horizontal 40 cells   18 times

Vertical blanking period
-----+                   +-----------------------------+                   +-----
     | Horizontal        |  Horizontal display period  | Horizontal        |
     | blanking period   |                             | blanking period   |
     +-------------------+                             +-------------------+
----------------> <------------------ 1 raster --------------------> <-----------
                          Horizontal 32 cells  167 times
                          Horizontal 40 cells  205 times
```

[TN: The next table is not printed; it restates the numbers of the figure.]

| Period | Display mode | Accesses per raster |
|---|---|---|
| Display period | Horizontal 32 cells | 16 times |
| Display period | Horizontal 40 cells | 18 times |
| Vertical blanking period | Horizontal 32 cells | 167 times |
| Vertical blanking period | Horizontal 40 cells | 205 times |

For example, in the horizontal 32 cell mode, if the capability of the CPU is not considered, 16 bytes (8 words) can be accessed in VRAM per raster during the display period, and 16 words can be accessed in CRAM and VSRAM. During the vertical blanking period, 167 bytes (83.5 words) can be accessed in VRAM per raster, and 167 words in CRAM and VSRAM.

When accesses from the VDP and the CPU overlap, such as during the display period, the CPU is made to wait until the VDP access ends. The wait time is at its maximum during the display period.

| Display mode | Maximum wait time |
|---|---|
| Horizontal 32 cells | Approx. 5.96 us |
| Horizontal 40 cells | Approx. 4.77 us |

However, there is a WRITE FIFO of 4 words for write accesses from the CPU to each RAM, so a write access is not made to wait unless the FIFO is FULL.

<!-- page 33 -->
<!-- printed page 27 -->

### HV Counter

The value of the HV counter can be latched, using the input of the HL pin as the trigger signal. The mode of this differs according to M3 (register #0). The HL pin is also used for the external interrupt, so an interrupt can be generated when the trigger occurs.

| M3 | Counter latch mode |
|---|---|
| 0 | The counter is not latched by the trigger input |
| 1 | The counter is latched by the trigger input |

M3: register #0

The HV counter can be READ at any time, without considering the delay time of the VDP. The values during the active screen differ according to the display mode, and are as follows.
Also, when "M3=0", although it is very rare, a READ by the CPU may give an extremely strange value at the point where the counter changes. (Therefore, please do something such as performing the READ 2 or 3 times.)

#### Non-interlace

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| $C00008 | VC7 | VC6 | VC5 | VC4 | VC3 | VC2 | VC1 | VC0 | (D15-D8) |
| $C00008 | HC8 | HC7 | HC6 | HC5 | HC4 | HC3 | HC2 | HC1 | (D7-D0) |

#### Interlace

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| $C00008 | VC7 | VC6 | VC5 | VC4 | VC3 | VC2 | VC1 | VC8 | (D15-D8) |
| $C00008 | HC8 | HC7 | HC6 | HC5 | HC4 | HC3 | HC2 | HC1 | (D7-D0) |

V counter: VC7-VC0

| Display mode | Counter value |
|---|---|
| Vertical 28 cells | 0-DFH |
| Vertical 30 cells | 0-EFH |

In interlace, VC0 cannot be determined.
VC8 distinguishes the even and odd fields.

H counter: HC8-HC1

| Display mode | Counter value |
|---|---|
| Horizontal 32 cells | 0-7FH |
| Horizontal 40 cells | 0-9FH |

There is no HC0, so the smallest unit that can be determined is 2 dots.

Note) During blanking (the period outside the active screen), the HV counter has values that are the same as values during the active screen. So determine whether it is in the active period or in the blanking period with the H-BLANK and V-BLANK flags of the status register.

<!-- page 34 -->
<!-- printed page 28 -->

## Section 7 DMA Transfer

In place of the CPU, the VDP performs transfers directly from the memory on the CPU side to VRAM, CRAM and VSRAM. The transfer amount differs between transfers to CRAM and VSRAM and transfers to VRAM, because of the conversion of the bus size. The CPU stops operating during a transfer from memory, but the Z-80 is not affected as long as it does not access the 68000 memory space.
The VDP side can also perform a COPY and a FILL of VRAM, independently of the operation of the CPU.
DMA has the 3 modes below, which are specified with DMD1 and DMD0.

| DMD1 | DMD0 | Transfer mode | SIZE |
|---|---|---|---|
| 0 | SA23 | A. MEMORY TO V-RAM | WORD to BYTE(H)&(L) |
| 1 | 0 | B. VRAM FILL | BYTE to BYTE |
| 1 | 1 | C. VRAM COPY | BYTE to BYTE |

DMD1, DMD0: REG#23
Note: DMD0=SA23

On the Mega Drive, the source area for MEMORY TO VRAM is $000000-$3FFFFF (ROM area) and $FF0000-$FFFFFF (work RAM) of the CPU.
Also, because of problems with the peripheral circuits, satisfy the following conditions when performing MEMORY TO VRAM (everything other than FILL VRAM and VRAM COPY).

- Issue a bus request to the Z-80.
- An access to work RAM must come immediately before the data is set in the VDP. Or keep the program resident in RAM. (In terms of the access cycles of the CPU, however, not the instruction execution cycles)
- The last setting must always be done in words
- After the DMA ends, rewrite the first 1 WORD. (The first 1 WORD is sometimes corrupted)

For example, the conditions can be satisfied by placing the program that sets up the DMA transfer in work RAM, and making the last setting as follows.

```
MOVE.W   #address 2nd, $C00004
```

Sample:

```
      LEA     VDP_CMD,AN       ; VDP_CMD=$C00000
       ; Set the source address in the VDP registers
       ; Set the data length in the VDP registers
      MOVE.L  XX,RAM0          ; XX is the destination address
                               ; RAM0 is work RAM
      MOVE.W  RAM0,(AN)
      MOVE.W  RAM-+2,(AN)      ; Pay attention to the order of the 1ST word and 2ND word
      RTS                      ; Always set the destination address in words
                                 A long word is not allowed.
```

[TN: "VDP_CMD=$C00000" is transcribed as printed. It looks like a misprint, since the line above the sample writes the address to $C00004. "RAM-+2" is also as printed, and is probably meant to be "RAM0+2".]

### MEMORY TO VRAM

Transfers word DATA from the MEMORY area on the CPU side to VRAM, CRAM and VSRAM.
The VDP operates as the bus master with respect to the 68000, so the 68000 stops operating until the transfer ends.
The areas that can be used as the transfer source are $000000-$3FFFFF (ROM area) and $FF0000-$FFFFFF (work RAM). Please avoid using any other area.
The transfer destination is set with CD2-CD0.

<!-- page 35 -->
<!-- printed page 29 -->

| CD2 | CD1 | CD0 | Transfer destination |
|---|---|---|---|
| 0 | 0 | 1 | VRAM |
| 0 | 1 | 1 | CRAM |
| 1 | 0 | 1 | VSRAM |

The DMA is set up as follows. [TN: The star before some steps is printed without an explanation.]

- (Note) Issue a bus request to the Z-80
- (A) M1 (register #1)=1 : DMA ENABLE
- (B) Set the post-increment amount in #15 (normally 2)
- (C) Set (number of transfer words) in registers #19, #20
- (D) Set the source address and the DMA mode in registers #21, #22, #23
- (E) Set the destination address and the transfer destination
- (F) [star] The VDP requests the CPU bus
- (G) [star] DMA transfer
- (H) [star] The VDP releases the CPU bus
- (I) After confirming the end of the DMA: M1=0 : DMA DISENABLE
- (Note) Cancel the Z-80 bus request, and rewrite the first 1 WORD.

The DMA starts at the point when (E) is finished.
Set M1=1 only while a DMA transfer is being performed. Operation is not guaranteed if M1=1 at any other time.
In a DMA transfer, the source address is post-incremented by +2, and the destination is post-incremented by the amount set in register #15.

The registers are as follows. Note that register #1 also has other setting bits.

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #15 | INC7 | INC6 | INC5 | INC4 | INC3 | INC2 | INC1 | INC0 |

- INC7-INC0: Post-increment amount

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #1 | 0 | DISP | IE0 | M1 | M2 | 1 | 0 | 0 |
| #19 | LG7 | LG6 | LG5 | LG4 | LG3 | LG2 | LG1 | LG0 |
| #20 | LG15 | LG14 | LG13 | LG12 | LG11 | LG10 | LG9 | LG8 |
| #21 | SA8 | SA7 | SA6 | SA5 | SA4 | SA3 | SA2 | SA1 |
| #22 | SA16 | SA15 | SA14 | SA13 | SA12 | SA11 | SA10 | SA9 |
| #23 | 0 | SA23 | SA22 | SA21 | SA20 | SA19 | SA18 | SA17 |

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| 1st $C00004 | CD1 | CD0 | DA13 | DA12 | DA11 | DA10 | DA9 | DA8 | (D15-D8) |
| 1st $C00004 | DA7 | DA6 | DA5 | DA4 | DA3 | DA2 | DA1 | DA0 | (D7-D0) |

<!-- page 36 -->
<!-- printed page 30 -->

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 2nd $C00004 | 1 | 0 | 0 | CD2 | 0 | 0 | DA15 | DA14 | (D7-D0) |

- LG15-LG0: Number of transfer words
- SA23-SA1: Source address (68000 side)
- DA15-DA0: Destination address (VDP side)
- CD2-CD0: Transfer destination RAM

### VRAM FILL

Fills VRAM with the FILL data, starting at the destination address, for (number of FILL bytes).
VRAM FILL is valid only for VRAM.

The DMA is set up as follows.

- (A) M1 (register #1)=1 : DMA ENABLE
- (B) Set the post-increment amount in #15 (normally 1)
- (C) Set (number of FILL bytes) in registers #19, #20
- (D) Set the DMA mode in #23
- (E) Set the destination address and the FILL data
- (F) [star] DMA transfer
- (G) After confirming the end of the DMA: M1=0 : DMA DISENABLE

The DMA starts at the point when (E) is finished.
Set M1=1 only while a DMA transfer is being performed. Operation is not guaranteed if M1=1 at any other time.
In a DMA transfer, the destination is post-incremented by the amount set in register #15.
The VDP does not request the CPU to release the bus during the DMA transfer, but the CPU cannot make any access to the VDP other than to the PSG, the HV counter and status reads.
The end of the DMA transfer is determined by looking at the DMA bit of the status register.

The registers are as follows. Note that register #1 also has other setting bits.

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #15 | INC7 | INC6 | INC5 | INC4 | INC3 | INC2 | INC1 | INC0 |

- INC7-INC0: Post-increment amount

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Status (upper row) | * | * | * | * | * | * | EMPT | FULL |
| Status (lower row) | F | SOVR | C | ODD | VB | HB | DMA | PAL |

[TN: The label is printed once, as "Status"; "upper row" and "lower row" are not printed.]

- DMA: DMA BUSY when 1
- \*: Undefined

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #1 | 0 | DISP | IE0 | M1 | M2 | 1 | 0 | 0 |
| #19 | LG7 | LG6 | LG5 | LG4 | LG3 | LG2 | LG1 | LG0 |
| #20 | LG15 | LG14 | LG13 | LG12 | LG11 | LG10 | LG9 | LG8 |
| #23 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

<!-- page 37 -->
<!-- printed page 31 -->

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| 1st $C00004 | 0 | 1 | DA13 | DA12 | DA11 | DA10 | DA9 | DA8 | (D15-D8) |
| 1st $C00004 | DA7 | DA6 | DA5 | DA4 | DA3 | DA2 | DA1 | DA0 | (D7-D0) |
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 2nd $C00004 | 1 | 0 | 0 | 0 | 0 | 0 | DA15 | DA14 | (D7-D0) |
| $C00000 | FD15 | FD14 | FD13 | FD12 | FD11 | FD10 | FD9 | FD8 | (D15-D8) |
| $C00000 | FD7 | FD6 | FD5 | FD4 | FD3 | FD2 | FD1 | FD0 | (D7-D0) |

- LG15-LG0: Number of FILL bytes
- DA15-DA0: Destination address
- FD15-FD0: FILL data

When the 1st and 2nd are set in a long word, the 1st is D31-D16 and the 2nd is D15-D0.

<!-- page 38 -->
<!-- printed page 32 -->

#### Usage examples

**1. When the FILL data is specified in a word and register #15=1**

a. When the V-RAM address is even

- (A) First, the LOW side of the FILL data is written to the specified VRAM address,
- (B) next, the HIGH side of the FILL data is written to the specified VRAM address + 1
- (C) After that, the value of register #15 is added to the VRAM address each time, and the value of the HIGH side of the FILL data is written to the VRAM address.

b. When the V-RAM address is odd

- (D) First, the HIGH side of the FILL data is written to the specified VRAM address - 1,
- (E) next, the LOW side of the FILL data is written to the specified VRAM address
- (F) After that, the value of register #15 is added to the VRAM address each time, and the value of the HIGH side of the FILL data is written to the VRAM address

[Figure: two memory maps, one byte per box, showing which of the steps (A)-(F) writes each address. The column headings are not printed; "Even" and "Odd" are printed beside the first two boxes only.]

When the VRAM address is even

| Address | Written by | Even/odd |
|---|---|---|
| ADD | (A) | Even |
| ADD+1 | (B) (C) | Odd |
| ADD+2 | (C) | |
| ADD+3 | (C) | |
| ADD+4 | (C) | |
| ADD+5 | (C) | |
| ADD+6 | (C) | |
| ADD+7 | | |

When the VRAM address is odd

| Address | Written by | Even/odd |
|---|---|---|
| ADD-1 | (D) | Even |
| ADD | (E) | Odd |
| ADD+1 | (F) | |
| ADD+2 | (F) | |
| ADD+3 | (F) | |
| ADD+4 | (F) | |
| ADD+5 | (F) | |
| ADD+6 | (F) | |
| ADD+7 | | |

Note: For ADD+1, after the data of (B) is written, the data of (C) is written to ADD+1 again.

<!-- page 39 -->
<!-- printed page 33 -->

**2. When the FILL data is specified in a word and register #15=2**

a. When the V-RAM address is even

- (A) First, the LOW side of the FILL data is written to the specified VRAM address,
- (B) next, the HIGH side of the FILL data is written to the specified VRAM address + 1
- (C) After that, the value of REG#15 is added to the VRAM address each time, and the value of the HIGH side of the FILL data is written to the VRAM address

b. When the V-RAM address is odd

- (D) First, the HIGH side of the FILL data is written to the specified VRAM address - 1,
- (E) next, the LOW side of the FILL data is written to the specified VRAM address
- (F) After that, the value of REG#15 is added to the VRAM address each time, and the value of the HIGH side of the FILL data is written to the VRAM address

[Figure: two memory maps in the same form as on the previous page.]

When the VRAM address is even

| Address | Written by | Even/odd |
|---|---|---|
| ADD | (A) | Even |
| ADD+1 | (B) | Odd |
| ADD+2 | (C) | |
| ADD+3 | | |
| ADD+4 | (C) | |
| ADD+5 | | |
| ADD+6 | (C) | |
| ADD+7 | | |

When the VRAM address is odd

| Address | Written by | Even/odd |
|---|---|---|
| ADD-1 | (D) | Even |
| ADD | (E) | Odd |
| ADD+1 | | |
| ADD+2 | (F) | |
| ADD+3 | | |
| ADD+4 | (F) | |
| ADD+5 | | |
| ADD+6 | (F) | |
| ADD+7 | | |

**3. When the FILL data is specified in a byte**

a. When the V-RAM address is even

Whether it is specified with UPPER DATA or LOWER DATA, (A) = (B) = (C) = BYTE DATA.

b. When the V-RAM address is odd

Whether it is specified with UPPER DATA or LOWER DATA, (D) = (E) = (F) = BYTE DATA.

<!-- page 40 -->
<!-- printed page 34 -->

### VRAM COPY

Transfers VRAM from the source address to the destination address, for (number of COPY bytes).
VRAM COPY is valid only for VRAM.

The DMA is set up as follows.

- (A) M1 (register #1)=1 : DMA ENABLE
- (B) Set (number of COPY bytes) in registers #19, #20
- (C) Set the source address and the DMA mode in #23
- (D) Set the destination address
- (E) [star] DAM transfer
- (F) After confirming the end of the DMA: M1=0 : DMA DISENABLE

[TN: "DAM" in (E) is as printed, a misprint of "DMA". (C) names only #23 as printed; the register layouts on the next page put the source address in #21 and #22.]

The DMA starts at the point when (D) is finished.
Set M1=1 only while a DMA transfer is being performed. Operation is not guaranteed if M1=1 at any other time.
In a DMA transfer, the destination is post-incremented by the amount set in register #15.
The VDP does not request the CPU to release the bus during the DMA transfer, but the CPU cannot make any access to the VDP other than to the PSG, the HV counter and status reads.
The end of the DMA transfer is determined by looking at the DMA bit of the status register.

#### Usage example: when the number of transfer bytes = 3 in VRAM COPY

[Figure: three memory maps side by side, one byte per box, addresses increasing downward: the transfer source, the transfer destination with REG#15=1, and the transfer destination with REG#15=2.]

| Transfer source address | REG#15=1 transfer destination address | REG#15=2 transfer destination address |
|---|---|---|
| DATA1 | DATA1 | DATA1 |
| DATA2 | DATA2 | |
| DATA3 | DATA3 | DATA2 |
| DATA4 | | |
| DATA5 | | DATA3 |
| DATA6 | | |
| DATA7 | | |

Note: Caution
VRAM COPY repeats [read from VRAM], [write to VRAM] one byte at a time.
For this reason, the transfer may not be performed correctly when the transfer source area and the transfer destination area overlap.

<!-- page 41 -->
<!-- printed page 35 -->

The registers are as follows. Note that register #1 also has other setting bits.

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #15 | INC7 | INC6 | INC5 | INC4 | INC3 | INC2 | INC1 | INC0 |

- INC7-INC0: Post-increment amount

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Status (upper row) | * | * | * | * | * | * | EMPT | FULL |
| Status (lower row) | F | SOVR | C [unclear] | ODD | VB | HB | DMA | PAL |

- DMA: DMA BUSY when 1

[TN: A stamp covers the "C" cell. The same status layout on PDF page 36 is clear and prints "C" there. The label is printed once, as "Status"; "upper row" and "lower row" are not printed. "*" is not explained on this page.]

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #1 | 0 | DISP | IE0 | M1 | M2 | 1 | 0 | 0 |
| #19 | LG7 | LG6 | LG5 | LG4 | LG3 | LG2 | LG1 | LG0 |
| #20 | LG15 | LG14 | LG13 | LG12 | LG11 | LG10 | LG9 | LG8 |
| #21 | SA7 | SA6 | SA5 | SA4 | SA3 | SA2 | SA1 | SA0 |
| #22 | SA15 | SA14 | SA13 | SA12 | SA11 | SA10 | SA9 | SA8 |
| #23 | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |

| | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| 1st $C00004 | 0 | 0 | DA13 | DA12 | DA11 | DA10 | DA9 | DA8 | (D15-D8) |
| 1st $C00004 | DA7 | DA6 | DA5 | DA4 | DA3 | DA2 | DA1 | DA0 | (D7-D0) |
| 2nd $C00004 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | (D15-D8) |
| 2nd $C00004 | 1 | 1 | 0 | 0 | 0 | 0 | DA15 | DA14 | (D7-D0) |

- LG15-LG0: Number of COPY bytes
- SA15-SA0: Source address
- DA15-DA0: Destination address

When the 1st and 2nd are set in a long word, the 1st is D31-D16 and the 2nd is D15-D0.

<!-- page 42 -->
<!-- printed page 36 -->

### DMA Transfer Capacity

The transfer amount differs according to the display mode, and is as follows.

| DMA mode | Display mode | Screen scan | Number of transfer bytes per line |
|---|---|---|---|
| MEMORY TO VRAM | Horizontal 32 cells | During the active screen | 16 bytes |
| MEMORY TO VRAM | Horizontal 32 cells | During V blank | 167 bytes |
| MEMORY TO VRAM | Horizontal 40 cells | During the active screen | 18 bytes |
| MEMORY TO VRAM | Horizontal 40 cells | During V blank | 205 bytes |
| VRAM FILL | Horizontal 32 cells | During the active screen | 15 bytes |
| VRAM FILL | Horizontal 32 cells | During V blank | 166 bytes |
| VRAM FILL | Horizontal 40 cells | During the active screen | 17 bytes |
| VRAM FILL | Horizontal 40 cells | During V blank | 204 bytes |
| VRAM COPY | Horizontal 32 cells | During the active screen | 8 bytes |
| VRAM COPY | Horizontal 32 cells | During V blank | 83 bytes |
| VRAM COPY | Horizontal 40 cells | During the active screen | 9 bytes |
| VRAM COPY | Horizontal 40 cells | During V blank | 102 bytes |

In MEMORY TO VRAM, when the transfer destination is CRAM or VSRAM, read the number of bytes as the number of words.
In 1 line during V blank, a transfer to all addresses of CRAM and VSRAM is possible.

When calculating the number of transfers in one screen (1/60 second), the number of transfers differs between the NTSC system (video signal) and the PAL system, because of the difference in the number of lines during V blank (see the item on display modes).

| Display mode | Number of horizontal lines |
|---|---|
| Vertical 28 cells (NTSC) | 36 |
| Vertical 28 cells (PAL) | 87 |
| Vertical 30 cells (PAL) | 71 |

When DISP=0 in register #1, that is, when the screen is not displayed, the number of transfers is the same as the "number of transfers per line" during blanking.

<!-- page 43 -->
<!-- printed page 37 -->

### Supplement to VDP Register #23

Registers #21, #22 and #23 of the VDP are the registers that set the source address and the direction for a DMA transfer.

- Registers #21, #22 operate as a counter.
- #23 operates as the bank and the direction.

#### a)

[Figure: registers #23, #22 and #21 drawn one below the other, each shifted to the right, with a line joining the LSB end of #23 to the MSB end of #22, and the LSB end of #22 to the MSB end of #21.]

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| #23 | 0 | A23 | A22 | A21 | A20 | A19 | A18 | A17 |
| #22 | A16 | A15 | A14 | A13 | A12 | A11 | A10 | A9 |
| #21 | A8 | A7 | A6 | A5 | A4 | A3 | A2 | A1 |

Text beside the figure: The increment operates in the range A1-A16. (For MEMORY TO V-RAM)

[Figure: a box with register settings, joined by a line labelled "Result" to a box with the addresses that are transferred.]

```
+-------------------------------+          +--------------------------------+
| #19=00H \ 2000H               |          |  +- $01E000 -+                 |
| #20=20H /   (WORD)            |  Result  |  |     |     |                 |
| #21=00H \                     |----------|  |     v     |                 |
| #22=F0H   $01E000             |          |  |  $01FFFF  | -> V-RAM        |
| #23=00H /   (source address)  |          |  |  $000000  |                 |
+-------------------------------+          |  |     |     |                 |
                                           |  |     v     |                 |
                                           |  +- $001FFF -+                 |
                                           |                                |
                                           | The contents of memory in the  |
                                           | same 128K-BANK are moved to    |
                                           | V-RAM                          |
                                           +--------------------------------+
```

Example) When trying to move 2000 WORD from $01E000 of memory to V-RAM.
(The address can be specified from A1 up)

[TN: "2000 WORD" is printed without "H"; the figure gives the length as 2000H.]

Note that after the source address REG. #21, #22 reaches FFFF, A17 of #23 is not incremented.

#### b)

[Figure: registers #23, #22 and #21 drawn and joined in the same way as in a).]

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| #23 | 1 | ? | 0 | 0 | 0 | 0 | 0 | 0 |
| #22 | A15 | A14 | A13 | A12 | A11 | A10 | A9 | A8 |
| #21 | A7 | A6 | A5 | A4 | A3 | A2 | A1 | A0 |

[TN: A stamp overlaps the "A8" cell, but the print is legible when enlarged.]

Text beside the figure:

- ?=0 V-RAM FILL
- ?=1 V-RAM COPY

[Figure: a box with register settings, joined by a line labelled "Result" to a box with the addresses that are copied.]

```
+--------------------------------------+          +------------------------------+
| #19=00H \ 2000H                      |          | +- $F000 -+  The 2000H at    |
| #20=20H /   (BYTE)                   |  Result  | |    |    |  the left is     |
| #21=00H \                            |----------| |    v    |  copied to the   |
| #22=F0H   $F000                      |          | |  $FFFF  |  specified       |
| #23=80H /   (V-RAM source address)   |          | |  $0000  |  V-RAM address.  |
+--------------------------------------+          | |    |    |                  |
                                                  | |    v    |                  |
                                                  | +- $0FFF -+                  |
                                                  +------------------------------+
```

[TN: "#23=80H" is transcribed as printed. It looks like a misprint: the result describes a copy, and by the "?" bit above, 80H selects V-RAM FILL while V-RAM COPY would be C0H.]

<!-- page 44 -->
<!-- printed page 38 -->

## Section 8 Scroll Planes

There are two scroll planes, A and B, and each can be scrolled up, down, left and right individually in units of dots. For the scroll method, one of the following can be selected: in the horizontal direction, the whole plane, or split scrolling in units of 1 cell or units of 1 line; in the vertical direction, the whole plane, or split scrolling in units of 2 cells.
The size of the scroll planes can also be changed in units of 32 cells.

[Figure: a large rectangle labelled "Scroll plane" with a smaller rectangle labelled "Display screen" inside it.]

To display the scroll planes, the following registers must be set and the following VRAM areas must be secured.

#### Scroll A pattern name table base address

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #2 | 0 | 0 | SA15 | SA14 | SA13 | 0 | 0 | 0 |

#### Scroll B pattern name table base address

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #4 | 0 | 0 | 0 | 0 | 0 | SB15 | SB14 | SB13 |

#### Mode set register No. 3

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #11 | 0 | 0 | 0 | 0 | IE2 | VSCR | HSCR | LSCR |

#### Mode set register No. 4

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #12 | RS0 | 0 | 0 | 0 | S/TE | LSM1 | LSM0 | RS1 |

#### H scroll data table base address

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #13 | 0 | 0 | HS15 | HS14 | HS13 | HS12 | HS11 | HS10 |

#### Scroll size

| | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #16 | 0 | 0 | VSZ1 | VSZ0 | 0 | 0 | HSZ1 | HSZ0 |

[TN: Printed as a list; the column headings of the next table are not printed.]

| RAM | Table | Size |
|---|---|---|
| VRAM | Scroll A pattern name table | max 8K bytes |
| VRAM | Scroll B pattern name table | max 8K bytes |
| VRAM | H scroll data table | max 960 bytes |
| VSRAM | V scroll data table | max 80 bytes |

<!-- page 45 -->
<!-- printed page 39 -->

### Scroll plane size

The screen size is set with VSZ1, VSZ0, HSZ1 and HSZ0 (register #16). The sizes that can be set are the following 6 types:

- 32\*32 / 32\*64 / 32\*128
- 64\*32 / 64\*64
- 128\*32

and the setting is common to both plane A and plane B.

[TN: the setting examples on this page and the next show that the order is vertical\*horizontal; register #16=03H is titled 32\*128 and is drawn 32 cells high and 128 cells wide.]

| VSZ1 | VSZ0 | Function |
|---|---|---|
| 0 | 0 | Vertical 32 cells |
| 0 | 1 | Vertical 64 cells |
| 1 | 0 | Setting prohibited |
| 1 | 1 | Vertical 128 cells |

| HSZ1 | HSZ0 | Function |
|---|---|---|
| 0 | 0 | Horizontal 32 cells |
| 0 | 1 | Horizontal 64 cells |
| 1 | 0 | Setting prohibited |
| 1 | 1 | Horizontal 128 cells |

The pattern name table of a scroll plane is allocated in VRAM and is specified with registers #2 and #4. The correspondence between VRAM and the scroll plane changes depending on the scroll plane size. Please take care.

#### Setting examples

**Register #16=00H : 32\*32 cells**

[Figure: name table map, 32 cells wide (labeled "32 cells" along the top edge) and 32 cells high (labeled "32 cells" along the left edge). Column numbers are printed above, row numbers at the left. Only the corner cells are drawn; `~` marks the omitted range.]

| Row | 0 | 1 | ~ | 30 | 31 |
|---|---|---|---|---|---|
| 0 | 0000 | 0002 | ~ | 003c | 003e |
| 1 | 0040 | 0042 | | 007c | 007e |
| (32 cells) | | | | | |
| 30 | 0780 | 0782 | | 07bc | 07be |
| 31 | 07c0 | 07c2 | ~ | 07fc | 07fe |

**Register #16=11H : 64\*64 cells**

[Figure: name table map, 64 cells wide (labeled "64 cells" along the top edge) and 64 cells high (labeled "64 cells" along the left edge), drawn in the same way.]

| Row | 0 | 1 | ~ | 62 | 63 |
|---|---|---|---|---|---|
| 0 | 0000 | 0002 | ~ | 007c | 007e |
| 1 | 0080 | 0082 | | 00fc | 00fe |
| (64 cells) | | | | | |
| 62 | 1f00 | 1f02 | | 1f7c | 1f7e |
| 63 | 1fc0 | 1fc2 | ~ | 1ffc | 1ffe |

[TN: 1fc0 and 1fc2 are as printed. They do not fit the other values of the figure: with 80H bytes per row, row 63 starts at 1f80, and the two cells would be 1f80 and 1f82. Suspected misprint.]

<!-- page 46 -->
<!-- printed page 40 -->

**Register #16=03H : 32\*128 cells**

[Figure: name table map, 128 cells wide (labeled "128 cells" along the top edge) and 32 cells high (labeled "32 cells" along the left edge), drawn in the same way as on the previous page.]

| Row | 0 | 1 | ~ | 126 | 127 |
|---|---|---|---|---|---|
| 0 | 0000 | 0002 | ~ | 00fc | 00fe |
| 1 | 0100 | 0102 | | 01fc | 01fe |
| (32 cells) | | | | | |
| 30 | 1e00 | 1e02 | | 1efc | 1efe |
| 31 | 1f00 | 1f02 | ~ | 1ffc | 1ffe |

The numbers inside the frames are offsets from the pattern name table base address.

### Horizontal scroll

The display screen can be scrolled in dot steps as a whole, or split in units of 1 cell or in units of 1 line. This is set with HSCR and LSCR (register #11).
The setting is common to scroll plane A and plane B.

| HSCR | LSCR | Function |
|---|---|---|
| 0 | 0 | Full screen scroll |
| 0 | 1 | Setting prohibited |
| 1 | 0 | Scroll in units of 1 cell |
| 1 | 1 | Scroll in units of 1 line |

HSCR, LSCR: register #11

10 bits of the scroll amount (000H-3FFH) are valid.

Taking the display screen as the reference, the scroll direction is as follows.

[Figure: a box labeled "Display screen". Inside it:]

```
+------------ Display screen ------------+
|                                        |
|       <--  Movement direction  -->     |
|        -      Scroll amount     +      |
|                                        |
+----------------------------------------+
```

(Negative scroll amount: movement to the left. Positive scroll amount: movement to the right.)

[TN: the sentence in parentheses describes the figure in words; it is not printed.]

<!-- page 47 -->
<!-- printed page 41 -->

The area that specifies the horizontal scroll amount, the H scroll data table, is allocated in VRAM. Starting from the base address specified with register #13, the plane A scroll amount and the plane B scroll amount are set alternately.
Also, the positions where the scroll amount data is set differ between full screen, 1 cell units and 1 line units.

| Mode | Set position |
|---|---|
| Full screen | Line 0 |
| 1 cell | Every 8 lines from line 0 |
| Line | All lines |

[Figure: H scroll data table. Bit numbers 15 to 0 are printed above; each entry is one word. Bits 15-10 are an empty field, bits 9-0 hold the scroll amount. The words at the right of each entry name the modes in which the entry is used; they are printed inside the bits 9-0 field.]

[TN: the column headings "Offset" and "Modes" are not printed.]

| Offset | 15 14 13 12 11 10 | 9 8 7 6 5 4 3 2 1 0 | Modes |
|---|---|---|---|
| 00 | | Plane A scroll amount | Full screen, cell, line |
| 02 | | Plane B scroll amount | Full screen, cell, line |
| 04 | | Plane A scroll amount | Line |
| 06 | | Plane B scroll amount | Line |
| 08 | | Plane A scroll amount | Line |
| 0A | | Plane B scroll amount | Line |
| (gap in figure) | | | |
| 1C | | Plane A scroll amount | Line |
| 1E | | Plane B scroll amount | Line |
| 20 | | Plane A scroll amount | Cell, line |
| 22 | | Plane B scroll amount | Cell, line |
| (gap in figure) | | | |
| 3FC | | Plane A scroll amount | Line |
| 3FE | | Plane B scroll amount | Line |

D15-D10 can be used freely by software.

<!-- page 48 -->
<!-- printed page 42 -->

### Vertical scroll

The display screen can be scrolled in dot units as a whole, or split every 2 cells. This is set with VSCR (register #11).
The setting is common to scroll plane A and plane B.

| VSCR | Function |
|---|---|
| 0 | Full screen scroll |
| 1 | Scroll in units of 2 cells |

VSCR: register #11

The scroll amount has 11 bits (000H-7FFH). However, depending on the interlace mode it is as follows.

| Mode | Scroll amount |
|---|---|
| Non-interlace | 10 bits of the scroll amount are valid |
| Interlace 1 | 10 bits of the scroll amount are valid [TN: printed as a ditto mark] |
| Interlace 2 | 11 bits of the scroll amount are valid |

Taking the display screen as the reference, the scroll direction is as follows.

[Figure: a box labeled "Display screen". Inside it:]

```
+------------ Display screen ------------+
|          ^                             |
|          |                  +          |
|                                        |
|  Movement direction   Scroll amount    |
|                                        |
|          |                  -          |
|          v                             |
+----------------------------------------+
```

(Positive scroll amount: movement up. Negative scroll amount: movement down.)

[TN: the sentence in parentheses describes the figure in words; it is not printed.]

<!-- page 49 -->
<!-- printed page 43 -->

The vertical scroll amount is specified in VSRAM. The plane A scroll amount and the plane B scroll amount are set alternately.
The positions where the scroll amount data is set differ depending on the scroll mode.

| Mode | Set position |
|---|---|
| Full screen | Set only at the beginning |
| 2 cells | Set in all |

[Figure: VSRAM table. Bit numbers 15 to 0 are printed above; each entry is one word. Bits 15-11 are an empty field, bits 10-0 hold the scroll amount. A short vertical mark in each entry separates bit 10 from bits 9-0. The text at the right of each entry names the cells (columns) or mode it applies to; it is printed inside the bits 10-0 field.]

[TN: the column headings "Offset" and "Applies to" are not printed. The scroll amount text is printed once per entry, to the right of the short mark; it is repeated here for bit 10 because the field covers bits 10-0.]

| Offset | 15 14 13 12 11 | 10 | 9 8 7 6 5 4 3 2 1 0 | Applies to |
|---|---|---|---|---|
| 00 | | Plane A scroll amount | Plane A scroll amount | Cells 0, 1; full screen |
| 02 | | Plane B scroll amount | Plane B scroll amount | Cells 0, 1; full screen |
| 04 | | Plane A scroll amount | Plane A scroll amount | Cells 2, 3 |
| 06 | | Plane B scroll amount | Plane B scroll amount | Cells 2, 3 |
| 08 | | Plane A scroll amount | Plane A scroll amount | Cells 4, 5 |
| 0A | | Plane B scroll amount | Plane B scroll amount | Cells 4, 5 |
| 0C | | Plane A scroll amount | Plane A scroll amount | Cells 6, 7 |
| 0E | | Plane B scroll amount | Plane B scroll amount | Cells 6, 7 |
| (gap in figure) | | | | |
| 4C | | Plane A scroll amount | Plane A scroll amount | Cells 38, 39 |
| 4E | | Plane B scroll amount | Plane B scroll amount | Cells 38, 39 |

D15-D11 are undefined.

<!-- page 50 -->
<!-- printed page 44 -->

### Scroll pattern name

The pattern name table of a scroll plane is allocated in VRAM and is specified with registers #2 and #4. A pattern name takes 2 bytes (1 word) per cell and indicates the pattern generator to display on the scroll plane and its attributes.
The correspondence between VRAM and the scroll plane changes depending on the size of the scroll plane, so please refer to the item on scroll plane size.

Pattern name:

| | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|
| pri | cp1 | cp0 | vf | hf | pt10 | pt9 | pt8 | (d15-d8) |
| pt7 | pt6 | pt5 | pt4 | pt3 | pt2 | pt1 | pt0 | (d7-d0) |

- pri : See the item on priority
- cp1 : Color palette selection bit (see color palette)
- cp0 : Color palette selection bit (see color palette) [TN: printed as a ditto mark]
- vf : Vertical (up/down) flip bit. Flipped when 1
- hf : Horizontal (left/right) flip bit. Flipped when 1
- pt10-pt0 : Pattern generator number

The flip bits vf and hf allow vertical and horizontal flipping in cell units.

[Figure: a cell with a small L-shaped pattern of black dots, shown first by itself, then as displayed with each combination of the flip bits. `#` is a black dot. In the four lower drawings the left and bottom edges of the cell are extended beyond the corners. The label "Original" is not printed.]

```
Original:

  +-----+
  |##...|
  |#....|
  |#....|
  |.....|
  +-----+

  +-----+      +-----+      +-----+      +-----+
  |##...|      |.....|      |...##|      |.....|
  |#....|      |#....|      |....#|      |....#|
  |#....|      |#....|      |....#|      |....#|
  |.....|      |##...|      |.....|      |...##|
  +-----+      +-----+      +-----+      +-----+
   vf=0         vf=1         vf=0         vf=1
   hf=0         hf=0         hf=1         hf=1
```

<!-- page 51 -->
<!-- printed page 45 -->

### Pattern generator

The pattern generator has 0000H of VRAM as its base address and represents one pattern in units of 8\*8 pixels.
Defining one pattern takes 32 bytes, and from 0000H on they are, in order, pattern generator 0, 1, 2, ...
The relation between the display pattern and memory is as follows.

[Figure: the display pattern, 8 pixels wide (columns 1-8) and 8 pixels high (rows a-h). Each box is one pixel.]

```
   1 2 3 4 5 6 7 8
a  [][][][][][][][]
b  [][][][][][][][]
c  [][][][][][][][]
d  [][][][][][][][]
e  [][][][][][][][]
f  [][][][][][][][]
g  [][][][][][][][]
h  [][][][][][][][]
```

[Figure: memory layout. Above the columns the numbers 0, 1, 2 and 3 are printed, one for each pair of columns, with D7 above the left column and D0 above the right column of each pair.]

[TN: "Memory layout", "Address", "Byte" and "side" are not printed.]

| Address | Byte 0 (D7 side) | Byte 0 (D0 side) | Byte 1 (D7 side) | Byte 1 (D0 side) | Byte 2 (D7 side) | Byte 2 (D0 side) | Byte 3 (D7 side) | Byte 3 (D0 side) |
|---|---|---|---|---|---|---|---|---|
| 00 | a1 | a2 | a3 | a4 | a5 | a6 | a7 | a8 |
| 04 | b1 | b2 | b3 | b4 | b5 | b6 | b7 | b8 |
| 08 | c1 | c2 | c3 | c4 | c5 | c6 | c7 | c8 |
| 0C | d1 | d2 | d3 | d4 | d5 | d6 | d7 | d8 |
| 10 | e1 | e2 | e3 | e4 | e5 | e6 | e7 | e8 |
| 14 | f1 | f2 | f3 | f4 | f5 | f6 | f7 | f8 |
| 18 | g1 | g2 | g3 | g4 | g5 | g6 | g7 | g8 |
| 1C | h1 | h2 | h3 | h4 | h5 | h6 | h7 | h8 |

The correspondence between the display color and memory is as follows.

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| COL3 | COL2 | COL1 | COL0 | COL3 | COL2 | COL1 | COL0 |

<!-- page 52 -->
<!-- printed page 46 -->

In interlace mode 2, one cell is 8\*16 pixels, so it takes 64 bytes (16 long words).

[Figure: the display pattern, 8 pixels wide (columns 1-8) and 16 pixels high (rows a-p). Each box is one pixel.]

```
   1 2 3 4 5 6 7 8
a  [][][][][][][][]
b  [][][][][][][][]
c  [][][][][][][][]
d  [][][][][][][][]
e  [][][][][][][][]
f  [][][][][][][][]
g  [][][][][][][][]
h  [][][][][][][][]
i  [][][][][][][][]
j  [][][][][][][][]
k  [][][][][][][][]
l  [][][][][][][][]
m  [][][][][][][][]
n  [][][][][][][][]
o  [][][][][][][][]
p  [][][][][][][][]
```

[Figure: memory layout. Above the columns the numbers 0, 1, 2 and 3 are printed, one for each pair of columns, with D7 above the left column and D0 above the right column of each pair.]

[TN: "Memory layout", "Address", "Byte" and "side" are not printed.]

| Address | Byte 0 (D7 side) | Byte 0 (D0 side) | Byte 1 (D7 side) | Byte 1 (D0 side) | Byte 2 (D7 side) | Byte 2 (D0 side) | Byte 3 (D7 side) | Byte 3 (D0 side) |
|---|---|---|---|---|---|---|---|---|
| 00 | a1 | a2 | a3 | a4 | a5 | a6 | a7 | a8 |
| 04 | b1 | b2 | b3 | b4 | b5 | b6 | b7 | b8 |
| 08 | c1 | c2 | c3 | c4 | c5 | c6 | c7 | c8 |
| 0C | d1 | d2 | d3 | d4 | d5 | d6 | d7 | d8 |
| 10 | e1 | e2 | e3 | e4 | e5 | e6 | e7 | e8 |
| 14 | f1 | f2 | f3 | f4 | f5 | f6 | f7 | f8 |
| 18 | g1 | g2 | g3 | g4 | g5 | g6 | g7 | g8 |
| 1C | h1 | h2 | h3 | h4 | h5 | h6 | h7 | h8 |
| 20 | i1 | i2 | i3 | i4 | i5 | i6 | i7 | i8 |
| 24 | j1 | j2 | j3 | j4 | j5 | j6 | j7 | j8 |
| 28 | k1 | k2 | k3 | k4 | k5 | k6 | k7 | k8 |
| 2C | l1 | l2 | l3 | l4 | l5 | l6 | l7 | l8 |
| 30 | m1 | m2 | m3 | m4 | m5 | m6 | m7 | m8 |
| 34 | n1 | n2 | n3 | n4 | n5 | n6 | n7 | n8 |
| 38 | o1 | o2 | o3 | o4 | o5 | o6 | o7 | o8 |
| 3C | p1 | p2 | p3 | p4 | p5 | p6 | p7 | p8 |

<!-- page 53 -->
<!-- printed page 47 -->

## Section 9 Window

To display the window, the following registers must be set and a VRAM area must be allocated.

[TN: no bit numbers are printed above the register layouts of this section; the leftmost cell is the first one printed.]

#### Window pattern name table base address

| Register | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #3 | 0 | 0 | WD15 | WD14 | WD13 | WD12 | WD11 | 0 |

#### Mode set register No. 4

| Register | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #12 | RS0 | 0 | 0 | 0 | S/TE | LSM1 | LSM0 | RS1 |

#### Window H position

| Register | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #17 | RIGT | 0 | 0 | WHP5 | WHP4 | WHP3 | WHP2 | WHP1 |

#### Window V position

| Register | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #18 | DOWN | 0 | 0 | WVP4 | WVP3 | WVP2 | WVP1 | WVP0 |

#### VRAM

VRAM : window pattern name table, max 4K bytes

### Display position

The display position of the window is specified with registers #17 and #18.
The screen display can be split in units of 2 cells horizontally and 1 cell vertically. The split positions change depending on the resolution.

[Figure: grid of the possible split positions. Column numbers printed above: 0 1 2 3 4 5 (gap) 34 35 36 37 38 39. Row numbers printed at the left: 0 1 2 (gap) 25 26 27. Vertical grid lines are drawn at every 2 cells (one box covers columns 0-1, 2-3, 4-5, 34-35, 36-37, 38-39), horizontal grid lines at every cell. The boxes are empty.]

```
      0   1   2   3   4   5             34  35  36  37  38  39
    +-------+-------+-------+-----------+-------+-------+-------+
 0  |       |       |       |           |       |       |       |
    +-------+-------+-------+-----------+-------+-------+-------+
 1  |       |       |       |           |       |       |       |
    +-------+-------+-------+-----------+-------+-------+-------+
 2  |       |       |       |           |       |       |       |
    +-------+-------+-------+-----------+-------+-------+-------+
    |                                                           |
    +-------+-------+-------+-----------+-------+-------+-------+
25  |       |       |       |           |       |       |       |
    +-------+-------+-------+-----------+-------+-------+-------+
26  |       |       |       |           |       |       |       |
    +-------+-------+-------+-----------+-------+-------+-------+
27  |       |       |       |           |       |       |       |
    +-------+-------+-------+-----------+-------+-------+-------+
```

Horizontal 40 cell / vertical 28 cell mode

<!-- page 54 -->
<!-- printed page 48 -->

| Register | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #17 | RIGT | 0 | 0 | WHP5 | WHP4 | WHP3 | WHP2 | WHP1 |
| Register #18 | DOWN | 0 | 0 | WVP4 | WVP3 | WVP2 | WVP1 | WVP0 |

| Bit | Value | Meaning |
|---|---|---|
| RIGT | 0 | Displays the window from the left edge to the horizontal split position |
| RIGT | 1 | Displays the window from the horizontal split position to the right edge |
| DOWN | 0 | Displays the window from the top edge to the vertical split position |
| DOWN | 1 | Displays the window from the vertical split position to the bottom edge |
| WHP5-WHP1 | | Horizontal split position |
| WVP4-WVP0 | | Vertical split position |

| Horizontal resolution | Split position (WHP) |
|---|---|
| 32 cells | 0-16 (0-32 cells) |
| 40 cells | 0-20 (0-40 cells) |

| Vertical resolution | Split position (WVP) |
|---|---|
| 28 cells | 0-28 |
| 30 cells | 0-30 |

#### Setting examples

- Register #17 : 00H+01H - window from the left edge to the 2nd cell
- Register #18 : 00H+10H - window from the top edge to the 16th cell

[Figure: display screen with column labels 0 1 2 3 4 ... 39 and row labels 0, 15, 27. Scroll A is the lower right rectangle: columns 2-39, rows 16-27. All the rest (rows 0-15 over the full width, and columns 0-1 of rows 16-27) is the window.]

```
     0   1   2   3   4                              39
   +--------------------------------------------------+
 0 |                                                  |
   |                      Window                      |
15 |                                                  |
   |       +------------------------------------------+
   |       |                                          |
   |       |              Scroll A                    |
27 |       |                                          |
   +-------+------------------------------------------+
```

The display screen is in 40\*28 cell mode.

- Register #17 : 80H+02H - window from the 4th cell from the left edge to the right edge
- Register #18 : 80H+01H - window from the 2nd cell to the bottom edge

[Figure: display screen with column labels 0 1 2 3 4 ... 39 and row labels 0, 1, 27. Scroll A is the upper left rectangle: columns 0-3, row 0. All the rest is the window.]

```
     0   1   2   3   4                              39
   +---------------+----------------------------------+
 0 |   Scroll A    |                                  |
   +---------------+                                  |
 1 |                                                  |
   |                      Window                      |
   |                                                  |
27 |                                                  |
   +--------------------------------------------------+
```

The display screen is in 40\*28 cell mode.

[TN: in the figure the window starts at the column labeled 4, which is the 5th cell when counting from 1, and at the row labeled 1, which is the 2nd cell when counting from 1. The text counts the two differently.]

<!-- page 55 -->
<!-- printed page 49 -->

- Register #17 : 80H+01H - window from the 4th cell to the right edge
- Register #18 : 00H+10H - window from the top edge to the 16th cell

[TN: 80H+01H is as printed. A split position of 1 is 2 cells (page 54 gives 0-20 for 0-40 cells), but the text and the figure show 4 cells, which would be 80H+02H. Suspected misprint.]

[Figure: display screen with column labels 0 1 2 3 4 ... 39 and row labels 0, 15, 27. Scroll A is the lower left rectangle: columns 0-3, rows 16-27. All the rest is the window.]

```
     0   1   2   3   4                              39
   +--------------------------------------------------+
 0 |                                                  |
   |                      Window                      |
15 |                                                  |
   +---------------+                                  |
   |               |                                  |
   |   Scroll A    |                                  |
27 |               |                                  |
   +---------------+----------------------------------+
```

The display screen is in 40\*28 cell mode.

- Register #17 : 00H+02H - window from the left side to the 4th cell
- Register #18 : 80H+01H - window from the 2nd cell to the bottom edge

[Figure: display screen with column labels 0 1 2 3 4 ... 39 and row labels 0, 1, 27. Scroll A is the upper right rectangle: columns 4-39, row 0. All the rest is the window.]

```
     0   1   2   3   4                              39
   +---------------+----------------------------------+
 0 |               |             Scroll A             |
   |               +----------------------------------+
 1 |                                                  |
   |                      Window                      |
   |                                                  |
27 |                                                  |
   +--------------------------------------------------+
```

The display screen is in 40\*28 cell mode.

<!-- page 56 -->
<!-- printed page 50 -->

### Window priority

The priority of the window is handled the same as scroll plane A. In the area where the window is displayed, scroll plane A is not displayed.
Also, only when the window is set on the left side and scroll A is moved horizontally, the display of the 2 cells to the right of the boundary between the window and scroll plane A is corrupted.
There is no abnormality when the window is set on the left side and scroll A is moved only vertically, or when the window is set on the right side.

[Figure: display screen divided by vertical lines. The left part is the window, the rest is scroll A. A second vertical line inside scroll A marks off a strip 2 cells wide directly to the right of the boundary. Two triangles below the screen point up at the two cells of this strip.]

```
+----------+----------+----------------------------------+
|          |          |                                  |
|          |          |                                  |
|  Window  |      Scroll A                               |
|          |          |                                  |
|          |          |                                  |
+----------+----------+----------------------------------+
              ^    ^
              The display of these 2 cells is corrupted, so mask it
              with a sprite or scroll B that has a higher priority
              than scroll A.
```

### Window pattern name

The pattern name table of the window is allocated in VRAM and its base address is specified with register #13.
A pattern name takes 2 bytes (1 word) per cell and has the same format as for the scroll planes.

[TN: "register #13" is as printed. Page 53 gives register #3 as the window pattern name table base address, and page 47 gives register #13 as the base address of the H scroll data table. Suspected misprint for #3.]

Pattern name:

| | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|
| pri | cp1 | cp0 | vf | hf | pt10 | pt9 | pt8 | (d15-d8) |
| pt7 | pt6 | pt5 | pt4 | pt3 | pt2 | pt1 | pt0 | (d7-d0) |

- pri : See the item on priority
- cp1 : Color palette selection bit
- cp0 : Color palette selection bit [TN: printed as a ditto mark]
- vf : Vertical (up/down) flip bit. Flipped when 1
- hf : Horizontal (left/right) flip bit. Flipped when 1
- pt10-pt0 : Pattern generator number

<!-- page 57 -->
<!-- printed page 51 -->

The correspondence between pattern names and VRAM changes between horizontal 32 cell mode and 40 cell mode, so please take care.

**Horizontal 32 cell mode**

[Figure: name table map, 32 cells wide (labeled "32 cells" along the top edge) and 32 cells high (labeled "32 cells" along the left edge). Column numbers are printed above, row numbers at the left. `~` marks the omitted range.]

| Row | 0 | 1 | ~ | 30 | 31 |
|---|---|---|---|---|---|
| 0 | 0000 | 0002 | ~ | 003c | 003e |
| 1 | 0040 | 0042 | | 007c | 007e |
| (32 cells) | | | | | |
| 30 | 0780 | 0782 | | 07bc | 07be |
| 31 | 07c0 | 07c2 | ~ | 07fc | 07fe |

**Horizontal 40 cell mode**

[Figure: name table map, columns 0-63, 32 cells high (labeled "32 cells" along the left edge). A downward triangle between the column numbers 39 and 40 marks the boundary, with the note "40-63 are not displayed".]

| Row | 0 | 1 | ~ | 39 | 40 | ~ | 62 | 63 |
|---|---|---|---|---|---|---|---|---|
| 0 | 0000 | 0002 | ~ | 004e | 0050 | ~ | 007c | 007e |
| 1 | 0080 | 0082 | | 00dc | 00e0 | | 00fc | 00fe |
| (32 cells) | | | | | | | | |
| 30 | 0f00 | 0f02 | | 0f4e | 0f50 | | 0f7c | 0f7e |
| 31 | 0fc0 | 0fc2 | ~ | 0fde | 0fe0 | ~ | 0ffc | 0ffe |

The numbers inside the frames are offsets from the base address.

[TN: six values are as printed but do not fit the other values of the figure, which has 80H bytes per row. Suspected misprints:]

| Row | Column | Printed | Value that fits the figure |
|---|---|---|---|
| 1 | 39 | 00dc | 00ce |
| 1 | 40 | 00e0 | 00d0 |
| 31 | 0 | 0fc0 | 0f80 |
| 31 | 1 | 0fc2 | 0f82 |
| 31 | 39 | 0fde | 0fce |
| 31 | 40 | 0fe0 | 0fd0 |

In horizontal 40 cell mode an area for 64 horizontal cells is allocated, but it is not displayed from the 41st cell on in the horizontal direction.
Also, in vertical 28 cell mode it is not displayed from the 29th cell on in the vertical direction, and in 30 cell mode from the 31st cell on.

<!-- page 58 -->
<!-- printed page 52 -->

## Section 10 Sprite

To display sprites, the following registers must be set and a VRAM area must be allocated.

[TN: no bit numbers are printed above the register layouts.]

#### Sprite attribute table base address

| Register | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #5 | 0 | AT15 | AT14 | AT13 | AT12 | AT11 | AT10 | AT9 |

#### Mode set register No. 4

| Register | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| Register #12 | RS0 | 0 | 0 | 0 | S/TE | LSM1 | LSM0 | RS1 |

#### VRAM

VRAM : sprite attribute table, max 640 bytes

### Display coordinates

The sprite coordinates and the display screen are as follows. Please note that when the horizontal position of a sprite is 0, a special mode applies.

| Resolution | Horizontal coordinate | Display area |
|---|---|---|
| Horizontal 32 cells | 001-1FFH | 080-17FH |
| Horizontal 40 cells | 001-1FFH | 080-1BFH |

| Resolution | | Vertical coordinate | Display area |
|---|---|---|---|
| Vertical 28 cells | Non-interlace | 000-1FFH | 080-15FH |
| Vertical 28 cells | Interlace 1 | 000-1FFH | 080-15FH |
| Vertical 28 cells | Interlace 2 | 000-3FFH | 100-2BFH |
| Vertical 30 cells | Non-interlace | 000-1FFH | 080-16FH |
| Vertical 30 cells | Interlace 1 | 000-1FFH | 080-16FH |
| Vertical 30 cells | Interlace 2 | 000-3FFH | 100-2DFH |

<!-- page 59 -->
<!-- printed page 53 -->

[Figure: the sprite coordinate space as a large box, with the display screen as a smaller box inside it.]

```
      001                                                   1ff
 000  +------------------ Sprite coordinates ----------------+
      |                                                      |
      |              080                        1bf          |
      |         080  +------ Display screen ------+          |
      |              |                            |          |
      |              |                            |          |
      |         15f  +----------------------------+          |
      |               Horizontal 40 cells / vertical         |
      |               28 cells / non-interlace mode          |
      |                                                      |
 1ff  +------------------------------------------------------+
```

When 0 is set as the horizontal position of a sprite, sprites with a lower priority that are on the same lines are not displayed.

[Figure: the sprite coordinate space (horizontal 000 to 1ff, vertical 000 to 1ff) with the display screen (starting at horizontal 080, vertical 080) inside it. Text in the upper part: "The horizontal position of sprite A is set to 0". Text in the lower part: "The sprite priority is B>A>C>D". Two dashed horizontal lines run from the top and bottom edge of sprite A across the whole coordinate space to the right; the band between them is labeled "Mask area".]

[TN: the following table describes the figure in words; it is not printed.]

| Sprite | Position | Vertical range relative to the mask area | How it is drawn |
|---|---|---|---|
| A | At the left edge of the coordinate space (horizontal position 0), outside the display screen | Defines the mask area | Solid outline |
| B | Inside the display screen, left | Upper half above the mask area, lower half inside it | Solid outline |
| C | Inside the display screen, center | Upper half inside the mask area, lower half below it | Upper half dotted, lower half solid; labeled "Masked" |
| D | Inside the display screen, right | Completely inside the mask area | Dotted outline; labeled "Masked" |

```
      000                                                   1ff
 000  +------------------ Sprite coordinates ----------------+
      |        The horizontal position of sprite A is        |
      |        set to 0                                      |
      |              080                                     |
      |         080  +------ Display screen ------+          |
      |              |  +---+                     |          |
      +---+ - - - -  |  | B | - - - - - .....  - | - - - -  |
      | A | Mask area|  +---+    .....  : D :     |          |
      +---+ - - - -  |   - - -   +-C-+  .....  - | - - - -  |
      |              |           +---+  Masked    |          |
      |              |          Masked            |          |
      |              +----------------------------+          |
      |        The sprite priority is B>A>C>D                |
 1ff  +------------------------------------------------------+
```

<!-- page 60 -->
<!-- printed page 54 -->

#### Sprite MASK function, supplementary explanation

**[Example 1]**

The priority is assumed to be 0>N>X.

[TN: the first character is the same glyph as the digit 0 used for the sprite number; N and X are not explained.]

[Figure: a large box (the screen) with sprites 0, 2 and 3 inside it, and sprite 1 outside it at the left, labeled "H POSI=0". All sprites are squares of the same size. Two dotted horizontal lines cross the screen at the top edge and the bottom edge of sprite 1. Vertical positions, measured from the figure in quarters of a sprite height from the top edge of sprite 0:]

| Sprite | Top | Bottom | Horizontal position in the figure |
|---|---|---|---|
| 0 | 0 | 4 | Left part of the screen |
| 1 | 4 | 8 | Outside the screen, H POSI=0 |
| 2 | 2 | 6 | Center of the screen |
| 3 | 4 | 8 | Right part of the screen |

[TN: the table is measured from the figure and is not printed. The bottom edge of sprite 0 is on the upper dotted line, so sprites 0 and 1 do not overlap vertically in the figure; the manual does not say this in words.]

Note: No sprite is MASKed. [TN: underlined in the original.]

**[Example 2]**

[Figure: drawn like example 1. Sprite 1 is outside the screen at the left, labeled "H POSI=0". Three dotted horizontal lines: at the top edge of sprite 1, at the bottom edge of sprite 0 (from sprite 0 to the right edge of the screen) and at the bottom edge of sprite 1. The label "MASK part" is at the right of the screen, beside and just below the middle dotted line. Vertical positions in quarters of a sprite height from the top edge of sprite 0:]

| Sprite | Top | Bottom | Horizontal position in the figure |
|---|---|---|---|
| 0 | 0 | 4 | Left part of the screen |
| 1 | 2 | 6 | Outside the screen, H POSI=0 |
| 2 | 2 | 6 | Center of the screen |
| 3 | 4 | 8 | Right part of the screen |

[TN: the table is measured from the figure and is not printed. On the same scale the dotted lines are at 2, 4 and 6.]

To MASK sprites, 2 sprites (0 and 1) are needed. The H-POSI of the first sprite (0) must not be set to 0. The H-POSI of the second sprite (1) is set to 0, and the part where the first and the second sprite overlap is MASKed. These two sprites are counted in the number of sprites side by side horizontally even when they are outside the display. With this function, the part where the sprite whose H-POSI is set to 0 and the sprite one before it in the link data overlap is MASKed. [TN: "the sprite one before it in the link data" is underlined in the original.]

<!-- page 61 -->
<!-- printed page 55 -->

**[Example 3]**

[Figure: drawn like example 2. Sprite 1 is outside the screen at the left, labeled "H POSI=0". Three dotted horizontal lines: at the top edge of sprite 1, at the bottom edge of sprite 0 (from sprite 0 to the right edge of the screen) and at the bottom edge of sprite 1. The label "MASK part" is at the right of the screen, between the upper and the middle dotted line. Vertical positions in quarters of a sprite height from the top edge of sprite 0:]

| Sprite | Top | Bottom | Horizontal position in the figure |
|---|---|---|---|
| 0 | 0 | 4 | 1st from the left in the screen |
| 1 | 2 | 6 | Outside the screen, H POSI=0 |
| 2 | 1 | 5 | 2nd from the left in the screen |
| 3 | 2 | 6 | 3rd from the left in the screen |
| 4 | 3 | 7 | 4th from the left in the screen |

[TN: the table is measured from the figure and is not printed. On the same scale the dotted lines are at 2, 4 and 6.]

**[Example 4]**

[Figure: drawn like example 3, but here sprite 2 is outside the screen at the left, labeled "H POSI=0". Three dotted horizontal lines: at the top edge of sprite 2, at the bottom edge of sprite 1 (from sprite 1 to the right edge of the screen) and at the bottom edge of sprite 2. The label "MASK part" is at the right of the screen, between the upper and the middle dotted line. Vertical positions in quarters of a sprite height from the top edge of sprite 0:]

| Sprite | Top | Bottom | Horizontal position in the figure |
|---|---|---|---|
| 0 | 0 | 4 | 1st from the left in the screen |
| 1 | 1 | 5 | 2nd from the left in the screen |
| 2 | 2 | 6 | Outside the screen, H POSI=0 |
| 3 | 3 | 7 | 3rd from the left in the screen |
| 4 | 2 | 6 | 4th from the left in the screen |
| 5 | 0 | 4 | 5th from the left in the screen |

[TN: the table is measured from the figure and is not printed. On the same scale the dotted lines are at 2, 5 and 6.]

<!-- page 62 -->
<!-- printed page 56 -->

### Sprite attribute

The sprite attribute table is allocated in VRAM and its base address is specified with register #5. An attribute takes 8 bytes (4 words) per sprite and indicates the display position, the priority order, the sprite generator number and the attributes. Sprites are numbered sprite 0, sprite 1, sprite 2, sprite 3 ... from the beginning of the attribute table. The priority order among sprites is not the order of the sprite numbers; it is specified with the LinkData of each sprite and is programmable.

| Word | | | | | | | | | Bits |
|---|---|---|---|---|---|---|---|---|---|
| 1st | | | | | | | vp9 | vp8 | (d15-d8) |
| 1st | vp7 | vp6 | vp5 | vp4 | vp3 | vp2 | vp1 | vp0 | (d7-d0) |
| 2nd | | | | | hs1 | hs0 | vs1 | vs0 | (d15-d8) |
| 2nd | | ld6 | ld5 | ld4 | ld3 | ld2 | ld1 | ld0 | (d7-d0) |
| 3rd | pri | cp1 | cp0 | vf | hf | sn10 | sn9 | sn8 | (d15-d8) |
| 3rd | sn7 | sn6 | sn5 | sn4 | sn3 | sn2 | sn1 | sn0 | (d7-d0) |
| 4th | | | | | | | | hp8 | (d15-d8) |
| 4th | hp7 | hp6 | hp5 | hp4 | hp3 | hp2 | hp1 | hp0 | (d7-d0) |

The empty fields can be used freely by software.

- vp9-vp0 : Vertical position
- hp8-hp0 : Horizontal position
- hs1, hs0 : Sprite horizontal size
- vs1, vs0 : Sprite vertical size
- ld6-ld0 : LinkData
- pri : Priority bit (see the item on priority)
- cp1, cp0 : Color palette selection bits (see the item on color palette)
- vf : Vertical flip bit. Flipped when 1
- hf : Horizontal flip bit. Flipped when 1
- sn10-sn0 : Sprite pattern generator number

The flip bits vf and hf allow vertical and horizontal flipping in sprite units.

[Figure: a sprite with a pattern of black dots and arrows, shown first by itself, then as displayed with each combination of the flip bits. `#` is a black dot; `>`, `<`, `^` and `v` are arrows to the right, left, up and down; `/` and `\` are diagonal strokes. In the four lower drawings the left and bottom edges are extended beyond the corners. The label "Original" is not printed.]

```
Original:

  +-----+
  |.#...|
  |##...|
  |#...>|
  |...^/|
  +-----+

  +-----+      +-----+      +-----+      +-----+
  |.#...|      |...v\|      |...#.|      |/v...|
  |##...|      |#...>|      |...##|      |<...#|
  |#...>|      |##...|      |<...#|      |...##|
  |...^/|      |.#...|      |\^...|      |...#.|
  +-----+      +-----+      +-----+      +-----+
   vf=0         vf=1         vf=0         vf=1
   hf=0         hf=0         hf=1         hf=1
```

<!-- page 63 -->
<!-- printed page 57 -->

### Sprite size

The number of pixels of one sprite can be set in cell units for each sprite with vs1, vs0, hs1 and hs0.

Vertical:

| vs1 | vs0 | Number of cells |
|---|---|---|
| 0 | 0 | 1 (8 pixels) |
| 0 | 1 | 2 (16 pixels) |
| 1 | 0 | 3 (24 pixels) |
| 1 | 1 | 4 (32 pixels) |

Horizontal:

| hs1 | hs0 | Number of cells |
|---|---|---|
| 0 | 0 | 1 (8 pixels) |
| 0 | 1 | 2 (16 pixels) |
| 1 | 0 | 3 (24 pixels) |
| 1 | 1 | 4 (32 pixels) |

However, in interlace mode 2 one cell is 8\*16 pixels, so the number of vertical pixels is doubled.

### Sprite display capability

The maximum number of sprites displayed changes depending on the horizontal resolution setting.

| Resolution | Number displayed per screen | Number displayed per line | Pixels displayed per line |
|---|---|---|---|
| Horizontal 32 cells | Max 64 sprites | Max 16 sprites | Max 256 pixels |
| Horizontal 40 cells | Max 80 sprites | Max 20 sprites | Max 320 pixels |

Sprites are displayed in order from the highest priority.

Examples

- When 30 sprites with a horizontal size of 1 cell are displayed on the same line, then because of the limit on the number displayed per line, up to 16 sprites are displayed in horizontal 32 cell mode and up to 20 sprites in horizontal 40 cell mode, from the highest priority.
- When 16 sprites with a horizontal size of 4 cells are displayed on the same line, then because of the limit on displayed pixels, up to 8 sprites are displayed in horizontal 32 cell mode and up to 10 sprites in horizontal 40 cell mode, from the highest priority.
- When 16 sprites with a horizontal size of 3 cells are displayed on the same line, then because of the limit on displayed pixels, 11 sprites are displayed in horizontal 32 cell mode (but only 16 pixels from the left edge of the 11th sprite) and 14 sprites in horizontal 40 cell mode (but only 8 pixels from the left edge of the 14th sprite), from the highest priority.

<!-- page 64 -->
<!-- printed page 58 -->

### Priority order among sprites

The priority order among sprites is specified with the LinkData that each sprite has.

Sprite 0 has priority number 1, and the LinkData of sprite 0 indicates the sprite with priority number 2. The LinkData of the sprite with priority number 2 indicates the sprite with priority number 3, the LinkData of the sprite with priority number 3 indicates the sprite with priority number 4, ... and so on. Since the LinkData of each sprite specifies the next in turn, the priority order has a list structure.

The values that can be set in LinkData are 0 to (maximum number displayed in 1 screen - 1). Always set 0 in the LinkData of the sprite with the last priority.

When 0 is specified in the LinkData of a sprite, the list ends with that sprite, and it has the lowest priority. Even when the number of sprites connected in the list is less than the maximum number displayed in 1 screen (64 or 80), the remaining sprites that are not connected in the list are not displayed.

When a value outside the specified range is set in LinkData, or when 0 is not set in the LinkData of the sprite with the last priority, operation is not guaranteed.

[Figure, left: the link list. Each sprite is a box with its name and its LD (LinkData) value; a line leads from the LD field to the box of the next sprite. The sprite names are Greek letters in the original.]

```
+--------------+----------+
| Sprite 0     | LD alpha |
+--------------+----------+
        +-----------+
+--------------+----------+
| Sprite alpha | LD beta  |
+--------------+----------+
        +-----------+
+--------------+----------+
| Sprite beta  | LD gamma |
+--------------+----------+
        +-----------+
+--------------+----------+
| Sprite gamma | LD delta |
+--------------+----------+
        +-----------+

  This continues until 0 comes
  in LD (LinkData).

        +-----------+
+--------------+----------+
| Sprite omega | LD 0     |
+--------------+----------+
```

[Figure, right: the sprites as overlapping rectangles. Sprite 0 is in front, sprite alpha is behind it, offset to the upper right, sprite beta is behind that, and after a gap sprite omega is at the very back, at the upper right; its outline is only partly drawn (top and right edge, with short pieces of the left and bottom edge). The labels are printed below the lower right part of each rectangle, for sprite 0 below its center.]

| Sprite | Label |
|---|---|
| Sprite 0 | Priority number 1 |
| Sprite alpha | Number 2 |
| Sprite beta | Number 3 |
| Sprite omega | Lowest |

<!-- page 65 -->
<!-- printed page 59 -->

#### Setting example

| | LinkData |
|---|---|
| Sprite 0 | 2 |
| Sprite 1 | 10 |
| Sprite 2 | 1 |
| Sprite 3 | 4 |
| Sprite 4 | 5 |
| Sprite 5 | 15 |
| Sprite 6 | - |
| Sprite 7 | 0 |
| Sprite 8 | - |
| Sprite 9 | - |
| Sprite 10 | 11 |
| Sprite 11 | 13 |
| Sprite 12 | - |
| Sprite 13 | 3 |
| Sprite 14 | - |
| Sprite 15 | 7 |
| Sprite 16 | - |

[TN: `-` stands for a row of four dashes in the original. The table is drawn open at the bottom, to show that it continues.]

| Display priority order |
|---|
| Sprite 0 |
| Sprite 2 |
| Sprite 1 |
| Sprite 10 |
| Sprite 11 |
| Sprite 13 |
| Sprite 3 |
| Sprite 4 |
| Sprite 5 |
| Sprite 15 |
| Sprite 7 |

As shown in the display priority order, 11 sprites are displayed on the screen.
Sprites 6, 8, 9, 12, 14 and sprite 16 and later are not displayed, because they are not connected in the LinkData list.

<!-- page 66 -->
<!-- printed page 60 -->

### Sprite pattern generator

The sprite pattern generator has 0000H of VRAM as its base address and represents one pattern in units of 8\*8 pixels.
Defining one pattern takes 32 bytes, and from 0000H on they are, in order, sprite pattern generator 0, 1, 2, ...
The relation between the display pattern and memory is the same as for the pattern generator.
Also, the relation between the sprite size and the pattern generator is as follows.

[Figure: 16 grids, one for each sprite size. Each box is one cell and contains the number (hexadecimal digit) of its pattern generator within the sprite. The numbers run down each column first, then to the next column on the right.]

```
Vertical 1 cell    Vertical 1 cell    Vertical 1 cell    Vertical 1 cell
Horizontal 1 cell  Horizontal 2 cells Horizontal 3 cells Horizontal 4 cells

0                  0 1                0 1 2              0 1 2 3


Vertical 2 cells   Vertical 2 cells   Vertical 2 cells   Vertical 2 cells
Horizontal 1 cell  Horizontal 2 cells Horizontal 3 cells Horizontal 4 cells

0                  0 2                0 2 4              0 2 4 6
1                  1 3                1 3 5              1 3 5 7


Vertical 3 cells   Vertical 3 cells   Vertical 3 cells   Vertical 3 cells
Horizontal 1 cell  Horizontal 2 cells Horizontal 3 cells Horizontal 4 cells

0                  0 3                0 3 6              0 3 6 9
1                  1 4                1 4 7              1 4 7 A
2                  2 5                2 5 8              2 5 8 B


Vertical 4 cells   Vertical 4 cells   Vertical 4 cells   Vertical 4 cells
Horizontal 1 cell  Horizontal 2 cells Horizontal 3 cells Horizontal 4 cells

0                  0 4                0 4 8              0 4 8 C
1                  1 5                1 5 9              1 5 9 D
2                  2 6                2 6 A              2 6 A E
3                  3 7                3 7 B              3 7 B F
```

<!-- page 67 -->
<!-- printed page 61 -->

### Section 11 Priority

The display priority can be specified among the sprites, the scroll A plane and the scroll B plane.
The priority is specified with the priority bit of each pattern name or attribute. It is set in cell units for the scroll planes and individually for each sprite.
The combinations of the priority bits give the following results.
Note that the background always has the lowest priority.

| S pri | A pri | B pri | Order of priority |
|---|---|---|---|
| 0 | 0 | 0 | S>A>B>G |
| 1 | 0 | 0 | S>A>B>G |
| 0 | 1 | 0 | A>S>B>G |
| 1 | 1 | 0 | S>A>B>G |
| 0 | 0 | 1 | B>S>A>G |
| 1 | 0 | 1 | S>B>A>G |
| 0 | 1 | 1 | A>B>S>G |
| 1 | 1 | 1 | S>A>B>G |

- S : Sprite
- A : Scroll A
- B : Scroll B
- G : Background

In addition, shadow and highlight effects can be used by combining the priority with S/TEN (register #12).

<!-- page 68 -->
<!-- printed page 62 -->

#### S/TEN=0

[Figure: eight stacks of four overlapping rectangles, two rows of four stacks. In each stack the rectangle at the lower left is in front and the one at the upper right (always G) is at the back. The priority bit values are printed under each stack. No rectangle is hatched.]

| Position in the figure | A | B | S | Front | 2nd | 3rd | Back |
|---|---|---|---|---|---|---|---|
| Upper row, 1st | 0 | 0 | 0 | S | A | B | G |
| Upper row, 2nd | 0 | 0 | 1 | S | A | B | G |
| Upper row, 3rd | 0 | 1 | 0 | B | S | A | G |
| Upper row, 4th | 0 | 1 | 1 | S | B | A | G |
| Lower row, 1st | 1 | 0 | 0 | A | S | B | G |
| Lower row, 2nd | 1 | 0 | 1 | S | A | B | G |
| Lower row, 3rd | 1 | 1 | 0 | A | B | S | G |
| Lower row, 4th | 1 | 1 | 1 | S | A | B | G |

This is the state of the priorities of the sprites, scroll A, scroll B and the background.
A pixel for which color code 0 is specified becomes transparent, so the scroll plane or sprite that is one step lower in priority appears.

[TN: the source prints "raa koodo 0", with the first character of "karaa koodo" (color code) missing, and "supuito" for "supuraito" (sprite).]

<!-- page 69 -->
<!-- printed page 63 -->

#### S/TEN=1

Sprite:

| Color palette | Color code |
|---|---|
| 0-2 | 0-15 |
| 3 | 0-13 |

[Figure: eight stacks of four overlapping rectangles, arranged as in the previous figure (lower left = front, upper right = back). Rectangles hatched with "///" are in the shadow state. Legend: a rectangle hatched with "//" = "Shadow state".]

| Position in the figure | A | B | S | Front | 2nd | 3rd | Back |
|---|---|---|---|---|---|---|---|
| Upper row, 1st | 0 | 0 | 0 | S (shadow) | A (shadow) | B (shadow) | G (shadow) |
| Upper row, 2nd | 0 | 0 | 1 | S | A (shadow) | B (shadow) | G (shadow) |
| Upper row, 3rd | 0 | 1 | 0 | B | S | A | G |
| Upper row, 4th | 0 | 1 | 1 | S | B | A | G |
| Lower row, 1st | 1 | 0 | 0 | A | S | B | G |
| Lower row, 2nd | 1 | 0 | 1 | S | A | B | G |
| Lower row, 3rd | 1 | 1 | 0 | A | B | S | G |
| Lower row, 4th | 1 | 1 | 1 | S | A | B | G |

When S/TEN=1, the display is in shadow when the priority bits of the scroll A plane and the scroll B plane are both 0.
Also, when the priority bit of the sprite is 0, the sprite itself is in shadow too.
For the state of the colors, refer to the color palette section.

<!-- page 70 -->
<!-- printed page 64 -->

#### S/TEN=1

Sprite:

| Color palette | Color code |
|---|---|
| 3 | 15 |

[Figure: eight stacks of four overlapping rectangles, arranged as in the previous figures (lower left = front, upper right = back). The S rectangle is drawn with a dotted outline in every stack, and the plane behind it shows through. Rectangles hatched with "///" are in the shadow state. Legend: a rectangle hatched with "//" = "Shadow state".]

| Position in the figure | A | B | S | Front | 2nd | 3rd | Back |
|---|---|---|---|---|---|---|---|
| Upper row, 1st | 0 | 0 | 0 | S (dotted) | A (shadow) | B (shadow) | G (shadow) |
| Upper row, 2nd | 0 | 0 | 1 | S (dotted) | A (shadow) | B (shadow) | G (shadow) |
| Upper row, 3rd | 0 | 1 | 0 | B | S (dotted) | A (shadow) | G (shadow) |
| Upper row, 4th | 0 | 1 | 1 | S (dotted) | B (shadow) | A (shadow) | G (shadow) |
| Lower row, 1st | 1 | 0 | 0 | A | S (dotted) | B (shadow) | G (shadow) |
| Lower row, 2nd | 1 | 0 | 1 | S (dotted) | A (shadow) | B (shadow) | G (shadow) |
| Lower row, 3rd | 1 | 1 | 0 | A | B | S (dotted) | G (shadow) |
| Lower row, 4th | 1 | 1 | 1 | S (dotted) | A (shadow) | B (shadow) | G (shadow) |

A sprite pixel of color code 15 acts as a shadow operator, and acts on the planes that have a lower priority than the sprite.
Because the sprite pixel acts as an operator, it is not displayed.

<!-- page 71 -->
<!-- printed page 65 -->

#### S/TEN=1

Sprite:

| Color palette | Color code |
|---|---|
| 3 | 14 |

[Figure: eight stacks of four overlapping rectangles, arranged as in the previous figures (lower left = front, upper right = back). The S rectangle is drawn with a dotted outline in every stack, and the plane behind it shows through. Rectangles hatched with "\\\" are in the highlight state. Legend: a rectangle hatched with "\\" = "Highlight state".]

| Position in the figure | A | B | S | Front | 2nd | 3rd | Back |
|---|---|---|---|---|---|---|---|
| Upper row, 1st | 0 | 0 | 0 | S (dotted) | A | B | G |
| Upper row, 2nd | 0 | 0 | 1 | S (dotted) | A | B | G |
| Upper row, 3rd | 0 | 1 | 0 | B | S (dotted) | A (highlight) | G (highlight) |
| Upper row, 4th | 0 | 1 | 1 | S (dotted) | B (highlight) | A (highlight) | G (highlight) |
| Lower row, 1st | 1 | 0 | 0 | A | S (dotted) | B (highlight) | G (highlight) |
| Lower row, 2nd | 1 | 0 | 1 | S (dotted) | A (highlight) | B (highlight) | G (highlight) |
| Lower row, 3rd | 1 | 1 | 0 | A | B | S (dotted) | G (highlight) |
| Lower row, 4th | 1 | 1 | 1 | S (dotted) | A (highlight) | B (highlight) | G (highlight) |

A sprite pixel of color code 14 acts as a highlight operator, and acts on the planes that have a lower priority than the sprite.
Because the sprite pixel acts as an operator, it is not displayed.

<!-- page 72 -->
<!-- printed page 66 -->

When no sprite is involved in the priority, the result is as follows.

[Figure: two rows of four stacks, each with three overlapping rectangles (lower left = front, upper right = back). The upper row is titled S/TEN=0, the lower row S/TEN=1. Rectangles hatched with "///" are in the shadow state. Legend: a rectangle hatched with "//" = "Shadow state".]

#### S/TEN=0

| A | B | Front | 2nd | Back |
|---|---|---|---|---|
| 0 | 0 | A | B | G |
| 0 | 1 | B | A | G |
| 1 | 0 | A | B | G |
| 1 | 1 | A | B | G |

#### S/TEN=1

| A | B | Front | 2nd | Back |
|---|---|---|---|---|
| 0 | 0 | A (shadow) | B (shadow) | G (shadow) |
| 0 | 1 | B | A | G |
| 1 | 0 | A | B | G |
| 1 | 1 | A | B | G |

<!-- page 73 -->
<!-- printed page 67 -->

### Section 12 Color palette

One pixel consists of 4 bits, and colors 0-15 can be specified. In addition, color palettes 0-3 can be specified in cell units for the scroll planes and individually for each sprite.
The CRAM data is as follows. R, G and B have 3 bits each, so the colors can be chosen freely from 512 colors.

Data

| D15 | | | | | | | D8 |
|---|---|---|---|---|---|---|---|
| 0 | 0 | 0 | 0 | B2 | B1 | B0 | 0 |

| D7 | | | | | | | D0 |
|---|---|---|---|---|---|---|---|
| G2 | G1 | G0 | 0 | R2 | R1 | R0 | 0 |

[TN: the bit numbers are printed only as "(D15-D8)" and "(D7-D0)" at the right of each row.]

The correspondence between CRAM addresses, color palettes and color codes is as follows.
Note that for the scroll A plane, the scroll B plane, the window and sprites, color code 0 of each palette is transparent (SEE THROUGH), regardless of the RGB specification.

| Address | BLUE | GREEN | RED | Palette | Code | Remarks |
|---|---|---|---|---|---|---|
| 00H | | | | 0 | 0 | For 0 to 15, the color specified with BRG is displayed |
| 02H | | | | 0 | 1 | For 0 to 15, the color specified with BRG is displayed |
| 04H | | | | 0 | 2 | For 0 to 15, the color specified with BRG is displayed |
| : | | | | 0 | : | For 0 to 15, the color specified with BRG is displayed |
| 1AH | | | | 0 | 13 | For 0 to 15, the color specified with BRG is displayed |
| 1CH | | | | 0 | 14 | For 0 to 15, the color specified with BRG is displayed |
| 1EH | | | | 0 | 15 | For 0 to 15, the color specified with BRG is displayed |
| 20H | | | | 1 | 0 | Same as palette 0 |
| : | | | | 1 | : | Same as palette 0 |
| 3EH | | | | 1 | 15 | Same as palette 0 |
| 40H | | | | 2 | 0 | Same as palette 0 |
| : | | | | 2 | : | Same as palette 0 |
| 5EH | | | | 2 | 15 | Same as palette 0 |
| 60H | | | | 3 | 0 | Same as palette 0. * For 14 and 15, refer to Priority |
| 62H | | | | 3 | 1 | Same as palette 0. * For 14 and 15, refer to Priority |
| : | | | | 3 | : | Same as palette 0. * For 14 and 15, refer to Priority |
| 7AH | | | | 3 | 13 | Same as palette 0. * For 14 and 15, refer to Priority |
| 7CH | | | | 3 | 14 | Same as palette 0. * For 14 and 15, refer to Priority |
| 7EH | | | | 3 | 15 | Same as palette 0. * For 14 and 15, refer to Priority |

[TN: the BLUE, GREEN and RED columns are empty in the source. "BRG" is printed in this order. Palette and remarks are one merged cell per palette.]

<!-- page 74 -->
<!-- printed page 68 -->

The relation between the R, G, B bits and the display color is as follows.

[Figure: three step charts, one above the other. In each chart the horizontal axis is labeled "R2-R0" with the values 0 1 2 3 4 5 6 7, and the vertical axis (a line at the right side) is the output level, from "Min" (bottom dotted line) to "Max" (top dotted line). A third dotted line marks the middle between Min and Max. Each chart is labeled "R output (same for G and B)". The label "Output level" is printed next to the axis of the first chart. No numeric output levels are printed. In each chart the level rises by one equal step from each value to the next.]

| Chart | Label | Level at R2-R0 = 0 | Level at R2-R0 = 7 |
|---|---|---|---|
| 1 (top) | (no state label) | Min | Max |
| 2 (middle) | Shadow state | Min | Middle line |
| 3 (bottom) | Highlight state | Middle line | Max |

In chart 1 the middle line lies between the levels for 3 and 4.

Levels as drawn, in fractions of the distance from Min (0) to Max (1):

| R2-R0 | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|---|
| Chart 1 (no state label) | 0 | 2/14 | 4/14 | 6/14 | 8/14 | 10/14 | 12/14 | 1 |
| Chart 2 (shadow state) | 0 | 1/14 | 2/14 | 3/14 | 4/14 | 5/14 | 6/14 | 1/2 |
| Chart 3 (highlight state) | 1/2 | 8/14 | 9/14 | 10/14 | 11/14 | 12/14 | 13/14 | 1 |

[TN: the fractions are measured from the drawing; the source prints no numbers for them. "Max" is printed at the right, level with the top dotted line. "Min" is printed at the left under "R2-R0", slightly below the bottom dotted line. The middle dotted line has no label. In chart 3 a vertical line is drawn from Min up to the middle line at the left edge of value 0.]

<!-- page 75 -->
<!-- printed page 69 -->

### Section 13 Interlace mode

The raster scan mode can be changed by the setting of LSM0 and LSM1 (register #12).

| LSM1 | LSM0 | Raster scan mode |
|---|---|---|
| 0 | 0 | Non-interlace mode |
| 0 | 1 | In interlace mode, the same pattern is displayed on the rasters of the even field and the odd field. (Interlace 1) |
| 1 | 1 | In interlace mode, different patterns are displayed on the rasters of the even field and the odd field. (Interlace 2) |

[TN: the table has no row for LSM1=1, LSM0=0.]

In non-interlace mode and interlace 1, one cell is defined as 8*8 pixels; in interlace 2, one cell is defined as 8*16 pixels. For display, one cell is 8*8 pixels in non-interlace mode and 8*16 pixels in the interlace modes.

In every case, the number of cells in one screen does not change.

Depending on the type of display, interlaced display may cause severe jitter in the vertical direction, so take care when using it.

<!-- page 76 -->
<!-- printed page 70 -->

[Figure: three grids titled "Non-interlace", "Interlace 1" and "Interlace 2". Each grid has 8 vertical lines (pixel columns, not numbered) and 8 horizontal lines numbered 0 to 7. Marks: filled square = 1st field, filled circle = 2nd field. Squares lie on the horizontal lines; circles lie halfway between a line and the next one (below line 7 for the last). In the diagrams below, # = square (1st field), o = circle (2nd field), . = no mark.]

Non-interlace

```
0   # . . . # . . .
1   # # . # # . . .
2   # . # . # . . .
3   # . . . # # # .
4   # . . . # . . #
5   . . . . # . . #
6   . . . . # . . #
7   . . . . # # # .
```

Interlace 1

```
0   # . . . # . . .
    o . . . o . . .
1   # # . # # . . .
    o o . o o . . .
2   # . # . # . . .
    o . o . o . . .
3   # . . . # # # .
    o . . . o o o .
4   # . . . # . . #
    o . . . o . . o
5   . . . . # . . #
    . . . . o . . o
6   . . . . # . . #
    . . . . o . . o
7   . . . . # # # .
    . . . . o o o .
```

Interlace 2

```
0   # . . . # . . .
    o o . o o . . .
1   # . # . # . . .
    o . . . o o o .
2   # . . . # . . #
    . . . . o . . o
3   . . . . # . . #
    . . . . o o o .
4   . . . . . . . .
    . o . . . o o .
5   # # . . # . . #
    . o . . o . . .
6   . # . . # # # .
    . o . . o . . o
7   # # # . . # # .
    . . . . . . . .
```

Legend:

- Filled square: 1st field
- Filled circle: 2nd field

<!-- page 77 -->
<!-- printed page 71 -->

## 3. Compatibility of the compatible mode

In the MARKIII & MS (MasterSystem) compatible mode, the Mega Drive differs from the originals in the following points.

### MARKIII (MS-JAPAN)

#### No OS-ROM is installed.

The selection of ROM cartridge/card is done by hardware, as on the MARKIII.
The START UP SLOT number is not written to 0C000H.
The START UP demonstration is not performed.

#### No FM sound source is installed.

The FM sound source (OPLL) was standard on the MS-JAPAN and could be installed as an option on the MARKIII. On the Mega Drive it can be connected, but there are no plans for an option.

Regard the Japanese specification Mega Drive as a MARKIII with the joystick ports of the MS-JAPAN, or as an MS-JAPAN without the FM sound source and OS-ROM.

#### VDP registers #11-#23 cannot be written unless BIT2 of register #1 is set to "1".

- To prevent malfunction in MKIII mode, registers #11-#23 are masked.
- The MKIII uses registers #0 to #10.
- BIT2=1 of register #1 indicates Mega Drive mode.
- The registers are set to "0" at power-on.

### MS

#### No OS-ROM is installed.

The RAM at 0C000H-0DFFFH is not ZERO CLEARed.
On hardware version 0, the START UP SLOT number is not written to 0C000H.
The START UP demonstration is not performed.

#### No FM sound source is installed.

The FM sound source (OPLL) could be installed as an option on the MS. On the Mega Drive it can be connected, but there are no plans for an option.

Regard the overseas specification Mega Drive as an MS without the OS-ROM.

### RAM board

In the MARKIII & MS compatible mode of the Mega Drive, development RAM boards that use D-RAM cannot be used because of a refresh problem. The board that cannot be used is the D-RAM board for 4M development.
The other development boards use S-RAM, so they can be used without problems.

<!-- page 78 -->
<!-- printed page 72 -->

## 4. System I/O

The system I/O area of the Mega Drive is assigned from $A00000. It contains the memory area and control of the Z80, which is the sub CPU, the I/O ports, and so on.

### Section 1 VERSION NO.

Shows the current state and version of the system.

| Address | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| $A10001 | MODE | VMOD | DISK | RSV | VER3 | VER2 | VER1 | VER0 |

| Bit | Access | Value | Meaning |
|---|---|---|---|
| MODE | (R ) | 0 | Domestic specification |
| MODE | (R ) | 1 | Overseas specification |
| VMOD | (R ) | 0 | NTSC specification, CPU clock 7.67Mhz |
| VMOD | (R ) | 1 | PAL specification, CPU clock 7.60Mhz |
| DISK | (R ) | 0 | FDD unit connected |
| DISK | (R ) | 1 | FDD unit not connected |
| RSV | (R ) | | Currently unused |
| VER3-0 | (R ) | | Shows the version of the Mega Drive as $0-$F. The current hardware version is $0. |

[TN: the column headings of the tables on this page, and the bit numbers, are not printed; the headings are added.]

### Section 2 I/O ports

The Mega Drive has three general-purpose I/O ports: CTRL1, CTRL2 and EXP.
The ports differ only in the shape of the connector; functionally they are identical.
The operating modes of the I/O ports are parallel, serial and INT input. To control them there are five registers for each port, as follows.

| Register | Description | Access |
|---|---|---|
| DATA | (Parallel data) | R/W |
| CTRL | (Parallel control) | R/W |
| S-CTRL | (Serial control) | R/W |
| TxDATA | (Txd data) | R/W |
| RxDATA | (Rxd data) | R |

<!-- page 79 -->
<!-- printed page 73 -->

The relation between the registers is as follows.

[Figure: block diagram of one I/O port. A large frame (open at the left) contains the registers and blocks; a second frame at the right (open at the right) is the connector, labeled "JS CON (CTRL1) (CTRL2) (EXP)". No arrowheads are drawn.]

Data lines (thick solid lines), from register bit to connector pin:

| Register bit | Blocks on the line | Connector pin | Handwritten |
|---|---|---|---|
| DATA D0 | I/O | UP | |
| DATA D1 | I/O | DOWN | |
| DATA D2 | I/O | LEFT | |
| DATA D3 | I/O | RIGTH | |
| DATA D4 | I/O, then P/S | TL | [Handwritten: b] |
| DATA D5 | I/O, then P/S | TR | [Handwritten: c] |
| DATA D6 | I/O | TH | [Handwritten: a] |

[TN: "RIGTH" is printed like this, a misprint for RIGHT.]

Other connections:

| From | Line type | To |
|---|---|---|
| CTRL | Hatched line | The column of I/O blocks (from below), and INT (from above) |
| HL pin | Thin line | INT (left side) |
| D6/TH line, between the I/O block and the connector | Thin line | INT (from above) |
| S-CTRL | Hatched line | INT (from below), P>S (from above), S>P (from above), P/S of the TR line (from below), P/S of the TL line (from below) |
| INT (right side) | Thin line | S>P (from above) |
| RxDATA | Thick solid line | S>P (left side) |
| S>P (right side) | Thick solid line | P/S of the TR line (from below) |
| TxDATA | Thick solid line | P>S (left side) |
| P>S (right side) | Thick solid line | P/S of the TL line (from below) |

[TN: the source does not explain the line types and draws no signal directions. "From" and "To" only name the two ends of each line.]

Legend:

- I/O : Input/output switching
- P/S : Parallel/serial mode switching
- INT : Interrupt control
- S>P : Serial-parallel conversion
- P>S : Parallel-serial conversion

<!-- page 80 -->
<!-- printed page 74 -->

The mapping is as follows.

| Address | Register |
|---|---|
| $A10003 | DATA 1 ( CTRL1 ) |
| $A10005 | DATA 2 ( CTRL2 ) |
| $A10007 | DATA 3 ( EXP ) |
| $A10009 | CTRL 1 |
| $A1000B | CTRL 2 |
| $A1000D | CTRL 3 |
| $A1000F | TxDATA 1 |
| $A10011 | RxDATA 1 |
| $A10013 | S-CTRL 1 |
| $A10015 | TxDATA 2 |
| $A10017 | RxDATA 2 |
| $A10019 | S-CTRL 2 |
| $A1001B | TxDATA 3 |
| $A1001D | RxDATA 3 |
| $A1001F | S-CTRL 3 |

Both byte and word access are possible, but for a word the lower byte is valid.

DATA shows the state of each port.
The input/output direction of each bit is set with CTRL and S-CTRL.

| Register | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| DATA | PD7 | PD6 | PD5 | PD4 | PD3 | PD2 | PD1 | PD0 |

| Bit | Access | Pin | Handwritten |
|---|---|---|---|
| PD7 | (RW) | | [Handwritten: Pause] |
| PD6 | (RW) | TH | [Handwritten: a] |
| PD5 | (RW) | TR | [Handwritten: c] |
| PD4 | (RW) | TL | [Handwritten: b] |
| PD3 | (RW) | RIGHT | |
| PD2 | (RW) | LEFT | |
| PD1 | (RW) | DOWN | |
| PD0 | (RW) | UP | |

[TN: nothing is printed for the pin of PD7. The column headings of the tables on this page are not printed.]

<!-- page 81 -->
<!-- printed page 75 -->

CTRL specifies the input/output direction of each corresponding port and the interrupt control of TH.

| Register | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| CTRL | INT | PC6 | PC5 | PC4 | PC3 | PC2 | PC1 | PC0 |

| Bit | Access | Value | Meaning |
|---|---|---|---|
| INT | (RW) | 0 | TH-INT prohibited |
| INT | (RW) | 1 | TH-INT permitted |
| PC6 | (RW) | 0 | PD6 input mode |
| PC6 | (RW) | 1 | PD6 output |
| PC5 | (RW) | 0 | PD5 input mode |
| PC5 | (RW) | 1 | PD5 output |
| PC4 | (RW) | 0 | PD4 input mode |
| PC4 | (RW) | 1 | PD4 output |
| PC3 | (RW) | 0 | PD3 input mode |
| PC3 | (RW) | 1 | PD3 output |
| PC2 | (RW) | 0 | PD2 input mode |
| PC2 | (RW) | 1 | PD2 output |
| PC1 | (RW) | 0 | PD1 input mode |
| PC1 | (RW) | 1 | PD1 output |
| PC0 | (RW) | 0 | PD0 input mode |
| PC0 | (RW) | 1 | PD0 output |

S-CTRL is the mode switching, baud rate, serial status and so on of each port.

| Register | | | | | | | | |
|---|---|---|---|---|---|---|---|---|
| S-CTRL | BPS1 | BPS0 | SIN | SOUT | RINT | RERR | RRDY | TFUL |

| Bit | Access | Value | Meaning |
|---|---|---|---|
| SIN | (RW) | 0 | TR - parallel mode |
| SIN | (RW) | 1 | TR - serial IN |
| SOUT | (RW) | 0 | TL - parallel mode |
| SOUT | (RW) | 1 | TL - serial OUT |
| RINT | (RW) | 0 | RxdREADY interrupt prohibited |
| RINT | (RW) | 1 | RxdREADY interrupt permitted |
| RERR | (R ) | 0 | |
| RERR | (R ) | 1 | RxdERROR |
| RRDY | (R ) | 0 | |
| RRDY | (R ) | 1 | RxdREADY |
| TFUL | (R ) | 0 | |
| TFUL | (R ) | 1 | TxdFULL |

| BPS1 | BPS0 | bps |
|---|---|---|
| 0 | 0 | 4800 |
| 0 | 1 | 2400 |
| 1 | 0 | 1200 |
| 1 | 1 | 300 |

[TN: the column headings of the tables on this page are not printed, except those of the BPS1/BPS0/bps table. For value 1 of PC6-PC0 the source prints only "output" (without the bit name and without "mode"), and for value 1 of SIN and SOUT only "serial IN" and "serial OUT"; the "PDn", "TR -" and "TL -" are repeated from the line above. Nothing is printed for value 0 of RERR, RRDY and TFUL. The access type of BPS1 and BPS0 is not printed.]

<!-- page 82 -->
<!-- printed page 76 -->

### Section 3 MEMORY MODE

The Mega Drive can generate a refresh signal for D-RAM internally, and can output the chip select of the ROM cartridge area to match the timing for D-RAM.
For example, when a development D-RAM board is inserted in the cartridge slot and used, set this to D-RAM mode.
At POWER ON RESET it is in ROM mode.

Only D8 of address $A11000 is valid, and it is WRITE ONLY.

| Address | Bit | Access | Value | Meaning |
|---|---|---|---|---|
| $A11000 | D8 | ( W) | 0 | ROM mode |
| $A11000 | D8 | ( W) | 1 | D-RAM mode |

$A11000 can also be accessed by byte.

### Section 4 Z80 control

#### Z80 BUSREQ

When the 68000 accesses the Z80 area, stop the operation of the Z80 before the access, so that no access conflict occurs. The Mega Drive uses the method of issuing a bus request to stop the operation of the Z80.
At POWER ON RESET, BUSREQ is applied to the Z80.

| Address | Bit | Access | Value | Meaning |
|---|---|---|---|---|
| $A11100 | D8 | ( W) | 0 | BUSREQ release |
| $A11100 | D8 | ( W) | 1 | BUSREQ request |
| $A11100 | D8 | (R ) | 0 | Z80 operation stopped, access possible |
| $A11100 | D8 | (R ) | 1 | Z80 operating |

To access the Z80 area, proceed as follows.

- (1) Write $0100 to $A11100 as a word
- (2) Confirm that D8 of $A11100 becomes 0
- (3) Access the Z80 area
- (4) Write $0000 to $A11100 as a word

$A11100 can also be accessed by byte.

#### Z80 RESET

The 68000 can apply a reset to the Z80.
At POWER ON RESET, RESET is applied to the Z80.

| Address | Bit | Access | Value | Meaning |
|---|---|---|---|---|
| $A11200 | D8 | ( W) | 0 | RESET request |
| $A11200 | D8 | ( W) | 1 | RESET release |

$A11200 can also be accessed by byte.

[TN: the column headings of the tables on this page are not printed.]

<!-- page 83 -->
<!-- printed page 77 -->

### Section 5 Z80 area

The Z80, which is the sub CPU, is mapped from $A00000.
Seen from the 68000, the memory map is as follows.

| Start address | Area |
|---|---|
| $A00000 | SOUND RAM |
| $A02000 | Use prohibited |
| $A04000 | SOUND CHIP |
| $A04004 | Use prohibited |
| $A06000 | BANK register |
| $A06002 | Use prohibited |
| $A08000 | Use prohibited |

[TN: the end address of the last area and the column headings are not printed.]

#### SOUND RAM

This is the program RAM of the Z80.
The 68000 accesses it by byte.

#### SOUND CHIP

This is the mapping area of the FM sound source (YM2612).
When it is accessed from the 68000, byte access is used because of a timing problem.

#### BANK register

When the Z80 accesses the memory area on the 68000 side, it accesses it in units of 32K bytes.
This register sets which bank is accessed in that case.
The register cannot be set from the 68000. Also, do not access the Z80 bank memory area with the 68000.

<!-- page 84 -->
<!-- printed page 78 -->

#### Setting method

When the Z80 side accesses addresses on the 68000 side, the whole space can be accessed by dividing it into banks.
The bank is set by writing 9 times to bit 0 of address 6000 (Z80 address). These 9 bits correspond to addresses 15-23 of the 68000, as shown below.

[Figure: three parts, from left to right: the Z80 memory map, a second map that starts at 6000, and the bank bit diagram. No line connects the two maps.]

[TN: the column headings of the tables on this page and the titles "Z80 memory map" and "Map of the area from 6000" are not printed.]

Z80 memory map (left):

| Start address | Area |
|---|---|
| 0000 | S_RAM |
| (not printed) | (blank) |
| 4000 | SOUND |
| (not printed) | Others |
| 8000 | BANK 68000 |

Map of the area from 6000 (middle):

| Start address | Area |
|---|---|
| 6000 | BANK |
| (not printed) | (blank) |
| 7F11 | VDP |

Bank bits (right), titled "68000 address". A row of 9 empty boxes, the leftmost labeled A23 and the rightmost labeled A15:

| A23 | | | | | | | | A15 |
|---|---|---|---|---|---|---|---|---|
| | | | | | | | | |

A line leads from below the A15 box to the top of the following table:

| Write | Address bit |
|---|---|
| 1st time | A23 |
| 2nd time | A22 |
| 3rd time | A21 |
| 4th time | A20 |
| 5th time | A19 |
| 6th time | A18 |
| 7th time | A17 |
| 8th time | A16 |
| 9th time | A15 |

[Handwritten: a vertical double-headed arrow along the right side of this table, from A23 to A15, with one character next to it, possibly the kanji for "reverse" [unclear]]

<!-- page 85 -->
<!-- printed page 79 -->

## 5. VRAM mapping

The following tables and pattern generators are allocated in VRAM. Of these, the pattern generator table and the sprite generator table have a base address fixed at 0000H, but the other base addresses can be placed freely in VRAM by setting the VDP registers. The areas can also overlap, so for example a table can be shared between a scroll plane and the window.

| Table | Size | Base address |
|---|---|---|
| Scroll A pattern name table | Maximum 8K bytes | Base address is specified with register #2 |
| Scroll B pattern name table | 8K bytes | Base address is specified with register #4 |
| Window pattern name table | Changes with the horizontal resolution | Base address is specified with register #3 |
| H scroll data table | 1K bytes | Base address is specified with register #13 |
| Sprite attribute table | Changes with the horizontal resolution | Base address is specified with register #5 |
| Pattern generator table | | Base address is fixed at 0000H |
| Sprite generator table | | Base address is fixed at 0000H |

[TN: "Maximum" is printed only in the scroll A row; the scroll B row prints "8K bytes" aligned below it, without a ditto mark. The base address text of the rows for registers #4, #3, #13, #5 and of the last row uses ditto marks; "specified with" and "fixed at" are printed only in the first row of each group. The column headings are not printed.]

1K bytes are allocated for the H scroll table, but the part that relates to the display is 896 bytes in vertical 28 cell mode and 960 bytes in vertical 30 cell mode.
For the window pattern name table, an area of 2K bytes is allocated in horizontal 32 cell mode and 4K bytes in horizontal 40 cell mode. For details, refer to the window section.
For the sprite attribute table, an area of 512 bytes is allocated in horizontal 32 cell mode and 1K bytes in horizontal 40 cell mode. However, in horizontal 40 cell mode the part that relates to the display is 640 bytes.

<!-- page 86 -->
<!-- printed page 80 -->

### Setting examples

#### 1. Horizontal 32 cell mode

| Table | Allocated area | Register |
|---|---|---|
| Scroll A pattern name table | 8K bytes from 0C000H | Register #2=$30 |
| Scroll B pattern name table | 8K bytes from 0E000H | Register #4=$07 |
| Window pattern name table | 2K bytes from 0B000H | Register #3=$2C |
| H scroll data table | 1K bytes from 0B800H | Register #13=$2E |
| Sprite attribute table | 512 bytes from 0BE00H | Register #5=$5F |

The free area is used for the pattern generator and sprite generator.

[Figure: VRAM map]

| Start address | Area |
|---|---|
| 00000H | (blank) |
| 0B000H | Window |
| 0B800H | H scroll |
| 0BE00H | Sprite attribute |
| 0C000H | Scroll A |
| 0E000H | Scroll B |

[TN: the end address and the column headings of both tables are not printed. The map draws the H scroll area up to 0BE00H, although the list gives it 1K bytes from 0B800H.]

<!-- page 87 -->
<!-- printed page 81 -->

#### 2. Horizontal 40 cell mode

| Table | Allocated area | Register |
|---|---|---|
| Scroll A pattern name table | 8K bytes from 0C000H | Register #2=$30 |
| Scroll B pattern name table | 8K bytes from 0E000H | Register #4=$07 |
| Window pattern name table | 4K bytes from 0B000H | Register #3=$2C |
| H scroll data table | 2K bytes from 0AC00H | Register #13=$2B |
| Sprite attribute table | 1K bytes from 0A800H | Register #5=$54 |

[TN: "2K bytes" for the H scroll data table is as printed. It does not fit the map below, where the area from 0AC00H to 0B000H is 1K bytes, or the size of 1K bytes given on printed page 79. In the window row the lower part of "0B000H" and "4K bytes" is missing in the scan; the values are still readable, and 0B000H to 0C000H in the map is 4K bytes.]

The free area is used for the pattern generator and sprite generator.

[Figure: VRAM map]

| Start address | Area |
|---|---|
| 00000H | (blank) |
| 0A800H | Sprite attribute |
| 0AC00H | H scroll |
| 0B000H | Window |
| 0C000H | Scroll A |
| 0E000H | Scroll B |

[TN: the end address and the column headings of both tables are not printed.]

<!-- page 88 -->

[Blank page]
