# Mega Drive PSG Manual (English translation)

English translation of the PSG Manual (revised 1989-10-04), PDF pages
103-115 of the scanned Japanese "MEGADRIVE Sound Tool Materials".

Each page starts with a `<!-- page N -->` marker matching the PDF page
number, so any statement can be checked against the scan. Values that
could not be read with certainty are marked `[unclear]` or `[illegible]`;
translator notes are marked `[TN: ...]`. Values are transcribed as
printed, including misprints.

A later revision (1989-10-24) is part of `Mega Drive Software Development
Manual Complement.md`, PDF pages 75-83. It prints 16, 32 and 64 for the noise
shift clock constant K, where this one has 512, 1024 and 2048, and adds pitch
tables, write order examples and figures.

<!-- page 103 -->

## PSG Manual

PSG Manual
Revised October 4, 1989

[A stray "0" is printed at the left margin.]

The PSG (Programable Sound Generator) contains 3 tone generators and 1 noise
generator.

Access from the CPU is by writes to I/O area 7FH. The base clock is 3.579545
MHz for NTSC and 3.546895 MHz for PAL. This difference is about 1%, so it need
not be taken into account, but note that the interrupt interval differs. Data
sent from the CPU is latched immediately inside the PSG, so no wait is
required. The sound output is turned OFF by power-on reset, but please also
turn the output OFF in software near the beginning of the program.

### (1) Tone generator

Each tone generator consists of a frequency setting section (programmable
counter) and a level setting section (programmable attenuator).

#### (1) How to calculate the 10-bit divider ratio n

In the frequency setting section, the base clock is divided to 1/32 by a
divider circuit, and that is further divided by a tone counter set by the 10
bits F9 (MSB: most significant bit) to F0 (LSB: least significant bit).
Therefore, by setting F9 to F0 to the value obtained by dividing the base clock
frequency by 32 and then by the desired frequency, the desired frequency can be
output.

```
n = N / (32 x f)
```

where:

- n: 10-bit divider ratio (F9 to F0)
- N: base clock
- f: desired frequency

#### (2) Tone frequency setting

Set the 10-bit divider ratio n (F9 to F0) in the tone counter to set the
desired frequency. The 1st byte and 2nd byte are distinguished by the most
significant bit.

1st byte

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| * | REG. ADDR. | | | n | | | |
| 1 | R2 | R1 | R0 | F3 | F2 | F1 | F0 |

2nd byte

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| * | | n | | | | | |
| 0 | x | F9 | F8 | F7 | F6 | F5 | F4 |

<!-- page 104 -->

| R2 | R1 | R0 | Control register assignment | 1st |
|---|---|---|---|---|
| 0 | 0 | 0 | Tone generator 1 | 8x |
| 0 | 1 | 0 | Tone generator 2 | Ax |
| 1 | 0 | 0 | Tone generator 3 | Cx |

(Remainder of the page is blank.)

<!-- page 105 -->

#### (3) Example of frequency setting

As an example, consider outputting from tone 1 a desired frequency of 440 Hz
(in music, this is the "A" (la) note at the center) with a base clock frequency
of 3.579545 MHz (NTSC).

a. Calculating the divider ratio n

```
n = N / (32 x f)
  = 3579545 / (32 x 440)
  ~= 254.229
```

Since n is a 10-bit integer, round it to the nearest integer: n = 254.

Therefore, the frequency actually output is

```
f = N / (32 x n)
  = 3579545 / (32 x 254)
  ~= 440.397 (Hz)
```

Here, the cent error dC is obtained by the following formula.

```
dC = { (f' - f) / f } / (1200th-root(2) - 1)
   ~= { (440.397 - 440) / 440 } / (1200th-root(2) - 1)
   ~= (0.397 / 440) / 0.000578
   ~= 1.56
```

- f: true frequency
- f': actual frequency
- 1200th-root(2): the 1200th root of 2

[TN: The original writes the root as a radical sign with index 1200 over 2.]

b. Data sent to the PSG

```
n = 254
  = 0011111110B
```

1st byte

| * | REG. ADDR. | | | n | | | |
|---|---|---|---|---|---|---|---|
| 1 | R2 | R1 | R0 | F3 | F2 | F1 | F0 |
| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
| 1 | 0 | 0 | 0 | 1 | 1 | 1 | 0 |

2nd byte

| * | | n | | | | | |
|---|---|---|---|---|---|---|---|
| 0 | x | F9 | F8 | F7 | F6 | F5 | F4 |
| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
| 0 | x | 0 | 0 | 1 | 1 | 1 | 1 |

#### (4) Tone level setting

The frequency set by the tone generator is sent to the level setting section,
where its volume is set. The level setting section is a programmable
attenuator; with a 4-bit attenuation value, the volume can be set in 16 steps
from 0 [db] to OFF.

1st byte only

<!-- page 106 -->

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| * | REG. ADDR. | | | ATT. DATA | | | |
| 1 | R2 | R1 | R0 | A3 | A2 | A1 | A0 |

| R2 | R1 | R0 | Control register assignment | HEX |
|---|---|---|---|---|
| 0 | 0 | 1 | Tone 1 attenuation | 9x |
| 0 | 1 | 1 | Tone 2 attenuation | Bx |
| 1 | 0 | 1 | Tone 3 attenuation | Dx |

(Remainder of the page is blank.)

<!-- page 107 -->

Attenuation

| [db] | A3 A2 A1 A0 | HEX |
|---|---|---|
| 0 | 0 0 0 0 | x0 |
| 2 | 0 0 0 1 | x1 |
| 4 | 0 0 1 0 | x2 |
| 6 | 0 0 1 1 | x3 |
| 8 | 0 1 0 0 | x4 |
| 10 | 0 1 0 1 | x5 |
| 12 | 0 1 1 0 | x6 |
| 14 | 0 1 1 1 | x7 |
| 16 | 1 0 0 0 | x8 |
| 18 | 1 0 0 1 | x9 |
| 20 | 1 0 1 0 | xA |
| 22 | 1 0 1 1 | xB |
| 24 | 1 1 0 0 | xC |
| 26 | 1 1 0 1 | xD |
| 28 | 1 1 1 0 | xE |
| OFF | 1 1 1 1 | xF |

[The original prints this as two side-by-side tables: 0-14 dB on the left, 16
dB-OFF on the right.]

### (2) Noise generator

The noise generator consists of a noise generation circuit and a level setting
section. The source of the noise supplied by the noise generation circuit is a
shift register with EX-OR feedback. The shift register is cleared every time
the noise control register is changed.

The shift clock of this shift register is determined by 4 modes selected by NF0
and NF1. For example, when NF0 = NF1 = 0, the shift clock is (N/32)/512; here,
if FB = 0, this shift clock is divided by 16, giving periodic noise
(synchronous noise) with a frequency of N/(32 x 512 x 16); if FB = 1, the shift
register is driven with EX-OR feedback by this shift clock, producing white
noise.

#### (1) Noise generation circuit control

1st byte only

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| * | REG. ADDR. | | | | | SHIFT | |
| 1 | 1 | 1 | 0 | x | FB | NF1 | NF0 |

<!-- page 108 -->

[TN: The header rows of the two tables below begin at the bottom of page 107
and the data rows continue on page 108; the full tables are given here.]

| FB | Noise selection |
|---|---|
| 0 | Synchronous noise |
| 1 | White noise |

| NF1 | NF0 | Shift clock | K |
|---|---|---|---|
| 0 | 0 | (N/32)/K | 512 |
| 0 | 1 | (N/32)/K | 1024 |
| 1 | 0 | (N/32)/K | 2048 |
| 1 | 1 | Tone generator 3 | |

An arrow points to the "1 1 / Tone generator 3" row with the note: "In this
case the noise frequency can be varied continuously."

N: base clock

<!-- page 109 -->

a. Synchronous noise (FB = 0)

- When other than NF0 = NF1 = 1

N / (32 x K)

Figure: Timing chart with two square waveforms. The top waveform is the shift
clock N/(32 x K), a continuous square wave; one clock period is marked "<- 1
clock ->", followed by a span marked "<- 15 clocks ->". The bottom waveform
labeled "Noise" goes high for one clock period of the top waveform (the "1
clock" interval), then stays low for the "15 clocks" interval, then goes high
again.

Note: The noise frequency is

```
(N / (32 x K)) / 16 = N / (32 x K x 16)
```

- When NF0 = NF1 = 1 (control by tone 3)

Figure: Same form of timing chart. The top waveform is labeled "Tone 3", a
square wave; one period is marked "<- 1 clock ->", followed by a span marked
"<- 15 clocks ->". The bottom waveform labeled "Noise" is high for the "1
clock" interval and low for the "15 clocks" interval, then goes high again.

Note: The noise frequency is

```
TONE3 frequency / 16 = N / (32 x n x 16)
```

b. White noise (FB = 1)

Spectrum when NF1 = 0, NF = 1, n = 1

[TN: "NF = 1" is printed as such; no spectrum figure appears on this page.]

<!-- page 110 -->

#### (2) Noise level setting

1st byte only

| D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
|---|---|---|---|---|---|---|---|
| * | REG. ADDR. | | | ATT. DATA | | | |
| 1 | 1 | 1 | 1 | A3 | A2 | A1 | A0 |

Note: Attenuation control is the same as for the tones.

<!-- page 111 -->

### (3) Register address field

The PSG determines which control register the data was sent for from the 3 bits
R2 to R0 of the 1ST byte. This is as shown in the table below.

| R2 | R1 | R0 | Control register assignment | 1st |
|---|---|---|---|---|
| 0 | 0 | 0 | Tone 1 divider ratio | 8x |
| 0 | 0 | 1 | Tone 1 attenuation | 9x |
| 0 | 1 | 0 | Tone 2 divider ratio | Ax |
| 0 | 1 | 1 | Tone 2 attenuation | Bx |
| 1 | 0 | 0 | Tone 3 divider ratio | Cx |
| 1 | 0 | 1 | Tone 3 attenuation | Dx |
| 1 | 1 | 0 | Noise generation circuit control | Ex |
| 1 | 1 | 1 | Noise attenuation | Fx |

### (4) Correspondence between sound elements and the PSG

| Sound element | Physical element | Correspondence in the PSG |
|---|---|---|
| Pitch | Frequency | (1)-(2) Tone frequency setting, (2)-(1) Noise generation circuit control |
| Timbre | Harmonic structure | This is mainly a matter of waveform; the PSG tones are only 50% duty pulse waves, but because three frequencies can be output simultaneously, harmonic structure can be controlled in combination with attenuation control. In synchronous noise mode, a tone with a 6.25% duty is output. |
| Loudness | Amplitude | The three tones and the noise can have their attenuation controlled with 4-bit data, as in (1)-(3) and (2)-(2). |
| Manner of sounding | Envelope | Achieved by controlling each attenuation with external data. This is possible to the extent that the 4-bit attenuation data is rewritten at each step to perform envelope sequence control. As for frequency, it is possible to the extent that the tone (continued on next page) |

[TN: The cross-references "(1)-(3)" and "(2)-(2)" under Loudness are printed as
such; the tone and noise level settings are numbered (1)-(4) and (2)-(2) in
this manual.]

<!-- page 112 -->

(Continuation of the "Manner of sounding / Envelope" row of the table above:)

| Sound element | Physical element | Correspondence in the PSG |
|---|---|---|
| | | ... frequency and the noise frequency are controlled component-wise. |

Full text of the Envelope row across pages 111-112: "Achieved by controlling
each attenuation with external data. This is possible to the extent that the
4-bit attenuation data is rewritten at each step to perform envelope sequence
control. As for frequency, it is possible to the extent that the tone frequency
and the noise frequency are controlled component-wise."

(Remainder of the page is blank.)

<!-- page 113 -->

### Relationship between pitch and frequency division ratio in 12-tone equal temperament (base clock: 3.579545 MHz)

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

<!-- page 114 -->

(Table continued)

| Pitch | Division ratio | HEX 1st | HEX 2nd | PSG output [Hz] | Actual frequency [Hz] |
|---|---|---|---|---|---|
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

Note: f = 3579545 / (32 x n)    n: 10-bit division ratio

The highest frequency is at n = 1.

<!-- page 115 -->

PSG manual END
