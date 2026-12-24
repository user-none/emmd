# Mega Drive Sound Development Manual (English translation)

English translation of the MEGA DRIVE SOUND Development Manual, PDF
pages 41-47 of the scanned Japanese "MEGADRIVE Sound Tool Materials".

Each page starts with a `<!-- page N -->` marker matching the PDF page
number, so any statement can be checked against the scan. Values that
could not be read with certainty are marked `[unclear]` or `[illegible]`;
translator notes are marked `[TN: ...]`. Values are transcribed as
printed, including misprints.

A later edition (1991-03-17) is part of `Mega Drive Software Development Manual
Complement.md`, PDF pages 27-34. It adds that bank switching cannot be done
from the 68000.

<!-- page 41 -->

MEGA DRIVE SOUND
Development Manual

[stamp: A04062]

-1-

<!-- page 42 -->

Contents

- I. Memory configuration as seen from the Z80
  - (1) Z80 memory map
  - (2) Interrupts
- II. Control of the Z80 from the 68K
  - (1) Starting the Z80
  - (2) Reading and writing data in the Z80 area
- III. Control of the FM sound source
  - (1) Access to the FM chip from the 68K
  - (2) Access to the FM chip from the Z80
- IV. Control of the PSG
  - (1) Access to the PSG from the 68K
  - (2) Access to the PSG from the Z80
- V. Control of the D/A

[stamp: A04062] [stamp, faint: S8610A [unclear]]

This manual is for Mega Drive sound development. In particular, it describes
the memory map and the method of accessing each area. A separate manual has
been prepared for the features of the FM sound source and the PSG, so please
refer to it.

-2-

<!-- page 43 -->

## I. Memory Configuration as Seen from the Z80

### (1) Z80 Map

The memory map is shown on the right. Because I/O is memory-mapped, there is no
I/O map assignment.

As seen from the 68K side, the Z80 covers the area A00000H-A0FFFFH.

The explanation is divided into the program, bank, and memory-mapped I/O areas.

Figure: Z80 memory map, with the heading "Z80 ADDRESS". Addresses on the left
and areas from top to bottom:

| Z80 ADDRESS | Area |
|---|---|
| 0 - 1FFF | S.RAM |
| 1FFF - 4000 | (blank) |
| 4000 | FM |
| (between FM and 6000) | (blank) |
| 6000 | BANK SELECT |
| 7F11 | PSG |
| 8000 - FFFF | BANK AREA |

[TN: The figure prints address labels at the box boundaries only: 0, 1FFF,
4000, 6000, 7F11, 8000, FFFF. The FM box and the blank box below it have no
separate boundary label between them.]

#### 1) Program Area

Program, data, work RAM, etc. use the S-RAM area at 0H-1FFFH.

#### 2) BANK Area and BANK Switching

8000H-FFFFH allows the 68000 memory area to be accessed in 8000H units by BANK
switching. This makes it possible to read cartridge data. However, the 68K-side
RAM area (FF0000H-FFFFFFH) can only be written. When reading 68K memory data
from the Z80 side, the hardware checks so that the BUS does not conflict.
Priority is first-come, first-served. BANK switching is done by writing the 9
bits of 68K address A15-A23 to Z80 address 6000H, one bit at a time, in order
starting from A15.

[stamp: A04062, printed over part of the "(FF0000H-FFFFFFH)" text and the following line]

#### 3) Memory-Mapped I/O Area

- FM sound source area

The FM sound source area is assigned to 4000H-4003H. The FM sound source
consists of two parts of 3 channels each.

-3-

<!-- page 44 -->

| Part | Function | Address |
|---|---|---|
| FM1 (channels 1-3) | Register SELECT | 4000H |
| | Data SEND | 4001H |
| FM2 (channels 4-6) | Register SELECT | 4002H |
| | Data SEND | 4003H |

- PSG area

The PSG is controlled by writing data to 7F11H.

Example) Mapping Z80 8000H to 68K C00000H

| A23 | | | | | | | | A15 |
|---|---|---|---|---|---|---|---|---|
| 1 | 1 | 0 | 0 | 0 [unclear] | 0 [unclear] | 0 | 0 | 0 |

Hex grouping labels printed below the bits: "C" (under A23-A20 group), "0"
(under the middle group), "0" (under A15).

[stamp: A04062, printed over the fifth and sixth bit cells] [stamp, faint: S8610A [unclear]]

Write to Z80-side 6000H, starting from A15, in the order 0, 0, 0, 0, 0, 0, 0, 1, 1.

[Note] (printed shaded)
The BANK switching DATA cannot be read back.

### (2) Interrupts

Only the V interrupt is applied as an interrupt. The FM chip timer interrupts
are not applied. (The V interrupt is generated starting at the beginning of
video V-BLANK, with a length of 1 LINE, approximately 64 us.)

-4-

<!-- page 45 -->

## II. Control of the Z80 from the 68K

### (1) Starting the Z80

The Z80 BUS REQ request and release, and Z80 reset and reset release, are
controlled from the 68K side.

1. Assert BUS REQ. [handwritten: "<- RESET wo kakeru" (apply RESET)]
2. Release BUS RESET. [handwritten, faint: [illegible]]
3. Transfer the program to the Z80 S-RAM.
4. Assert BUS RESET.
5. Release BUS REQ.
6. Release BUS RESET.

> BUS REQUEST
>
> - When asserting BUS REQ:
>   Writing 100H (Word) to A11100H asserts BUS REQ, and the Z80 stops.
> - When releasing BUS REQ:
>   Writing 0H (Word) to A11100H releases it.

[stamp: A04062] [stamp, faint: S8610A [unclear]]

> Z80 RESET
>
> - When resetting:
>   Writing 0H (Word) to A11200H applies a reset to the Z80, and the program counter, registers, etc. are cleared. The Z80 enters a stopped state.
> - When releasing the reset:
>   Writing 100H (Word) to A11200H releases the reset, and the Z80 starts running.
>   (Note) The FM sound source is also reset. A reset state of 26ms is required.

-5-

<!-- page 46 -->

> Checking the BUS ownership state
>
> This can be checked by reading A11100H. For a Byte access, if Bit 0 is 1, the Z80 owns the bus. If 0, BUS REQ has been accepted and the 68K can access.

### (2) Reading and Writing the Z80 Area

When reading or writing data in the Z80 area (A00000H-A07FFFH), always assert
BUS REQ first.

Because the Z80 data BUS is 8 Bit, correct data can only be read or written
with byte accesses.

[stamp, faint: S8610A [unclear], printed over "A00000H-A07FFFH"]

## III. Control of the FM Sound Source

### (1) Access to the FM Chip from the 68K

The FM sound source memory exists in the Z80-side area. Therefore, assert BUS
REQ and then access A04000H-A04003H.

[stamp: A04062, printed over "A04000H"]

### (2) Access to the FM Chip from the Z80

Access the Z80 memory area 4000H-4003H.

## IV. Control of the PSG

### (1) Access to the PSG from the 68K

Write to C00011H in the VDP control area. (Can be accessed regardless of the
Z80 space.)

### (2) Access to the PSG from the Z80

Write to 7F11H in the VDP control area.

-6-

<!-- page 47 -->

## V. Control of the D/A

Because the FM D/A converter (FM register 2AH) is used, channel 6 becomes unusable.

Follow the procedure below. (A Z80 is assumed.)

1. SELECT FM register 2BH and write data 80H, putting channel 6 into D/A mode.
2. SELECT FM register 2AH and write the D/A data.
3. Repeat step 2 for the number of data items.
4. SELECT FM register 2BH and write data 0H, switching channel 6 back to FM mode.

[stamp: A04062] [stamp, faint: S8610A [unclear]]

-7-
