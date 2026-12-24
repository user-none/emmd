# Mega Drive Software Development Manual Complement (English translation)

English translation of the Japanese "Mega Drive Software Development Manual Complement",
Ver 2.0 (1991-03-17), all 84 pages of the scan
`MegaDriveSoftwareDevelopmentManualComplement_JP_1991-03-17.pdf`. It contains the
supplement to the software manual, the sound manual, the YM2612 manual and the
PSG manual.

Each page starts with a `<!-- page N -->` marker matching the PDF page number,
followed by the printed page number if there is one, so any statement can be
checked against the scan. Values are transcribed as printed, including
misprints. Values that could not be read with certainty are marked `[unclear]`
or `[illegible]`, handwritten additions `[Handwritten: ...]`, and translator
notes, including text that is not printed in the original, `[TN: ...]`.

<!-- page 1 -->

# MEGA DRIVE SOFTWARE DEVELOPMENT MANUAL <<COMPLEMENT>>

17. MAR 1991 REVISION

SEGA ENTERPRISES, LTD.

VER2.0

<!-- page 2 -->

[Blank page]

<!-- page 3 -->

## Complement - Table of Contents

| Entry | Page |
|---|---|
| 1. Mega Drive required settings | 1 |
| 1. Section 1: Cartridge data | 1 |
| 1. Section 2: Initial program | 2 |
| 1. Section 3: Notation of external RAM information | 3 |
| 1. Section 4: Notation of ID modem information | 4 |
| 1. Section 5: How to take the checksum | 5 |
| 2. VDP setting data | 6 |
| 3. Settings for maintaining compatibility during MD development | 7 |
| 4. 68000 instructions and peripherals | 8 |
| 4. Section 1: The VDP and 68000 instructions | 8 |
| 4. Section 2: Joystick, peripherals | 9 |
| 4. Section 2: ID code | 9 |
| 4. Section 2: Peripherals | 10 |
| 4. Section 2: JOY PAD | 12 |
| 5. Cautions when creating software | 14 |
| 5. Section 1: When the Z80 cannot correctly access the 68000 side bus | 14 |
| 5. Section 2: When H_INT and V_INT are used in an MD program | 15 |
| 5. Section 3: Interrupt problem during communication | 16 |
| 5. Section 4: Cautions when using A, B scroll | 17 |
| 5. Section 5: Other cautions | 17 |
| 5. Section 5: Caution on the MAIN PROGRAM and Z80 BUS requests | 17 |
| 5. Section 5: Caution on sound access | 18 |
| 5. Section 5: About repeated pressing of reset | 18 |
| 5. Section 5: About the control pad and its read PROGRAM | 19 |
| 6. About the MD European version | 20 |
| 6. Section 1: PAL | 20 |
| 6. Section 1: Differences between NTSC and PAL | 20 |
| 6. Section 1: Differences and cautions when creating MD software | 20 |
| 6. Section 2: Vertical 30 cell mode | 21 |
| 7. About backup RAM | 22 |

[TN: The column headings are not printed, and the chapter and section numbers in front of the sub-entries are repeated here for reference. The original prints the section sign and number once, and marks the sub-entries with a diamond or a bullet only.]

<!-- page 4 -->

[Blank page]

<!-- page 5 -->
<!-- printed page 1 -->

## 1. Mega Drive required settings

### Section 1: Cartridge data

In a product, always put the following data (below, the "ID") correctly from address 100H.

| Address | Contents | No. |
|---|---|---|
| 100H | 'SEGA MEGA DRIVE' | 1 |
| 110H | '(C)SEGA 1991.MAR' | 2 |
| 120H | 'domestic game name' | 3 |
| 150H | 'overseas game name' | 4 |
| 180H | 'GM XXXXXXXX-XX' | 5 |
| 18EH | $XXXX | 6 |
| 190H | Control data | 7 |
| 1A0H | $000000, $XXXXXX | 8 |
| 1A8H | $FF0000, $FFFFFF | 9 |
| 1B0H | External RAM information | 10 |
| 1BCH | Modem information | 11 |
| 1C8H | Use prohibited | 12 |
| 1F0H | Supported countries | 13 |

[TN: The tables on this page are plain lists in the original; their column headings are not printed.]

#### Explanation of the above

1. Hardware it runs on -> 'SEGA MEGA DRIVE'
   or -> 'SEGA GENESIS'

2. A 4 character company name or company code goes after (C).

   | Developer | Entry |
   |---|---|
   | In-house, subcontracted | (C)SEGA |
   | Third party | (C)T-XX (company code) |

3. Put in the Japanese game name. (Shift JIS kanji codes are allowed, but put it in ASCII as far as possible.)

4. Put in the overseas game name. (Shift JIS kanji codes are allowed, but put it in ASCII as far as possible.)

5. Cartridge type, product number and version number

   | Item | Contents |
   |---|---|
   | Cartridge type | Game: GM |
   | Cartridge type | Education: AI |
   | Product number | Decided for each game. |
   | Version | Raise it when there was a change at the product level. |

6. Check sum (see "How to take the CHECK SUM")

7. I/O use support information

   | Device | Code |
   |---|---|
   | Joystick for MK III | O |
   | Joystick for MD | J |
   | Keyboard | K |
   | Serial (RS232C) | R |
   | Printer | P |
   | Tablet | T |
   | Trackball | B |
   | Paddle controller | V |
   | FDD | F |
   | CDROM | C |
   | Analog joystick | A |

   [TN: The MK III code is a single round glyph. Its width matches the letter O of "CDROM" and not the digit 0 of the addresses, so it is read as the letter O.]

<!-- page 6 -->
<!-- printed page 2 -->

8. ROM capacity: start address, end address

   | ROM size | Entry |
   |---|---|
   | For 2M | $000000, $03FFFF |
   | For 4M | $000000, $07FFFF |

9. RAM capacity: fixed -> $FF0000, $FFFFFF

10. External RAM information: see a later page

11. Modem information: see a later page

12. Use prohibited: fill with spaces.

13. Supported country data

    | Country | Code |
    |---|---|
    | Japan | J |
    | America | U |
    | Europe | E |

[TN: The tables on this page are plain lists in the original; their column headings are not printed.]

\* Note \* Always put spaces in the unused addresses.

- The data in the ID is used when the product is checked, so put it in accurately.
- Always put in the ID and the initial program (see section 2) from the check sample stage.

### Section 2: Initial program

To make the state of every MEGA DRIVE unit equal at power on, and to perform the hardware security, the things that must be done at reset, and so on, always put the initial program (ICD_BLK4.PRG, see the sample program) in the product.

Always put this program in from the program start, without any change whatsoever. [TN: this sentence is underlined in the original.]

(Note that anything where it has been changed, or where it is not placed from the program start, cannot be released.)

<!-- page 7 -->
<!-- printed page 3 -->

### Section 3: Notation of external RAM information

```
1B0H:    dc.b    'RA',%1x1yz000,%abcdefgh
1B4H:    dc.l    start_address,end_address
```

[TN: "start_address" and "end_address" are printed in Japanese. The tables on this page are plain lists in the original; their column headings are not printed.]

#### x: data retention

| x | Type | Description |
|---|---|---|
| 1 | Nonvolatile | Backup, EEPROM and so on: the data does not disappear when the power is turned off. |
| 0 | Volatile | The data disappears when the power is turned off. |

#### yz: data size

| yz | Size | Description |
|---|---|---|
| 10 | Even bytes (D15-D8) | |
| 11 | Odd bytes (D7-D0) | |
| 00 | Word | |
| 01 | Other | Serial access EEPROM, RAM with a 4 bit data bus, and so on |

#### abc: type of device used

| abc | Device |
|---|---|
| 000 | |
| 001 | SRAM |
| 010 | EEPROM |
| 011 | |
| 100 | |
| 101 | |
| 110 | |
| 111 | |

#### defgh: spare, set to 0

#### start_address, end_address

The addresses where the RAM is mounted, or the area of the control port.

#### Notation examples

8k backup RAM cartridge

```
+
+  Memory     SRAM backup
+  Odd bytes only
+  Capacity   8K bytes
+  Address    $200001,$203fff
+

   dc.b    'RA',%11111000,%00100000
   dc.l    $200001,$203fff
```

EEPROM cartridge (for modem)

The EEPROM for the modem is serial access, so the data size is "other". Also, the data in an EEPROM does not disappear when the power is turned off, so the data retention is 1. The address is that of the control port, $200001.

```
+
+  Memory     EEPROM
+  Serial access
+  Capacity   1K bit (128x8)
+  Address    $200001,$200001
+

   dc.b    'RA',%11101000,%01000000
   dc.l    $200001,$200001
```

<!-- page 8 -->
<!-- printed page 4 -->

### Section 4: Notation of ID modem information

```
1BCH:    'MO','company name','xx,y','zz'
```

[TN: The tables on this page are plain lists in the original; their column headings are not printed.]

#### Company name

The same as the company name or company code that is entered from 110H.

#### xx: game No.

Communication is possible if this No. is the same.

| xx | Game |
|---|---|
| 00 | TELTEL Stadium |
| 01 | TELTEL Mahjong |
| 02 | Mega Answer |
| 03 | SEGA NET GAME |

#### y: Version no.

#### zz: modem information

| zz | Meaning |
|---|---|
| 00 | Japan only - no microphone |
| 10 | Japan only - with microphone |
| 20 | Overseas only - no microphone |
| 30 | Overseas only - with microphone |
| 40 | Common to Japan and overseas - no microphone |
| 50 | Common to Japan and overseas - with microphone |
| 60 | Japan no microphone, overseas with microphone |
| 70 | Japan with microphone, overseas no microphone |
| 80 | |
| 90 | |

#### Notation examples

(1) Suppose SEGA releases a baseball game "A-I-U-E-O" for Japan only, with microphone support. The modem information is then

```
1BCH:  'MO','SEGA','00,0','10'
```

(2) Some time later the company TOTO (third party / company code = T-00) released the software "KA-KI-KU-KE-KO", a game for Japan only with microphone support, which can also communicate with "A-I-U-E-O" of (1). The modem information is then

```
1BCH:  'MO','T-00','00,1','10'
```

xx is common, and the version y changes.
Because xx is common, it is known that (1) and (2) can communicate.

\*\* The game No. and the Version no. are managed by SEGA.

<!-- page 9 -->
<!-- printed page 5 -->

### Section 5: How to take the checksum

A program that finds the checksum is given below. Here 0FF8000H, which is in RAM space, was chosen for now as the program start.

First fill the capacity of the game with -1 (0FFH), and after that load the whole program. Next load this program (the checksum program too) and run it from 0FF8000H. After a while, stop the program. The lower word of data register 0 (d0) at this time is the checksum value. It is probably better to have released any breaks on memory beforehand.

Also when burning the ROM, first fill the capacity of the game with -1 (0FFH).

```
end_addr        equ     $1a4
        org     -$8000

start:
                lea     end_addr,a0
                move.l  (a0),d1
                addq.l  #$1,d1
                movea.l #$200,a0
                sub.l   a0,d1
                asr.l   #1,d1                   ; counter
                move    d1,d2
                subq.w  #$1,d2
                swap    d1
                moveq   #$0,d0
        ?l2:
                add     (a0)+,d0
                dbra    d2,?l2
                dbra    d1,?l2
                nop
                nop
                nop
                nop
                nop
                nop
                nop
        ?le:
                nop
                nop
                bra.b   ?le
```

<!-- page 10 -->
<!-- printed page 6 -->

## 2. VDP setting data

Always keep the parts below fixed.

(40 cell mode, NTSC mode)

| Register | | | | | | | | | Mark |
|---|---|---|---|---|---|---|---|---|---|
| R0 | 0 | 0 | 0 | | 0 | 1 | 0 | 0 | |
| 1 | 0 | | | | 0 | 1 | 0 | 0 | |
| 2 | 0 | 0 | | | | 0 | 0 | 0 | |
| 3 | 0 | 0 | | | | | | 0 | |
| 4 | 0 | 0 | 0 | 0 | 0 | | | | |
| 5 | 0 | | | | | | | | |
| 6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | |
| 7 | 0 | 0 | | | | | | | |
| 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | |
| 9 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | |
| 10 | | | | | | | | | |
| 11 | 0 | 0 | 0 | 0 | 0 | | | | |
| 12 | 1 | 0 | 0 | 0 | | | | 1 | |
| 13 | 0 | 0 | | | | | | | |
| 14 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | |
| 15 | | | | | | | | | |
| 16 | 0 | 0 | | | 0 | 0 | | | |
| 17 | | 0 | 0 | | | | | | |
| 18 | | 0 | 0 | | | | | | |
| 19 | | | | | | | | | [star] |
| 20 | | | | | | | | | [star] |
| 21 | | | | | | | | | [star] |
| 22 | | | | | | | | | [star] |
| 23 | | | | | | | | | [star] |

[TN: The original prints no column headings and no bit numbers; "Register" and "Mark" are supplied. A dotted line separates the fourth and the fifth column. Empty cells are empty in the original. The star is printed once, on a bracket that covers rows 19 to 23.]

[star] Set the DMA registers so that only memory that exists is accessed. Do not use techniques that make use of images and the like. [TN: "image" is printed as a loanword without explanation; from the preceding sentence it probably means mirrored memory.]

<!-- page 11 -->
<!-- printed page 7 -->

## 3. Settings for maintaining compatibility during MD development

#### 68000 side (ER-ICE, 178, 378 alike), in I1 mode

[TN: A stamp touches the digit after "I", but its full height vertical stroke is visible and reads as 1. The column headings of the tables on this page are not printed, except "STEP".]

(1) For a cartridge

| Command | Description |
|---|---|
| MA 0000000,0FFFFFF=NO | (specify the whole area as NO MEMORY) |
| MA 0000000,007FFFF=US | (specify only the needed part of the D-RAM area) |
| MA 0A00000,0A01FFF=US | (Z80 S-RAM area) |
| MA 0A04000,0A04FFF=US | (FM sound source area) |
| MA 0A10000,0A11FFF=US | (I/O and Z80 control) |
| MA 0C00000,0C00FFF=US | (VDP and SOUND control) |
| MA 0FF0000,0FFFFFF=US | (WORK-RAM area) |

[TN: item (1) is the only numbered item; no (2) is printed.]

[Note] When using the WRITE-PROTECT function of the D-RAM board

| STEP | Command | Description |
|---|---|---|
| 1. | MA 0A13000,0A13FFF=US | |
| 2. | E 0A130F0=XXXX | (set or release) |
| 3. | MA 0A13000,0A13FFF=NO | |

It is convenient to define the above steps as a MACRO (names such as WE, WP are good).

#### Z80 side (178, 278, 378 alike), in I2 mode

| Command | Description |
|---|---|
| MA 00000,0FFFF=NO | (specify the whole area as No MEMORY) |
| MA 00000,01FFF=US | (Z80 S-RAM area) |
| MA 04000,043FF=US | (YM2612 area) |
| MA 06000,063FF=US | (BANK Reg. area) |
| MA 07C00,07FFF=US | (PSG on the VDP side) |
| MA 08000,0FFFF=US | (68000 memory area) |

<!-- page 12 -->
<!-- printed page 8 -->

## 4. 68000 instructions and peripherals

### Section 1: The VDP and 68000 instructions

The MEGA Drive does not support the TAS instruction.
The TAS instruction tests and sets the byte operand specified by the effective address field. When this instruction is executed the test completes, but the write of the set is ignored.

In VRAM access, a READ operation in WRITE mode and a WRITE operation in READ mode are not possible.

- In VRAM access, when a READ operation is done in WRITE mode, the VDP stops the 68000. (The VDP does not return DTACK to the 68000.)
- In VRAM access, when a WRITE operation is done in READ mode, only the VRAM access address advances; the write to VRAM is not done.

For these reasons, do not use the destination of the following instructions for access to VRAM.

#### Example: CLR instruction

The CLR instruction READs the target memory and then goes to WRITE 0.
A READ access occurs in the VRAM WRITE access mode, so the VDP stops the 68000.

#### Others

| Instructions | Group |
|---|---|
| CLR, NBCD, NEG, NEGX, NOT, Scc, TAS | (single operand instructions) |
| BCHG, BSET, BCLR | (BIT manipulation instructions) |
| ASR, ASL, LSR, LSL, ROR, ROL, ROXR, ROXL | (shift, rotate instructions) |
| ADDI, ADDQ, ANDI, CMPI, EORI, ORI, SUBI, SUBQ | (immediate instructions) |

(The above instruction groups cannot be used for VRAM access, because both a READ and a WRITE exist for one destination.)

[TN: The column headings of the table are not printed. CMPI is printed in this list although a compare does not write its destination.]

<!-- page 13 -->
<!-- printed page 9 -->

### Section 2: Joystick, peripherals

Besides the joystick, various peripherals connect to the I/O ports. They have their own ID codes, and by examining the ID code from the CPU it is possible to determine what kind of device is connected to the port. Note, however, that among the peripherals for the MARK3 & MS there are some that cannot be determined with this method.

#### ID code

The ID code is expressed by the OR (logical sum) of PD3 and PD2, and of PD1 and PD0, of DATA1, 2, 3 of the I/O ports that correspond to the external connectors CTRL1, CTRL2, EXT.
Specifically, the TH pin is put in output mode, and the code is expressed as follows by the data when 1 is output and the data when 0 is output.

```
ID3=(PD6=1) AND (PD3 OR PD2)
ID2=(PD6=1) AND (PD1 OR PD0)
ID1=(PD6=0) AND (PD3 OR PD2)
ID0=(PD6=0) AND (PD1 OR PD0)
```

The relation between the ID codes and the peripherals is as follows.

| Device name | ID3 | ID2 | ID1 | ID0 | |
|---|---|---|---|---|---|
| Old joystick (2TRIG) | 1 | 1 | 1 | 1 | ($F) |
| Not defined | 1 | 1 | 1 | 0 | ($E) |
| New joystick (3TRIG) | 1 | 1 | 0 | 1 | ($D) |
| SEGA RESERVED | 1 | 1 | 0 | 0 | ($C) |
| Not defined | 1 | 0 | 1 | 1 | ($B) |
| SEGA RESERVED | 1 | 0 | 1 | 0 | ($A) |
| Not defined | 1 | 0 | 0 | 1 | ($9) |
| Not defined | 1 | 0 | 0 | 0 | ($8) |
| Not defined | 0 | 1 | 1 | 1 | ($7) |
| Not defined | 0 | 1 | 1 | 0 | ($6) |
| SEGA RESERVED | 0 | 1 | 0 | 1 | ($5) |
| Not defined | 0 | 1 | 0 | 0 | ($4) |
| Not defined | 0 | 0 | 1 | 1 | ($3) |
| Not defined | 0 | 0 | 1 | 0 | ($2) |
| Not defined | 0 | 0 | 0 | 1 | ($1) |
| SEGA RESERVED | 0 | 0 | 0 | 0 | ($0) |

<!-- page 14 -->
<!-- printed page 10 -->

#### Peripherals

#### ID=$F: old joystick

The joystick supplied as standard with the MARK3 & MS has a 4 direction switch and A, B triggers.
The switches correspond as follows. Each switch becomes 0 when pressed.

| | CTRL1 | CTRL2 | EXT. |
|---|---|---|---|
| CTRL | $A10009 | $A1000B | $A1000D |
| DATA | $A10003 | $A10005 | $A10007 |

| | PD7 | PD6 | PD5 | PD4 | PD3 | PD2 | PD1 | PD0 |
|---|---|---|---|---|---|---|---|---|
| CTRL | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| DATA | * | * | TB | TA | R | L | D | U |

[Figure: outline of the joystick. On the left is a square direction pad with U at the top, L at the left, R at the right, D at the bottom and a dot in the center. To its right are two buttons side by side: TA, then TB.]

```
+------------------------------------+
|  +---------+                       |
|  |    U    |                       |
|  |  L . R  |      +----+  +----+   |
|  |    D    |      | TA |  | TB |   |
|  +---------+      +----+  +----+   |
+------------------------------------+
```

<!-- page 15 -->
<!-- printed page 11 -->

#### ID=$D: new joystick

This is the joystick adopted with the Mega Drive. It consists of a 4 direction switch, A, B, C triggers and start.
The mode is switched by making the TH pin an output and setting 0 or 1.
The switches correspond as follows. Each switch becomes 0 when pressed.

| | CTRL1 | CTRL2 | EXT. |
|---|---|---|---|
| CTRL | $A10009 | $A1000B | $A1000D |
| DATA | $A10003 | $A10005 | $A10007 |

| | | PD7 | PD6 (TH) | PD5 | PD4 | PD3 | PD2 | PD1 | PD0 |
|---|---|---|---|---|---|---|---|---|---|
| | CTRL | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| TH=1 | DATA | * | 1 | TC | TB | R | L | D | U |
| TH=0 | DATA | * | 0 | ST | TA | 0 | 0 | D | U |

[TN: "(TH)" is printed below the PD6 column.]

[Figure: outline of the joystick. On the left is a square direction pad with U at the top, L at the left, R at the right, D at the bottom and a dot in the center. To its right are three buttons in a row, TA, TB, TC, and above TB the button ST.]

```
+------------------------------------------+
|  +---------+             +------+        |
|  |    U    |             |  ST  |        |
|  |  L . R  |             +------+        |
|  |    D    |     +----+  +----+  +----+  |
|  +---------+     | TA |  | TB |  | TC |  |
|                  +----+  +----+  +----+  |
+------------------------------------------+
```

After TH is changed it takes about 1 usec until the data settles. (The time of 2 NOP instructions)

Example: the switch value that appears on PD4 of DATA when TH is changed, and the time difference

[Figure: timing chart with two signals, TH and DATA (PD4). TH starts high, goes low, and later goes high again. DATA (PD4) shows TB while TH is high and TA while TH is low. From each TH edge there is a 1 usec interval, marked by two triangles, in which the data is undefined.]

| | Interval 1 | Interval 2 | Interval 3 | Interval 4 | Interval 5 |
|---|---|---|---|---|---|
| TH | high | low | low | high | high |
| DATA (PD4) | TB | undefined | TA | undefined | TB |
| Length | | 1 usec | | 1 usec | |

[TN: The table restates the chart; the interval numbers and the "Length" label are not printed.]

<!-- page 16 -->
<!-- printed page 12 -->

#### JOY PAD

The button operation of the JOY PAD is determined by reading the DATA of the I/O addresses $A10003 and $A10005 through CONTROL1 and CONTROL2.
CONTROL1, 2 carry 7 bits, D6-D0, of the I/O, but there are 8 buttons, so the D6 bit is used as a select and the buttons are read in two passes.

\*\* SAMPLE PROGRAM \*\*

```
MOVE.B  #$40,$A10009     ;D5-D0 of CONTROL1 are input.
                         ;D6 (select bit) is set to output
MOVE.B  #$40,$A10003     ;output 1 to D6 (select C, B, right, left, down, up)
NOP
NOP
MOVE.B  $A10003,D0       ;read the value of D5-D0 into REG. D0
MOVE.B  #$00,$A10003     ;output 0 to D6 (select START, A, down, up)
NOP
NOP
MOVE.B  $A10003,D1       ;read the value of D5-D0 into REG. D1
```

\* Each button outputs 0 when it is pressed.

Register values after the PROGRAM is run

| DATA REG | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| REGISTER D0 | 0 | 1 | C button | B button | RIGHT | LEFT | DOWN | UP |
| REGISTER D1 | 0 | 0 | START | A button | 0 | 0 | DOWN | UP |

HC157 logic

| Input S | Input G | Output Yx |
|---|---|---|
| X | 1 | -Z- |
| 0 | 0 | Ax |
| 1 | 0 | Bx |

<!-- page 17 -->
<!-- printed page 13 -->

#### JOY PAD and Mega Drive

[Figure: circuit diagram. A large box on the left labelled "JOY PAD" (inside it, "JOY PAD circuit") is connected by lines to a tall narrow box on the right labelled "MD main unit", with "I/O REG" and the pins D6, D5, D4, D3, D2, D1, D0 from top to bottom.]

Switches, left to right: SW START, SW A, SW B, SW C, SW RIGHT, SW LEFT, SW DOWN, SW UP. The lower side of every switch goes to a common line labelled GND. The upper side of every switch goes to its signal line, and the line continues upward through a dotted part to a common line labelled PULL UP. START and A share one PULL UP line; B, C, RIGHT, LEFT, DOWN and UP share a second one.

[TN: The two tables below restate the connections drawn in the diagram; they are not printed as tables. "Thick line" is a short thick horizontal line at the end of the connection. It has no label, but is drawn in the same way as the line labelled GND.]

Switch connections as drawn:

| Switch | Goes to |
|---|---|
| START | HC157 A0 |
| A | HC157 A1 |
| B | HC157 B0 |
| C | HC157 B1 |
| RIGHT | HC157 B2 |
| LEFT | HC157 B3 |
| DOWN | MD D1 (direct) |
| UP | MD D0 (direct) |

HC157 pins:

| HC157 pin | Goes to |
|---|---|
| S | MD D6 |
| A0 | SW START |
| A1 | SW A |
| A2 | thick line (common with A3) |
| A3 | thick line (common with A2) |
| B0 | SW B |
| B1 | SW C |
| B2 | SW RIGHT |
| B3 | SW LEFT |
| G | thick line (separate from that of A2 and A3) |
| Y0 | MD D5 |
| Y1 | MD D4 |
| Y2 | MD D3 |
| Y3 | MD D2 |

[TN: Suspected misprint. As drawn, SW B reaches D5 (B0 -> Y0) and SW C reaches D4 (B1 -> Y1). The tables on printed pages 11 and 12 give C on D5 and B on D4.]

<!-- page 18 -->
<!-- printed page 14 -->

## 5. Cautions when creating software

### Section 1: When the Z80 cannot correctly access the 68000 side bus

When the Z80 enters a 68000 side bus cycle in order to read or write an address on the 68000 side, and the 68000 side bus cycle immediately before the one it enters is an access to $A100XX, the bus cycle that is entered for the Z80 becomes short, and correct data sometimes cannot be read or written.

[Figure: timing chart of the problem. Signals from top to bottom: /BR, /BG, /BGACK (printed with overlines), 68000 side bus, Z80 side bus. The positions below are relative horizontal positions measured from the drawing; the original has no time scale.]

| Signal | Drawn as |
|---|---|
| /BR | high; low 32 to 46; high; low 116 to 130; high |
| /BG | high; low 37 to 51; high; low 121 to 134; high |
| /BGACK | high; low 37 to 65; high; low 121 to 139; high |
| 68000 side bus | other (until 37); Z80 (37 to 65); other (65 to 93); $A100XX (93 to 121); Z80 (121 to 139); other (from 139) |
| Z80 side bus | instruction (until 32); $8XXX (32 to 65); instruction (65 to 102); $8XXX (102 to 139); instruction (from 139) |

Labels between the two buses: "^ cause" (an upward arrow) under the $A100XX cycle, and "short" under the second Z80 cycle. A dotted line leads from the start of the second Z80 cycle on the 68000 side bus (121) down and to the left to the start of the second $8XXX cycle on the Z80 side bus (102). A second dotted line leads straight down from the end of that Z80 cycle (139) to the end of the second $8XXX cycle.

Countermeasure: when the 68000 side is going to access $A100XX

1. Apply BUSREQ to the Z80 (stop the bus access of the Z80: $A11100=0100H)
2. Access address $A100XX.
3. Release the BUSREQ of the Z80 (the Z80 starts bus access: $A11100=0000H)

Change the 68000 program so that it follows the above procedure.

Other: there is no problem if the program structure is synchronized with V_INT or the like, and is built so that the bad bus access pattern does not occur.

[Figure: timing chart with the countermeasure. Signals from top to bottom: /BR, /BG, /BGACK, 68000 side bus, Z80 /BUSREQ, Z80 /BUSACK, Z80 bus. The positions are relative horizontal positions measured from the drawing; the original has no time scale.]

| Signal | Drawn as |
|---|---|
| /BR | high; low 151 to 159; high |
| /BG | high; low 153 to 161; high |
| /BGACK | high; low 157 to 183; high |
| 68000 side bus | unlabelled (until 29); other (29 to 54); other (54 to 80); $A11100=100H, marked (1) (80 to 106); $A100XX, marked (2) (106 to 131); $A11100=0H, marked (3) (131 to 157); Z80 (157 to 183); unlabelled (from 183) |
| Z80 /BUSREQ | high; low 80 to 132; high |
| Z80 /BUSACK | high; low 90 to 151; high |
| Z80 bus | unlabelled (until 29); instruction (29 to 60); instruction (60 to 90); single line at mid level (90 to 151); $8XXX (151 to 182); unlabelled (from 182) |

<!-- page 19 -->
<!-- printed page 15 -->

### Section 2: When H_INT and V_INT are used in an MD program

When IE1=1 in VDP register #0 and #10=00H are set, H_INT and V_INT occur with the timing below. The problem is at the timing of H_INT No. 224. In this case the time until the V_INT that occurs next is only 14.7 us, so if the acceptance of H_INT No. 224 is prolonged and it is accepted past the time V_INT occurs, V_INT is cancelled. Furthermore, when V_INT is cancelled, H_INT No. 225 occurs instead of V_INT.

[Figure: timing chart of /IPL1 and /IPL2 (printed with overlines). The pulses of /IPL1 are numbered at the top: 0, 1, 2, 3, then a break in the chart, then 222H(DEH), 223H(DFH), 224H.]

| Pulse | /IPL1 | /IPL2 | Label at the arrow below |
|---|---|---|---|
| 0 | low pulse | high | H-INT |
| 1 | low pulse | high | H-INT |
| 2 | low pulse | high | H-INT |
| 3 | low pulse | high | (arrow without label) |
| (break) | | | |
| 222H(DEH) | low pulse | high | H-INT |
| 223H(DFH) | low pulse | high | (arrow without label) |
| 224H | low pulse | high | (arrow without label) |
| (no number, after 224H) | low pulse | low pulse at the same time | V-INT |

A long double headed arrow runs below the chart from left of pulse 0 to 224H. Dimensions: 63.7 us from the start of 223H to the start of 224H, and 14.7 us from the start of 224H to the V-INT.

[TN: The H after 222, 223 and 224 cannot mean hexadecimal: 222 is DEH and 223 is DFH.]

#### Countermeasure A

1. Before the end of H_INT No. 223, set IE0=0 in register #1 so that No. 224 is not generated.
2. Accept V_INT and, before it ends, set IE0=1 in register #1 to enable H_INT. (No. 224 also becomes enabled.)
3. H_INT No. 224 is accepted.

[TN: Suspected misprint. Register #1 and IE0 are legible in both steps (a stamp touches the "#1" of step 2), but the first paragraph of this section enables H_INT with IE1 in register #0.]

#### Countermeasure B

1. Before the end of H_INT No. 223, set SR=25XX in the 68000 so that No. 224 is not accepted.
2. Accept V_INT and, before it ends, put the SR of the 68000 back. (Makes it possible to accept No. 224.)
3. H_INT No. 224 is accepted.

\* When changing SR, be sure not to destroy the flags.

#### A case that became a problem (trouble caused by a multiply instruction)

[Figure: timing chart of /IPL1, /IPL2 and /AS (printed with overlines), with program activity below. The positions are relative horizontal positions measured from the drawing; the original has no time scale.]

| Signal | Drawn as |
|---|---|
| /IPL1 | high; low 39 to 167, labelled NO.224; high |
| /IPL2 | high; low 79 to 86, labelled "<- V-INT"; high |
| /AS | high; low 15 to 20; low 25 to 29; low 34 to 39; high for a long time (39 to 74); low 74 to 79, marked (1); low 84 to 88, marked (2); low 93 to 98, marked (3); high; low from 102 on, with a break in the chart at 121; high 143 to 148; low 148 to 152, marked (4); low 156 to 161, marked (5); low 165 to 170, marked (6); high; low from 174 on, with a break at 188 |

| Position | Label under the chart |
|---|---|
| until 79 | MAIN PROGRAM (arrow pointing right, ends at 79) |
| at the first low /AS | MOVE |
| at the second low /AS | MOVE |
| at the third low /AS | MULS |
| after it, while /AS stays high | multiplication being executed |
| 74, at (1) | MOVE, with "H-INT enabled" below |
| 79 to 88 (between two vertical lines), at (2) | VPA |
| 138 | RTE, with "H-INT enabled" below |
| from 148 (vertical line; further vertical lines at 156 and 161) | VPA |
| right of 161 | NO.225 H-INT processing |

1. At the MOVE after the multiplication, the 68000 decides to accept H_INT.
2. The 68000 generates VPA (/INT-ACK). (No. 224 accepted)
   The VDP has not seen a VPA after H_INT occurred, so it regards H_INT as not processed.
   It receives a VPA after V_INT occurred and mistakes this for the acceptance of V_INT. It keeps H_INT.
3. H_INT (No. 224) was received in (1), so its processing is executed.
4. At the RTE after the H_INT processing, the 68000 decides again to accept H_INT.
5. The 68000 generates VPA (/INT-ACK). (This becomes No. 225.) The VDP processes it as the acceptance of the H_INT it kept.
6. H_INT (No. 225) is accepted in (4), and the processing is done again.

[TN: "/INT-ACK" is printed as INT-ACK with an overline.]

<!-- page 20 -->
<!-- printed page 16 -->

### Section 3: Interrupt problem during communication

Trouble similar to "the problem of programs that use H_INT and V_INT" also occurs between

- a) "H_INT and the INT at data reception"
- b) "V_INT and the INT at data reception"

(See section 2.)
The "INT at data reception" occurs asynchronously to V_INT and H_INT, so the countermeasure is different from that of section 2.

#### Countermeasure for case a)

At data reception, the receive flag is set at the same time as the INT. When it does not overlap with H_INT, reading the received data in the "INT at data reception" clears the receive flag.
When it overlaps with H_INT, and H_INT has turned into a second "INT at data reception", the receive flag remains cleared.
Therefore, determine from the state of the receive flag whether it is an "INT at data reception" or an "H_INT that turned into a 'data reception INT'", and deal with it.

#### Countermeasure for case b)

Set the mode in which V_INT is not generated, detect the V timing with the V_BLK bit of the VDP status, and do the same processing as for V_INT.

#### Other

The timing of H_INT and V_INT can be judged with H_BLK, V_BLK, the HV_counter and so on. With the receive flag, "INT at reception" and "INT at reception that H or V turned into" can be told apart.
For the rest, work out a countermeasure by combining these with the settings of IE0, IE1, IE2 in the VDP registers and so on.

<!-- page 21 -->
<!-- printed page 17 -->

### Section 4: Cautions when using A, B scroll

When vertical scroll in units of 2 cells is used together with horizontal scroll, note that if the horizontal scroll amount is a number not divisible by 16 dots (2 cells) (for example 1 to 15, 17 to 31, ...), a part of up to 15 dots that does not scroll vertically appears at the left edge of the screen.

[Figure: the screen drawn as a row of vertical strips, with the middle left out ("..."). Above it: "<-> horizontal scroll amount 16n+m".]

| Strip, left to right | Width | Drawn as |
|---|---|---|
| Leftmost strip | m (1 to 15 dots) | shaded, labelled "vertical scroll amount undefined" |
| Second strip | 2 cells | vertical double headed arrow |
| Third strip | 2 cells | vertical double headed arrow |
| ... | | |
| Second strip from the right | 2 cells | vertical double headed arrow |
| Rightmost strip | (16-m) | empty |

\* When the horizontal scroll amount = 16n+m (1<=m<=15), the vertical scroll amount of the leftmost m columns becomes undefined.

\* Reason

When the horizontal scroll amount is 16n+m (1<=m<=15) on plane A or plane B, 21 WORDs of RAM are needed to set the vertical scroll, but there is actually only 20 WORDs of RAM.

### Section 5: Other cautions

#### Caution on the MAIN PROGRAM and Z80 BUS requests

In the MAIN routine of the 68000, note the following when accessing the Z80 area.

```
        .
        .   MAIN routine
        .
        .
```

1. Apply a BUS request to the Z80.
2. Confirm the acknowledge.
3. An interrupt occurs.
4. Inside the interrupt routine, a BUS request to the Z80 is made (for example to read the control pad or the like).
5. The BUS request is released inside the INT.
6. Return to the MAIN routine.
7. Data is written to the Z80 area.
   However, the Z80 should by rights be in the state where the BUS request is applied, but it was released in (5).

Therefore the following situations can occur.

- The RAM of the Z80 is corrupted.
- Wrong DATA is read when the Z80 accesses the BANK.

\* Countermeasure \*

Disable interrupts before (1).

<!-- page 22 -->
<!-- printed page 18 -->

[TN: in this block a signal name printed with an overline is written with a leading slash, for example `/BR`. Names printed without an overline have no slash.]

### Notes on sound access

#### (1) Sound stops playing during a game.

Cause and countermeasure for the above

When reading the BUSY FLAG in the status of the FM sound source (YM2612), the read was being done with

    (CS, RD, WR, A1, A0) = (0, 0, 1, 0, 1)

<address 4001H on the Mega Drive was being accessed>. However, for the YM2612 there is no specification of the output for the above condition, so by chance it can be read as NOT BUSY, and the sound may malfunction.

**Countermeasure**

When reading the BUSY FLAG of the FM sound source, do not access it with anything other than

    (A1, A0) = (0, 0)   <address 4000H on the Mega Drive>

### Repeated pressing of reset

#### (1) The software runs out of control when reset is pressed repeatedly.

Cause and countermeasure for the above

- When a reset is applied, the CPU is reset but the VDP is not reset.
- Even if a reset is applied in the middle of a DMA, the VDP continues the DMA.
- When the VDP is accessed immediately after a reset, if the VDP is performing DMA, this access becomes invalid.

**Countermeasure**

After the initial program (ICD_BLK4) and before accessing the VDP, CHECK DMA BUSY in the status register, and do not access the VDP if DMA is in progress.

#### (2) The software sometimes runs out of control even with the above measure in place.

Cause and countermeasure for the above

The above trouble occurs when a reset comes in between the time the CPU finishes setting the parameters for executing DMA and the time the actual DMA starts.

[Figure: timing chart of the CPU bus cycles that set up a DMA, with the bus arbitration signals below.]

[TN: the description, the two tables and the ASCII redrawing below are made from the drawing. The order numbers are not printed, and the drawing has no name for the upper waveform. Printed are the labels under the low pulses, the names /BR, /BG and /BGACK, and the text at the arrow.]

The upper waveform is one unlabeled signal that starts high and goes low once for each bus cycle, returning high between cycles. Vertical dotted lines separate the cycles. The cycles, left to right:

| Order | Low pulse label |
|---|---|
| 1 | Instruction |
| 2 | WR VDP #21 |
| 3 | Instruction |
| 4 | WR VDP #22 |
| 5 | Instruction |
| 6 | WR VDP #23 |
| 7 | Instruction |
| 8 | WR DMA ADD(L) |
| 9 | Instruction |
| 10 | WR DMA ADD(H) |

The low pulse of cycle 10 is longer than the others; after it the signal goes high and stays high.

The lower signals, drawn under cycles 9 and 10:

| Signal | Behavior |
|---|---|
| /BR | High, falls at the start (falling edge) of the low pulse of WR DMA ADD(H), then stays low |
| /BG | High, falls after /BR, near the middle of the low pulse of WR DMA ADD(H), then stays low |
| /BGACK | High, falls last, after the end (rising edge) of the low pulse of WR DMA ADD(H), then stays low |

A thick vertical line marks the boundary between cycle 6 (WR VDP #23) and cycle 7 (Instruction). A second thick vertical line, drawn as three separate segments (above the low pulse of cycle 10, below its label, and at the arrow), is aligned with the falling edge of /BG. A double-headed arrow spans the two lines, labeled: "Trouble occurs if a reset comes in during this period."

```
           ins     WR      ins     WR      ins     WR      ins     WR      ins     WR
                   VDP             VDP             VDP             DMA             DMA
                   #21             #22             #23             ADD(L)          ADD(H)
        __      __      __      __      __      __      __      __      __      __              ________
bus       |____|  |____|  |____|  |____|  |____|  |____|  |____|  |____|  |____|  |____________|
                                                         |       _________________       :
/BR                                                      |                        |_______________________
                                                         |       ________________________:
/BG                                                      |                               |________________
                                                         |       _________________________________
/BGACK                                                   |                               :        |_______
                                                         |<----------------------------->|
                                                         Trouble occurs if a reset comes in
                                                         during this period
```

**Countermeasure**

This occurs only very rarely, but in addition to the countermeasure in (1), take measures such as not using DMA immediately after a reset.

<!-- page 23 -->
<!-- printed page 19 -->

### Control pad and the reading PROGRAM

The control pad is designed and manufactured so that up and down, or left and right, are not input at the same time. However, due to aging of the internal rubber, or when a strong force beyond the design limit is applied, simultaneous input can occur on rare occasions. Therefore, make the software handle simultaneous input so that it does not run out of control or the like.

<!-- page 24 -->
<!-- printed page 20 -->

## 6. The European version of the MD

### Section 1 PAL

For overseas software, supporting PAL is easy if the software is created with PAL in mind from the beginning.

#### Differences between NTSC and PAL

- The vertical size becomes 2 cells larger.
- The interrupt interval becomes longer. (16 msec -> 20 msec)

#### Differences and cautions when creating MD software

- The vertical 30 cell mode can be used.
- Color changes become visible at the bottom of the screen, so wait approximately 3 msec or more after entering the V-interrupt before changing colors.
- Everything that is synchronized by interrupts becomes slower, so set movement and speed to suit the screen.
- If sound is played in sync with interrupts, the tempo needs to be made faster. Have a data table for PAL.
- If sound is played using the FM timer, no change between NTSC and PAL is necessary.

<!-- page 25 -->
<!-- printed page 21 -->

### Section 2 Vertical 30 cell mode

1. In PAL, when the vertical 28 cell mode is switched to the vertical 30 cell mode, the display has the 2 cells of the non-displayed area at the bottom in 28 cell mode added to it.
2. In 28 cell mode there is a non-displayed area of 1 cell each at the top and bottom, but in 30 cell mode the entire screen can be used.
3. The V blank period is approximately 5.6 ms in 28 cell mode, but shrinks to approximately 4.6 ms in 30 cell mode. (Nearly the same as in NTSC)
4. By programming with the PAL 30 cell mode in mind, software common to NTSC and PAL that has little border area even in PAL can be made easily.

[Figure: two screens side by side, comparing "28 cell mode" (left) and "30 cell mode" (right).]

- 28 cell mode: a solid rectangle (the screen) divided by horizontal lines into three bands. The narrow top band and the narrow bottom band each contain a dark shaded bar (non-displayed area). The large middle band is labeled "Display area" with a vertical dimension of 28. Below the solid rectangle a further narrow band is drawn with a dotted outline, also containing a dark shaded bar. The label "Non-displayed area" is printed vertically to the left of the screen and refers to the dark shaded bars.
- 30 cell mode: a solid rectangle of the same size as the solid rectangle on the left, with no shaded bars. The whole rectangle is labeled "Display area" with a vertical dimension of 30 from top to bottom. A horizontal dotted line crosses it at roughly two thirds of the height from the top. [TN: the dotted line has no label or dimension; its position is judged from the drawing.]

```
                 28 cell mode                        30 cell mode
             +-------------------+              +-------------------+
Non-         |###################|              |  |                |
displayed    +-------------------+              |  |                |
area (###)   |  |                |              |  30  Display area |
             |  28  Display area |              |  |                |
             |  |                |              |..|................|
             +-------------------+              |  |                |
             |###################|              |  |                |
             +-------------------+              +-------------------+
             :###################:
             :...................:
```

[Figure: "For SCROLL SIZE 64 x 64 (VSCROLL amount = 0, horizontal 40 cell mode)", "(unit: cells)".]

A large rectangle (the 64 x 64 scroll plane) is divided by one vertical and one horizontal solid line into four quadrants, each 32 cells wide and 32 cells high (dimension 32 shown horizontally in the lower left quadrant and vertically in the lower right quadrant). The display area starts at the upper left corner of the plane:

- Width 40: from the left edge, past the vertical center line at 32, to a dotted vertical line in the upper right quadrant.
- Height 28: lightly shaded and labeled "Display area", ending at a dotted horizontal line.
- Height 30: ends at a second dotted horizontal line, just above the horizontal center line at 32. The band between 28 and 30 is filled with a dark shaded bar over the full width of 40.

A leader line from the dark band is labeled: "When switching from 28 cells -> 30 cells, the characters written in this table are displayed as they are."

```
            |<------------ 40 ------------>|            (unit: cells)
   -- -- -- +------------------------+-----+------------------+
   |  |     | . . . . . . . . . . . .| . . :                  |
   |  28    | . . . Display area. . .| . . :                  |
   30 |     | . . . . . . . . . . . .| . . :                  |
   |  -- -- |........................|.....:                  |
   |        |########################|#####:                  |
   -- -- -- |...........+............|.....:                  |
            +-----------|------------+------------------------+
            |           +------------|- When switching from   |  |
            |                        |  28 cells -> 30 cells, |  |
            |<--------- 32 --------->|  the characters written|  32
            |                        |  in this table are     |  |
            |                        |  displayed as they are |  |
            +------------------------+------------------------+  -
```

When the vertical direction is used continuously, as in a vertically scrolling game, it is thought that 28 cells -> 30 cells can be switched and used without problems.

<!-- page 26 -->
<!-- printed page 22 -->

## 7. Backup RAM

There are 2 types of backup RAM.

- Odd address side of 200000H - 203FFFH: 64 KBIT
- Odd address side of 200000H - 20FFFFH: 256 KBIT

The access method is the same as for work RAM, but note the following.

- The contents (initial settings) of the backup RAM are undefined at the time the cartridge (product) is shipped. Always initialize it at power on. (In many cases it is cleared with $FF when shipped from the factory, but this is not absolute.)
- Data in the backup RAM can be corrupted, although infrequently. For this reason, always perform data checking and recovery processing. Also, the 1 WORD at each of the first and last addresses of the backup RAM has a high possibility of being corrupted, so do not place important data there.

<!-- page 27 -->

# MEGA DRIVE SOUND MANUAL

17. MAR 1991 REVISION

SEGA ENTERPRISES, LTD.

<!-- page 28 -->

[Blank page]

<!-- page 29 -->

## Sound table of contents

[TN: printed as a list; the column headings are not printed.]

| No. | Item | Title | Page |
|---|---|---|---|
| I | | Memory configuration as seen from the Z80 | 1 |
| I | (1) | Z80 memory map | 1 |
| I | (2) | Interrupt | 2 |
| II | | Control of the Z80 from the 68K | 3 |
| II | (1) | Starting the Z80 | 3 |
| II | (2) | Reading and writing data in the Z80 area | 4 |
| III | | Control of the FM sound source | 4 |
| III | (1) | Access to the FM chip from the 68K | 4 |
| III | (2) | Access to the FM chip from the Z80 | 4 |
| IV | | Control of the PSG | 4 |
| IV | (1) | Access to the PSG from the 68K | 4 |
| IV | (2) | Access to the PSG from the Z80 | 4 |
| V | | Control of the D/A | 5 |

This manual is for Mega Drive sound development. In particular, it describes the memory map and the method of accessing each area. Separate manuals have been prepared for the characteristics of the FM sound source and the PSG, so please refer to those.

<!-- page 30 -->
<!-- printed page 1 -->

## I. Memory configuration as seen from the Z80

### (1) Z80 map

The memory map is shown at the right. Since I/O is memory mapped, nothing is assigned to the I/O map. As seen from the 68K side, the Z80 covers the area from A00000H to A0FFFFH. The program, bank and memory mapped I/O areas are explained separately.

[Figure: memory map, "Z80 ADDRESS". One column of boxes; each address is printed beside a boundary line.]

```
Z80 ADDRESS
   0  +-----------+
      |  S.RAM    |
1FFF  +-----------+
      |           |
4000  +-----------+
      |  FM       |
4004  +-----------+   <- 4004 is handwritten
      |           |
6000  +-----------+
      |  BANK     |
      |   SELECT  |
7F11  +-----------+
      |  PSG      |
8000  +-----------+
      |           |
      |  BANK     |
      |   AREA    |
      |           |
FFFF  +-----------+
```

[TN: the table below restates the figure and is not printed. The figure gives one address per boundary line and does not say which box a boundary address belongs to.]

| Address at upper boundary | Address at lower boundary | Area |
|---|---|---|
| 0 | 1FFF | S.RAM |
| 1FFF | 4000 | |
| 4000 | [Handwritten: 4004] | FM |
| [Handwritten: 4004] | 6000 | |
| 6000 | 7F11 | BANK SELECT |
| 7F11 | 8000 | PSG |
| 8000 | FFFF | BANK AREA |

[Handwritten: 4004, beside the lower boundary of the FM box, where no address is printed.]

[Handwritten: faint pencil below the map, possibly "80", a very faint character, and an overwritten digit [unclear].]

#### 1) Program area

Programs, data, work RAM and so on use the S-RAM area of 0H - 1FFFH.

#### 2) BANK area and BANK switching

Through BANK switching, 8000H - FFFFH can access the memory area of the 68000 in units of 8000H. This makes it possible to read out cartridge data. However, only writing is possible to the RAM area on the 68K side (FF0000H - FFFFFFH). When data in 68K memory is read from the Z80 side, checking is done in hardware so that the BUS does not conflict. Priority is on a first come, first served basis. BANK switching is done by writing the 9 bits of addresses A15 - A23 of the 68 side to 6000H of the Z80, 1 bit at a time in order from A15. [TN: "68 side" is printed without the K.]

However, BANK switching cannot be done using the 68000.

#### 3) Memory mapped I/O area

- FM sound source area

  4000H - 4003H is assigned to the FM sound source area. The FM sound source is made up of 2 parts of 3 channels each.

<!-- page 31 -->
<!-- printed page 2 -->

[TN: printed as a list without column headings; "(channels 1 - 3)" and "(channels 4 - 6)" are printed once each, under FM1 and FM2.]

| Part | Channels | Function | Address |
|---|---|---|---|
| FM1 | Channels 1 - 3 | Register SELECT | 4000H |
| FM1 | Channels 1 - 3 | Data SEND | 4001H |
| FM2 | Channels 4 - 6 | Register SELECT | 4002H |
| FM2 | Channels 4 - 6 | Data SEND | 4003H |

- PSG area

  The PSG is controlled by writing data to 7F11H.

Example) When 8000H of the Z80 is made to correspond to C00000H of the 68K

| A23 | | | | | | | | A15 |
|---|---|---|---|---|---|---|---|---|
| 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

[TN: only A23 and A15 are printed above the bit boxes.] Digits are printed below the boxes: `C` below the 2nd box from the left, `0` below the 6th box, `0` below the 9th box (A15). [TN: no brackets show which boxes each digit covers. The lines after the 4th and the 8th box are drawn slightly thicker.]

[Handwritten: a short vertical stroke below the 8th box, between the second digit (0) and the last digit (0); a separator or a "1" [unclear].]

Write to 6000H on the Z80 side, starting from A15, in the order 0, 0, 0, 0, 0, 0, 0, 1, 1.

**Caution** [unclear] [TN: this label is printed under heavy shading.]

The BANK switching DATA cannot be read out.

### (2) Interrupt

Of the interrupts, only the V interrupt occurs. The FM chip timer interrupt does not occur. (The V interrupt is generated from the start of the video V-BLANK with a length of 1 LINE, approximately 64 us.)

<!-- page 32 -->
<!-- printed page 3 -->

## II. Control of the Z80 from the 68K

### (1) Starting the Z80

The Z80 BUS REQ request and release, and the Z80 reset and reset release, are controlled from the 68K side.

1. (1) Apply BUS REQ.
2. (2) Release BUS RESET.
3. (3) Transfer the program to the Z80 S-RAM.
4. (4) Apply BUS RESET.
5. (5) Release BUS REQ.
6. (6) Release BUS RESET.

[TN: steps (2), (4) and (6) are printed as "BUS RESET". The term is not explained on this page; the boxes below are headed "BUS REQUEST" and "Z80 reset".]

[Figure: boxed text]

> BUS REQUEST
>
> - To apply BUS REQ
>
>   When 100H (Word) is written to A11100H, BUS REQ is applied and the Z80 stops.
>
> - To release BUS REQ
>
>   When 0H (Word) is written to A11100H, it is released.

[Figure: boxed text]

> Z80 reset
>
> - To reset
>
>   When 0H (Word) is written to A11200H, a reset is applied to the Z80, and the program counter, registers and so on are cleared. The Z80 enters the stopped state.
>
> - To release the reset
>
>   When 100H (Word) is written to A11200H, the reset is released and the Z80 starts running.
>
>   (Note) The FM sound source is also reset. A reset state of 26 ms is necessary.

[TN: the unit is printed as "ms".]

<!-- page 33 -->
<!-- printed page 4 -->

[Figure: boxed text]

> Checking the BUS ownership state
>
> This can be checked by reading A11100H. With Byte access, if Bit 0 is 1, the Z80 owns the bus. If it is 0, BUS REQ has been accepted and the 68K can access.

### (2) Reading and writing the Z80 area

When reading or writing data in the Z80 area (A00000H - A07FFFH), always apply BUS REQ first.

Since the Z80 data BUS is 8 Bit, correct data can be read and written only with byte access.

## III Control of the FM sound source

### (1) Access to the FM chip from the 68K

The FM sound source memory exists in the area on the Z80 side. Therefore, access A04000H - A04003H after applying BUS REQ.

### (2) Access to the FM chip from the Z80

Access the memory area 4000H - 4003H of the Z80.

## IV Control of the PSG

### (1) Access to the PSG from the 68K

Write to C00011H in the VDP control area. (Accessible regardless of the Z80 space)

### (2) Access to the PSG from the Z80

Write to 7F11H in the VDP control area.

<!-- page 34 -->
<!-- printed page 5 -->

## V Control of the D/A

Because the D/A converter of the FM (FM register 2AH) is used, channel 6 becomes unusable.

Follow the procedure below. (The Z80 is assumed.)

1. SELECT FM register 2BH, write data 80H, and put channel 6 in D/A mode.
2. SELECT FM register 2AH and write the D/A data.
3. Repeat step 2 for the number of data items.
4. SELECT FM register 2BH, write data 0H, and switch channel 6 to FM mode.

<!-- page 35 -->

PRELIMINARY

# YM2612 Application Manual

Yamaha Corporation, Semiconductor Division

<!-- page 36 -->

[Blank page]

<!-- page 37 -->
<!-- printed page 1 -->

## Overview

The YAMAHA sound source LSI YM2612 is an FM type sound source LSI with a built-in D/A converter. While maintaining compatibility with the OPN (YM2203), it further makes it possible to sound 6 voices simultaneously.

## Features

- 4 operators, 6 voices sounding simultaneously.
- Built-in sine wave LFO function.
- Software compatible with the YM2203.
- Built-in 9 bit D/A converter. 2 ch output.
- Master clock: 8 MHz
- Nch-Si gate MOS LSI
- Single 5 V power supply
- 24 pin plastic DIP

<!-- page 38 -->
<!-- printed page 2 -->

## 1. Configuration and functions

### 1-1. Main functions

The functions of the YM2612 are as follows.
(Basically the same as the OPN (YM2203))

| Function | Description |
|---|---|
| Sound generation mode | 4 operator FM method, **6 voices sounding simultaneously**. |
| Algorithm | 8 types. |
| Parameters | See the register address and FM sound source sections. |
| **LFO function** | Sine wave LFO. Pitch (PM) and amplitude (AM) modulation. LFO frequency variable. PMS and AMS control, and AM on/off for each operator, are possible. |
| Composite sine wave synthesis | Possible for 1 voice out of the 6 voices. |
| Timer function | 2 types of timer, A and B. |
| **Output control** | Built-in 9 bit D/A converter. L and R on/off. |
| PCM function | Sampling rate 55.5 kHz |

[TN: the items in bold are printed with shading. Printed as a list; the column headings are not printed.]

<!-- page 39 -->
<!-- printed page 3 -->

### 1-2. Block diagram

[Figure: block diagram of the YM2612. A large rectangle (the chip) contains nine blocks in three rows of three. Pins are circles on the edge of the chip.]

[TN: the three tables describe the drawing; only the block names and pin names are printed.]

| Row | Left | Center | Right |
|---|---|---|---|
| Top | BUS CTRL | TIMING CTRL | TIMER |
| Middle | PG | OP | DAC |
| Bottom | REG | EG | LFO |

Pins:

| Pin | Edge of the chip | Direction | Connected block |
|---|---|---|---|
| /CS | Top | Input | BUS CTRL |
| /RD | Top | Input | BUS CTRL |
| /WR | Top | Input | BUS CTRL |
| phiM | Top | Input | TIMING CTRL |
| A1 | Left | Input | BUS CTRL |
| A0 | Left | Input | BUS CTRL |
| D0 - D7 | Left | Bidirectional (double line) | BUS CTRL |
| /IC | Left | Input | REG |
| /IRQ | Right | Output | TIMER |
| MOL | Right | Output | DAC |
| MOR | Right | Output | DAC |

Internal connections:

| From | To | Note |
|---|---|---|
| BUS CTRL | REG | One-way arrow |
| REG | EG | One-way arrow, with a branch point (dot) |
| REG | TIMING CTRL | Vertical line from the branch point on the REG -> EG line, one-way arrow into TIMING CTRL |
| REG | PG and OP | The same vertical line crosses a horizontal line between PG and OP that has an arrowhead at both ends, one into PG and one into OP; a dot marks the crossing |
| PG | OP | Separate one-way arrow, above the line with two arrowheads |
| TIMING CTRL | TIMER | One-way arrow |
| OP | DAC | One-way arrow |
| EG | OP | One-way arrow |
| LFO | EG | One-way arrow, with a branch point (dot) |
| LFO | PG | From the branch point on the LFO -> EG line, one-way arrow into PG |

[TN: "phiM" is printed as the Greek letter phi with a subscript M.]

<!-- page 40 -->
<!-- printed page 4 -->

### 1-3. Pin layout

[Figure: top view of the 24 pin package, with the notch at the top. Pins 1 - 12 run down the left side and pins 13 - 24 run up the right side. The pin number and the I/O type are printed inside the outline, the signal name outside. The column headings below are not printed.]

| Signal | Pin | I/O | I/O | Pin | Signal |
|---|---|---|---|---|---|
| GND | 1 | I | I | 24 | phiM |
| D0 | 2 | I/O | I | 23 | Vcc |
| D1 | 3 | I/O | I | 22 | AVcc |
| D2 | 4 | I/O | O | 21 | MOL |
| D3 | 5 | I/O | O | 20 | MOR |
| D4 | 6 | I/O | I | 19 | AGND |
| D5 | 7 | I/O | I | 18 | A1 |
| D6 | 8 | I/O | I | 17 | A0 |
| D7 | 9 | I/O | I | 16 | /RD |
| /TEST | 10 | I/O | I | 15 | /WR |
| /IC | 11 | I | I | 14 | /CS |
| GND | 12 | I | O | 13 | /IRQ |

<!-- page 41 -->
<!-- printed page 5 -->

### 1-4. Pin functions

#### phiM

Master clock input.

#### MOL, MOR

2 channel analog outputs. Output is by source follower.

#### D0 - D7

8 bit bidirectional data bus. Exchanges data with the processor.

#### /CS, /RD, /WR, A1, A0

These control the D0 - D7 data bus.

| CS | RD | WR | A1 | A0 | Address range | Contents |
|---|---|---|---|---|---|---|
| 0 | 1 | 0 | 0 | 0 | $21 - $2C | Writes the register address of the timers etc. |
| 0 | 1 | 0 | 0 | 0 | $30 - $B6 | Writes the register address of channels 1 - 3. |
| 0 | 1 | 0 | 0 | 1 | $21 - $2C | Writes the register data of the timers etc. |
| 0 | 1 | 0 | 0 | 1 | $30 - $B6 | Writes the register data of channels 1 - 3. |
| 0 | 1 | 0 | 1 | 0 | $30 - $B6 | Writes the register address of channels 4 - 6. |
| 0 | 1 | 0 | 1 | 1 | $30 - $B6 | Writes the register data of channels 4 - 6. |
| 0 | 0 | 1 | 0 | 0 | $XX | Reads the status. |
| 1 | X | X | X | X | $XX | D0 - D7 become high impedance. |

[TN: the table has no caption. Section 1-5 refers to it as Table 1.1. The column headers CS, RD and WR are printed without overlines.]

#### /IRQ

Interrupt signal output from the two timers. It goes to the low level when the time programmed in the timer has elapsed. Output is open drain.

#### /IC

Initializes the internal registers.

#### /TEST

Pin for testing this LSI. Do not connect it to anything.

#### GND, AGND

Ground pins.

#### Vcc, AVcc

+5 V power supply pins.

<!-- page 42 -->
<!-- printed page 6 -->

### 1-5. Data bus control

Data bus control for specifying register addresses and for reading/writing data is done with the signals /CS, /WR, /RD, A1 and A0. The address ranges that can be controlled and the contents of the data, according to the states of these signals, are as shown in Table 1.1 in 1-4. Pin functions.

The registers of the YM2612 consist of two register banks that share the addresses $20 - $B6. The bank is specified by the bus control signal A1. This method makes it possible to access each register.

The assignment of register addresses by A1 is as follows.

[Figure: Figure 1.1 Register address assignment. Two memory maps side by side.]

| Address | When A1 = "0" | When A1 = "1" |
|---|---|---|
| $20 - $2F | FM common section | |
| $30 - $B6 | FM (CH1 - CH3) | FM (CH4 - CH6) |

[TN: in the A1 = "1" map the box starts at $30; nothing is drawn for $20 - $2F. The heading "Address" is not printed.]

The register control modes set by /CS, /WR, /RD, A0 and A1 are as shown in Table 1.2 below.

Table 1.2 Read/write mode selection

| | /CS | /WR | /RD | A1 | A0 | Mode |
|---|---|---|---|---|---|---|
| 1 | 0 | 0 | 1 | * | 0 | Address write mode |
| 2 | 0 | 0 | 1 | * | 1 | Data write mode |
| 3 | 0 | 1 | 0 | 0 | 0 | Status read mode |
| 5 | 1 | X | X | X | X | Inactive mode |

[TN: the rows are numbered 1, 2, 3, 5 as printed; there is no row 4.]

A1 = "*" specifies the bank.

<!-- page 43 -->
<!-- printed page 7 -->

#### 1) Address write mode

To write data from the CPU to a register, or to read data from a register, first specify the address of the register, and then write or read the data.

To specify the address, write the address data to the data bus D0 - D7 when the bus control signals are in <address write mode>.

The specified address is held until the next address is newly specified, so when the same address is accessed repeatedly, the address data only has to be written once at the beginning and is not needed after that.

#### 2) Data write mode

After the address is specified, set the bus control signals to <data write mode> and write the data on the data bus to the register.

[Figure: two write sequences, drawn as boxes joined by lines. The wait times W1 and W2 are marked below the joining lines. Both sequences continue to the right as a dotted line.]

```
[Address]--[Data]----[Address]--[Data]--......
          W1      W2           W1      W2

[Address]--[Data]----[Data]----[Data]--......
          W1      W2        W2        W2
```

W1: wait time after an address write

W2: wait time after a data write

[Boxed note:]

> The point that requires care with address and data writes is that, after a write ends, the prescribed wait time must be set before moving on to the next process. This is caused by the data processing method inside the LSI.
>
> Therefore, to set data in the registers correctly, always be sure to set the wait time.
>
> The wait times for register writes are as shown in Tables 1.3 and 1.4.

#### 3) Status read mode

When the bus control signals are set to <status read mode>, the status information generated in the status register is output on the data bus.

#### 4) Inactive mode

When /CS is "1", the data bus D0 - D7 becomes high impedance.

[TN: /CS is printed as CS with an overbar.]

<!-- page 44 -->
<!-- printed page 8 -->

#### << Wait times in write mode >>

Table 1.3 After an address write

| Address | Wait cycles |
|---|---|
| $21 - $B6 | 17 |

Table 1.4 After a data write

| Address | Wait cycles |
|---|---|
| $21 - $9E | 83 |
| $A0 - $B6 | 47 |

* The number of cycles is the number of cycles of the master clock phiM.

<!-- page 45 -->
<!-- printed page 9 -->

### 1-6. YM2612 register map

[Figure: memory map with two columns of boxes. Left column: when A1 = "0". Right column: when A1 = "1". The top of the right box is at the same height as the $30 boundary of the left column.]

| ADDRESS | When A1 = "0" | When A1 = "1" |
|---|---|---|
| $21 - $2C | LFO, timer, KEY-ON/OFF, DAC Data | (no box drawn) |
| $30 - $B6 | FM parameters, channels 1 - 3 | FM parameters, channels 4 - 6 |

<!-- page 46 -->
<!-- printed page 10 -->

[Figure: register table. Each register is drawn as a row of 8 bits. No bit numbers are printed; the bit columns below are given from left to right. "/" is printed in unused bits.]

| ADDRESS | 1st bit (left) | 2nd bit | 3rd bit | 4th bit | 5th bit | 6th bit | 7th bit | 8th bit (right) | COMMENT |
|---|---|---|---|---|---|---|---|---|---|
| $21 | Test | Test | Test | Test | Test | Test | Test | Test | Test Data of the LSI |
| $22 | / | / | / | / | LFO | LFO | LFO | LFO | FREQ CONTROL of the LFO |
| $24 | Timer-A | Timer-A | Timer-A | Timer-A | Timer-A | Timer-A | Timer-A | Timer-A | Upper 8 bits of Timer-A |
| $25 | / | / | / | / | / | / | Timer-A | Timer-A | Lower 2 bits of Timer-A |
| $26 | Timer-B | Timer-B | Timer-B | Timer-B | Timer-B | Timer-B | Timer-B | Timer-B | Data of Timer-B |
| $27 | Mode | Mode | Reset B | Reset A | Enable B | Enable A | Load B | Load A | Control of Timer-A/B and Mode of 3 CH |
| $28 | SLOT | SLOT | SLOT | SLOT | / | CH | CH | CH | Key ON/OFF |
| $2A | DAC Data | DAC Data | DAC Data | DAC Data | DAC Data | DAC Data | DAC Data | DAC Data | DAC Data |
| $2B | SEL | / | / | / | / | / | / | / | DAC Select |
| $2C | Test | Test | Test | Test | Test | Test | Test | Test | Test Data of the LSI |
| $30 - $3E | / | DT | DT | DT | MULTI | MULTI | MULTI | MULTI | Detune/Multiple (addresses 33, 37, 3B do not exist) |
| $40 - $4E | / | TL | TL | TL | TL | TL | TL | TL | Total Level (addresses 43, 47, 4B do not exist) |
| $50 - $5E | KS | KS | / | AR | AR | AR | AR | AR | Key Scale/Attack Rate (addresses 53, 57, 5B do not exist) |
| $60 - $6E | AM | / | / | DR | DR | DR | DR | DR | AMON/Decay Rate (addresses 63, 67, 6B do not exist) |
| $70 - $7E | / | / | / | SR | SR | SR | SR | SR | Sustain Rate (addresses 73, 77, 7B do not exist) |
| $80 - $8E | SL | SL | SL | SL | RR | RR | RR | RR | Sustain Level/Release Rate (addresses 83, 87, 8B do not exist) |
| $90 - $9E | / | / | / | / | SSG-EG | SSG-EG | SSG-EG | SSG-EG | SSG-Type Envelop Control (addresses 93, 97, 9B do not exist) |
| $A0, $A1, $A2 | F-Num. 1 | F-Num. 1 | F-Num. 1 | F-Num. 1 | F-Num. 1 | F-Num. 1 | F-Num. 1 | F-Num. 1 | F-Number/BLOCK |
| $A4, $A5, $A6 | / | / | BLOCK | BLOCK | BLOCK | F-Num. 2 | F-Num. 2 | F-Num. 2 | F-Number/BLOCK |
| $A8, $A9, $AA | 3 CH * F-Num. 1 | 3 CH * F-Num. 1 | 3 CH * F-Num. 1 | 3 CH * F-Num. 1 | 3 CH * F-Num. 1 | 3 CH * F-Num. 1 | 3 CH * F-Num. 1 | 3 CH * F-Num. 1 | 3 CH-3 Slot F-Number/BLOCK |
| $AC, $AD, $AE | / | / | 3 CH * BLOCK | 3 CH * BLOCK | 3 CH * BLOCK | 3 CH * F-Num. 2 | 3 CH * F-Num. 2 | 3 CH * F-Num. 2 | 3 CH-3 Slot F-Number/BLOCK |
| $B0, $B1, $B2 | / | / | FB | FB | FB | CONNECT | CONNECT | CONNECT | Self-Feedback/Connection |
| $B4, $B5, $B6 | L | R | AMS | AMS | / | PMS | PMS | PMS | LR/AMS/PMS |

[TN: In the scan the comment for $A0 - $A6 is one entry covering both the $A0 - $A2 and $A4 - $A6 rows, and the comment for $A8 - $AE is one entry covering both the $A8 - $AA and $AC - $AE rows. "Envelop" is printed as such.]

<!-- page 47 -->
<!-- printed page 11 -->

### 1-7. Status flags

[Figure: register drawn as a row of 8 bits. No bit numbers are printed; the bit columns below are given from left to right.]

| ADDRESS | 1st bit (left) | 2nd bit | 3rd bit | 4th bit | 5th bit | 6th bit | 7th bit | 8th bit (right) | COMMENT |
|---|---|---|---|---|---|---|---|---|---|
| $XX | BUSY | / | / | / | / | / | FLAG A | FLAG B | Status |

[Handwritten: the letters A and B under FLAG are each circled, and a curved line with an arrowhead at both ends joins them from below, with a small mark under it, possibly "?" [unclear].]

[TN: The order printed here is A on the left, B on the right. In register $27 (PDF pages 46 and 50) the timer bits are printed with B on the left and A on the right. The text on PDF page 49 places the timer flags in D1 and D0 without saying which is A and which is B. The handwritten marks carry no explanation.]

<!-- page 48 -->
<!-- printed page 12 -->

## 2. FM sound source functions

The YM2612 is a 4-operator FM sound source LSI that can sound 6 notes / 6 tones simultaneously. In addition to the high quality FM sound of the 4-operator method, the built-in LFO function has greatly increased the possibilities of tone creation. It is also software compatible with the YM2203, so tones made with the YM2203 can be used.

This chapter explains each block that makes up an operator, with a focus on the register functions of the YM2612.

### 2-1. Register configuration

The parameters that control the operators are placed in the registers $21 - $B6. Sound creation and sounding control of the FM sound source are done by writing appropriate data to each register.

#### 2-1-1. Common registers: $21 - $28

This is the block that holds the functions common to all channels of the sound output. It is made up of the LFO, the timers, the channel assignment function and so on.

##### [] Test: $21

This is a register for testing the YM2612. It is not used in user applications.

##### [] LFO: $22 (see 2-5. LFO)

Sets the on/off control of the LFO and the oscillation frequency that determines the speed of the LFO.

<!-- page 49 -->
<!-- printed page 13 -->

##### [] Timer-A: $24, $25

The timers are made up of two kinds of presettable timer, and a timer controller that performs the start, stop and flag control of each timer. At the same time as a timer flag, placed in D1 and D0 of the status (read mode), becomes "1", an IRQ is generated and a timer interrupt is made to the CPU.

Timer A is a timer counter with a resolution of 9 us (phiM = 8 MHz), made with the 10 bits of $24 and $25. The time interval that can be set can be calculated with formula (1).

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $24 | P9 | P8 | P7 | P6 | P5 | P4 | P3 | P2 |
| $25 | / | / | / | / | / | / | P1 | P0 |

```
tA = 72 * (1024 - NA) / phiM   ...(1)

    NA   : 0 - 1023
    phiM : master clock

(Example)  When phiM = 8 MHz,

    tA (MAX) = 9216 us
    tA (MIN) =    9 us
```

##### [] Timer-B: $26

Timer B is a timer counter with a resolution of 144 us (phiM = 8 MHz), made with the 8 bits of $26. The time interval that can be set can be calculated with formula (2).

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $26 | P7 | P6 | P5 | P4 | P3 | P2 | P1 | P0 |

```
tB = 1152 * (256 - NB) / phiM   ...(2)

    NB   : 0 - 255
    phiM : master clock
```

<!-- page 50 -->
<!-- printed page 14 -->

##### [] Timer Control: $27

Timers A and B are controlled by the timer controller at $27.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $27 | MODE | MODE | RESET B | RESET A | ENABLE B | ENABLE A | LOAD B | LOAD A |

- LOAD: controls the start and stop of the timer.

  "1" starts it.
  "0" stops the timer.

- ENABLE: controls the timer flag of the status (read mode).

  When "1", the timer flag is set to "1" at the same time as the timer counter overflows. This timer flag also generates an interrupt signal on the /IRQ pin.

  When "0", the flag does not change even if the timer counter overflows.

- RESET: resets the timer flag.

  When "1", the timer flag of the status is reset, and at the same time this bit itself is also cleared to "0".

- MODE: sets the mode of channel 3.

  The mode of channel 3 can be set with $27 "D7, D6".

| D7 | D6 | Mode | Function |
|---|---|---|---|
| 0 | 0 | Normal | Normal sounding, the same as the other CHs. |
| 0 | 1 | CSM | Becomes the CSM voice synthesis mode, and the F-Number can be set separately for the 4 slots. Key-on/off in CSM mode is done using timer A. |
| 1 | 0 | Sound effect | As with CSM, a separate F-Number can be set for each slot. |

[Handwritten: the D7/D6 cells of the CSM row and of the sound effect row are each outlined, a double-headed arrow to the left of the table joins the two rows, and above the arrow is written "It's the other way round!"]

[TN: /IRQ is printed as IRQ with an overbar. The D7 digits of the CSM row (0) and the sound effect row (1) are lighter in the scan than the rest of the table but can be read. The combination D7 = 1, D6 = 1 is not listed.]

<!-- page 51 -->
<!-- printed page 15 -->

##### [] Key on/off: $28

Key assignment for each channel is done by the channel specification and the on/off of the slots.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $28 | SLOT | SLOT | SLOT | SLOT | / | CH. | CH. | CH. |

[TN: The two tables below are printed under the register, the slot table below D7 - D4 and the channel table below D2 - D0. Dotted lines join the channel table to the left and right edges of the CH. field. Neither table has printed column headings; the headings and the lines "SLOT (D7 - D4)" and "CH. (D2 - D0)" are supplied here.]

SLOT (D7 - D4):

| Bit | Function |
|---|---|
| D4 | ON/OFF of slot 1 |
| D5 | ON/OFF of slot 2 |
| D6 | ON/OFF of slot 3 |
| D7 | ON/OFF of slot 4 |

CH. (D2 - D0):

| D2 | D1 | D0 | Channel |
|---|---|---|---|
| 0 | 0 | 0 | Channel 1 |
| 0 | 0 | 1 | Channel 2 |
| 0 | 1 | 0 | Channel 3 |
| 1 | 0 | 0 | Channel 4 |
| 1 | 0 | 1 | Channel 5 |
| 1 | 1 | 0 | Channel 6 |

##### [] Test: $2C

This is a register for testing the YM2612. It is not used in user applications.

#### 2-1-2. D/A registers: $2A, $2B

The YM2612 can send data written by the CPU directly to the D/A converter in place of the FM sound of channel 6. These are the registers that implement this function.

##### [] DAC Data: $2A

Gives the data to be D/A converted. Create the data in offset binary.

Note that bit 0 is the LSB and bit 7 is the MSB.

##### [] DAC Select: $2B

This is the register that selects whether channel 6 outputs the FM sound or the data written to register $2A.

When bit 7 of this register is set to "0", the FM sound is output; when it is set to "1", the DAC Data is output.

<!-- page 52 -->
<!-- printed page 16 -->

#### 2-1-3. Channel registers: $30 - $B6

These are the registers that hold the tone parameters, F-Number and so on for 3 channels. $30 - $9E are parameters set per slot, and $A0 - $B6 are parameters set per channel.

The channel selection is controlled with the bus control signal A1.

- When A1 = "0", parameter control of CH1 - CH3.
- When A1 = "1", parameter control of CH4 - CH6.

[Handwritten: in the left margin next to the two A1 lines, in faint pencil, two pairs of numbers: "40000" [unclear] and "40001" next to the first, "40002" [unclear] and "40003" [unclear] next to the second.]

The relationship between register addresses and channels/slots is as shown in Table 2.1.

Table 2.1 Relationship between register addresses and channels/slots

| Parameter | | CH1/CH4 SLOT 1 | CH1/CH4 SLOT 3 | CH1/CH4 SLOT 2 | CH1/CH4 SLOT 4 | CH2/CH5 SLOT 1 | CH2/CH5 SLOT 3 | CH2/CH5 SLOT 2 | CH2/CH5 SLOT 4 | CH3/CH6 SLOT 1 | CH3/CH6 SLOT 3 | CH3/CH6 SLOT 2 | CH3/CH6 SLOT 4 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| DT/MULTI | 3* | 30 | 34 | 38 | 3C | 31 | 35 | 39 | 3D | 32 | 36 | 3A | 3E |
| TL | 4* | 40 | 44 | 48 | 4C | 41 | 45 | 49 | 4D | 42 | 46 | 4A | 4E |
| KS/AR | 5* | 50 | 54 | 58 | 5C | 51 | 55 | 59 | 5D | 52 | 56 | 5A | 5E |
| AM/DR | 6* | 60 | 64 | 68 | 6C | 61 | 65 | 69 | 6D | 62 | 66 | 6A | 6E |
| SR | 7* | 70 | 74 | 78 | 7C | 71 | 75 | 79 | 7D | 72 | 76 | 7A | 7E |
| SL/RR | 8* | 80 | 84 | 88 | 8C | 81 | 85 | 89 | 8D | 82 | 86 | 8A | 8E |
| SSG-EG | 9* | 90 | 94 | 98 | 9C | 91 | 95 | 99 | 9D | 92 | 96 | 9A | 9E |
| F-Num1 | F-Num1 | A0 | A0 | A0 | A0 | A1 | A1 | A1 | A1 | A2 | A2 | A2 | A2 |
| Block/F-Num2 | Block/F-Num2 | A4 | A4 | A4 | A4 | A5 | A5 | A5 | A5 | A6 | A6 | A6 | A6 |
| 3CH*F-Num1 (*1) | | | | | | | | | | A9 | A8 | AA | A2 |
| 3CH*(Block/F-Num2) (*1) | | | | | | | | | | AD | AC | AE | A6 |
| FB/Algorithm | FB/Algorithm | B0 | B0 | B0 | B0 | B1 | B1 | B1 | B1 | B2 | B2 | B2 | B2 |
| L/R,AMS/PMS | L/R,AMS/PMS | B4 | B4 | B4 | B4 | B5 | B5 | B5 | B5 | B6 | B6 | B6 | B6 |

[TN: The slot columns are printed in the order 1, 3, 2, 4. In the two 3CH rows the name cell extends over the CH1/CH4 and CH2/CH5 columns, which hold no values.]

*1: $A8 - $AA and $AC - $AE are the frequency (Block, F-Number) setting registers for when channel 3 is set to the sound effect mode or the CSM voice synthesis mode. They are not used in the normal sounding mode.
For the mode setting of channel 3, see 2-1-1.

<!-- page 53 -->
<!-- printed page 17 -->

### 2-2. Operators

#### 2-2-1. Operator

An FM sound source can create a wide variety of tones by combining several operators. However, a single operator is no more than a function that performs calculation according to the data written to the registers.

[Boxed note:]

> What is an operator... a sine wave oscillator that generates a sine wave according to the given frequency information and output level (envelope) information.

An operator is represented by a block diagram like the one below.

[Figure: block diagram of an operator. A dotted frame contains three boxes: OP (upper right), PG (lower left) and EG (lower right, below OP). "Frequency information" enters from below the frame into the left side of PG. The right side of PG connects to the left side of OP. "Envelope information" enters from below the frame into the bottom of EG. The top of EG connects to the bottom of OP. The right side of OP leaves the frame as OUT.]

```
        +.........................+
        :                 +----+  :
        :          +------| OP |--:---- OUT
        :          |      +----+  :
        :          |         |    :
        :  +----+  |      +----+  :
     +--:--| PG |--+      | EG |  :
     |  :  +----+         +----+  :
     |  +....................|....+
     |                       |
 Frequency               Envelope
 information             information
```

- OP: sine table.
- PG: phase generator. Circuit that generates frequency (phase) information. Generates the speed at which the data of the sine table is read out.
- EG: envelope generator. Controls the output level of the sine table, and the change of the output level over time.

In other words, if frequency information is given to the PG and envelope information to the EG, the operator outputs a sine wave. However, with this alone only a sine wave can be obtained, which is not very interesting. So, by connecting several operators, it was made possible to create tones that contain harmonic components.

[Boxed note:]

> The principle of FM... by modulating a sine wave with a sine wave, a waveform with a complex harmonic structure can be made.

Figure 2.1 shows the block diagram of 2-operator FM, which is the basis of the FM method.

<!-- page 54 -->
<!-- printed page 18 -->

The YM2612 makes FM tones by connecting 4 operators. The method of connection is called the algorithm, and 8 kinds of algorithm can be selected.

-> See 2-2-2 Algorithm

[Boxed note:]

> Algorithm... the form in which the operators are connected (how they are combined). In 4-operator FM there are 8 kinds. Because the algorithm determines the role of each operator, it is the parameter to decide first when creating a tone.

The beta in Figure 2.1 represents the feedback ratio of feedback modulation. Feedback feeds an operator's own output back to its input and applies self modulation. This effect is equal to operators being connected infinitely, and because the harmonic structure becomes integer-order harmonics, it is effective for sawtooth-like waveforms, for example string type tones. The feedback function can be thought of as one of the connection forms.

-> See 2-2-2 Algorithm

Operators are distinguished by calling the modulating side the modulator, and the modulated (whether or not there is modulation) output side the carrier. However, the original function of the operator does not change, and depending on the algorithm it can be either a modulator or a carrier.

These are no more than names for the role, that is, whether each operator works as a carrier or as a modulator when an algorithm is selected.

In Figure 2.1, OP1 is the modulator and OP2 is the carrier.

To summarize the above, sound creation with the FM sound source is done by making the following settings.

[Boxed note:]

> A. Select the algorithm and decide the role of each operator.
>
> B. Set the parameters of the PG (phase generator) and decide the output frequency of each operator.
>
> C. Set the parameters of the EG (envelope generator) and decide the envelope and output level of each operator.
>
> D. Use feedback FM depending on the tone.

[Figure: block diagram of 2-operator FM. Two operators, OP1 and OP2, each in a dotted frame and each with the same three boxes OP, PG and EG as in the operator diagram of 2-2-1. In both, "Frequency information" enters PG, "Envelope information" enters the bottom of EG, EG connects up to the bottom of OP, and the output of PG joins the line into the left side of OP. The output of the OP box of OP1 goes to the input line of the OP box of OP2, whose output is OUT. A branch from the output of OP1 goes back through a box marked beta, above OP1, to the input line of the OP box of OP1.]

```
   +-----------[beta]---------+
   |     OP1                  |        OP2
   |   +....................+ |   +....................+
   |   :             +----+ : |   :             +----+ :
   +---:------+------| OP |-:-+---:------+------| OP |-:---- OUT
       :      |      +----+ :     :      |      +----+ :
       :      |         |   :     :      |         |   :
       : +----+      +----+ :     : +----+      +----+ :
    +--:-| PG |      | EG | :  +--:-| PG |      | EG | :
    |  : +----+      +----+ :  |  : +----+      +----+ :
    |  +................|...+  |  +................|...+
    |                   |      |                   |
Frequency          Envelope  Frequency         Envelope
information        information information     information
```

beta: self feedback

Figure 2.1

<!-- page 55 -->
<!-- printed page 19 -->

#### 2-2-2. Algorithm

The combination (connection form) of the operators is called the algorithm. For a 4-operator FM method such as that of the YM2612, 8 kinds of algorithm are provided, and the operators function as carriers or modulators according to the algorithm selected.

However, the 4th slot is always set as a carrier, regardless of the algorithm.

The selection of the algorithm is the most important element in sound creation with an FM sound source. The basic procedure of sound creation starts by first selecting the algorithm best suited to the target tone. After that, the parameters are set for each slot to determine the tone.

Figure 2.2 shows the forms of the algorithms. The features of each algorithm are shown below.

- Features of each algorithm

1) Serial 4-stage mode

   Connects the 4 slots in series and performs multiple modulation. In the multiple modulation method, as a result of the repeated successive modulation, a very complex harmonic structure is obtained at the final carrier output.

   The basic tone is made with S4 and S3, and S2 and S1 adjust the harmonic components to give subtle flavor to the tone.

2) Double modulation serial 3-stage mode

   Modulates S3 with the combined output of S2 and S1. As in 1), the basic tone is made with S4 and S3, and more detailed sound creation is done by setting the parameters of S2 and S1.

3) Double modulation mode (1)

   S4 is modulated by two series of modulators. The basic tone is made with S1 and S4, and S2 and S3 add an additional sound that gives the tone a natural feel.

4) Double modulation mode (2)

   Very similar to 3), but because self feedback cannot be applied to S3, it is suited to the sound of woodwind instruments such as the flute. S2 and S1 make the noise component.

1) to 4) have one carrier, so they give a single tone type and are suited to the tones of solo instruments with complex harmonic components.

5) Serial 2-stage, 2-parallel mode

   This is an algorithm made up of two series of 2 operators. This mode is somewhat unsuited to tones with many harmonic components, but because sound creation is relatively simple and two kinds of tone can be created, it can be used for a wide range of sound creation.

<!-- page 56 -->
<!-- printed page 20 -->

6) Common modulation 3-parallel mode

   The common modulator S1 modulates the three carriers S2, S3 and S4.

7) Serial 2-stage + 2 sine mode

   The combined output of one 2-operator FM and two sine waves is obtained.

8) 4-parallel sine wave synthesis mode

   An output that combines four sine waves is obtained. However, for S1, a distorted sound can be made by applying feedback.

In algorithms with more than one carrier, the parameters related to the frequency information of each carrier are the deciding factor in sound creation.

For example, with algorithm "7", setting the Multiple of each carrier to a different value gives a coupler effect like an organ sound. Furthermore, by shifting the pitch slightly with the Detune setting value, the sound undulates, and a so-called chorus (detune) effect can be made.

[TN: The list above numbers the algorithms 1) to 8), while Figure 2.2 numbers them 0 to 7 with matching names in the same order. By that numbering, algorithm "7" is item 8).]

<!-- page 57 -->
<!-- printed page 21 -->

[Figure: Figure 2.2 Algorithm. A grid of 2 columns by 4 rows, one cell per algorithm, numbered 0 to 7. S1 - S4 are the slots, drawn as boxes. M: modulator, C: carrier. In every cell S1 has a feedback line from its output back to its input.]

[TN: The figure is printed only as block diagrams. The table, its "Connection" column and the "fb" abbreviation below are supplied here as a restatement of the drawing. In cell 7 the feedback line of S1 is drawn from the common output line, at a point between S1 and S2, back to the top of S1.]

| No. | Name | S1 | S2 | S3 | S4 | Connection |
|---|---|---|---|---|---|---|
| 0 | Serial 4-stage mode | M | M | M | C | S1 -> S2 -> S3 -> S4 -> output |
| 1 | Double modulation serial 3-stage mode | M | M | M | C | (S1 + S2) -> S3 -> S4 -> output |
| 2 | Double modulation mode (1) | M | M | M | C | S2 -> S3; (S1 + S3) -> S4 -> output |
| 3 | Double modulation mode (2) | M | M | M | C | S1 -> S2; (S2 + S3) -> S4 -> output |
| 4 | Serial 2-stage, 2-parallel mode | M | C | M | C | S1 -> S2; S3 -> S4; (S2 + S4) -> output |
| 5 | Common modulation 3-parallel mode | M | C | C | C | S1 -> S2, S1 -> S3, S1 -> S4; (S2 + S3 + S4) -> output |
| 6 | Serial 2-stage + 2 sine mode | M | C | C | C | S1 -> S2; (S2 + S3 + S4) -> output |
| 7 | 4-parallel sine synthesis mode | C | C | C | C | (S1 + S2 + S3 + S4) -> output |

```
"fb" = feedback line from the output of S1 to its input

0:  fb[S1]M--[S2]M--[S3]M--[S4]C--

1:  fb[S1]M--+
             +--[S3]M--[S4]C--
      [S2]M--+

2:         fb[S1]M--+
                    +--[S4]C--
    [S2]M----[S3]M--+

3:  fb[S1]M--[S2]M--+
                    +--[S4]C--
             [S3]M--+

4:  fb[S1]M--[S2]C--+
                    +--
      [S3]M--[S4]C--+

5:           +--[S2]C--+
    fb[S1]M--+--[S3]C--+--
             +--[S4]C--+

6:  fb[S1]M
        |
      [S2]C  [S3]C  [S4]C
        |      |      |
        +------+------+
               |
               +--

7:  fb[S1]C  [S2]C  [S3]C  [S4]C
        |      |      |      |
        +------+--+---+------+
                  |
                  +--
```

Figure 2.2 Algorithm

M: modulator

C: carrier

<!-- page 58 -->
<!-- printed page 22 -->

#### 2-2-3. Feedback

The 1st slot of each channel has a self feedback function. Feedback is a function in which an operator performs self modulation by returning its own output to its input as the modulation signal. The feedback ratio beta represents the modulation degree, and can be set in 8 steps from 0 to 7.

Feedback gives a state equal to several operators set to the same frequency being connected in series. The effect is an integer-order harmonic structure with evenly distributed harmonic components, that is, the harmonic spectrum seen in a sawtooth wave, and it is suited to string type tones or, by deepening the modulation degree, to the generation of noise components and so on.

[Figure: on the left, a box S1 with a line from its output back to its input. An equals sign. On the right, three S1 boxes connected output to input, with a line that is dotted at its left end coming into the first one.]

```
 +------+
 |      |
 +-[S1]-+---    =    .......--[S1]--[S1]--[S1]--
```

##### [] FB/Algorithm: $B0 - $B2

This is the register that sets the modulation degree of the self feedback, and the algorithm.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $B0 - $B2 | / | / | Feedback | Feedback | Feedback | Algorithm | Algorithm | Algorithm |

Table 2.2 shows the feedback modulation degree.

Table 2.2 Modulation degree of self feedback

| Feedback | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|---|
| Modulation degree | OFF | pi/16 | pi/8 | pi/4 | pi/2 | pi | 2 pi | 4 pi |

<!-- page 59 -->
<!-- printed page 23 -->

### 2-3. PG (phase generator)

The output frequency of an operator (the speed at which the sine table of the OP is read out with the given phase values) is determined by the frequency (phase) information generated by the PG. In other words, by increasing and decreasing the phase value, the operator can sound at any output frequency.

The phase value, that is, the frequency information, is set with the parameters F-Number/Block, Multiple and Detune.

#### 2-3-1. F-Number and Block

The scale of musical sounds is made up of a combination of the pitch within one octave and the octave. So, if the pitch within one octave is made with the F-Number and the octave information is set with the Block, a scale of 8 octaves can easily be created.

The F-Number value within one octave can be calculated with the following formula once the master clock and the frequency of the required pitch are decided.

```
F-Number = (144 x fnote x 2^20 / phiM) / 2^(B-1)

    fnote : sounding frequency
    phiM  : master clock
    B     : block data

(Example)  Find the F-Number of A4 (440 Hz) when phiM = 8 MHz.

    F-Number (A4) = (144 x 440 x 2^20 / 8 x 10^6) / 2^(4-1)
                  = 1038.1
```

##### [] F-Number/Block: $A0 - $A2 / $A4 - $A6

These are the registers that set the F-Number and Block data. The F-Number is made up of a total of 11 bits, the lower 8 bits / upper 3 bits, and the Block of 3 bits. This data works as data common to the 4 operators in the channel.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A4 - A6 / A0 - A2 | / | / | Block | Block | Block | F-Num2 | F-Num2 | F-Num2 | F-Num1 | F-Num1 | F-Num1 | F-Num1 | F-Num1 | F-Num1 | F-Num1 | F-Num1 |

[TN: The first D7 - D0 group is $A4 - $A6 and the second is $A0 - $A2; a dotted line separates them.]

[Handwritten: in faint pencil below bits D5 - D0 of the first group, two rows of digits, one digit under each bit. Upper row "1 0 1 0 1" and a sixth mark that may be "1" [unclear], with a vertical stroke between the second and third digits. Lower row "1 1 0 0 1" [unclear] and a sixth mark, a curve open to the left, that may be "0" or "2" [unclear], with a scribbled mark above its fourth digit.]

[Boxed note:]

> Always set the F-Number/Block data in the following order.
>
> (1) Data write of Block/F-Num2: $A4 - $A6
>
> (2) Data write of F-Num1: $A0 - $A2

<!-- page 60 -->
<!-- printed page 24 -->

#### 2-3-2. Setting example of the F-Number table

phiM = 8 MHz, octave: 4 (C4# - C5), A4 = 440 Hz.

| Note | Pitch [Hz] | F-Number | F11 - F9 (D2 D1 D0) | F8 - F5 (D7 D6 D5 D4) | F4 - F1 (D3 D2 D1 D0) | Key Code N4 | Key Code N3 | Key Code Division |
|---|---|---|---|---|---|---|---|---|
| C# | 277.2 | 654.0 | 010 | 1000 | 1110 | 0 | 0 | 0 |
| D | 293.7 | 692.8 | 010 | 1011 | 0100 | 0 | 0 | 0 |
| D# | 311.1 | 734.0 | 010 | 1101 | 1110 | 0 | 0 | 0 |
| E | 329.6 | 777.7 | 011 | 0000 | 1001 | 0 | 0 | 0 |
| F | 349.2 | 823.9 | 011 | 0011 | 0111 | 0 | 0 | 0 |
| F# | 370.0 | 872.9 | 011 | 0110 | 10[blank]0 | 0 | 0 | 0 |
| G | 392.0 | 924.8 | 011 | 1001 | 1100 | 0 | 1 | 1 |
| G# | 415.3 | 979.8 | 011 | 1101 | 0011 | 0 | 1 | 1 |
| A | 440.0 | 1038.1 | 100 | 0000 | 1110 | 1 | 0 | 2 |
| A# | 466.2 | 1099.8 | 100 | 0100 | 1100 | 1 | 0 | 2 |
| B | 493.9 | 1165.2 | 100 | 1000 | 1101 | 1 | 1 | 3 |
| C | 523.3 | 1234.5 | 100 | 1101 | 0010 | 1 | 1 | 3 |

[TN: In the F# row the third digit of F4 - F1 (D1) is missing from the print: "10 0" with a blank space. The F-Number column value 872.9 corresponds to 1000 if cut to 872; 1010 would be 874.]

[TN: The printed bits are the F-Number cut to an integer in every complete row except A#, where 100 0100 1100 is 1100, the rounded value of 1099.8 (1099 would be 100 0100 1011).]

#### 2-3-3. Creating the Key Code from the F-Number

One of the parameters of the envelope generator is the Key-scale function. Key-Scale can give scaling in which the envelope rate (time) changes according to the pitch being sounded. (See 2-4. EG.)

The division within one octave that is needed for key scaling is done using the F-Number value, and this division data is called the Key Code.

One octave is divided into 4 from the upper 4 bits (F11 - F8) of the F-Number data.

* Frequency division within one octave (N4, N3)

```
N4 = F11
N3 = F11 . (F10 + F9 + F8) + /F11 . F10 . F9 . F8
```

[TN: "." is the printed centered dot (AND), "+" is OR. /F11 is printed as F11 with an overbar; the overbar is drawn over the letter F.]

Furthermore, a Key Code of 32 steps over the full range of 8 octaves is made from the 3 bits of the Block data.

The frequency division for Detune, explained in the next item, is also done with this Key Code.

<!-- page 61 -->
<!-- printed page 25 -->

#### 2-3-4. Multiple

Multiple is the parameter that sets the multiplication factor of the frequency information made by the F-Number. The factors that can be set are as shown in Table 2.3.

#### 2-3-5. Detune

Detune is the parameter that gives a subtle frequency shift, per slot, to the frequency information made by the F-Number. Detune also takes a value corresponding to each piece of frequency information according to the Key Code obtained from the F-Number.

##### [] Detune/Multiple

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $30 - $3E | / | Detune | Detune | Detune | Multiple | Multiple | Multiple | Multiple |

Table 2.3 Multiplication factor by Multiple

| Multiple(H) | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | A | B | C | D | E | F |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Factor | 1/2 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 | 13 | 14 | 15 |

Table 2.4 Detune

| Detune | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|---|
| FD | 0 | 1 | 2 | 3 | 0 | -1 | -2 | -3 |

* D6 is the sign bit.

[TN: In the table below "^" stands for the printed up arrow. The manual does not explain the arrow; it is read here as "same value as the row above". The table has no title of its own. It is printed as two halves side by side, blocks 0 - 3 on the left and blocks 4 - 7 on the right; they are given one after the other here. No unit is printed for the values.]

| BLOCK | NOTE | FD=0 | FD=1 | FD=2 | FD=3 |
|---|---|---|---|---|---|
| 0 | 0 | 0.000 | 0.000 | 0.053 | 0.106 |
| 0 | 1 | ^ | ^ | ^ | ^ |
| 0 | 2 | ^ | ^ | ^ | ^ |
| 0 | 3 | ^ | ^ | ^ | ^ |
| 1 | 0 | ^ | 0.053 | 0.106 | ^ |
| 1 | 1 | ^ | ^ | ^ | 0.159 |
| 1 | 2 | ^ | ^ | ^ | ^ |
| 1 | 3 | ^ | ^ | ^ | ^ |
| 2 | 0 | ^ | ^ | ^ | 0.212 |
| 2 | 1 | ^ | ^ | 0.159 | ^ |
| 2 | 2 | ^ | ^ | ^ | ^ |
| 2 | 3 | ^ | ^ | ^ | 0.264 |
| 3 | 0 | ^ | 0.106 | 0.212 | ^ |
| 3 | 1 | ^ | ^ | ^ | 0.317 |
| 3 | 2 | ^ | ^ | ^ | ^ |
| 3 | 3 | 0.000 | ^ | 0.264 | 0.370 |

| BLOCK | NOTE | FD=0 | FD=1 | FD=2 | FD=3 |
|---|---|---|---|---|---|
| 4 | 0 | 0.000 | 0.106 | 0.264 | 0.423 |
| 4 | 1 | ^ | 0.159 | 0.317 | 0.423 |
| 4 | 2 | ^ | ^ | ^ | 0.476 |
| 4 | 3 | ^ | ^ | 0.370 | 0.529 |
| 5 | 0 | ^ | 0.212 | 0.423 | 0.582 |
| 5 | 1 | ^ | ^ | ^ | 0.635 |
| 5 | 2 | ^ | ^ | 0.476 | 0.688 |
| 5 | 3 | ^ | 0.264 | 0.529 | 0.741 |
| 6 | 0 | ^ | ^ | 0.582 | 0.846 |
| 6 | 1 | ^ | 0.317 | 0.635 | 0.899 |
| 6 | 2 | ^ | ^ | 0.688 | 1.005 |
| 6 | 3 | ^ | 0.370 | 0.741 | 1.058 |
| 7 | 0 | ^ | 0.423 | 0.846 | 1.164 |
| 7 | 1 | ^ | ^ | ^ | ^ |
| 7 | 2 | ^ | ^ | ^ | ^ |
| 7 | 3 | 0.000 | ^ | ^ | ^ |

<!-- page 62 -->
<!-- printed page 26 -->

### 2-4. EG (envelope generator)

The EG is the circuit that generates the change over time of the volume and tone, from the rise of the sound until it disappears.

The EG is made up of an envelope generator that generates the envelope, and an output control circuit that determines the level of the envelope generator. The envelope information for starting the EG is set for each operator by the EG parameters placed in the registers.

#### 2-4-1. Envelope generator

Generates the envelope that forms the change of the sound over time. The envelope is expressed by the four rates attack, decay, sustain and release, and by the sustain level.

Figure 2.3 shows the envelope waveform.

[Figure: Figure 2.3 Envelope waveform and each parameter. Vertical axis: level, with a dotted line at 0dB at the top and the horizontal axis at 54dB at the bottom. Horizontal axis: time. Dotted horizontal lines mark Total Level (a little below 0dB) and Sustain Level (below Total Level). Dotted vertical lines separate the sections AR, DR, SR and RR.]

| Section | Starts at | Ends at | Shape drawn |
|---|---|---|---|
| AR | Key-on, 54dB | Total Level | Rising curve, steep at first and then flatter |
| DR | Total Level | Sustain Level | Falling straight line |
| SR | Sustain Level | Key-off, at a level between Sustain Level and 54dB | Falling straight line, less steep than DR |
| RR | Key-off | 54dB | Falling straight line, steeper than SR |

```
 Level
  0dB  |- - - - - - - - - - - - - - - -
       |      . - - - - - - - - - - - -  Total Level
       |    /   \
       |- -/- - - -\- - - - - - - - - -  Sustain Level
       |  /         :  - _
       | /    :     :       - _
       |/     :     :           \
 54dB  +------+-----+-----------+--\---
       |- AR -|- DR-|--- SR ----|-RR-|   Time
     Key-on                  Key-off
```

* The waveform of the envelope changes exponentially during attack, and linearly during the other rates.

Figure 2.3 Envelope waveform and each parameter

##### [] AR (Attack Rate): $50 - $5E

The attack rate is the speed of reaching the maximum level from the moment of Key-on, and AR is the parameter that determines this rate. It is set with 5 bits; 32 steps, and the larger AR is, the faster the rise. If it is set to "0", the attack rate becomes infinite and the EG does not start, so no change of the envelope is obtained.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $50 - $5E | KS | KS | / | Attack Rate | Attack Rate | Attack Rate | Attack Rate | Attack Rate |

Note: for KS, see the following item. [TN: KS is printed shaded in the layout.]

##### [] DR (Decay Rate): $60 - $6E

The decay rate is the speed of attenuation from the maximum level to the sustain level, and DR is the parameter that determines this rate. It is set with 5 bits; 32 steps, and the larger DR is, the faster the attenuation. If it is set to "0", the decay rate becomes infinite and the sound is sustained at the maximum level.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $60 - $6E | AMON | / | / | Decay Rate | Decay Rate | Decay Rate | Decay Rate | Decay Rate |

Note: for AMON, see 2-5. LFO. [TN: AMON is printed shaded in the layout.]

[TN: "infinite" for AR = 0 and DR = 0 is printed as a statement about the rate. The results given (the EG does not start, the sound is sustained) fit an infinitely long time, not an infinitely high speed; that reading is not printed.]

<!-- page 63 -->
<!-- printed page 27 -->

##### [] SL (Sustain Level): $80 - $8E

The sustain level is the level (attenuation amount) of the point where the decay rate switches to the sustain rate, and SL is the parameter that determines this level. It is set with 4 bits; 16 steps, and the larger SL is, the larger the attenuation amount. If it is set to "0", the attenuation amount becomes 0, and no feeling of attenuation by the decay is obtained. The weighting of each bit is as shown in Table 2.5.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $80 - $8E | Sustain Level | Sustain Level | Sustain Level | Sustain Level | Release Rate | Release Rate | Release Rate | Release Rate |

Table 2.5 Weighting of each bit of SL

| | D7 | D6 | D5 | D4 |
|---|---|---|---|---|
| Attenuation amount (dB) | 24 | 12 | 6 | 3 |

Note: when D7 - D4 are all "1" (15), it becomes 93 dB.

[TN: The sum of the four weights is 45 dB; the note states 93 dB as a separate value for 15. Figure 2.3 on the previous page prints 54dB as the bottom of the level axis, which is less than 93 dB.]

##### [] SR (Sustain Rate): $70 - $7E

The sustain rate is the speed of attenuation from the sustain level, and SR is the parameter that determines this rate. It is set with 5 bits; 32 steps, and the larger SR is, the faster the attenuation. If it is set to "0", the sustain level is held.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $70 - $7E | / | / | / | Sustain Rate | Sustain Rate | Sustain Rate | Sustain Rate | Sustain Rate |

##### [] RR (Release Rate): $80 - $8E

The release rate is the speed of attenuation after Key-off, and RR is the parameter that determines this rate. It is set with 4 bits; 16 steps, and the larger RR is, the faster the attenuation.

The envelope of the operator is made by setting the A. D. S. R. parameters above. However, with this alone, an envelope with the same rate is always given to the operator regardless of its output frequency, and this can be unnatural depending on the tone.

So, by using the F-Number/Block data, each rate was made to change according to the pitch. This function is called key scaling.

##### [] KS (Key-Scale): $50 - $5E

Key scale is the function that changes the time of the envelope according to the pitch. In other words, the higher the sound, the shorter each rate becomes. It can be set with 2 bits; 4 steps. At 0 there is no effect, and at 3 the difference (of time) is largest.

Table 2.6 shows the key scaling values of the rates by KS.

<!-- page 64 -->
<!-- printed page 28 -->

Each rate of the envelope generator is finally determined by the setting data of the A. D. S. R. parameters and the key scaling value. This value is expressed by the following formula.

```
Rate = 2R + Rks     ; when R = 0, Rate = 0
```

- R is the set value of each A. D. S. R. parameter. However, for RR (Release Rate), (set value x 2 + 1) is taken as R.
- Rks is the key scaling value.

Note: The maximum of Rate is 63. Whenever the result of the calculation is larger than 63, Rate = 63.

**Table 2.6 Key-Scaling of Rate**

[TN: The first column has no heading for the values 0 to 3 of the lower four rows. "Block" and "Note" label the two header rows. The table is printed in two halves, Block 0-3 and Block 4-7. Merged cells are repeated here.]

| Block | 0 | 0 | 0 | 0 | 1 | 1 | 1 | 1 | 2 | 2 | 2 | 2 | 3 | 3 | 3 | 3 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Note | 0 | 1 | 2 | 3 | 0 | 1 | 2 | 3 | 0 | 1 | 2 | 3 | 0 | 1 | 2 | 3 |
| 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| 1 | 0 | 0 | 0 | 0 | 1 | 1 | 1 | 1 | 2 | 2 | 2 | 2 | 3 | 3 | 3 | 3 |
| 2 | 0 | 0 | 1 | 1 | 2 | 2 | 3 | 3 | 4 | 4 | 5 | 5 | 6 | 6 | 7 | 7 |
| 3 | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 | 13 | 14 | 15 |

| Block | 4 | 4 | 4 | 4 | 5 | 5 | 5 | 5 | 6 | 6 | 6 | 6 | 7 | 7 | 7 | 7 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Note | 0 | 1 | 2 | 3 | 0 | 1 | 2 | 3 | 0 | 1 | 2 | 3 | 0 | 1 | 2 | 3 |
| 0 | 2 | 2 | 2 | 2 | 2 | 2 | 2 | 2 | 3 | 3 | 3 | 3 | 3 | 3 | 3 | 3 |
| 1 | 4 | 4 | 4 | 4 | 5 | 5 | 5 | 5 | 6 | 6 | 6 | 6 | 7 | 7 | 7 | 7 |
| 2 | 8 | 8 | 9 | 9 | 10 | 10 | 11 | 11 | 12 | 12 | 13 | 13 | 14 | 14 | 15 | 15 |
| 3 | 16 | 17 | 18 | 19 | 20 | 21 | 22 | 23 | 24 | 25 | 26 | 27 | 28 | 29 | 30 | 31 |

<!-- page 65 -->
<!-- printed page 29 -->

#### 2-4-2. SSG-type Envelope Control

The envelope of the envelope generator can be controlled by preset SSG-type envelopes. The SSG-type Envelope is made up of the same waveforms as the envelopes found in SSG sound sources, and makes it possible to add envelope changes that cannot be obtained by setting the EG parameters alone. The envelope shapes are shown in Figure 2.4.

When this envelope is used, the EG parameters correspond as follows.

1. The data setting of AR is fixed to "$1F".
2. The change of the envelope in the Key-on state is determined by the DR and SR rates and the level setting by SL.
3. RR works the same as in the normal mode, and sets the decay time after Key-off.

##### SSG-EG: $90-$9E

| Address | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $90-$9E | / | / | / | / | SSG-EG | SSG-EG | SSG-EG | SSG-EG |

**Figure 2.4 SSG-type envelopes**

| No | D3 | D2 | D1 | D0 | Envelope shape |
|---|---|---|---|---|---|
| 0 | 1 | 0 | 0 | 0 | [Figure: vertical rise to the top, then a slope down to the bottom, repeated (falling sawtooth)] |
| 1 | 1 | 0 | 0 | 1 | [Figure: vertical rise to the top, one slope down to the bottom, then held flat at the bottom] |
| 2 | 1 | 0 | 1 | 0 | [Figure: vertical rise to the top, slope down to the bottom, slope up to the top, slope down, and so on (repeating triangle, starting downward)] |
| 3 | 1 | 0 | 1 | 1 | [Figure: vertical rise to the top, one slope down to the bottom, vertical rise to the top, then held flat at the top] |
| 4 | 1 | 1 | 0 | 0 | [Figure: slope up from the bottom to the top, then a vertical drop to the bottom, repeated (rising sawtooth)] |
| 5 | 1 | 1 | 0 | 1 | [Figure: one slope up from the bottom to the top, then held flat at the top] |
| 6 | 1 | 1 | 1 | 0 | [Figure: slope up from the bottom to the top, slope down to the bottom, slope up, and so on (repeating triangle, starting upward)] |
| 7 | 1 | 1 | 1 | 1 | [Figure: one slope up from the bottom to the top, vertical drop to the bottom, then held flat at the bottom] |

<!-- page 66 -->
<!-- printed page 30 -->

#### 2-4-3. Output control circuit

The level of the envelope created by the envelope generator is set in the output control circuit. This determines the output level of the operator. Its dynamic range is 96 dB, and the resolution that can be set is 0.75 dB.

A point to note here is that the output level is expressed as an amount of attenuation. In other words, what is set is the attenuation when the maximum value of the operator output is taken as 0 dB.

##### TL (Total Level): $40-$4E

The output level is set with the total level. The weight of each bit indicates an amount of attenuation. Therefore "00" gives 0 dB (level max), and "7F" gives an attenuation of 96 dB (level min).

However, in the case of the YM2612, the built-in D/A converter is 9 bit, so the actual analog audio output is equivalent to 54 dB. Therefore, compared with the OPN, the analog audio output may overflow or underflow even when exactly the same parameters are set.

| Address | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $40-$4E | / | Total Level | Total Level | Total Level | Total Level | Total Level | Total Level | Total Level |

**Table 2.8 Weight of each TL bit**

| | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| Attenuation (dB) | 48 | 24 | 12 | 6 | 3 | 1.5 | 0.75 |

[TN: The printed weights add up to 95.25 dB for "7F"; the text prints 96 dB.]

<!-- page 67 -->
<!-- printed page 31 -->

### 2-5. LFO: Low Frequency Oscillator

The LFO is a function that modulates operators with the output of a built-in low frequency oscillator to give the sound a periodic change. The LFO waveform of the YM2612 is a sine wave, and the modulation is controlled by 5 kinds of parameters.

##### LFO FREQ.: $22

Sets the on/off control of the LFO and the oscillation frequency that determines the speed of the LFO.

| Address | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $22 | / | / | / | / | ON | FREQ.CONT | FREQ.CONT | FREQ.CONT |

- D3: LFO on when "1".
- D2-D0: Setting of the oscillation frequency.

| FREQ.CONT | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|---|
| freq (Hz) | 3.98 | 5.56 | 6.02 | 6.37 | 6.88 | 9.63 | 48.1 | 72.2 |

##### PMS (Phase Modulation Sensitivity): $B4-$B6

A periodic change in pitch is obtained by adding the LFO to (modulating) the frequency (phase) information set with F-Number/Block. PMS is a parameter that sets the depth of modulation, the degree of phase modulation, per channel.

##### AMS (Amplitude Modulation Sensitivity): $B4-B6

[TN: Printed "$B4-B6", without the second "$".]

By adding the LFO to the Total Level, the output level of an operator can be changed periodically. AMS is a parameter that sets the depth of modulation, the degree of amplitude modulation, per channel.

The effect on the sound of amplitude modulation by the LFO differs according to the role of the operator. That is, when a carrier is modulated the volume changes, and with a modulator the timbre changes.

| Address | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $B4-$B6 | L | R | AMS | AMS | / | PMS | PMS | PMS |

[TN: L (D7) and R (D6) are printed shaded.]

| PMS | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|---|
| Degree of modulation (cent) | 0 | 3.4 | 6.7 | 10 | 14 | 20 | 40 | 80 |

| AMS | 0 | 1 | 2 | 3 |
|---|---|---|---|---|
| Degree of modulation (dB) | 0 | 1.4 | 5.9 | 11.8 |

<!-- page 68 -->
<!-- printed page 32 -->

##### AMON: $60-$6E

A switch for turning amplitude modulation on/off for each slot. On when "1".

| Address | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $60-$6E | AMON | / | / | Decay Rate | Decay Rate | Decay Rate | Decay Rate | Decay Rate |

[TN: "Decay Rate" (D4-D0) is printed shaded.]

The LFO is set with the above parameters.

When a sufficient effect cannot be obtained with the built-in LFO, a software LFO (sawtooth wave, square wave, triangle wave, S/H, etc.) is necessary. For this, it should be sufficient to give data corresponding to the LFO waveform to the operator parameters in interrupt processing that uses the built-in timer.

Figure 2.5 shows a block diagram of the LFO function.

**Figure 2.5 LFO function block diagram**

[Figure: block diagram]

```
                                       +- CH. 1 ------------------------------------+
                                       |             +- Operators ----------------+ |
 +-------+                             |             |  [S1]   [S2]   [S3]   [S4] | |
 |       |      ON/OFF switch          |             |   |      |      |      |   | |
 |  LFO  |------o/ o--------+----------+-+->[PMS]--->|   sw     sw     sw     sw  | |
 |       |     $22 "D3"     |          | |           |   |      |      |      |   | |
 +-------+                  |          | +->[AMS]----+---+------+------+------+   | |
     |                      |          |  $B4 "D5-D0 |        AMON $6* "D7"       | |
     |                      |          |             +----------------------------+ |
 +--------------+           |          +--------------------------------------------+
 | FREQ.CONTROL |           |
 +--------------+           |          +--------------------------------------------+
   $22 "D2-D0"              +--------->| CH. 2                                      |
                            |          +--------------------------------------------+
                            :                       :
                            :                       :
                            |          +--------------------------------------------+
                            +--------->| CH. 6                                      |
                                       +--------------------------------------------+
```

- FREQ.CONTROL ($22 "D2-D0") is connected to the LFO.
- The LFO output passes an ON/OFF switch ($22 "D3") and goes to every channel, CH. 1 to CH. 6 (CH. 3 to CH. 5 are represented by a dashed line).
- Inside CH. 1 the signal branches to PMS and AMS ($B4 "D5-D0). The PMS output goes with an arrow to the whole operator block. The AMS output goes to a line that is connected to each of the slots S1, S2, S3 and S4 through one switch per slot (AMON $6* "D7").

[TN: The closing quote of `$B4 "D5-D0` is missing in the original. In the diagram above, "switch" and "sw" are not printed; the original draws switch symbols there, and the label of the first one is only "ON/OFF". The bulleted description is also not printed text.]

**[Reference]** The periodic change of the sound by the LFO gives the following musical effects.

- Change of pitch: vibrato
- Change of volume (level): tremolo
- Change of timbre (tone): wah-wah

<!-- page 69 -->
<!-- printed page 33 -->

### 2-6. Accumulator

The accumulator cumulatively adds the slot outputs (9 bits) of each channel sent from the operators, and sends the result to the D/A converter.

Therefore, it needs no particular attention when creating sounds.

### 2-7. D/A converter and output selection

#### 2-7-1. D/A converter

The D/A converter converts the result calculated by the accumulator into an analog voltage.

The YM2612 can also D/A convert data written to the register at address $2A. This is done by coding analog audio into 8-bit data and writing that data sequentially to the $2A register.

The sampling rate in this case is 55.5 kHz.

-> See 2-1-2. Registers for D/A.

#### 2-7-2. Output selection

The YM2612 has 2 channels of analog output called MOL and MOR, and can distribute 6 channels of FM sound, or 5 channels of FM sound + 1 PCM sound, to MOL and MOR respectively.

##### L/R: $B4-$B6 "D7, D6"

"1" is ON, and the sound is output to that CH.

However, even when "0" is specified, the sound may be slightly audible, depending on the timbre parameters and total level that are set.

<!-- page 70 -->
<!-- printed page 34 -->

## 3. Electrical characteristics

### 3-1. Absolute maximum ratings

| Item | Rated value | Unit |
|---|---|---|
| Pin voltage | -0.3 to 7.0 | V |
| Operating ambient temperature | 0 to 70 | deg C |
| Storage temperature | -50 to 125 | deg C |

### 3-2. Recommended operating conditions

| Item | Symbol | Minimum | Standard | Maximum | Unit |
|---|---|---|---|---|---|
| Power supply voltage | Vcc | 4.75 | 5.0 | 5.25 | V |
| Power supply voltage | GND | | 0 | | V |

<!-- page 71 -->
<!-- printed page 35 -->

### 3-3. DC characteristics (operating ambient temperature Ta = 0 to 70 deg C)

[TN: A leading "/" on a signal name stands for the overbar in the original (active low). "phiM" is the Greek letter phi followed by M.]

| Item | Pins | Symbol | Condition | Minimum | Standard | Maximum | Unit |
|---|---|---|---|---|---|---|---|
| Input High level voltage | All inputs | VIH | | 2.0 | | Vcc | V |
| Input Low level voltage | All inputs | VIL | | -0.3 | | 0.8 | V |
| Clock input High level voltage | phiM | VCH | | 2.0 | | Vcc | V |
| Clock input Low level voltage | phiM | VCL | | -0.3 | | 0.8 [unclear] | V |
| Input leak current | phiM, /WR, /RD, A0, A1 | IL | Vin = 0 to 5V | -10 | | 10 | uA |
| Three-state input current (off state) | D0-D7 | ITSL | Vin = 0 to 5V | -10 | | 10 | uA |
| Output High level voltage | D0-D7 | VOH1 | IOH1 = 0.4mA | 2.4 | | | V |
| Output High level voltage | D0-D7 | VOH2 | IOH2 = 40uA | 3.3 | | | V |
| Output Low level voltage | D0-D7 | VOL | IOL = 2mA | | | 0.4 | V |
| Output leak current (off state) | /IRQ | IOL | VOH = 0 to 5V | -10 | | 10 | uA |
| Analog output voltage | MOR, MOL | VOA | Maximum volume, RL = 2.2 kohm | 1.4 | 1.5 | 1.6 | Vpp |
| Analog output voltage | MOR, MOL | VC | RL = 2.2 kohm | | 3.0 | | V |
| Power supply current | | ICC | | | | 110 | mA |
| Pull-up resistance | /TEST, /IC, /CS | RPU | | 60 | | 600 | kohm |
| Input capacitance | All inputs | CI | f = 1MHz | | | 10 | pF |
| Output capacitance | All outputs | CO | | | | 10 | pF |

[TN: The maximum of VCL is partly faded on the scan. The remaining strokes fit 0.8.]

<!-- page 72 -->
<!-- printed page 36 -->

### 3-4. AC characteristics (operating ambient temperature Ta = 0 to 70 deg C)

| Item | Pins | Symbol | Condition | Minimum | Standard | Maximum | Unit |
|---|---|---|---|---|---|---|---|
| Input clock frequency | phiM | fC | (Figure 3-1) | | 8.0 | | MHz |
| Input clock duty | phiM | | | | 50 | | % |
| Input clock rise time | phiM | TCR | (Figure 3-1) | | | 50 | nS |
| Input clock fall time | phiM | TCF | (Figure 3-1) | | | 50 | nS |
| Address setup time | A0, A1 | TAS | (Figure 3-2, 3) | 10 | | | nS |
| Address hold time | A0, A1 | TAH | (Figure 3-2, 3) | 10 | | | nS |
| Chip select write width | /CS | TCSW | (Figure 3-2) | 200 | | | nS [unclear] |
| Write pulse width | /WR | TWW | (Figure 3-2) | 200 | | | nS |
| Write data setup time | D0-D7 | TWDS | (Figure 3-2) | 100 | | | nS |
| Write data hold time | D0-D7 | TWDH | (Figure 3-2) | 20 | | | nS |
| Chip select read width | /CS | TCSR | (Figure 3-3) | 350 | | | nS |
| Read pulse width | /RD | TRW | (Figure 3-3) | 350 | | | nS |
| Read data access time | D0-D7 | TACC | (Figure 3-3) CL = 100pF | | | 250 | nS |
| Read data hold time | D0-D7 | TRDH | (Figure 3-3) | 10 | | | nS |

[TN: The unit of TCSW is partly covered by a punch hole; "n" and the top of the second letter are visible.]

\* Reset

| Item | Pins | Symbol | Condition | Minimum | Standard | Maximum | Unit |
|---|---|---|---|---|---|---|---|
| Reset pulse width | /IC | TICW | (Figure 3-4) | | 192 | | cycles |

### 3-5. DAC characteristics

| Item | Pins | Symbol | Condition | Minimum | Standard | Maximum | Unit |
|---|---|---|---|---|---|---|---|
| Maximum output amplitude | MOR, MOL | VOUT | | | 2/5Vcc | | V |
| Resolution | MOR, MOL | | | | 9 | | BIT |

<!-- page 73 -->
<!-- printed page 37 -->

The settings of the timing charts are referenced to VH = 2.0V and VL = 0.8V.

[TN: In Figures 3-1 to 3-4 only the signal names, the time labels, 2.0V and 0.8V, the captions and the notes are printed. The waveform descriptions and the From/To tables are read from the drawings. The manual does not explain the hatching or the middle level of D0-D7.]

**Figure 3-1 Clock timing**

[Figure: waveform of phiM with two horizontal reference lines, 2.0V and 0.8V. The signal starts low, rises, stays high, falls, stays low and rises again.]

| Label | From | To |
|---|---|---|
| TCR | rising edge crosses 0.8V | same rising edge crosses 2.0V |
| TCF | falling edge crosses 2.0V | same falling edge crosses 0.8V |
| 1/fC | rising edge crosses 0.8V | next rising edge crosses 0.8V |

**Figure 3-2 Write timing**

[Figure: waveforms of A0, A1; /CS; /WR; D0-D7, from top to bottom]

- A0, A1: change (crossing of high and low), stable, change.
- /CS: high, falls after A0, A1 are stable, low, rises before A0, A1 change.
- /WR: hatched between the high and the low line until it falls after /CS has fallen, low, rises together with /CS, then hatched again.
- D0-D7: middle level (single line), becomes valid after /WR has fallen, stays valid past the rise of /CS and /WR, then returns to the middle level.

| Label | From | To |
|---|---|---|
| TAS | A0, A1 stable | /CS falls to the low level |
| TCSW | /CS falls to the low level | /CS starts to rise from the low level |
| TAH | /CS starts to rise from the low level | A0, A1 start to change |
| TWW | /WR falls to the low level | /WR starts to rise from the low level (same time as /CS) |
| TWDS | D0-D7 valid | /CS and /WR start to rise from the low level |
| TWDH | /CS and /WR start to rise from the low level | D0-D7 stop being valid |

(Note) TCSW, TWW, TWDS and TWDH are referenced to the time when either /CS or /WR goes to the HIGH level.

[TN: In the drawings of Figures 3-2 and 3-3 the reference marks on the rising edges of /CS, /WR and /RD are at the low level, not at the high level.]

**Figure 3-3 Read timing**

[Figure: waveforms of A0; /CS; /RD; D0-D7, from top to bottom]

- A0: a high line and a low line; the high line falls to low, only low, then a high line rises again. The low line is drawn over the whole width.
- /CS: high, falls after A0 is low, low, rises before A0 changes.
- /RD: hatched between the high and the low line until it falls after /CS has fallen, low, rises together with /CS, then hatched again.
- D0-D7: middle level (single line) until /RD has fallen, then a hatched section, then a crossing, then valid, stays valid past the rise of /CS and /RD, then returns to the middle level.

| Label | From | To |
|---|---|---|
| TAS | A0 low | /CS falls to the low level |
| TCSR | /CS falls to the low level | /CS starts to rise from the low level |
| TAH | /CS starts to rise from the low level | A0 starts to change |
| TRW | /RD falls to the low level | /RD starts to rise from the low level (same time as /CS) |
| TACC | /RD falls to the low level | D0-D7 valid |
| TRDH | /CS and /RD start to rise from the low level | D0-D7 stop being valid |

(Note) TACC is referenced to the time when whichever of /CS and /RD is later goes to the LOW level.

TCSR, TRW and TRDH are referenced to the time when either /CS or /RD goes to the HIGH level.

<!-- page 74 -->
<!-- printed page 38 -->

**Figure 3-4 Reset pulse width**

[Figure: waveforms of phiM and /IC. phiM is a continuous clock; the middle part is replaced by a dashed line. /IC is high, falls, stays low, and rises. TICW is measured from the rising edge of phiM (at its high reference level) where /IC has fallen to the low level, to the rising edge of phiM where /IC has risen to the high level.]

[Handwritten: 26ms (below the low part of /IC)]

[TN: 192 cycles (page 72) of an 8.0 MHz clock are 24 us, so the handwritten unit "ms" does not agree with the printed values. The handwriting is clearly "ms". A dot stands to the left of the "2" at middle height; it looks like one of the many specks on this page, not a decimal point.]

<!-- page 75 -->
<!-- printed page 1 -->

## PSG Manual

Revised October 24, 1989

The PSG (Programable Sound Generator) contains 3 tone generators and 1 noise generator.

Access from the CPU is by a write to I/O area 7FH. The basic clock is 3.579545MHz for NTSC and 3.546895MHz for PAL. This difference is about 1%, so it does not need to be considered, but please note that the interrupt interval is different. The data sent from the CPU is latched immediately inside the PSG, so no wait is necessary. The sound output is turned OFF by the power-on reset, but please also turn the output OFF by software near the beginning of the program.

### (1) Tone generator

Each tone generator consists of a frequency setting section (programmable counter) and a level setting section (programmable attenuator).

#### (1)-1 Method of calculating the 10bit division ratio n

In the frequency setting section, the basic clock is divided to 1/32 by a divider circuit, and the result is divided by the tone counter, which is set with the 10 bits F9 (MSB: most significant bit) to F0 (LSB: least significant bit). Therefore, if the basic clock frequency is divided by 32 and then by the desired frequency, and the resulting value is set in F9-F0, the desired frequency can be output.

```
n = N / (32 x f)

    where  n: 10bit division ratio (F9-F0)
           N: basic clock
           f: desired frequency
```

#### (1)-2 Tone frequency setting

Set the 10bit division ratio n (F9-F0) in the tone counter to set the desired frequency. The 1st byte and the 2nd byte are distinguished by the most significant bit.

1st byte

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| * | REG. ADDR. | REG. ADDR. | REG. ADDR. | n | n | n | n |
| 1 | R2 | R1 | R0 | F3 | F2 | F1 | F0 |

2nd byte

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| * | | n | n | n | n | n | n |
| 0 | x | F9 | F8 | F7 | F6 | F5 | F4 |

| R2 | R1 | R0 | Control register assignment | 1st |
|---|---|---|---|---|
| 0 | 0 | 0 | Tone generator 1 | 8x |
| 0 | 1 | 0 | Tone generator 2 | Ax |
| 1 | 0 | 0 | Tone generator 3 | Cx |

**Output frequency versus division ratio**

[Figure: log-log graph. Horizontal axis: division ratio n, labelled 1, 10, 100, 1K. Vertical axis: frequency f (Hz), labelled 10, 100, 1K, 10K, 100K. Five parallel straight lines fall from the upper left to the lower right, one per basic clock. The topmost line starts above 100K at n = 1 and ends a little above 100 at n = 1K; the lowest starts at about 30K at n = 1 and ends at about 30 at n = 1K. The legend in the graph is very small and blurred:]

| Line style | Legend text |
|---|---|
| Long dashes | 4MHz [unclear] |
| Solid | 3.579MHz [unclear] |
| Dashes | 3 MHz [unclear] |
| Dash-dot | 2 MHz [unclear] |
| Dash-dash-dash | 1 MHz [unclear] |

Formula above the legend: f = N/(32n) [Hz] [unclear], followed by a second line of small characters below "[Hz]" [illegible].

<!-- page 76 -->
<!-- printed page 2 -->

#### (1)-3 Example of frequency setting

As an example, consider outputting the desired frequency 440Hz (in music, the "A" in the middle) from tone 1 with a basic clock frequency of 3.579545MHz (NTSC).

a. Calculation of the division ratio n

```
n = N / (32 x f)
  = 3579545 / (32 x 440)
  ~ 254.229          (approximately equal)
```

n is a 10bit integer, so it is rounded to n = 254.

Therefore, the frequency actually output is

```
f = N / (32 x n)
  = 3579545 / (32 x 254)
  ~ 440.397 (Hz)
```

Here, the cent error dC (delta C) is found with the following formula.

```
dC = {(f' - f) / f} / (1200th root of 2 - 1)
   ~ {(440.397 - 440) / 440} / (1200th root of 2 - 1)
   ~ (0.397 / 440) / 0.000578
   ~ 1.56

   f: true frequency    f': actual frequency    1200th root of 2: the 1200th root of 2
```

[TN: In the original, "~" is the "approximately equal" sign and "1200th root of 2" is written as a root sign with a small 1200.]

b. Data sent to the PSG

```
n = 254
  = 0011111110B
```

1st byte

| * | REG. ADDR. | REG. ADDR. | REG. ADDR. | n | n | n | n |
|---|---|---|---|---|---|---|---|
| 1 | R2 | R1 | R0 | F3 | F2 | F1 | F0 |

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| 1 | 0 | 0 | 0 | 1 | 1 | 1 | 0 |

2nd byte

| * | | n | n | n | n | n | n |
|---|---|---|---|---|---|---|---|
| 0 | x | F9 | F8 | F7 | F6 | F5 | F4 |

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| 0 | x | 0 | 0 | 1 | 1 | 1 | 1 |

#### (1)-4 Tone level setting

The frequency set in the tone generator is sent to the level setting section, where its volume is set. The level setting section is a programmable attenuator, and the volume can be set in 16 steps from 0 [db] to OFF with a 4bit attenuation value.

1st byte only

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| * | REG. ADDR. | REG. ADDR. | REG. ADDR. | ATT. DATA | ATT. DATA | ATT. DATA | ATT. DATA |
| 1 | R2 | R1 | R0 | A3 | A2 | A1 | A0 |

| R2 | R1 | R0 | Control register assignment | HEX |
|---|---|---|---|---|
| 0 | 0 | 1 | Tone 1 attenuation | 9x |
| 0 | 1 | 1 | Tone 2 attenuation | Bx |
| 1 | 0 | 1 | Tone 3 attenuation | Dx |

<!-- page 77 -->
<!-- printed page 3A -->

[TN: The page number "3A" is handwritten.]

Attenuation

| [db] | A3 | A2 | A1 | A0 | HEX |
|---|---|---|---|---|---|
| 0 | 0 | 0 | 0 | 0 | x0 |
| 2 | 0 | 0 | 0 | 1 | x1 |
| 4 | 0 | 0 | 1 | 0 | x2 |
| 6 | 0 | 0 | 1 | 1 | x3 |
| 8 | 0 | 1 | 0 | 0 | x4 |
| 10 | 0 | 1 | 0 | 1 | x5 |
| 12 | 0 | 1 | 1 | 0 | x6 |
| 14 | 0 | 1 | 1 | 1 | x7 |
| 16 | 1 | 0 | 0 | 0 | x8 |
| 18 | 1 | 0 | 0 | 1 | x9 |
| 20 | 1 | 0 | 1 | 0 | xA |
| 22 | 1 | 0 | 1 | 1 | xB |
| 24 | 1 | 1 | 0 | 0 | xC |
| 26 | 1 | 1 | 0 | 1 | xD |
| 28 | 1 | 1 | 1 | 0 | xE |
| OFF | 1 | 1 | 1 | 1 | xF |

### (2) Noise generator

[TN: The number "(2" is removed by a punch hole; only ")" is visible. The next section is (3), and page 79 refers to this section as (2).]

The noise generator consists of a noise generating circuit and a level setting section. The source of the noise supplied by the noise generating circuit is a shift register with EX-OR feedback. The shift register is cleared every time the noise control register is changed.

The shift clock of this shift register is determined by 4 modes selected with NF0 and NF1. For example, when NF0 = NF1 = 0, the shift clock is (N/32)/16. In this case, if FB = 0, this shift clock is divided by 16 and gives synchronous noise with a frequency of N/(32 x 16 x 16). If FB = 1, the shift register is driven by this shift clock with EX-OR feedback and white noise is created.

#### (2)-1 Noise generating circuit control

1st byte only

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| * | REG. ADDR. | REG. ADDR. | REG. ADDR. | | | SHIFT | SHIFT |
| 1 | 1 | 1 | 0 | x | FB | NF1 | NF0 |

| FB | Noise selection |
|---|---|
| 0 | Synchronous noise |
| 1 | White noise |

| NF1 | NF0 | Shift clock | k |
|---|---|---|---|
| 0 | 0 | (N/32)/k | 16 |
| 0 | 1 | (N/32)/k | 32 |
| 1 | 0 | (N/32)/k | 64 |
| 1 | 1 | Tone generator 3 | |

N: basic clock

Note at the row NF1 = 1, NF0 = 1: <- In this case the timbre of the noise can be varied continuously.

[TN: The last row has no "k" cell in the original.]

<!-- page 78 -->
<!-- printed page 4 -->

[TN: The page number "4" is handwritten.]

a. Synchronous noise (FB = 0)

- When not NF0 = NF1 = 1

[Figure: timing chart of the clock N/(32 x k) and the noise output. The clock is a square wave with 50% duty; part of it is replaced by a dotted line.]

```
              __    ______      ______                  ______
N/(32 x k)      |__|      |____|      |_____......_____|      |__

                   |<-1 clock->|<-     15 clocks     ->|
                    ___________                         _________
Noise         _____|           |________.......________|
```

[TN: Read from the figure, not printed as text: the noise goes high at a rising edge of the clock, stays high for 1 clock, and is low for 15 clocks. It then goes high again.]

Note: The frequency of the noise is (N/(32 x k))/16 = N/(32 x k x 16)

- When NF0 = NF1 = 1 (control by tone 3)

[Figure: the same timing chart, with "Tone 3" as the clock instead of N/(32 x k)]

```
              __    ______      ______                  ______
Tone 3          |__|      |____|      |_____......_____|      |__

                   |<-1 clock->|<-     15 clocks     ->|
                    ___________                         _________
Noise         _____|           |________.......________|
```

Note: The frequency of the noise is the frequency of TONE3 / 16 = N/(32 x n x 16)

b. White noise (FB = 1)

Spectrum when NF1 = 0, NF = 1, n = 1

[TN: Printed "NF = 1"; probably NF0 = 1.]

[Figure: spectrum graph. Horizontal axis: frequency f (Hz), labelled 0, 10K, 20K. Vertical axis: output level (dB), labelled 0, -20, -40, -60, -80, -100. The curve starts at 0 dB at 0 Hz, falls to about -27 dB at about 1K, and from there to 20K stays an irregular, on average flat band, mostly between about -18 dB and -35 dB, with single dips to about -40 dB.]

#### (2)-2 Noise level setting

1st byte only

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| * | REG. ADDR. | REG. ADDR. | REG. ADDR. | ATT. DATA | ATT. DATA | ATT. DATA | ATT. DATA |
| 1 | 1 | 1 | 1 | A3 | A2 | A1 | A0 |

Note: The control of the attenuation is the same as for tones.

<!-- page 79 -->
<!-- printed page 5 -->

### (3) Register address field

The PSG determines which control register the data was sent for from the 3 bits R2-R0 of the 1ST byte. This is as in the table below.

| R2 | R1 | R0 | Control register assignment | 1st |
|---|---|---|---|---|
| 0 | 0 | 0 | Tone 1 division ratio | 8x |
| 0 | 0 | 1 | Tone 1 attenuation | 9x |
| 0 | 1 | 0 | Tone 2 division ratio | Ax |
| 0 | 1 | 1 | Tone 2 attenuation | Bx |
| 1 | 0 | 0 | Tone 3 division ratio | Cx |
| 1 | 0 | 1 | Tone 3 attenuation | Dx |
| 1 | 1 | 0 | Noise generating circuit control | Ex |
| 1 | 1 | 1 | Noise attenuation | Fx |

### (4) Correspondence between the elements of sound and the PSG

| Element of sound | Physical element | Correspondence to the PSG |
|---|---|---|
| Pitch of the sound | Frequency | (1)-2 Tone frequency setting, (2)-1 Noise generating circuit control |
| Timbre | Harmonic structure | This is mainly a matter of waveform. For tones the PSG has only a pulse waveform with a duty of 50%, but because 3 frequencies can be output at the same time, the harmonic structure can be controlled by using this together with attenuation control. In synchronous noise mode it outputs a tone with a duty of 6.25%. |
| Loudness of the sound | Amplitude | The attenuation of the 3 tones and the noise can be controlled with 4-bit data as in (1)-3 and (2)-2. |
| How the sound is sounded | Envelope [Figure: envelope curve: flat at the bottom, steep rise to a peak, slight fall to a sustained level, then a fall back to the bottom] | Can be realized by controlling each attenuation with external data. This is possible within the range of rewriting the 4-bit attenuation data at each step to perform sequence control of the envelope. For frequency, it is possible within the range of controlling the tone frequency and the noise frequency as components. |

[TN: "(1)-3" in the row "Loudness of the sound" is as printed. The tone level setting is item (1)-4 on page 76; (1)-3 is the frequency setting example.]

<!-- page 80 -->
<!-- printed page 6 -->

**Relation between pitch and division ratio in 12-tone equal temperament (basic clock: 3.579545MHz)**

| Pitch | Division ratio | HEX 1st | HEX 2nd | PSG output [Hz] | Actual frequency [Hz] |
|---|---|---|---|---|---|
| A 2 | 1017 | X9 | 3F | 109.991 | 110.000 |
| A#2 | 960 | X0 | 3C | 116.522 | 116.541 |
| B 2 | 906 | XA | 38 | 123.467 | 123.471 |
| C 3 | 855 | X7 | 35 | 130.832 | 130.813 |
| C#3 | 807 | X7 | 32 | 138.613 | 138.591 |
| D 3 | 762 | XA | 2F | 146.799 | 146.832 |
| D#3 | 719 | XF | 2C | 155.578 | 155.563 |
| E 3 | 679 | X7 | 2A | 164.744 | 164.814 |
| F 3 | 641 | X1 | 28 | 174.510 | 174.614 |
| F#3 | 605 | XD | 25 | 184.894 | 184.997 |
| G 3 | 571 | XB | 23 | 195.904 | 195.998 |
| G#3 | 539 | XB | 21 | 207.534 | 207.652 |
| A 3 | 508 | XC | 1F | 220.199 | 220.000 |
| A#3 | 480 | X0 | 1E | 233.044 | 233.082 |
| B 3 | 453 | X5 | 1C | 246.934 | 246.942 |
| C 4 | 428 | XC | 1A | 261.357 | 261.626 |
| C#4 | 404 | X4 | 19 | 276.884 | 277.183 |
| D 4 | 381 | XD | 17 | 293.598 | 293.665 |
| D#4 | 360 | X8 | 16 | 310.725 | 311.127 |
| E 4 | 339 | X3 | 15 | 329.973 | 329.628 |
| F 4 | 320 | X0 | 14 | 349.565 | 349.228 |
| F#4 | 302 | XE | 12 | 370.400 | 369.994 |
| G 4 | 285 | XD | 11 | 392.495 | 391.995 |
| G#4 | 269 | XD | 10 | 415.840 | 415.305 |
| A 4 | 254 | XE | 0F | 440.397 | 440.000 |
| A#4 | 240 | X0 | 0F | 466.087 | 466.164 |
| B 4 | 226 | X2 | 0E | 494.960 | 493.883 |
| C 5 | 214 | X6 | 0D | 522.715 | 523.251 |
| C#5 | 202 | XA | 0C | 553.767 | 554.365 |
| D 5 | 190 | XE | 0B | 588.742 | 587.330 |
| D#5 | 180 | X4 | 0B | 621.450 | 622.254 |
| E 5 | 170 | XA | 0A | 658.005 | 659.255 |
| F 5 | 160 | X0 | 0A | 699.131 | 698.456 |
| F#5 | 151 | X7 | 09 | 740.801 | 739.989 |
| G 5 | 143 | XF | 08 | 782.244 | 783.991 |
| G#5 | 135 | X7 | 08 | 828.600 | 830.609 |
| A 5 | 127 | XF | 07 | 880.795 | 880.000 |
| A#5 | 120 | X8 | 07 | 932.174 | 932.328 |
| B 5 | 113 | X1 | 07 | 989.920 | 987.767 |
| C 6 | 107 | XB | 06 | 1045.429 | 1046.502 |
| C#6 | 101 | X5 | 06 | 1107.534 | 1108.731 |
| D 6 | 95 | XF | 05 | 1177.484 | 1174.659 |
| D#6 | 90 | XA | 05 | 1242.899 | 1244.508 |
| E 6 | 85 | X5 | 05 | 1316.011 | 1318.510 |
| F 6 | 80 | X0 | 05 | 1398.262 | 1396.913 |
| F#6 | 76 | XC | 04 | 1471.854 | 1479.978 |
| G 6 | 71 | X7 | 04 | 1575.506 | 1567.982 |
| G#6 | 67 | X3 | 04 | 1669.566 | 1661.219 |
| A 6 | 64 | X0 | 04 | 1747.827 | 1760.000 |
| A#6 | 60 | XC | 03 | 1864.349 | 1864.655 |
| B 6 | 57 | X9 | 03 | 1962.473 | 1975.533 |

Note: f = 3579545 / (32 x n)     n: 10bit division ratio

The highest frequency is at n = 1.

<!-- page 81 -->
<!-- printed page 7 -->

Note: The preceding table is calculated with 440Hz as the concert pitch.

Note: Regarding HEX, the X part is

- TONE1 -> 8
- TONE2 -> A
- TONE3 -> C

1st is the 1st byte.

2nd is the 2nd byte.

The upper limit is = 3579545 / (32 x 1)

[Figure: notes on a treble staff and a bass staff, continued downward with 11 ledger lines, with an arrow and the frequency of each note and two braces on the right. One empty ledger line is drawn between the two staves.]

[TN: The column headings and the staff positions in the table are not printed; the positions are read from the figure.]

| Note on the staff | Frequency | Pitch | Brace |
|---|---|---|---|
| Treble staff, 2nd space from the bottom | 440 Hz | A4 | TONE 1-3, duty 50% |
| Bass staff, top line | 220 Hz | A3 | TONE 1-3, duty 50% |
| Bass staff, bottom space | 110 Hz | A2 | TONE 1-3, duty 50% |
| On the 3rd ledger line below the bass staff | 55 Hz | A1 | Bass sound in synchronous noise mode, duty 6.25% |
| Between the 6th and the 7th ledger line below the bass staff | 27.5 Hz | A0 | Bass sound in synchronous noise mode, duty 6.25% |
| On the 10th ledger line below the bass staff | 13.75Hz | | Bass sound in synchronous noise mode, duty 6.25% |

<!-- page 82 -->
<!-- printed page 8 -->

### Data control and supplementary items

**Data input timing chart**

[Figure: chart with one column per PSG register and one row per case. Time runs from top to bottom. Boxes are writes to the register of the column; arrows give the order of the writes.]

The header of the chart is "PSG". Its columns, from left to right:

| NOISE | NOISE | TONE #3 | TONE #3 | TONE #2 | TONE #2 | TONE #1 | TONE #1 | |
|---|---|---|---|---|---|---|---|---|
| Attenuation byte | Shift register control | Attenuation byte | Frequency byte | Attenuation byte | Frequency byte | Attenuation byte | Frequency byte | (description of the case) |

A long arrow pointing down on the right side of the chart, next to the rows from "Power on" to example 3, is labelled: "Flow of data control timing (controlled by an external processor [unclear])".

[TN: The two or three characters before "external" in the arrow label are illegible.]

The rows, from top to bottom:

[TN: The "Description" column is printed text. The "Sequence of writes" column is read from the boxes and arrows; only the box labels "OFF", "1st", "2nd", "set", "set 1" and so on, "set (OFF)" and "shift register set" are printed.]

| Description | Sequence of writes |
|---|---|
| Power on | (no writes) |
| Set each ATT to OFF. | TONE #1 attenuation: OFF -> TONE #2 attenuation: OFF -> TONE #3 attenuation: OFF -> NOISE attenuation: OFF |
| When only #1 is output at A dB for time t (example 1) | TONE #1 frequency: 1st, 2nd -> TONE #1 attenuation: set -> (time t) -> TONE #1 attenuation: OFF |
| When the envelope is controlled with only #2, fixed at f HZ (example 2) | TONE #2 frequency: 1st, 2nd -> TONE #2 attenuation: set 1, set 2, set 3, set 4, set 5 (OFF) [unclear] |
| When a chord is output with #1, 2, 3 for time t only (example 3) | TONE #1 frequency: 1st, 2nd -> TONE #2 frequency: 1st, 2nd -> TONE #3 frequency: 1st, 2nd -> TONE #1 attenuation: set -> TONE #2 attenuation: set -> TONE #3 attenuation: set -> TONE #1 attenuation: set (OFF) -> TONE #2 attenuation: set (OFF) -> TONE #3 attenuation: set (OFF) |
| When the envelope of #1, 2 is controlled for time t only (example 4) | TONE #1 frequency: 1st, 2nd -> TONE #2 frequency: 1st, 2nd -> TONE #1 attenuation: set 1 -> TONE #2 attenuation: set 1 -> TONE #1 attenuation: set 2 -> TONE #2 attenuation: set 2 -> TONE #1 attenuation: set 3 -> TONE #2 attenuation: set 3 -> TONE #1 attenuation: set (OFF) -> TONE #2 attenuation: set (OFF) |
| When the clock of the shift register is made variable with TONE #3 while the attenuation of NOISE stays fixed (example 5) | TONE #3 frequency: 1st, 2nd -> NOISE shift register control: shift register set -> NOISE attenuation: set 1 -> TONE #3 frequency: (tall empty box, lasting for most of the time t) -> NOISE attenuation: set (OFF) |

Details of the figure:

- Example 1: a vertical line from "set" to "OFF" is marked with the time t [unclear].
- Example 2: the five attenuation boxes are stacked without gaps. A vertical line runs along their right side, with four pairs of small marks next to it, one pair near each of the four boundaries between the boxes [illegible]. The last label reads as "set 5 (OFF)"; its digit is blurred.
- Example 3: a vertical line runs from "set" to "set (OFF)" in the attenuation column of each of the three tones. The one of TONE #1 is marked with the time t [unclear].
- A break mark (wavy double lines) crosses all columns between example 3 and example 4.
- Example 4: a vertical line runs along the attenuation boxes of TONE #1 (on the right side, with arrow heads) and of TONE #2 (on the left side).
- Example 5: a vertical arrow runs from "set 1" to "set (OFF)" in the NOISE attenuation column, marked with the time t [unclear].
- Note in example 5 pointing to the TONE #3 frequency box "1st, 2nd": "Set the frequency at the start beforehand."
- Note in example 5 in the TONE #3 attenuation column: "The sound output of #3 is not needed, so ATT stays OFF."

[TN: In the description of example 5 the original has the misprints "atteeshon" for "atteneeshon" (attenuation) and "furokku" for "kurokku" (clock).]

<!-- page 83 -->
<!-- printed page 9 -->

[TN: The lower right corner of this sheet is folded over. The page number "9" and the last letter of "END" are visible on the scan of the back, PDF page 84.]

When frequencies below the range generated by the tone generator section are output, the output in the table below is possible with the synchronous noise mode of the noise generator section. (Basic clock: 3.579545MHz)

| Pitch | Division ratio | HEX (TONE3) 1st | HEX (TONE3) 2nd | PSG output [Hz] | Actual frequency [Hz] |
|---|---|---|---|---|---|
| C 0 | 428 | CC | 1A | 16.335 | 16.352 |
| C#0 | 404 | C4 | 19 | 17.305 | 17.324 |
| D 0 | 381 | CD | 17 | 18.350 | 18.354 |
| D#0 | 360 | C8 | 16 | 19.420 | 19.445 |
| E 0 | 339 | C3 | 15 | 20.623 | 20.602 |
| F 0 | 320 | C0 | 14 | 21.848 | 21.827 |
| F#0 | 302 | CE | 12 | 23.150 | 23.125 |
| G 0 | 285 | CD | 11 | 24.531 | 24.500 |
| G#0 | 269 | CD | 10 | 25.990 | 25.957 |
| A 0 | 254 | CE | 0F | 27.525 | 27.500 |
| A#0 | 240 | C0 | 0F | 29.130 | 29.135 |
| B 0 | 226 | C2 | 0E | 30.935 | 30.868 |
| C 1 | 214 | C6 | 0D | 32.670 | 32.703 |
| C#1 | 202 | CA | 0C | 34.610 | 34.648 |
| D 1 | 190 | CE | 0B | 36.796 | 36.708 |
| D#1 | 180 | C4 | 0B | 38.841 | 38.891 |
| E 1 | 170 | CA | 0A | 41.125 | 41.203 |
| F 1 | 160 | C0 | 0A | 43.696 | 43.654 |
| F#1 | 151 | C7 | 09 | 46.300 | 46.249 |
| G 1 | 143 | CF | 08 | 48.890 | 48.999 |
| G#1 | 135 | C7 | 08 | 51.787 | 51.913 |
| A 1 | 127 | CF | 07 | 55.050 | 55.000 |
| A#1 | 120 | C8 | 07 | 58.261 | 58.270 |
| B 1 | 113 | C1 | 07 | 61.870 | 61.735 |
| C 2 | 107 | CB | 06 | 65.339 | 65.406 |
| C#2 | 101 | C5 | 06 | 69.221 | 69.296 |
| D 2 | 95 | CF | 05 | 73.593 | 73.416 |
| D#2 | 90 | CA | 05 | 77.681 | 77.782 |
| E 2 | 85 | C5 | 05 | 82.251 | 82.407 |
| F 2 | 80 | C0 | 05 | 87.391 | 87.307 |
| F#2 | 76 | CC | 04 | 91.991 | 92.499 |
| G 2 | 71 | C7 | 04 | 98.469 | 97.999 |
| G#2 | 67 | C3 | 04 | 104.348 | 103.826 |

Note: E3H is set in the noise generating circuit control (synchronous noise mode).

f = frequency of TONE3 / 16 = 3579545 / (32 x n x 16)

PSG Manual END

<!-- page 84 -->

[Blank page]

[TN: Back of the sheet of PDF page 83. Only show-through and the folded corner of page 83 ("D" and "9") are visible.]
