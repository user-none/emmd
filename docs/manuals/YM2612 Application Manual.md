# YM2612 Application Manual (English translation)

English translation of the Yamaha YM2612 Application Manual
(preliminary), PDF pages 2-40 of the scanned Japanese "MEGADRIVE Sound
Tool Materials". Page 40 is a feedback/connection table bound with it.
Printed page 21 (Figure 2.2, algorithm diagrams) is not in the scan.

The same manual is part of `Mega Drive Software Development Manual
Complement.md`, PDF pages 35-74, from another scan that includes printed page
21 (PDF page 57). These values are hard to read here and were taken from that
scan: the width of DR and SR on page 12, address 6E in Table 2.1, the bits of
A and A# and the missing digit of F# in the F-Number table, the 2^20 in the
F-Number formula, LFO frequencies 2 and 3, the L in D7 of $B4-$B6, and the
minimum and standard Vcc.

Each page starts with a `<!-- page N -->` marker matching the PDF page
number, so any statement can be checked against the scan. Values that
could not be read with certainty are marked `[unclear]` or `[illegible]`;
translator notes are marked `[TN: ...]`. Values are transcribed as
printed, including misprints.

<!-- page 2 -->

[stamp: PRELIMINARY]

YM2612
Application Manual

[stamp over the title: A04062]

Yamaha Corporation, Semiconductor Division

<!-- page 3 -->

## Overview

The YAMAHA sound generator LSI YM2612 is an FM-type sound generator LSI with a
built-in D/A converter. While maintaining compatibility with the OPN (YM2203),
it additionally makes 6 simultaneous voices possible.

## Features

- 4 operators, 6 simultaneous voices.
- Built-in sine-wave LFO function.
- Software compatible with the YM2203.
- Built-in 9-bit D/A converter. 2 ch output.
- Master clock .... 8 MHz
- Nch-Si gate MOS LSI
- Single 5 V power supply
- 24 pin plastic DIP

[stamp: A04062, with a second faint stamp, partly illegible]

Page number: 1

<!-- page 4 -->

## 1. Configuration and Functions

### 1-1. Main Functions

The functions of the YM2612 are as follows.
(Basically the same as the OPN (YM2203).)

| Item | Description |
|------|-------------|
| Sound generation mode | 4-operator FM type, 6 simultaneous voices. |
| Algorithms | 8 types. |
| Parameters | See register addresses and the FM sound generator section. |
| LFO function | Sine-wave LFO. Pitch (PM) and amplitude (AM) modulation. LFO frequency variable. PMS and AMS control, and AM on/off per operator possible. |
| Composite sine wave synthesis | Possible on 1 of the 6 voices. |
| Timer function | 2 types of timer, A and B. |
| Output control | Built-in 9-bit D/A converter. L and R on/off. |
| PCM function | Sampling rate 55.5kHz |

[The text "6 simultaneous voices", "LFO function" and "Output control" are
highlighted (screened) in the original.]

[stamp: A04062, with a second faint stamp, partly illegible]

Page number: 2

<!-- page 5 -->

### 1-2. Block Diagram

Figure: Block diagram of the YM2612. A rectangular outline encloses nine blocks arranged in a 3 x 3 grid:
- Top row: BUS CTRL, TIMING CTRL, TIMER.
- Middle row: PG, OP, DAC.
- Bottom row: REG, EG, LFO.

External pins and connections:
- /CS, /RD, /WR (top, active low) -> BUS CTRL.
- A1, A0 (left) -> BUS CTRL; D0-D7 (left) <-> BUS CTRL (bidirectional).
- phiM (top) -> TIMING CTRL.
- /IC (left) -> REG.
- TIMER -> /IRQ (right).
- DAC -> MOL and MOR (right).

Internal connections:
- BUS CTRL -> REG (line down the left side).
- TIMING CTRL -> TIMER.
- A vertical line from REG/EG area goes up to TIMING CTRL (arrow into TIMING CTRL).
- REG -> EG.
- PG <-> OP (bidirectional).
- OP -> DAC.
- EG -> OP (arrow up).
- LFO -> EG, and LFO -> PG (line from LFO running to PG with an arrow up into PG).
- A dot connects a line at the bottom of TIMER.

[stamp: A04062 over the PG block, with a second faint stamp, partly illegible]

Page number: 3

<!-- page 6 -->

### 1-3. Pin Assignment

Figure: 24-pin DIP package outline (notch at top) with pin names, numbers and
directions:

| Pin name | Pin | I/O | | I/O | Pin | Pin name |
|----------|-----|-----|-|-----|-----|----------|
| GND | 1 | I | | I | 24 | phiM |
| D0 | 2 | I/O | | I | 23 | Vcc |
| D1 | 3 | I/O | | I | 22 | AVcc |
| D2 | 4 | I/O | | O | 21 | MOL |
| D3 | 5 | I/O | | O | 20 | MOR |
| D4 | 6 | I/O | | I | 19 | AGND |
| D5 | 7 | I/O | | I | 18 | A1 |
| D6 | 8 | I/O | | I | 17 | A0 |
| D7 | 9 | I/O | | I | 16 | /RD |
| /TEST | 10 | I/O | | I | 15 | /WR |
| /IC | 11 | I | | I | 14 | /CS |
| GND | 12 | I | | O | 13 | /IRQ |

[Overbars in the original on TEST, IC, RD, WR, CS, IRQ are written here with a
leading "/".]

[stamp: A04062 and a second faint stamp, partly illegible, over pins 17-18]

Page number: 4

<!-- page 7 -->

### 1-4. Pin Functions

**phiM**
Master clock input.

**MOL, MOR**
2-channel analog outputs. Output through a source follower.

**D0-D7**
8-bit bidirectional data bus. Exchanges data with the processor.

**/CS, /RD, /WR, A1, A0**
Control the D0-D7 data bus.

| /CS | /RD | /WR | A1 | A0 | Address range | Contents |
|-----|-----|-----|----|----|---------------|----------|
| 0 | 1 | 0 | 0 | 0 | $21-$2C | Writes the register address for timer etc. |
| | | | | | $30-$B6 | Writes the register address for channels 1-3. |
| 0 | 1 | 0 | 0 | 1 | $21-$2C | Writes the register data for timer etc. |
| | | | | | $30-$B6 | Writes the register data for channels 1-3. |
| 0 | 1 | 0 | 1 | 0 | $30-$B6 | Writes the register address for channels 4-6. |
| 0 | 1 | 0 | 1 | 1 | $30-$B6 | Writes the register data for channels 4-6. |
| 0 | 0 | 1 | 0 | 0 | $XX | Reads the status. |
| 1 | X | X | X | X | $XX | D0-D7 become high impedance. |

[The second group of rows ($21-$2C / $30-$B6 data write) is partly obscured by
a stamp (A04062); the A0 value "1" and the range "$21-$2C" are partly covered
but readable.]

**/IRQ**
Interrupt signal issued by the two timers. Goes low when the time programmed
into a timer has elapsed. Open-drain output.

**/IC**
Initializes the internal registers.

**/TEST**
Pin for testing this LSI. Do not connect it to anything.

**GND, AGND**
Ground pins.

**Vcc, AVcc**
+5 V power supply pins.

Page number: 5

<!-- page 8 -->

### 1-5. Data Bus Control

Data bus control for specifying register addresses and for reading/writing data
is performed with the /CS, /WR, /RD, A1 and A0 signals. The address ranges and
data contents that can be controlled by the states of these signals are as
shown in Table 1.1 in 1-4. Pin Functions.

The YM2612 registers consist of two register banks that share the addresses
$20-$B6. The bank is selected by the bus control signal A1. With this method
every register can be accessed.

The assignment of register addresses by A1 is as follows.

Figure: Two register blocks side by side.
- Left, captioned "When A1 = "0"": addresses $20-$2F labeled "FM common section"; below it, from $30 to $B6, a block labeled "FM (CH1-CH3)".
- Right, captioned "When A1 = "1"": from $30 to $B6, a block labeled "FM (CH4-CH6)" [partly obscured by stamps A04062 and a second faint stamp]. There is no block for $20-$2F.

Figure 1.1 Register address assignment

The register control modes selected by /CS, /WR, /RD, A0 and A1 are as shown in
Table 1.2 below.

Table 1.2 Read/write mode selection

| | /CS | /WR | /RD | A1 | A0 | Mode |
|---|-----|-----|-----|----|----|------|
| 1 | 0 | 0 | 1 | * | 0 | Address write mode |
| 2 | 0 | 0 | 1 | * | 1 | Data write mode |
| 3 | 0 | 1 | 0 | 0 | 0 | Status read mode |
| 5 | 1 | X | X | X | X | Inactive mode |

A1 = "*" performs bank selection.

[The row numbers are printed as 1, 2, 3, 5 in the original.]

Page number: 6

<!-- page 9 -->

#### 1) Address write mode

To write data from the CPU to a register, or to read data from a register,
first specify the register address, then write or read the data. The address is
specified by writing the address data to the data bus D0-D7 while the bus
control signals are in <address write mode>. The specified address is retained
until the next address is specified, so when accessing the same address
repeatedly, the address data only needs to be written the first time; it is not
needed after that.

#### 2) Data write mode

After the address has been specified, set the bus control signals to <data
write mode> to write the data on the data bus into the register.

Figure: Two write-sequence diagrams made of boxes joined by lines.
- Upper sequence: [Address] -W1- [Data] -W2- [Address] -W1- [Data] -W2- ......
- Lower sequence: [Address] -W1- [Data] -W2- [Data] -W2- [Data] -W2- ......
- Legend: W1: wait time after address write. W2: wait time after data write.

[stamp: A04062 and a second faint stamp over the diagrams]

> [Boxed note] What must be observed with address and data writes is that a specified wait time must be provided after a write completes, before moving on to the next operation. This is due to the way data is processed inside the LSI.
> Therefore, to set data into the registers correctly, always make sure to provide the wait time.
> The wait times for register writes are as shown in Tables 1.3 and 1.4.

#### 3) Status read mode

When the bus control signals are set to <status read mode>, the status
information generated in the status register is output on the data bus.

#### 4) Inactive mode

When /CS is "1", the data bus D0-D7 becomes high impedance.

Page number: 7

<!-- page 10 -->

<<Wait time in write mode>>

Table 1.3 After address write

| Address | Wait cycles |
|---------|-------------|
| $21-$B6 | 17 |

Table 1.4 After data write

| Address | Wait cycles |
|---------|-------------|
| $21-$9E | 83 |
| $A0-$B6 | 47 |

[The "$B6" in Table 1.4 is partly obscured by a stamp (A04062).]

* The number of cycles is the number of master clock phiM cycles.

Page number: 8

<!-- page 11 -->

### 1-6. YM2612 Register Map

Figure: Register map in two columns.
- Column "ADDRESS / When A1="0"": $21 to $2C contains "LFO", "Timer", "KEY-ON/OFF", "DAC Data". $30 to $B6 contains "FM parameters, channels 1-3" [partly obscured by stamp A04062 and a second faint stamp].
- Column "When A1="1"": nothing for $21-$2C. $30 to $B6 contains "FM parameters, channels 4-6".

Page number: 9

<!-- page 12 -->

6. 2 WRITE DATA

[This page appears to be inserted from another document; it carries the printed
page number "-5-" and contains many handwritten annotations.]

Bit layout columns are D7 (left) to D0 (right). "/" indicates an unused bit as printed.

| Address | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 | Comment |
|---------|----|----|----|----|----|----|----|----|---------|
| $21 | Test (D7-D0) | | | | | | | | LSI Test Data |
| $22 | / | / | / | / | LFO (D3-D0) | | | | LFO FREQ CONTROL |
| $24 | Timer-A (D7-D0) | | | | | | | | Upper 8 bits of Timer-A |
| $25 | / | / | / | / | / | / | Timer-A (D1-D0) | | Lower 2 bits of Timer-A |
| $26 | Timer-B (D7-D0) | | | | | | | | Timer-B data |
| $27 | Mode (D7-D6) | | Reset B | Reset A | Enable B | Enable A | Load B | Load A | Timer-A/B Control and 3 CH Mode |
| $28 | SLOT (D7-D4) | | | | / | CH (D2-D0) | | | Key ON/OFF |
| $2A | DAC Data (D7-D0) | | | | | | | | DAC Data |
| $2B | SEL | / | / | / | / | / | / | / | DAC Select |
| $2C | Test (D7-D0) | | | | | | | | LSI Test Data |
| $30-$3E | / | DT (D6-D4) | | | MULTI (D3-D0) | | | | Detune/Multiple (addresses 33, 37, 3B do not exist) |
| $40-$4E | / | TL (D6-D0) | | | | | | | Total Level (addresses 43, 47, 4B do not exist) |
| $50-$5E | KS (D7-D6) | | / | AR (D4-D0) | | | | | Key Scale/Attack Rate (addresses 53, 57, 5B do not exist) |
| $60-$6E | AM | / | / | DR (D4-D0) | | | | | AMON/Decay Rate (addresses 63, 67, 6B do not exist) |
| $70-$7E | / | / | / | SR (D4-D0) | | | | | Sustain Rate (addresses 73, 77, 7B do not exist) |
| $80-$8E | SL (D7-D4) | | | | RR (D3-D0) | | | | Sustain Level/Release Rate (addresses 83, 87, 8B do not exist) |
| $90-$9E | / | / | / | / | SSG-EG (D3-D0) | | | | SSG-Type Envelop Control (addresses 93, 97, 9B do not exist) |
| $A0, $A1, $A2 | F-Num. 1 (D7-D0) | | | | | | | | F-Number/BLOCK |
| $A4, $A5, $A6 | / | / | BLOCK (D5-D3) | | | F-Num. 2 (D2-D0) | | | F-Number/BLOCK |
| $A8, $A9, $AA | 3 CH * F-Num. 1 (D7-D0) | | | | | | | | 3 CH-3 Slot F-Number/BLOCK |
| $AC, $AD, $AE | / | / | 3 CH * BLOCK (D5-D3) | | | 3 CH * F-Num. 2 (D2-D0) | | | 3 CH-3 Slot F-Number/BLOCK |
| $B0, $B1, $B2 | / | / | FB (D5-D3) | | | CONNECT (D2-D0) | | | Self-Feedback/Connection |
| $B4, $B5, $B6 | L | R | AMS (D5-D4) | | // (D3) | PMS (D2-D0) | | | LR/AMS/PMS |

Notes on the layout as printed:
- In the $60-$6E and $70-$7E rows, the cell for D4 is drawn without a "/" mark and the DR / SR fields look as if they span only D3-D0. The other scan shows both fields over D4-D0.
- Comment column text in parentheses for $30-$9E reads, in the original, "(xx, xx, xx no adoresu wa nashi)", i.e. "these addresses do not exist".

Handwritten annotations on this page:
- [handwritten: "OPN / no 3ch" (OPN's 3ch) in the left margin, with an arrow pointing to the $27 Mode field.]
- [handwritten: thick bracket lines drawn around the $27 and $28 rows; a scrawl over the "CH" field of $28 and after "LFO" in $22 (possibly "FT"), unclear.]
- [handwritten: "(DT1)" next to DT in $30; "(D1R)" next to DR in $60; "(D2R)" next to SR in $70; "(D1L)" next to SL in $80.]
- [handwritten: in $60 the AM cell is circled; in $70 "DT2" written across D7-D6, "0" in D5 and "C" in D4.]
- [handwritten: "70" written and circled over AMS in $B4-$B6.]
- [handwritten: in the right margin beside the address rows: "40" and "5F" by $30-$3E; "60" and "7F" by $40-$4E; "80 ~ 9F" by $50-$5E; "A0" by $60-$6E; "C0" and "D~F" by $70-$7E; "E0 ~ FF" by $80-$8E; "B0" crossed out, then "20 ~ 3F" by $B0-$B2.]
- [handwritten: small "4" next to $3E.]

Page number: -5-

<!-- page 13 -->

### 1-7. Status Flags

| Address | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 | Comment |
|---------|----|----|----|----|----|----|----|----|---------|
| $XX | BUSY | / | / | / | / | / | FLAG A | FLAG B | Status |

[stamp: A04062, and a second faint stamp below]

Page number: 11

<!-- page 14 -->

## 2. FM Sound Generator Functions

The YM2612 is a 4-operator FM-type sound generator LSI capable of producing 6
voices / 6 timbres simultaneously. In addition to the high-quality FM sound of
the 4-operator method, the built-in LFO function greatly expands the
possibilities for creating timbres. It is also software compatible with the
YM2203, so timbres created on the YM2203 can be used. This chapter describes
each block that makes up an operator, centered on the register functions of the
YM2612.

### 2-1. Register Configuration

The parameters that control the operators are located in registers $21-$B6.
Timbre creation and sound-generation control of the FM sound generator are
performed by writing appropriate data into each register.

#### 2-1-1. Common registers: $21-$28

This block contains the functions common to all channels of the audio output.
It consists of the LFO, timers, channel assignment function, and so on.

**[ ] Test: $21**

YM2612 test register. Not used in user applications.

**[ ] LFO: $22** (see 2-5. LFO)

Sets LFO on/off control and the oscillation frequency that determines the LFO speed.

[stamp: A04062, and a second faint stamp]

Page number: 12

<!-- page 15 -->

**[ ] Timer-A: $24, $25**

The timers consist of two types of presettable timer and a timer controller
that starts, stops and controls the flags of each timer. When a timer flag
located at D1 or D0 of the status (read mode) becomes "1", /IRQ is generated at
the same time, issuing a timer interrupt to the CPU.

Timer A is a timer counter with a resolution of 9 uS (phiM=8MHz), made from the
10 bits of $24 and $25. The time interval that can be set can be calculated
with formula (1).

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|----|----|----|----|----|----|----|----|
| $24 | P9 | P8 | P7 | P6 | P5 | P4 | P3 | P2 |
| $25 | / | / | / | / | / | / | P1 | P0 |

[The $25 row is partly obscured by a stamp (A04062); P1 and P0 in D1-D0 are partly covered.]

tA = 72 * (1024 - NA) / phiM ... (1)

NA: 0-1023
phiM: master clock

(Example) When phiM = 8MHz,

tA (MAX) = 9216 uS
tA (MIN) = 9 uS

**[ ] Timer-B: $26**

Timer B is a timer counter with a resolution of 144 uS (phiM = 8MHz), made from
the 8 bits of $26. The time interval that can be set can be calculated with
formula (2).

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|----|----|----|----|----|----|----|----|
| $26 | P7 | P6 | P5 | P4 | P3 | P2 | P1 | P0 |

tB = 1152 * (256 - NB) / phiM ... (2)

NB: 0-255
phiM: master clock

Page number: 13

<!-- page 16 -->

**[ ] Timer Control: $27**

Timers A and B are controlled by the timer controller at $27.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|----|----|----|----|----|----|----|----|
| $27 | MODE | | RESET B | RESET A | ENABLE B | ENABLE A | LOAD B | LOAD A |

- LOAD: Controls timer start and stop.
  - "1" starts the timer.
  - "0" stops the timer.
- ENABLE: Controls the timer flag of the status (read mode).
  - When "1", the timer flag is set to "1" at the same time the timer counter overflows. This timer flag also generates an interrupt signal on the /IRQ pin.
  - When "0", the flag does not change even if the timer counter overflows.
- RESET: Resets the timer flag.
  - When "1", the timer flag in the status is reset, and at the same time this bit itself is also cleared to "0".
- MODE: Sets the mode of channel 3.
  - The mode of channel 3 can be set with $27 "D7, D6".

| D7 | D6 | Mode | Function |
|----|----|------|----------|
| 0 | 0 | Normal | Normal sound generation, the same as the other CHs. |
| 0 | 1 | CSM | CSM speech synthesis mode; F-Number can be set separately for each of the 4 slots. Key-on/off in CSM mode is performed using Timer A. |
| 1 | 0 | Effect sound (koukaon) | As with CSM, a separate F-Number can be set for each slot. |

[stamp: A04062 and a second faint stamp]

Page number: 14

<!-- page 17 -->

#### Key on/off: $28

Performs the key assignment for each channel by specifying a channel and
turning slots on/off.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $28 | SLOT | SLOT | SLOT | SLOT | / | CH. | CH. | CH. |

SLOT bits:

| Bit | Function |
|---|---|
| D4 | Slot 1 ON/OFF |
| D5 | Slot 2 ON/OFF |
| D6 | Slot 3 ON/OFF |
| D7 | Slot 4 ON/OFF |

CH. bits:

| D2 | D1 | D0 | Channel |
|---|---|---|---|
| 0 | 0 | 0 | Channel 1 |
| 0 | 0 | 1 | Channel 2 |
| 0 | 1 | 0 | Channel 3 |
| 1 | 0 | 0 | Channel 4 |
| 1 | 0 | 1 | Channel 5 |
| 1 | 1 | 0 | Channel 6 |

[stamp: A04062]

#### Test: $2C

YM2612 test register. Not used in user applications.

[stamp: S8010A]

### 2-1-2. D/A registers: $2A, $2B

In place of the channel 6 FM sound, the YM2612 can send data written by the CPU
directly to the D/A converter. These are the registers that implement this
function.

#### DAC Data: $2A

Supply the data to be D/A converted. Prepare the data in offset binary.
Bit 0 is the LSB and bit 7 is the MSB.

#### DAC Select: $2B

Register that selects whether channel 6 outputs the FM sound or outputs the
data written to register $2A. When bit 7 of this register is set to "0", the FM
sound is output; when it is set to "1", the DAC Data is output.

(page number: 15)

<!-- page 18 -->

### 2-1-3. Channel registers: $30-$B6

These registers hold the voice parameters, F-Number, etc. for 3 channels.
$30-$9E are parameters set per slot, and $A0-$B6 are parameters set per
channel. Channel selection is controlled by the bus control signal A1.

- When A1 = "0": parameter control of CH1-CH3.
- When A1 = "1": parameter control of CH4-CH6.

The relationship between register addresses and channels/slots is as shown in
Table 2.1.

[stamp: S8010A]

Table 2.1 Relationship between register addresses and channels/slots

| Parameter | | CH1/CH4 slot 1 | slot 3 | slot 2 | slot 4 | CH2/CH5 slot 1 | slot 3 | slot 2 | slot 4 | CH3/CH6 slot 1 | slot 3 | slot 2 | slot 4 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| DT/MULTI | 3* | 30 | 34 | 38 | 3C | 31 | 35 | 39 | 3D | 32 | 36 | 3A | 3E |
| TL | 4* | 40 | 44 | 48 | 4C | 41 | 45 | 49 | 4D | 42 | 46 | 4A | 4E |
| KS/AR | 5* | 50 | 54 | 58 | 5C | 51 | 55 | 59 | 5D | 52 | 56 | 5A | 5E |
| AM/DR | 6* | 60 | 64 | 68 | 6C | 61 | 65 | 69 | 6D | 62 | 66 | 6A | 6E |
| SR | 7* | 70 | 74 | 78 | 7C | 71 | 75 | 79 | 7D | 72 | 76 | 7A | 7E |
| SL/RR | 8* | 80 | 84 | 88 | 8C | 81 | 85 | 89 | 8D | 82 | 86 | 8A | 8E |
| SSG-EG | 9* | 90 | 94 | 98 | 9C | 91 | 95 | 99 | 9D | 92 | 96 | 9A | 9E |

| Parameter | CH1/CH4 | CH2/CH5 | CH3/CH6 |
|---|---|---|---|
| F-Num1 | A0 | A1 | A2 |
| Block/F-Num2 | A4 | A5 | A6 |
| FB/Algorithm | B0 | B1 | B2 |
| L/R, AMS/PMS | B4 | B5 | B6 |

| Parameter | CH3/CH6 slot 1 | slot 3 | slot 2 | slot 4 |
|---|---|---|---|---|
| 3CH*F-Num1 *1 | A9 | A8 | AA | A2 |
| 3CH*(Block/F-Num2) *1 | AD | AC | AE | A6 |

[TN: The slot column order in the original table is 1, 3, 2, 4 for each channel
group. The 3CH rows appear only under the CH3/CH6 columns. The AM/DR entry for
CH3/CH6 slot 4 is transcribed as printed; the glyph resembles "CE".]

[stamp: A04062]

*1: $A8-$AA and $AC-$AE are the frequency (Block, F-Number) setting registers
used when channel 3 is in effect sound mode or CSM speech synthesis mode. They
are not used in normal sound generation mode. For the channel 3 mode setting,
see 2-1-1.

(page number: 16)

<!-- page 19 -->

## 2-2. Operator

### 2-2-1. Operator

An FM sound source can create a variety of voices by combining multiple
operators. However, a single operator has no function other than performing
calculations according to the data written into the registers.

> An operator is ... a sine wave oscillator that generates a sine wave
> according to the supplied frequency information and output level (envelope)
> information.

An operator is represented by the block diagram below.

Figure: A dashed box contains three blocks: PG, OP and EG. An external line
labeled "frequency information" (bottom left) enters PG. PG connects to OP. EG
connects up to OP. An external line labeled "envelope information" (bottom)
enters EG. OP has an output line labeled "OUT".

- OP: Sine table.
- PG: Phase generator. Frequency (phase) information generation circuit. Generates the speed at which the sine table data is read out.
- EG: Envelope generator. Controls the output level of the sine table and the change of the output level over time.

[stamps: S8010A (partial), A04062]

In other words, if frequency information is given to the PG and envelope
information is given to the EG, the operator outputs a sine wave. However, this
alone only yields a sine wave, which is not very interesting. Therefore, by
connecting multiple operators, it was made possible to create voices containing
harmonic components.

> Principle of FM ... By modulating a sine wave with a sine wave, a waveform
> with a complex harmonic structure can be created.

Figure 2.1 shows the block diagram of 2-operator FM, which is the basis of the FM method.

(page number: 17)

<!-- page 20 -->

The YM2612 creates FM voices by connecting 4 operators. This connection method
is called the algorithm, and 8 types of algorithm can be selected. See 2-2-2 Algorithm

> Algorithm ... The connection form (method of combination) of the operators.
> There are 8 types in 4-operator FM. Because the algorithm determines the role
> of each operator, it is the parameter decided first when creating a voice.

The beta in Figure 2.1 represents the feedback ratio of feedback modulation.
Feedback feeds an operator's own output back to its input to apply
self-modulation. The effect is equivalent to an infinite number of operators
connected, and since the harmonic structure becomes integer-order harmonics, it
is effective for sawtooth-like waveforms, for example string-type voices. The
feedback function can be considered one of the connection forms. See 2-2-2 Algorithm

Operators are distinguished by calling the modulating side the modulator and
the output side (regardless of whether it is modulated) the carrier. However,
the original function of the operator does not change; depending on the
algorithm it can become either a modulator or a carrier. These are only names
that express the role of each operator, whether it works as a carrier or as a
modulator, once the algorithm is selected. In Figure 2.1, OP1 is the modulator
and OP2 is the carrier.

[stamps: A04062, S8010A]

Summarizing the above, sound creation with an FM sound source consists of making the following settings.

> A. Select the algorithm to determine the role of each operator.
>
> B. Set the PG (phase generator) parameters to determine the output frequency of each operator.
>
> C. Set the EG (envelope generator) parameters to determine the envelope and output level of each operator.
>
> D. Use feedback FM depending on the voice.

Figure: Figure 2.1. Two dashed boxes labeled OP1 and OP2, each containing PG,
EG and OP blocks connected as in the single-operator diagram. OP1's PG input is
labeled "frequency information" and its EG input "envelope information". The
output of OP1's OP block is fed back through a block labeled "beta" to the
input side of OP1 (the PG-to-OP path), and also goes to the input of OP2's OP
block (joining OP2's PG-to-OP path). OP2's PG input is labeled "frequency
information" and its EG input "envelope information". OP2's OP block output is
labeled "OUT". Legend: "beta: self feedback".

Figure 2.1

(page number: 18)

<!-- page 21 -->

### 2-2-2. Algorithm

The combination (connection form) of operators is called the algorithm. In a
4-operator FM system such as the YM2612, 8 types of algorithm are provided, and
by selecting an algorithm each operator functions as a carrier or as a
modulator.

However, the 4th slot is always set as a carrier regardless of the algorithm.

Selection of the algorithm is the most important element of sound creation with
an FM sound source. The basic procedure of sound creation starts with first
selecting the algorithm best suited to the target voice. After that, parameters
are set for each slot to determine the voice.

Figure 2.2 shows the forms of the algorithms. In addition, the characteristics
of each algorithm are shown below.

[stamp: S8010A]

- Characteristics of each algorithm

1) Serial 4-stage mode

Four slots are connected in series to perform multiple modulation. With the
multiple modulation method, as a result of repeated successive modulation, a
very complex harmonic structure is obtained at the final carrier output. S4 and
S3 create the basic voice, and S2 and S1 adjust the harmonic components to give
subtle flavor to the voice.

[stamp: A04062]

2) Double modulation serial 3-stage mode

S3 is modulated with the combined output of S2 and S1. As in 1), S4 and S3
create the basic voice, and the S2 and S1 parameter settings allow finer sound
creation.

3) Double modulation mode (1)

S4 is modulated by two series of modulators. The basic voice is created with S1
and S4, and S2 and S3 add supplementary sound that gives naturalness to the
voice.

4) Double modulation mode (2)

Very similar to 3), but since self feedback cannot be applied to S3, it is
suited to woodwind instrument sounds such as flute. S2 and S1 create noise
components.

1) to 4) have a single carrier, so they are single-voice types and are suited to solo instrument voices with complex harmonic components.

5) Serial 2-stage / 2 parallel mode

An algorithm with 2 series of 2 operators. This mode is somewhat unsuited to
voices with many harmonic components, but because sound creation is relatively
easy and two kinds of voice can be created, it can be used for a wide range of
sound creation.

(page number: 19)

<!-- page 22 -->

6) Common modulation 3 parallel mode

The common modulator S1 modulates the three carriers S2, S3 and S4.

7) Serial 2-stage + 2 sine mode

A combined output of one 2-operator FM and two sine waves is obtained.

8) 4 parallel sine wave synthesis mode

An output combining four sine waves is obtained. However, S1 can create a
distorted sound by applying feedback.

In algorithms with multiple carriers, the parameters relating to the frequency
information of each carrier are decisive for sound creation. For example, in
algorithm "7", setting a different multiple for each carrier gives a coupler
effect like an organ sound. In addition, by slightly shifting the pitch with
the detune setting, beating is produced in the sound, creating the so-called
chorus (detune) effect.

[stamps: A04062, S8010A]

(page number: 20)

<!-- page 23 -->

### 2-2-3. Feedback

The 1st slot of each channel has a self feedback function. Feedback is the
function by which an operator performs self-modulation by returning its own
output to its input as the modulation signal. The feedback ratio beta
represents the modulation depth and can be set in 8 steps, 0-7.

Feedback is equivalent to connecting in series multiple operators set to the
same frequency. The effect is an integer-order harmonic structure with harmonic
components uniformly distributed, that is, the harmonic spectrum seen in a
sawtooth wave, and it is suited to string-type voices or, by deepening the
modulation, to generating noise components.

Figure: Left: a block S1 with its output looped back to its own input. "=".
Right: a dotted line leading into a chain of three S1 blocks connected in
series, with an output line at the right end.

[stamps: S8010A, A04062]

#### FB/Algorithm: $B0-$B2

Register that sets the self feedback modulation depth and the algorithm.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $B0-$B2 | / | / | Feedback | Feedback | Feedback | Algorithm | Algorithm | Algorithm |

Table 2.2 shows the feedback modulation depth.

Table 2.2 Self feedback modulation depth

| Feedback | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|---|
| Modulation depth | OFF | pi/16 | pi/8 | pi/4 | pi/2 | pi | 2pi | 4pi |

(page number: 22)

<!-- page 24 -->

## 2-3. PG (Phase Generator)

The operator output frequency (the speed at which the OP sine table is read out
with the given phase value) is determined by the frequency (phase) information
generated by the PG. In other words, by increasing and decreasing the phase
value, the operator can sound at an arbitrary output frequency.

The phase value, that is, the frequency information, is set by the
F-Number/Block, Multiple and Detune parameters.

### 2-3-1. F-Number and Block

The musical scale is made up of the combination of the pitches within one
octave and the octave. Therefore, if F-Number creates the pitches within one
octave and Block sets the octave information, a scale of 8 octaves can easily
be created.

[stamp: A04062]

The F-Number values within one octave can be calculated with the following
formula once the master clock and the required pitch frequency are determined.

F-Number = (144 x fnote x 2^20 / phiM) / 2^(B-1)

[TN: The exponent of the first power of 2 is printed small and could read "20"
or "28" in this scan. The other scan prints 20, and the worked example below
evaluates to 1038.1 with 2^20.]

- fnote: Note frequency
- phiM: Master clock
- B: Block data

(Example) Find the F-Number of A4 (440 Hz) when phiM = 8 MHz.

F-Number (A4) = (144 x 440 x 2^20 / 8 x 10^6) / 2^(4-1)
= 1038.1

#### F-Number/Block: $A0-$A2/$A4-$A6

Registers that set the F-Number and Block data. The F-Number consists of a
total of 11 bits, the lower 8 bits and upper 3 bits, and the Block consists of
3 bits. This data acts as data common to the 4 operators in the channel.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| A4-A6 | / | / | Block | Block | Block | F-Num2 | F-Num2 | F-Num2 |

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| A0-A2 | F-Num1 | F-Num1 | F-Num1 | F-Num1 | F-Num1 | F-Num1 | F-Num1 | F-Num1 |

[TN: In the original the two registers are drawn as one continuous 16-bit field
labeled "A4-A6 / A0-A2": / / Block F-Num2 (first byte) followed by F-Num1
(second byte).]

> Always set the F-Number/Block data in the following order.
>
> (1) Data write of Block/F-Num2: $A4-$A6
>
> (2) Data write of F-Num1: $A0-$A2

(page number: 23)

<!-- page 25 -->

### 2-3-2. F-Number table setting example

phiM = 8 MHz, octave: 4 (C4# - C5), A4 = 440 Hz.

| Note | Pitch [Hz] | F-Number | F11-F9 (D2D1D0) | F8-F5 (D7D6D5D4) | F4-F1 (D3D2D1D0) | Key Code N4 | Key Code N3 | Key Code division |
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

[stamp: A04062, overlapping the A and A# rows]

[TN: In the F# row the second lowest bit is not printed. 872 needs 1000.]

### 2-3-3. Creating the Key Code from the F-Number

One of the envelope generator parameters is the Key-scale function. Key-Scale
can give scaling in which the envelope rate (time) changes according to the
pitch being sounded. (See 2-4. EG.)

The division within one octave needed for key scaling is done using the
F-Number value; this division data is called the Key Code.

One octave is divided into 4 from the upper 4 bits of the F-Number data
(F11-F8).

\* Frequency division within one octave (N4, N3)

N4 = F11
N3 = F11 . (F10 + F9 + F8) + /F11 . F10 . F9 . F8

[TN: "/F11" denotes F11 with an overbar (logical NOT); "." is logical AND and "+" is logical OR.]

Further, from the 3 bits of Block data, a 32-step Key Code over the entire 8-octave range is created.

In addition, for Detune, explained in the next section, frequency division is also done by this Key Code.

(page number: 24)

<!-- page 26 -->

### 2-3-4. Multiple

Multiple is the parameter that sets the multiplication factor of the frequency
information created by the F-Number. The factors that can be set are as shown
in Table 2.3.

### 2-3-5. Detune

Detune is the parameter that gives a subtle frequency shift, per slot, to the
frequency information created by the F-Number. Detune also takes a value
corresponding to each frequency information by the Key Code obtained from the
F-Number.

#### Detune/Multiple

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $30-$3E | / | Detune | Detune | Detune | Multiple | Multiple | Multiple | Multiple |

Table 2.3 Factor by Multiple

| Multiple(H) | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | A | B | C | D | E | F |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Factor | 1/2 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 | 13 | 14 | 15 |

[stamp: A04062, overlapping factors 5-7]

Table 2.4 Detune

| Detune | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|---|
| FD | 0 | 1 | 2 | 3 | 0 | -1 | -2 | -3 |

\*D6 is the sign bit.

[TN: In the following table an upward arrow in the original, meaning "same as
the value above", is written as "^".]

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

[TN: In the original, BLOCK 0-3 and BLOCK 4-7 are printed side by side; they
are combined into one table here. No unit is printed for the FD values.]

(page number: 25)

<!-- page 27 -->

## 2-4. EG (Envelope Generator)

The EG is the circuit that generates the change over time of volume and timbre
from the rise of a sound to its extinction. The EG consists of the envelope
generator that generates the envelope and the output control circuit that
determines the level of the envelope generator. The envelope information for
starting the EG is set for each operator by the EG parameters placed in the
registers.

### 2-4-1. Envelope generator

Generates the envelope that shapes the change of the sound over time. The
envelope is expressed by four rates, attack, decay, sustain and release, and
the sustain level. Figure 2.3 shows the envelope waveform.

Figure: Figure 2.3. Vertical axis labeled "Level", with "0dB" at the top and
"54dB" at the bottom. Horizontal axis labeled "Time". Dashed horizontal
reference lines labeled "Total Level" (below 0dB) and "Sustain Level" (below
Total Level). The envelope starts at the bottom (54dB) at "Key-on", rises along
a curve to the Total Level line during the "AR" interval, falls in a straight
line to the Sustain Level during the "DR" interval, continues falling in a
straight line with a shallower slope during the "SR" interval until "Key-off",
then falls in a straight line to the bottom during the "RR" interval. Dashed
vertical lines mark the boundaries between AR, DR, SR and RR.

\* The envelope waveform changes exponentially during attack and changes linearly during the other rates.

Figure 2.3 Envelope waveform and parameters

[stamps: S8010A (partial, over SR label), A04062]

#### AR (Attack Rate): $50-$5E

The attack rate is the speed at which the maximum level is reached from the
moment of Key-on, and AR is the parameter that determines this rate. It is set
with 5 bits; 32 steps, and the larger AR is, the faster the rise. When set to
"0", the attack rate becomes infinite, and since the EG does not start, no
envelope change is obtained.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $50-$5E | KS | KS | / | Attack Rate | Attack Rate | Attack Rate | Attack Rate | Attack Rate |

\* For KS, see the next section. [KS field shaded in the original]

#### DR (Decay Rate): $60-$6E

The decay rate is the speed of decay from the maximum level to the sustain
level, and DR is the parameter that determines this rate. It is set with 5
bits; 32 steps, and the larger DR is, the faster the decay. When set to "0",
the decay rate becomes infinite and the sound is sustained at the maximum
level.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $60-$6E | AMON | / | / | Decay Rate | Decay Rate | Decay Rate | Decay Rate | Decay Rate |

\* For AMON, see 2-5. LFO. [AMON field shaded in the original]

(page number: 26)

<!-- page 28 -->

#### SL (Sustain Level): $80-$8E

The sustain level is the level (amount of attenuation) at the point where the
decay rate switches to the sustain rate, and SL is the parameter that
determines this level. It is set with 4 bits; 16 steps, and the larger SL is,
the larger the amount of attenuation. When set to "0", the amount of
attenuation becomes 0 and no sense of decay from the decay is obtained. The
weighting of each bit is as shown in Table 2.5.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $80-$8E | Sustain Level | Sustain Level | Sustain Level | Sustain Level | Release Rate | Release Rate | Release Rate | Release Rate |

Table 2.5 Weighting of each SL bit

| | D7 | D6 | D5 | D4 |
|---|---|---|---|---|
| Attenuation (dB) | 24 | 12 | 6 | 3 |

\* When D7-D4 are all "1" (15), it becomes 93 dB.

#### SR (Sustain Rate): $70-$7E

The sustain rate is the speed of decay from the sustain level, and SR is the
parameter that determines this rate. It is set with 5 bits; 32 steps, and the
larger SR is, the faster the decay. When set to "0", the sustain level is
maintained.

[stamp: A04062]

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $70-$7E | / | / | / | Sustain Rate | Sustain Rate | Sustain Rate | Sustain Rate | Sustain Rate |

#### RR (Release Rate): $80-$8E

[stamp: S8010A (partial)]

The release rate is the speed of decay after Key-off, and RR is the parameter
that determines this rate. It is set with 4 bits; 16 steps, and the larger RR
is, the faster the decay.

The operator envelope is created by the settings of the above A. D. S. R.
parameters. However, with this alone, an envelope of always the same rate is
given to the operator regardless of the operator output frequency, which can be
unnatural depending on the voice. Therefore, by using the F-Number/Block data,
each rate was made to change according to the pitch. This function is called
key scaling.

#### KS (Key-Scale): $50-$5E

Key scale is a function that changes the envelope time according to the pitch.
In other words, the higher the pitch, the shorter each rate becomes. It can be
set with 2 bits; 4 levels. At 0 there is no effect, and at 3 the difference (in
time) is largest. Table 2.6 shows the rate key scaling values by KS.

(page number: 27)

<!-- page 29 -->

Each rate of the envelope generator is finally determined by the A. D. S. R.
parameter setting data and the key scaling value. This value is expressed by
the following formula.

Rate = 2R + Rks ; when R = 0, Rate = 0

- R is the setting value of each A. D. S. R. parameter. However, for RR (Release Rate), (setting value x 2 + 1) is used as R.
- Rks is the key scaling value.

\* Rate has a maximum of 63; when the calculation result is a value greater than 63, Rate = 63 in all cases.

Table 2.6 Key-Scaling of Rate

[TN: The leftmost column (0-3) is the KS value. Cells spanning several Block/Note columns in the original are expanded so that every Block/Note combination has its value.]

Block 0-3:

| KS \ Block-Note | 0-0 | 0-1 | 0-2 | 0-3 | 1-0 | 1-1 | 1-2 | 1-3 | 2-0 | 2-1 | 2-2 | 2-3 | 3-0 | 3-1 | 3-2 | 3-3 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| 1 | 0 | 0 | 0 | 0 | 1 | 1 | 1 | 1 | 2 | 2 | 2 | 2 | 3 | 3 | 3 | 3 |
| 2 | 0 | 0 | 1 | 1 | 2 | 2 | 3 | 3 | 4 | 4 | 5 | 5 | 6 | 6 | 7 | 7 |
| 3 | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 | 13 | 14 | 15 |

Block 4-7:

| KS \ Block-Note | 4-0 | 4-1 | 4-2 | 4-3 | 5-0 | 5-1 | 5-2 | 5-3 | 6-0 | 6-1 | 6-2 | 6-3 | 7-0 | 7-1 | 7-2 | 7-3 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 0 | 2 | 2 | 2 | 2 | 2 | 2 | 2 | 2 | 3 | 3 | 3 | 3 | 3 | 3 | 3 | 3 |
| 1 | 4 | 4 | 4 | 4 | 5 | 5 | 5 | 5 | 6 | 6 | 6 | 6 | 7 | 7 | 7 | 7 |
| 2 | 8 | 8 | 9 | 9 | 10 | 10 | 11 | 11 | 12 | 12 | 13 | 13 | 14 | 14 | 15 | 15 |
| 3 | 16 | 17 | 18 | 19 | 20 | 21 | 22 | 23 | 24 | 25 | 26 | 27 | 28 | 29 | 30 | 31 |

[stamp: A04062, overlapping KS=3 values 7-9 in the Block 0-3 table]

(page number: 28)

<!-- page 30 -->

### 2-4-2. SSG-type Envelope Control

The envelope of the envelope generator can be controlled by preset SSG-type
envelopes. The SSG-type Envelope consists of the same waveforms as the
envelopes found in SSG sound sources, and makes it possible to apply envelope
changes that cannot be obtained with the EG parameter settings alone. The
envelope shapes are shown in Figure 2.4. When using this envelope, the EG
parameters correspond as follows.

(1) The AR data setting is fixed at "$1F".

(2) The envelope change in the Key-on state is determined by the DR and SR rates and the level setting by SL.

(3) RR works as in the normal mode and sets the decay time after Key-off.

[stamp: S8010A (partial)]

#### SSG-EG: $90-$9E

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $90-$9E | / | / | / | / | SSG-EG | SSG-EG | SSG-EG | SSG-EG |

| No | D3 | D2 | D1 | D0 | Envelope shape |
|---|---|---|---|---|---|
| 0 | 1 | 0 | 0 | 0 | Repeated falling ramps: each segment falls linearly from high to low, then jumps back to high (sawtooth, falling) |
| 1 | 1 | 0 | 0 | 1 | One falling ramp from high to low, then stays at low |
| 2 | 1 | 0 | 1 | 0 | Triangle wave starting high: falls, rises, falls, repeating |
| 3 | 1 | 0 | 1 | 1 | One falling ramp from high to low, then jumps to high and stays at high |
| 4 | 1 | 1 | 0 | 0 | Repeated rising ramps: each segment rises linearly from low to high, then jumps back to low (sawtooth, rising) |
| 5 | 1 | 1 | 0 | 1 | One rising ramp from low to high, then stays at high |
| 6 | 1 | 1 | 1 | 0 | Triangle wave starting low: rises, falls, rises, repeating |
| 7 | 1 | 1 | 1 | 1 | One rising ramp from low to high, then jumps to low and stays at low |

[stamp: A04062, overlapping row 1]

Figure 2.4 SSG-type envelope

(page number: 29)

<!-- page 31 -->

### 2-4-3. Output control circuit

The envelope created by the envelope generator has its level set by the output
control circuit. This determines the operator output level; its dynamic range
is 96 dB and the settable resolution is 0.75 dB. A point to note here is that
the output level is expressed as an amount of attenuation. In other words, the
amount of attenuation is set with the maximum operator output value taken as 0
dB.

#### TL (Total Level): $40-$4E

The output level is set by the total level. The weighting of each bit indicates
the amount of attenuation. Therefore, "00" gives 0 dB (level max) and "7F"
gives an attenuation of 96 dB (level min). However, in the case of the YM2612,
because the built-in D/A converter is 9 bits, the actual analog audio output
corresponds to 54 dB. Therefore, compared with the OPN, even when set to
exactly the same parameters, the analog audio output may overflow or underflow.

[stamp: A04062]

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $40-$4E | / | Total Level | Total Level | Total Level | Total Level | Total Level | Total Level | Total Level |

Table 2.8 Weighting of each TL bit

| | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| Attenuation (dB) | 48 | 24 | 12 | 6 | 3 | 1.5 | 0.75 |

[stamp: S8010A (partial)]

(page number: 30)

<!-- page 32 -->

## 2-5. LFO: Low Frequency Oscillator

The LFO is a function that modulates operators with the output of a built-in
low frequency oscillator to give periodic change to the sound. The YM2612 LFO
waveform is a sine wave, and modulation is controlled by 5 kinds of parameters.

#### LFO FREQ.: $22

Sets LFO on/off control and the oscillation frequency that determines the LFO speed.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $22 | / | / | / | / | ON | FREQ.CONT | FREQ.CONT | FREQ.CONT |

D3: When "1", LFO on.
D2-D0: Oscillation frequency setting.

| FREQ.CONT | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|---|
| freq(Hz) | 3.98 | 5.56 | 6.02 | 6.37 | 6.88 | 9.63 | 48.1 | 72.2 |

[stamp: A04062, overlapping FREQ.CONT 2 and 3 values]

#### PMS (Phase Modulation Sensitivity): $B4-$B6

[stamp: S8010A (partial)]

By adding the LFO to (modulating) the frequency (phase) information set by
F-Number/Block, periodic change of pitch is obtained. PMS is the parameter that
sets the modulation depth, the phase modulation degree, per channel.

#### AMS (Amplitude Modulation Sensitivity): $B4-B6

By adding the LFO to the Total Level, the operator output level can be changed
periodically. AMS is the parameter that sets the modulation depth, the
amplitude modulation degree, per channel. The effect on the sound during
amplitude modulation by the LFO differs depending on the role of the operator.
That is, when a carrier is modulated it becomes a change in volume, and with a
modulator the timbre changes.

| | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $B4-$B6 | [shaded, L] | [shaded, R] | AMS | AMS | / | PMS | PMS | PMS |

[TN: D7 and D6 are shaded in the original; the D6 cell shows a faint "R", the D7 label is legible only in the other scan.]

| PMS | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|---|
| Modulation depth (cent) | 0 | 3.4 | 6.7 | 10 | 14 | 20 | 40 | 80 |

| AMS | 0 | 1 | 2 | 3 |
|---|---|---|---|---|
| Modulation depth (dB) | 0 | 1.4 | 5.9 | 11.8 |

(page number: 31)

<!-- page 33 -->

#### AMON: $60-$6E

A switch for turning amplitude modulation on/off individually for each slot. On when "1".

| Address | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|---|
| $60-$6E | AMON | / | / | Decay Rate | | | | |

[TN: "Decay Rate" spans D4-D0 and is printed shaded in the original; "/" marks unused bits.]

The LFO is configured with the parameters above.

If the built-in LFO does not give a sufficient effect, a software LFO (sawtooth
wave, square wave, triangle wave, S/H, etc.) is needed. This can be done with
interrupt processing using the built-in timers, supplying data corresponding to
the LFO waveform to each of the operator parameters.

Figure 2.5 shows a block diagram of the LFO function.

Figure: Figure 2.5 - LFO function block diagram. A box labeled "LFO" outputs
through a switch labeled "ON/OFF $22 "D3"". Below the LFO box, connected to it,
is a box "FREQ. CONTROL" labeled "$22 "D2-D0"". After the switch, the LFO
signal is distributed to dashed boxes "CH. 1", "CH. 2", ... (vertical dotted
line indicating omission) ..., "CH. 6". Inside CH. 1 the signal feeds two
boxes, "PMS" and "AMS", labeled "$B4 "D5-D0"". Also inside CH. 1 is a dashed
box labeled "Operator" containing four slots "S1", "S2", "S3", "S4". The PMS
output arrow goes into the operator box. The AMS output runs along a line
connected to each of S1-S4 through an individual switch; these switches are
labeled "AMON $6* "D7"".

[stamp: A04062] [stamp, faint: S8610A [unclear]]

[Reference] Periodic variation of sound produced by the LFO gives the following musical effects:

- Variation of pitch: vibrato
- Variation of volume (level): tremolo
- Variation of tone (timbre): wah-wah

[Printed page number: 32]

<!-- page 34 -->

### 2-6. Accumulator

The accumulator cumulatively adds the slot outputs (9 bits) of each channel
sent from the operators, and sends the result to the D/A converter.

Therefore, no particular care is needed with respect to it when creating
sounds.

### 2-7. D/A Converter and Output Selection

#### 2-7-1. D/A Converter

The D/A converter converts the result calculated by the accumulator to an analog voltage.

In addition, the YM2612 can D/A convert data written to the register at address
$2A. This is done by encoding analog audio into 8-bit data and writing that
data sequentially to the $2A register.

The sampling rate in this case is 55.5 kHz.

See 2-1-2. Registers for the D/A.

[stamp: A04062 [unclear]] [stamp, faint: S8610A [unclear]]

#### 2-7-2. Output Selection

The YM2612 has two channels of analog output, MOL and MOR, and can assign 6
channels of FM sound, or 5 channels of FM sound + 1 PCM sound, to MOL and MOR
respectively.

#### L/R: $B4-$B6 "D7, D6"

"1" turns the output ON, and the sound is output to that CH.

However, even when "0" is specified, the sound may still be slightly audible
depending on the configured voice parameters and total level.

[Printed page number: 33]

<!-- page 35 -->

## 3. Electrical Characteristics

### 3-1. Absolute Maximum Ratings

| Item | Rated value | Unit |
|---|---|---|
| Terminal voltage | -0.3 - 7.0 | V |
| Operating ambient temperature | 0 - 70 | deg C |
| Storage temperature | -50 - 125 | deg C |

### 3-2. Recommended Operating Conditions

| Item | Symbol | Min | Typ | Max | Unit |
|---|---|---|---|---|---|
| Supply voltage | Vcc | 4.75 | 5.0 | 5.25 | V |
| | GND | | 0 | | V |

[stamp: A04062, printed over the Min/Typ values of the Vcc row]

[Printed page number: 34]

<!-- page 36 -->

### 3-3. DC Characteristics (operating ambient temperature Ta = 0 - 70 deg C)

| Item | Pins | Symbol | Conditions | Min | Typ | Max | Unit |
|---|---|---|---|---|---|---|---|
| Input high level voltage | All inputs | VIH | | 2.0 | | Vcc | V |
| Input low level voltage | All inputs | VIL | | -0.3 | | 0.8 | V |
| Clock input high level voltage | phiM | VCH | | 2.0 | | Vcc | V |
| Clock input low level voltage | phiM | VCL | | -0.3 | | 0.8 [unclear] | V |
| Input leakage current | phiM, /WR, /RD, A0, A1 | IL | Vin = 0 - 5V | -10 | | 10 | uA |
| Three-state input current (off state) | D0-D7 | ITSL | Vin = 0 - 5V | -10 | | 10 | uA |
| Output high level voltage | D0-D7 | VOH1 | IOH1 = 0.4mA | 2.4 | | | V |
| | | VOH2 | IOH2 = 40uA | 3.3 | | | V |
| Output low level voltage | D0-D7 | VOL | IOL = 2mA | | | 0.4 | V |
| Output leakage current (off state) | /IRQ | IOL | VOH = 0 - 5V | -10 | | 10 | uA |
| Analog output voltage | MOR, MOL | VOA | Maximum volume, RL = 2.2k ohm | 1.4 | 1.5 | 1.6 | VPP |
| | | VC | RL = 2.2k ohm | | 3.0 | | V |
| Supply current | | ICC | | | | 110 | mA |
| Pull-up resistance | /TEST, /IC, /CS | RPU | | 60 | | 600 | k ohm |
| Input capacitance | All inputs | CI | f = 1MHz | | | 10 | pF |
| Output capacitance | All outputs | CO | | | | 10 | pF |

[TN: A leading "/" denotes an active-low signal printed with an overbar.]

[stamp: A04062] [stamp, faint: S8610A [unclear]]

[Printed page number: 35]

<!-- page 37 -->

### 3-4. AC Characteristics (operating ambient temperature Ta = 0 - 70 deg C)

| Item | Pins | Symbol | Conditions | Min | Typ | Max | Unit |
|---|---|---|---|---|---|---|---|
| Input clock frequency | phiM | fc | (Fig. 3-1) | | 8.0 | | MHz |
| Input clock duty | phiM | | | | 50 | | % |
| Input clock rise time | phiM | TCR | (Fig. 3-1) | | | 50 | nS |
| Input clock fall time | phiM | TCF | (Fig. 3-1) | | | 50 | nS |
| Address setup time | A0, A1 | TAS | (Fig. 3-2, 3) | 10 | | | nS |
| Address hold time | A0, A1 | TAH | (Fig. 3-2, 3) | 10 | | | nS |
| Chip select write width | /CS | TCSW | (Fig. 3-2) | 200 | | | nS |
| Write pulse width | /WR | TWW | (Fig. 3-2) | 200 | | | nS |
| Write data setup time | D0-D7 | TWDS | (Fig. 3-2) | 100 | | | nS |
| Write data hold time | D0-D7 | TWDH | (Fig. 3-2) | 20 | | | nS |
| Chip select read width | /CS | TCSR | (Fig. 3-3) | 350 | | | nS |
| Read pulse width | /RD | TRW | (Fig. 3-3) | 350 | | | nS |
| Read data access time | D0-D7 | TACC | (Fig. 3-3) CL = 100pF | | | 250 | nS |
| Read data hold time | D0-D7 | TRDH | (Fig. 3-3) | 10 | | | nS |

[stamp: A04062]

*Reset

| Item | Pins | Symbol | Conditions | Min | Typ | Max | Unit |
|---|---|---|---|---|---|---|---|
| Reset pulse width | /IC | TICW | (Fig. 3-4) | | 192 | | cycles |

### 3-5. DAC Characteristics

| Item | Pins | Symbol | Conditions | Min | Typ | Max | Unit |
|---|---|---|---|---|---|---|---|
| Maximum output amplitude | MOR, MOL | VOUT | | | 2/5Vcc | | V |
| Resolution | MOR, MOL | | | | 9 | | BIT |

[Printed page number: 36]

<!-- page 38 -->

The timing diagrams are referenced to VH = 2.0V and VL = 0.8V.

Figure: Figure 3-1 - Clock timing. Waveform of phiM with two horizontal
reference lines labeled "2.0V" (upper) and "0.8V" (lower). TCR is marked as the
rise time between the 0.8V and 2.0V crossings on a rising edge; TCF is marked
as the fall time between the 2.0V and 0.8V crossings on a falling edge. "1/fc"
is marked as the period from the start of one rising edge to the start of the
next rising edge.

[stamp, faint: S8610A [unclear]]

Figure: Figure 3-2 - Write timing. Signals from top: A0,A1; /CS; /WR; D0-D7.
A0,A1 transitions to valid, then /CS falls; TAS is marked from the A0,A1
transition to the /CS falling edge. TCSW is marked as the /CS low period. TAH
is marked from the /CS rising edge to the next A0,A1 transition. /WR is hatched
(don't care) before and after its low pulse; TWW is marked as the /WR low
period, ending at the same time as /CS rises. D0-D7 becomes valid during the
pulse; TWDS is marked from data valid to the rising edge of /WR (/CS), and TWDH
from that rising edge to the end of valid data.

[stamp: A04062]

(Note) TCSW, TWW, TWDS and TWDH are referenced to the time at which either /CS
or /WR goes to HIGH level.

Figure: Figure 3-3 - Read timing. Signals from top: A0; /CS; /RD; D0-D7. TAS is
marked from the A0 transition to the /CS falling edge; TCSR is the /CS low
period; TAH is marked from the /CS rising edge to the next A0 transition. /RD
is hatched (don't care) before and after its low pulse; TRW is the /RD low
period. D0-D7 shows a hatched (undefined) region after /RD falls, followed by
valid data; TACC is marked from the /RD falling edge to valid data, and TRDH
from the /RD (/CS) rising edge to the end of valid data.

(Note) TACC is referenced to the time at which the later of /CS and /RD goes to
LOW level.

TCSR, TRW and TRDH are referenced to the time at which either /CS or /RD goes
to HIGH level.

[Printed page number: 37]

<!-- page 39 -->

Figure: Figure 3-4 - Reset pulse width. Upper trace: phiM clock pulses (with a
dashed gap indicating omitted cycles). Lower trace: /IC, which goes low and
later returns high; TICW is marked as the /IC low period, aligned with phiM
clock edges at both ends.

[handwritten: "26ms" [unclear], under the /IC trace] [stamp: A04062] [stamp, faint: S8610A [unclear]]

[Printed page number: 38]

<!-- page 40 -->

-1-

DX21 * YM2151 Correspondence Table

BY NAVY

FEED BACK / CONNECTION(ALGORISM)

CONNECTION (columns) vs. FEED BACK (rows):

| FEED BACK \ CONNECTION | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|---|
| 0 | 00 | 01 | 02 | 03 | 04 | 05 | 06 | 07 |
| 1 | 08 | 09 | 0A | 0B | 0C | 0D | 0E | 0F |
| 2 | 10 | 11 | 12 | 13 | 14 | 15 | 16 | 17 |
| 3 | 18 | 19 | 1A | 1B | 1C | 1D | 1E | 1F |
| 4 | 20 | 21 | 22 | 23 | 24 | 25 | 26 | 27 |
| 5 | 28 | 29 | 2A | 2B | 2C | 2D | 2E | 2F |
| 6 | 30 | 31 | 32 | 33 | 34 | 35 | 36 | 37 |
| 7 | 38 | 39 | 3A | 3B | 3C | 3D | 3E | 3F |

CONEECTION [sic]

| DX21 | YM2151 |
|---|---|
| OP1 | 4 |
| OP2 | 3 |
| OP3 | 2 |
| OP4 | 1 |

[handwritten, diagonally across the left side of the table: "CMNOKY.ON" [unclear]]
