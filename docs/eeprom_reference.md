# Mega Drive Cartridge Serial EEPROM Reference

Technical reference for cartridges that keep their save data in a serial
(two-wire) EEPROM instead of battery backed SRAM: how the cartridge header
declares it, the serial protocol of the chips used, and, per game, how the
chip is wired and how the game uses it.

Per-game facts come from the games' own code (disassembly), with the code
address where each fact shows. Values that have not been determined yet are
marked "not yet determined"; values inferred but not confirmed are marked
"not verified".

---

## 1. Overview

A serial EEPROM is not memory-mapped. The game drives the chip's clock
line (SCL) and data line (SDA) by writing single bits to a cartridge
address, and reads the data line back from a cartridge address. Which
addresses and which data bits carry each line depends on the cartridge
board (section 5); the header does not identify it (section 2).

The chips keep their contents without a battery. Writes take a few
milliseconds inside the chip after the transfer ends (section 4.6).

---

## 2. Cartridge Header

The external memory block at $1B0-$1BB (`genesis_system_reference.md`
section 7.3.8, Genesis Software Development Manual Complement):

- $1B2 bits 4-3 = 01: "others (EEPROMs which are serially accessed, ...)".
- $1B3 bits 7-5 = 010: EEPROM.
- The start and end address give the control port. The Complement's
  example is $200001.

The header gives neither the bit assignment of SCL and SDA nor the chip
type or size. Some games that use a serial EEPROM do not declare one in
the header (section 6).

---

## 3. Sources

| Source | File | Covers |
|--------|------|--------|
| Xicor X24C01 datasheet (IC Microsystems, 3837-1.2, 1997) | `manuals/Xicor X24C01 1K Serial EEPROM (IC Microsystems 3837-1.2 1997).pdf` | X24C01: word address sent without a device address |
| Atmel AT24C01A/02/04/08A/16A datasheet (0180Z1-SEEPR, 2007) | `manuals/Atmel AT24C01A-02-04-08A-16A Two-wire Serial EEPROM (0180Z1-SEEPR 2007).pdf` | 1K-16K parts with a device address byte |
| Microchip 24C02C datasheet (DS21202G, 2007) | `manuals/Microchip 24C02C 2K Serial EEPROM (DS21202G 2007).pdf` | A second maker's 2K part |
| Microchip 24AA64/24LC64/24FC64 datasheet (DS21189L, 2007) | `manuals/Microchip 24AA64-24LC64-24FC64 64K Serial EEPROM (DS21189L 2007).pdf` | 64K part with two address bytes, 32-byte page |
| Microchip 24AA65/24LC65/24C65 datasheet (DS21073K, 2008) | `manuals/Microchip 24AA65-24LC65-24C65 64K Smart Serial EEPROM (DS21073K 2008).pdf` | 64K part with two address bytes, 64-byte cache |
| Genesis Software Development Manual Complement | `manuals/Genesis Software Development Manual Complement - Ver 2.0 [1991-07-09] (Sega Ozisoft).pdf` | Header declaration |
| Game code | the cartridge ROMs | Wiring and use per game (sections 5-7) |

---

## 4. Serial Protocol

### 4.1 Bus conditions

All the parts in section 3 share these rules (X24C01 Device Operation;
AT24C Device Operation; 24C02C, 24C64 and 24C65 section 3/4 Bus
Characteristics):

- SDA may change only while SCL is low. Data is stable while SCL is high.
- START: SDA high to low while SCL is high. Every command begins with a
  START.
- STOP: SDA low to high while SCL is high. Every operation ends with a
  STOP.
- Bytes are sent most significant bit first, one bit per SCL clock. Data
  is clocked into the chip on the rising edge of SCL and out of it on the
  falling edge (AT24C Pin Description).
- Acknowledge: after each byte the receiver pulls SDA low during a ninth
  clock. SDA is open drain with a pull-up, so a released line reads 1.
- Output timing (AT24C Table 5, 2.7 V and 5.0 V): data out is valid t_AA
  after SCL goes low, 0.1 us minimum and 0.9 us maximum, and is held for
  t_DH, 50 ns minimum, after the next falling edge. A bit the chip sends
  is therefore readable during the low phase that follows the falling
  edge, and through the high phase that follows it.

### 4.2 Addressing forms

| Form | Parts | Sequence after START |
|------|-------|----------------------|
| Word address only | X24C01 | 7-bit word address, R/W bit (1 = read) |
| Device address, one word address byte | AT24C01A-AT24C16A, 24C02C | `1010 A2 A1 A0 R/W`, then an 8-bit word address on a write |
| Device address, two word address bytes | 24C64, 24C65 | `1010 A2 A1 A0 R/W`, then the address high byte and low byte on a write |

- X24C01: there is no device address byte. A write is START, word address
  with R/W = 0, data; a read is START, word address with R/W = 1, data
  (X24C01 Write Operations fig. 4, Byte Read fig. 7).
- 1K-16K parts: on the 1K and 2K parts A2-A0 must match the chip's pins.
  The 4K, 8K and 16K parts use one, two or three of those bits as the top
  word address bits (P0-P2) (AT24C Device Addressing, fig. 7). The 1K part
  uses a 7-bit word address; its most significant bit is "don't care"
  (AT24C fig. 8-9).
- 64K parts: the address high byte carries A12-A8; only A12-A0 are used
  (24C64 3.6 fig. 3-3; 24C65 3.6). On the 24C65, a first address byte
  with bit 7 set starts a security or high endurance configuration
  command instead of a write (24C65 5.7-5.8, fig. 8-1).
- A device address that does not match returns the chip to standby (AT24C
  Device Addressing).

### 4.3 Writes

| Part | Page write | Page roll-over |
|------|-----------|----------------|
| X24C01 | 4 bytes | The two low address bits increment and roll over within the page (Write Operations) |
| AT24C01A, AT24C02 | 8 bytes | Three low bits (Write Operations) |
| AT24C04, AT24C08A, AT24C16A | 16 bytes | Four low bits (Write Operations) |
| 24C02C | 16 bytes | Four low bits (6.2) |
| 24C64 | 32 bytes | Five low bits (4.2) |
| 24C65 | 64-byte cache of eight 8-byte pages | Three low bits within a cache page, then the next cache page; more than 64 bytes wrap to the start of the cache; after STOP each loaded page is written to sequential array pages (4.2, 7.0-7.2) |

A write is a byte write (one data byte, then STOP) or a page write (more
data bytes before STOP). More bytes than the page size overwrite the start
of the page.

### 4.4 Reads

- Current address read: the chip keeps the address of the last byte
  accessed plus one (AT24C Read Operations; 24C02C 8.1; 24C65 5.1). The
  X24C01 has no current address read; every read sends the word address
  (X24C01 Read Operations).
- Random read (device address forms): a write sequence that sends the
  word address and no data, then a repeated START and the device address
  with R/W = 1 (AT24C Read Operations fig. 11).
- Sequential read: after each byte the master acknowledges and the chip
  sends the next byte. The address rolls over from the last byte of the
  memory to the first (X24C01 127 to 0; AT24C last page to first; 24C02C
  FF to 00).
- The master ends a read by not acknowledging and sending STOP. On the
  X24C01 the ninth clock of a read is "don't care": the master either
  sends STOP during it or holds SDA high (X24C01 Read Operations).

### 4.5 Reset

After an interrupted transfer, clocking up to nine cycles with SDA high
and then sending START resets the chip's protocol state (AT24C Memory
Reset).

### 4.6 Write cycle

After the STOP of a write the chip writes internally. During that time it
does not respond and does not acknowledge. Software either waits or polls:
it sends START and the address (X24C01) or device address (other parts)
with R/W = 0 until the chip acknowledges.

| Part | Write cycle time |
|------|------------------|
| X24C01 | 5 ms typical, 10 ms max (Write Cycle Limits) |
| AT24C01A-AT24C16A | 5 ms max (AC Characteristics) |
| 24C02C | 1 ms typical (Features) |
| 24C64 | 5 ms (AC Characteristics) |
| 24C65 | 5 ms per page (AC Characteristics) |

Page size and write time differ between makers for the same capacity
(AT24C02 8 bytes and 5 ms, 24C02C 16 bytes and 1 ms). The datasheets do not
tell which maker's chip a cartridge has; it matters only if a game writes
past the smallest page or relies on the write time (section 6).

---

## 5. Cartridge Wiring

Per board, the addresses and data bits the game uses for SCL out, SDA out
and SDA in, taken from each game's code (section 7). One row per distinct
wiring found.

| Wiring | SCL out | SDA out | SDA in | Games |
|--------|---------|---------|--------|-------|
| A | $200001 bit 1 (byte write) | $200001 bit 0 (byte write) | $200001 bit 0 (byte read) | Wonder Boy in Monster World, Monster World III, Turma da Monica, Evander Holyfield, Greatest Heavyweights, Ninja Burai Densetsu, Dodge Danpei, Sega Game Toshokan and Game no Kanzume entries, Wily Wars / Rockman Mega World (2-wire driver) |
| B | $200000 bit 1 (word write) | $200000 bit 0 (word write) | $200000 bit 1 (word read) | NBA Jam |
| C | $200000 bit 0 (byte write) | $200001 bit 0 (byte write) | $200001 bit 0 (byte read) | NBA Jam TE, Blockbuster WVGC II, NFL Quarterback Club, NFL Quarterback Club 96, College Slam, Frank Thomas Big Hurt Baseball |
| D | $200000 bit 6 (word write) | $200000 bit 7 (word write) | $200000 bit 7 (word read) | NHLPA Hockey 93, Rings of Power, John Madden Football '93, John Madden Football - Championship Edition, Bill Walsh College Football |
| E | $300000 bit 1 (byte write) | $300000 bit 0 (byte write) | $380001 bit 7 (byte read) | Micro Machines 2, Micro Machines Military, Micro Machines Turbo Tournament 96, Brian Lara Cricket, Brian Lara Cricket 96, Shane Warne Cricket |

Wiring A: the game keeps the last value written in a register and changes
one bit at a time, so both lines are written together in every byte write
to $200001.

Wiring B: both lines are written together with a word write to $200000;
the bits are in the low byte, the byte at $200001. SDA is read as bit 1 of
a word read of $200000, so SDA in and SCL out share bit 1 of $200001.

Wiring C: each line has its own address. SCL changes are byte writes of 0
or 1 to $200000; SDA changes are byte writes of 0 or 1 to $200001. The
driver's setup ($AC4 in NBA Jam TE) also writes a word of 0 to $200000.

Wiring D: both lines are written together with a word write to $200000 of
$00, $40, $80 or $C0; the bits are in the low byte, the byte at $200001
(bit 7 SDA, bit 6 SCL). SDA is read as bit 7 of the low byte of a word
read of $200000.

The Wily Wars / Rockman Mega World 3-wire driver (section 7.6) uses
$200001 bit 2 select, bit 1 clock and bit 0 data out and in, all by byte
writes and reads of $200001.

Wiring C games check SDA at boot (NBA Jam TE $78A, called from $688 via
$732): with SCL low after two STOP conditions, the game writes SDA 1 and
reads $200001 bit 0, expecting 1, then writes SDA 0 and reads it, expecting
0, 256 times. On a mismatch it fills the screen and stops. The same check
is present in all six wiring C games (Blockbuster $7CC, College Slam $F2E,
Frank Thomas $3AAE, NFL Quarterback Club $13FB8, NFL Quarterback Club 96
$43BE); its call from the boot code is confirmed only in NBA Jam TE. So
when the chip is not driving SDA, a read of SDA returns the level last
written.

---

## 6. Games

### 6.1 Games to review

Status per game. "Header" is whether $1B2-$1B3 declare EEPROM. The other
columns come from the game code (section 7). "Chip" is the smallest part
consistent with the highest address the game uses and its addressing
form.

| Game | Serial | Header | Wiring | Addressing form | Highest address | Longest write | Write wait | Chip | Reviewed |
|------|--------|--------|--------|-----------------|-----------------|---------------|------------|------|----------|
| College Slam (USA) | T-81576-00 | Yes ($200001) | C | Device address, two address bytes | $124F | 8 bytes | Acknowledge polling, up to 80 | 24C64 or 24C65 | Yes |
| Evander Holyfield's 'Real Deal' Boxing (World) | MK-1215-00 | Yes ($200001) | A | Word address only | $7F | 4 bytes | Fixed, about 11 ms | X24C01 | Yes |
| Frank Thomas Big Hurt Baseball (USA, Europe) | T-81476-00 | Yes ($200000-$200001) | C | Device address, two address bytes | $1FFF | 8 bytes | Acknowledge polling, up to 80 | 24C64 or 24C65 | Yes |
| Greatest Heavyweights (Europe) | MK-1228-00 | Yes ($200001) | A | Word address only | $7F | 4 bytes | Fixed, about 11 ms | X24C01 | Yes |
| Greatest Heavyweights (Japan) (En) | G-5538-00 | Yes ($200001) | A | Word address only | $7F | 4 bytes | Fixed, about 11 ms | X24C01 | Yes |
| Greatest Heavyweights (USA) | MK-1228-00 | Yes ($200001) | A | Word address only | $7F | 4 bytes | Fixed, about 11 ms | X24C01 | Yes |
| Honoo no Toukyuuji - Dodge Danpei (Japan) | GM_00004076-00 | Yes ($200001) | A | Word address only | $2B | 4 bytes | Retry on missing acknowledge | X24C01 | Yes |
| Mega Man - The Wily Wars (Europe) | T-12046-00 | Yes ($200001) | A (2-wire path) | Word address only (2-wire path) | $7F | 4 bytes | Acknowledge polling | Not determined (section 7.6) | Yes |
| Mega Man - The Wily Wars (USA) (Genesis Mini) | T-12053-00 | Yes ($200001) | A (2-wire path) | Word address only (2-wire path) | $7F | 4 bytes | Acknowledge polling | Not determined (section 7.6) | Yes |
| NBA Jam (Japan) (En) | T-8103300 | Yes ($200001) | B | Device address, one address byte | $FF | 4 bytes | Acknowledge polling | 24C02 | Yes |
| NBA Jam (USA, Europe) | T-08132600 | Yes ($200001) | B | Device address, one address byte | $FF | 4 bytes | Acknowledge polling | 24C02 | Yes |
| NBA Jam (USA, Europe) (Rev 1) | T-08132601 | Yes ($200001) | B | Device address, one address byte | $FF | 4 bytes | Acknowledge polling | 24C02 | Yes |
| NBA Jam - Tournament Edition (World) | | No | C | Device address, one address byte | $FF | 4 bytes | Acknowledge polling, up to 80 | 24C02 | Yes |
| Blockbuster World Video Game Championship II (USA) | | No | C | Device address, one address byte (driver only) | No save calls found | 4 bytes (self-test only) | Acknowledge polling, up to 80 | Not determined | Yes |
| NFL Quarterback Club (World) | T-08127600 | Yes ($200000-$200001) | C | Device address, one address byte | $FF | 4 bytes | Acknowledge polling, up to 80 | 24C02 | Yes |
| NFL Quarterback Club 96 (USA, Europe) | T-081586-00 | Yes ($200000-$200001) | C | Device address with block bits, one address byte | $700 | 4 bytes | Acknowledge polling, up to 80 | AT24C16A | Yes |
| NHLPA Hockey 93 (USA, Europe) (and Rev 1, Rev 2) | | No | D | Word address only | $7F | 1 byte | Fixed, about 10 ms, then read back | X24C01 | Yes |
| Ninja Burai Densetsu (Japan) | G-4524-00 | Yes ($200001) | A | Word address only | $7F | 4 bytes | Fixed, about 11 ms | X24C01 | Yes |
| Rings of Power (USA, Europe) | | No | D | Word address only | $7F | 1 byte | Fixed, about 10 ms, then read back | X24C01 | Yes |
| Rockman - Mega World (Japan) | T-12053-00 | Yes ($200001) | A (2-wire path) | Word address only (2-wire path) | $7F | 4 bytes | Acknowledge polling | Not determined (section 7.6) | Yes |
| Rockman - Mega World (Japan) (Mega Drive Mini) | T-12053-00 | Yes ($200001) | A (2-wire path) | Word address only (2-wire path) | $7F | 4 bytes | Acknowledge polling | Not determined (section 7.6) | Yes |
| Turma da Monica na Terra dos Monstros (Brazil) | G-4060-00 | Yes ($200001) | A | Word address only | $3F | 4 bytes | Fixed, about 11 ms | X24C01 | Yes |
| Wonder Boy in Monster World (USA, Europe) | G-4060-00 | Yes ($200001) | A | Word address only | $3F | 4 bytes | Fixed, about 11 ms | X24C01 | Yes |
| Wonder Boy V - Monster World III (Japan, Korea) (Ja) | G-4060-00 | Yes ($200001) | A | Word address only | $3F | 4 bytes | Fixed, about 11 ms | X24C01 | Yes |
| Micro Machines 2 - Turbo Tournament (Europe) | | No | E | Device address with block bits, one address byte | $3FF | 16 bytes | Fixed, about 6 ms, then acknowledge polling, up to 51 | AT24C08A | Yes |
| Micro Machines - Military (Europe) (J-Cart) | | No | E | Device address with block bits, one address byte | $3FF | 16 bytes | Fixed, about 8.5 ms, then acknowledge polling, up to 51 | AT24C08A | Yes |
| Micro Machines - Turbo Tournament 96 (Europe) (J-Cart, and Rev 1) | | No | E | Device address with block bits, one address byte | $7FF | 16 bytes | Fixed, about 8.5 ms, then acknowledge polling, up to 51 | AT24C16A | Yes |
| Pete Sampras Tennis (USA, Europe) (J-Cart, and Rev 1), (Europe) (Rev 2) | | No | None found | | | | | | Yes |
| Sampras Tennis 96 (Europe) (J-Cart) | | No | None found | | | | | | Yes |
| Mega Man - The Wily Wars (USA) (Retro-Bit) | T-12053-00 | No (declares SRAM, $F820) | SRAM, serial driver unused (section 7.6) | | | | | | Yes |
| HardBall '94 (USA, Europe), HardBall '95 (USA) | | No (declare SRAM, $F820) | SRAM | | | | | | Yes |
| NBA Jam (USA, Europe) (Beta) (1993-04-xx) | | No | None found | | | | | | Yes |
| Micro Machines 2 - Turbo Tournament (Europe) (Beta 1, Beta 2) | | No | E | Device address with block bits, one address byte | $3FF | 16 bytes | Fixed, about 6 ms, then acknowledge polling, up to 51 | AT24C08A | Yes |
| Micro Machines - Military (Europe) (Beta) | | No | E | Device address with block bits, one address byte | $3FF | 16 bytes | Fixed, about 8.5 ms, then acknowledge polling, up to 51 | AT24C08A | Yes |
| Brian Lara Cricket (Europe), (Australia) | | No | E | Device address with block bits, one address byte | $3FF | 16 bytes | Fixed, about 6 ms, then acknowledge polling, up to 51 | AT24C08A | Yes |
| Brian Lara Cricket 96 (Europe) (and Rev 1) | | No | E | Device address, two address bytes | $1FFF | 64 bytes | Acknowledge polling | 24C65 | Yes |
| Shane Warne Cricket (Australia) | | No | E | Device address, two address bytes | $1FFF | 64 bytes | Acknowledge polling | 24C65 | Yes |
| John Madden Football '93 (USA, Europe) (and Rev 1) | | No | D | Word address only | $7F | 1 byte | Fixed, about 10 ms, then read back | X24C01 | Yes |
| John Madden Football - Championship Edition (USA) | | No | D | Word address only | $7F | 1 byte | Fixed, about 10 ms, then read back | X24C01 | Yes |
| Bill Walsh College Football (USA, Europe) | | No (declares SRAM, $F820) | D | Word address only | $7F | 1 byte | Fixed, about 10 ms, then read back | X24C01 | Yes |

The list holds the games whose header declares EEPROM, the games found by
two scans of the whole library, and games checked and ruled out:

- Run scan: every game run for 600 frames with scripted input, recording
  its writes to $000000-$3FFFFF. Games writing one $200000-$3FFFFF
  address many times with values of at most three set bits were checked
  in their code. This found Brian Lara Cricket, Brian Lara Cricket 96,
  Shane Warne Cricket, John Madden Football '93, John Madden Football -
  Championship Edition, Bill Walsh College Football and the Micro
  Machines betas. It only sees games that access the chip in the first
  600 frames.
- Code scan: every ROM searched for the line routines of each driver in
  section 7 (Wonder Boy, Evander Holyfield, Ninja Burai Densetsu, Dodge
  Danpei, Wily Wars, NBA Jam, NBA Jam TE, NHLPA Hockey 93, Micro
  Machines 2). Every match is in this list or in section 6.2, except
  Renzhe Wu lei Chuanshuo (China) (Pirate), which holds the Ninja Burai
  Densetsu routines at the same address ($6BEA). A game with a driver not
  like any of these is not found by this scan.

### 6.2 Other headers that declare EEPROM

These declare EEPROM ($1B3 = $40) but are not yet known to use a serial
EEPROM. Each group is to be checked before it is included or ruled out.

| Group | Games | Header | Status |
|-------|-------|--------|--------|
| Accolade, odd bytes over a range | Barkley Shut Up and Jam 2 (USA), Hoops Shut Up and Jam 2 (World) (Evercade), Brett Hull Hockey 95 (USA), Jack Nicklaus' Power Challenge Golf (USA, Europe), Pele! (USA, Europe), Pele II - World Tournament Soccer (USA, Europe), Unnecessary Roughness '95 (USA) | $1B2 = $F8, ranges $200001-$2003FF to $200001-$200FFF | Not serial: byte reads and writes at the odd addresses of the range, like SRAM (see below) |
| Sega Game Toshokan / Game no Kanzume entries | About 40 entries with serial 00054503-00, the Sega Game Toshokan program, Devi to Pii (Japan) (Mega Drive Mini 2) | $1B2 = $E8, $200001 | Serial EEPROM, the Dodge Danpei driver (see below); Devi to Pii has no driver |
| Betas and odd headers | Ristar (Japan) (En) (Beta) (1994-07-01 and 1994-07-18), Dexstar (USA, Europe) (Beta), Sports Talk Baseball (USA) (range $030D41-$030D41) | $E8 $40 | No serial driver found |

Sega Game Toshokan / Game no Kanzume group, from the code: every Sega Game
Toshokan and Game no Kanzume Otokuyou entry and the Sega Game Toshokan
program hold the line, read and write routines of Honoo no Toukyuuji -
Dodge Danpei (section 7.5) at $4B2C-$4D45 (the program at $4A7A); the line
routines ($4B2C-$4B6D) are byte for byte the Dodge Danpei ones and the
read ($4B6E) and write ($4C5E) routines follow the same steps. The Game no
Kanzume Vol. 1 and Vol. 2 entries have the same line and read routines at
$4818-$4820. Wiring A, A0 = $200001.

- Load, $4A7A (Sonic Eraser (Japan) (Sega Game Toshokan)): writes 3 to
  $200001, then reads words 0-$3F into $FFF960, retrying a word up to 256
  times while the read returns -1.
- Save, $4AAE: one word per call, for the first word whose flag in
  $FFF9E0 is set; the flag counts the write ($4C5E, 4-byte aligned page)
  and a read back ($4B6E) that clears it when the word matches.
- Findings: wiring A; word address only form; byte addresses $00-$7F;
  4-byte aligned page writes; the write cycle is covered by the retry of
  the next access.

Devi to Pii (Japan) (Mega Drive Mini 2): the $200000 references are
`MOVE.L #$200000,D0` data values; no serial driver.

Ristar (Japan) (En) (Beta) (both) and Dexstar (USA, Europe) (Beta): the
$200001 references are `MOVE.L #$200001,(abs).L` stores of a value into
RAM ($FFAEB6); no serial driver. Sports Talk Baseball (USA): no reference
to $200000 or $200001 as an instruction operand.

Accolade group, from the code:

- Jack Nicklaus' Power Challenge Golf: read, $1928A, copies $7CE bytes
  from every second byte starting at $200001 (`MOVE.B (A0),(A1)+`,
  `ADDQ.W #2,A0`). Write, $19294: for each byte, if it differs from the
  stored one it is written with `MOVE.B D4,(A0)`, then the stored byte is
  read back and compared up to 200 times with a `MULU` between reads until
  it matches.
- Pele! ($1DA92) and Pele II ($274DA): checksums read with
  `MOVE.B $1(A0),D1` and `ADDA.L #2,A0` over the odd bytes from $200003.
- Unnecessary Roughness '95, $1A47C: base $200001; a presence test at
  $1A48A inverts the byte at base + $FFE with `NOT.B (A1)` and checks the
  read back, then inverts it again.
- Brett Hull Hockey 95, $13F66: base $200000 with a byte routine at
  $14276 (not followed further).
- Barkley Shut Up and Jam 2: no absolute operand in the $200000 range
  found; not checked further.

None of them drive a clock or data line; the memory is read and written a
byte at a time at its address. The read-back loop after a write in Jack
Nicklaus' Power Challenge Golf waits for the stored value to appear. These
are outside the serial EEPROM scope of this document.

### 6.3 ROM identification

The header cannot identify these games (section 2): many do not declare
EEPROM, one declaration covers several wirings, forms and sizes, and the
product number and header checksum repeat across games that differ (for
example `00000000-00` with checksum $165E in Micro Machines Turbo
Tournament 96, Micro Machines 2 Beta 2 and Pete Sampras Tennis). The
CRC-32 (IEEE) of the whole ROM file is unique for every ROM below.

Configurations, from sections 4 and 7. Size is the smallest part that
holds the highest address the game uses; page is the smallest page of
the matching parts that holds the game's longest write.

| Config | Wiring | Addressing form | Size | Page |
|--------|--------|-----------------|------|------|
| 1 | A | Word address only | 128 bytes | 4 bytes |
| 2 | B | Device address, one address byte | 256 bytes | 8 bytes |
| 3 | C | Device address, one address byte | 256 bytes | 8 bytes |
| 4 | C | Device address with block bits, one address byte | 2 KB | 16 bytes |
| 5 | C | Device address, two address bytes | 8 KB | 32 bytes |
| 6 | D | Word address only | 128 bytes | 4 bytes |
| 7 | E | Device address with block bits, one address byte | 1 KB | 16 bytes |
| 8 | E | Device address with block bits, one address byte | 2 KB | 16 bytes |
| 9 | E | Device address, two address bytes | 8 KB | 64 bytes |

Config 1 covers the 2-wire driver of Mega Man - The Wily Wars / Rockman -
Mega World (section 7.6). Config 9 is the 24C65, whose 64-byte cache
holds the 64-byte writes of these games (section 4.3).

| Config | Game | CRC-32 | ROM size |
|--------|------|--------|----------|
| 1 | 16t (Japan) (Game no Kanzume Otokuyou) | 98149EAF | 262144 |
| 1 | 16t (Japan) (Game no Kanzume Vol. 2) [b] | CCBCA73F | 186288 |
| 1 | 16t (Japan) (Sega Game Toshokan) | 537F04B6 | 262144 |
| 1 | Aworg - Hero in the Sky (Japan) (Game no Kanzume Vol. 2) [b] | 6A39E46D | 182204 |
| 1 | Aworg - Hero in the Sky (Japan) (Sega Game Toshokan) | 069C27C1 | 262144 |
| 1 | Evander Holyfield's 'Real Deal' Boxing (World) | 4FEF37C8 | 524288 |
| 1 | Greatest Heavyweights (Europe) | 9778C181 | 2097152 |
| 1 | Greatest Heavyweights (Japan) (En) | 7EF8B162 | 2097152 |
| 1 | Greatest Heavyweights (USA) | 6E3621D5 | 2097152 |
| 1 | Honoo no Toukyuuji - Dodge Danpei (Japan) | 630F07C6 | 524288 |
| 1 | Hyper Marbles (Japan) (Game no Kanzume Otokuyou) | 9ED72146 | 262144 |
| 1 | Hyper Marbles (Japan) (Game no Kanzume Vol. 1) [b] | 7BF840B1 | 177910 |
| 1 | Hyper Marbles (Japan) (Sega Game Toshokan) | 83BB2799 | 262144 |
| 1 | Ikasuze! Koi no Doki Doki Penguin Land MD (Japan) (Game no Kanzume Otokuyou) | 22736650 | 262144 |
| 1 | Ikasuze! Koi no Doki Doki Penguin Land MD (Japan) (Sega Game Toshokan) | 0053BFD6 | 262144 |
| 1 | Kiss Shot (Japan) (Sega Game Toshokan) | E487088C | 262144 |
| 1 | Medal City (Japan) (Sega Game Toshokan) | 3EF4135D | 262144 |
| 1 | Mega Man - The Wily Wars (Europe) | DCF6E8B2 | 2097152 |
| 1 | Mega Man - The Wily Wars (USA) (Genesis Mini) | 0CD405DB | 2097152 |
| 1 | MegaMind (Japan) (Sega Game Toshokan) | 76DF2AE2 | 262144 |
| 1 | Ninja Burai Densetsu (Japan) | A8D828A0 | 1048576 |
| 1 | Paddle Fighter (Japan) (Game no Kanzume Otokuyou) | EBEF05A4 | 262144 |
| 1 | Paddle Fighter (Japan) (Sega Game Toshokan) | 3D8147E6 | 262144 |
| 1 | Phantasy Star II - Amia's Adventure (Japan) (Game no Kanzume Vol. 1) | B1E01B9F | 175510 |
| 1 | Phantasy Star II - Amia's Adventure (Japan) (Sega Game Toshokan) | A3A724AA | 262144 |
| 1 | Phantasy Star II - Anne's Adventure (Japan) (Game no Kanzume Vol. 2) | 699A64DF | 175020 |
| 1 | Phantasy Star II - Anne's Adventure (Japan) (Sega Game Toshokan) | FAFA5B6F | 262144 |
| 1 | Phantasy Star II - Huey's Adventure (Japan) (Game no Kanzume Vol. 1) | BCCF4FA7 | 175576 |
| 1 | Phantasy Star II - Huey's Adventure (Japan) (Sega Game Toshokan) | 1A076F83 | 262144 |
| 1 | Phantasy Star II - Kinds's Adventure (Japan) (Game no Kanzume Vol. 2) | FB5A6AE4 | 175508 |
| 1 | Phantasy Star II - Kinds's Adventure (Japan) (Sega Game Toshokan) | C334F308 | 262144 |
| 1 | Phantasy Star II - Nei's Adventure (Japan) (Sega Game Toshokan) | 3D9AD465 | 262144 |
| 1 | Phantasy Star II - Rudger's Adventure (Japan) (Sega Game Toshokan) | 6B5916D2 | 262144 |
| 1 | Phantasy Star II - Shilka's Adventure (Japan) (Sega Game Toshokan) | 1F83BEB2 | 262144 |
| 1 | Phantasy Star II - Yushis's Adventure (Japan) (Sega Game Toshokan) | D40C76D6 | 262144 |
| 1 | Putter Golf (Japan) (Game no Kanzume Otokuyou) | A6557FAA | 262144 |
| 1 | Putter Golf (Japan) (Sega Game Toshokan) | 20F168A6 | 262144 |
| 1 | Pyramid Magic (Japan) (Game no Kanzume Otokuyou) | B20272EA | 262144 |
| 1 | Pyramid Magic (Japan) (Sega Game Toshokan) | 306D839E | 262144 |
| 1 | Pyramid Magic II (Japan) (Sega Game Toshokan) | C9DDAC72 | 262144 |
| 1 | Pyramid Magic III (Japan) (Sega Game Toshokan) | 8329820A | 262144 |
| 1 | Pyramid Magic Special (Japan) (Sega Game Toshokan) | 153A3AFA | 262144 |
| 1 | Renzhe Wu lei Chuanshuo (China) (Pirate) | 107CBF61 | 1048576 |
| 1 | Riddle Wired (Japan) (Sega Game Toshokan) | FAE3D720 | 262144 |
| 1 | Robot Battler (Japan) (Sega Game Toshokan) | FDF23EFF | 262144 |
| 1 | Rockman - Mega World (Japan) | 85C956EF | 2097152 |
| 1 | Rockman - Mega World (Japan) (Mega Drive Mini) | E8F5668E | 2097152 |
| 1 | Sega Game Toshokan (Japan) (En) (Rev A) (Program) | C185C819 | 131072 |
| 1 | Shi no Meikyuu - Labyrinth of Death (Japan) (Sega Game Toshokan) | A6D7E02D | 262144 |
| 1 | Sonic Eraser (Japan) (Sega Game Toshokan) | 62D8A0E7 | 262144 |
| 1 | Teddy Boy Blues (Japan) (Sega Game Toshokan) | 733D2EB3 | 262144 |
| 1 | Turma da Monica na Terra dos Monstros (Brazil) | F8288DE1 | 1048576 |
| 1 | Wonder Boy V - Monster World III (Japan, Korea) (Ja) | 45A50F96 | 655360 |
| 1 | Wonder Boy in Monster World (USA, Europe) | 0D901482 | 1048576 |
| 2 | NBA Jam (Japan) (En) | A6C6305A | 2097152 |
| 2 | NBA Jam (USA, Europe) | 10FA248F | 2097152 |
| 2 | NBA Jam (USA, Europe) (Rev 1) | EB8360E6 | 2097152 |
| 3 | Blockbuster World Video Game Championship II (USA) | 4385E366 | 4194304 |
| 3 | NBA Jam - Tournament Edition (World) | E9FFCB37 | 3145728 |
| 3 | NFL Quarterback Club (World) | 21979ABB | 4194304 |
| 4 | NFL Quarterback Club 96 (USA, Europe) | D5A37CAB | 4194304 |
| 5 | College Slam (USA) | 96A42431 | 4194304 |
| 5 | Frank Thomas Big Hurt Baseball (USA, Europe) | 863E0950 | 4194304 |
| 6 | Bill Walsh College Football (USA, Europe) | 3ED83362 | 1048576 |
| 6 | John Madden Football '93 (USA, Europe) | CA323B3E | 1048576 |
| 6 | John Madden Football '93 (USA, Europe) (Rev 1) | 6756D749 | 1048576 |
| 6 | John Madden Football - Championship Edition (USA) | CA534B1A | 1048576 |
| 6 | NHLPA Hockey 93 (USA, Europe) | CBBF4262 | 524288 |
| 6 | NHLPA Hockey 93 (USA, Europe) (Rev 1) | F361D0BF | 524288 |
| 6 | NHLPA Hockey 93 (USA, Europe) (Rev 2) | EFA0D2CB | 524288 |
| 6 | Rings of Power (USA, Europe) | 41FCC497 | 1048576 |
| 7 | Brian Lara Cricket (Australia) | 408CF5C3 | 1048576 |
| 7 | Brian Lara Cricket (Europe) | 90F5C2B7 | 1048576 |
| 7 | Micro Machines - Military (Europe) (Beta) | B33D01BC | 1048576 |
| 7 | Micro Machines - Military (Europe) (J-Cart) | B3ABB15E | 1048576 |
| 7 | Micro Machines 2 - Turbo Tournament (Europe) | 42BFB7EB | 1048576 |
| 7 | Micro Machines 2 - Turbo Tournament (Europe) (Beta 1) | 01C22A5D | 1048576 |
| 7 | Micro Machines 2 - Turbo Tournament (Europe) (Beta 2) | 51C9F851 | 1048576 |
| 8 | Micro Machines - Turbo Tournament 96 (Europe) (J-Cart) | 7492B1DE | 1048576 |
| 8 | Micro Machines - Turbo Tournament 96 (Europe) (Rev 1) (J-Cart) | 23319D0D | 1048576 |
| 9 | Brian Lara Cricket 96 (Europe) | FA3024AF | 1048576 |
| 9 | Brian Lara Cricket 96 (Europe) (Rev 1) | FE52F7E1 | 1048576 |
| 9 | Shane Warne Cricket (Australia) | 68865F6F | 1048576 |

---

## 7. Per-game Findings

One section per game or group of releases with the same code. Each lists
the code addresses of the EEPROM routines and what they show.

### 7.1 College Slam (USA)

4 MB ROM. The NBA Jam TE driver (section 7.8) changed for two address
bytes and 8-byte pages; wiring C; setup $125C.

- Read, $11CE (vector $EC0): START, $A0, address high byte
  (`(address >> 8) & $1F`), address low byte, START, $A1, sequential read
  ($128E).
- Write, $1214 (vector $EC4): splits the range on 8-byte boundaries
  ($130C); each part is START, $A0, address high byte, address low byte,
  the data bytes, STOP, then up to 80 polls of START + $A0 until it is
  acknowledged ($1374).
- Save calls: read and write $1250 bytes from address 0 at $FF296E
  ($C12, $C36).
- Self-test at $1160 (writes, reads and compares $2000 bytes from address 0
  three times) and the boot SDA check at $F2E.
- Findings: wiring C; device address with two address bytes; addresses
  $0000-$124F used; longest write 8 bytes, page aligned; acknowledge
  polling.

### 7.2 Evander Holyfield's 'Real Deal' Boxing (World)

The same serial routines as Wonder Boy in Monster World (section 7.14),
512 KB ROM, with these differences:

- Entries: read $7F2C, write $7F42. Both use address 0 and 128 bytes
  (`MOVEQ #$7F,D2`) at $FFFE00, with the same `CMPI.B #$20,($1B3)` header
  check selecting SRAM ($8096, $80AA) or the serial EEPROM.
- Write ($8060): the status register is saved and restored around it
  (`MOVE SR,-(A7)` ... `MOVE (A7)+,SR`); 32 page writes of 4 bytes, each
  followed by the same fixed wait (154 calls to the delay at $7F86).
- Missing acknowledge ($7FFA): sends STOP, then loops forever writing
  $0000 to CRAM ($7FFE-$8010).
- Line routines $7F58-$7F86, receive byte $7F98, send byte $7FC2, START
  $8012, STOP $8036.
- Findings: wiring A; word address only form; addresses $00-$7F used;
  longest write 4 bytes, page aligned; fixed wait of about 11 ms.

### 7.3 Frank Thomas Big Hurt Baseball (USA, Europe)

4 MB ROM. The same driver as College Slam (section 7.1); setup $3DDC, read
$3D4E (vector $3A40), write $3D94 (vector $3A44).

- Save calls: read and write $2000 bytes from address 0 at $FF0000
  ($3272, $328C).
- Boot SDA check at $3AAE.
- Findings: wiring C; device address with two address bytes; addresses
  $0000-$1FFF used; longest write 8 bytes, page aligned; acknowledge
  polling.

### 7.4 Greatest Heavyweights

The routine block of Evander Holyfield's 'Real Deal' Boxing (section 7.2,
$7F58-$8095) appears byte for byte in all three releases: Europe and
Japan at $C7F8, USA at $CACA. Entries (read, write): Europe and Japan
$C7CC, $C7E2; USA $CA9E, $CAB4. Each uses address 0 and 128 bytes
(`MOVEQ #$7F,D2`) at $FFFDEC with the same header check.

Findings: as section 7.2 (wiring A, word address only form, $00-$7F, 4-byte
writes, fixed wait).

### 7.5 Honoo no Toukyuuji - Dodge Danpei (Japan)

512 KB ROM. Own routines, with the same word-pair scheme as the 2-wire
driver of section 7.6. A0 = $200001 (`MOVEA.L #$200001,A0`); every line
change is a byte write of the whole state (bit 0 SDA, bit 1 SCL); SDA is
read with `BTST #0,(A0)` or `MOVE.B (A0),D0`; the delay is three NOPs
($152B0).

- Read word, $152BC (D0 = word number): START, then
  `(word << 2) | 1` (byte address `word * 2`, read, no device address),
  acknowledge test, two bytes with a master acknowledge between them
  ($1527A), then no acknowledge and STOP. Returns the word, or -1 if the
  address byte was not acknowledged.
- Write word, $153B2 (D0 = word, D2 = data): reads the other word of the
  pair (`word ^ 1`) with $152BC; if that fails it returns -1. Then START,
  `(word << 2) & $F8` (byte address of the 4-byte aligned page, write),
  four data bytes ($15376) with an acknowledge test after each, STOP.
  Returns 0, or -1 on a missing acknowledge.
- Callers retry each call until it does not return -1: read words 2-5
  into $FFE5A0 ($14026), words 6-$15 into $FFE5A8 ($17020), word 2 alone
  ($1028C); write words 2-5 from $FFE5A0 with interrupts masked
  ($12C16), words 6-$15 from $FFE5A8 ($16F38).
- Findings: wiring A; word address only form; byte addresses $04-$2B
  used; every write is a 4-byte aligned page; the end of the write cycle
  is found by retrying the next operation until its address byte is
  acknowledged.

### 7.6 Mega Man - The Wily Wars / Rockman - Mega World

The same routine block in all four releases: Wily Wars (Europe) at
$6DBB8-$6DFA1, Wily Wars (USA) (Genesis Mini) at $6DB1A, both Rockman -
Mega World releases at $6E0B2. Addresses below are for Wily Wars (Europe).

The game holds two serial drivers and picks one on every call.

- Dispatcher, $6DBB8: D0 is the operation (0 detect, 1 read word, 2 write
  word, 3 busy check). For operations 1-3 it tests bit 1 of a byte read of
  $200001 (`BTST #1,($200001).L`, $6DBC8) and indexes a jump table at
  $6DBE8 with `operation * 2 + bit`. Bit 1 = 0 selects the 2-wire driver,
  bit 1 = 1 the 3-wire driver.
- Detect, $6DC08: reads bit 1 of $200001 sixteen times. Always 1: runs
  the 3-wire enable sequence ($6DD6A) and returns 1. Always 0: returns 0.
  Changing: returns -1.
- Callers: read all, $6DB58 (64 word reads, words 0-$3F, into $FFCC70);
  write all, $6DB90 (64 word writes from $FFCC70); both gated by the word
  at $641AA. Detect is called from $6DB40.
- Line routines (A0 = $200001, D0 holds the line state, every change is a
  byte write): $6DC80 / $6DC88 clear / set bit 0; $6DC90 / $6DC98 clear /
  set bit 2; $6DCA0 / $6DCA8 clear bit 1; $6DCB0 / $6DCB8 set bit 1. The
  $6DCA8 / $6DCB8 forms add a longer delay.

2-wire driver (bit 0 SDA out and in, bit 1 SCL, wiring A):

- START and send byte, $6DE1E: writes 3, SDA low, SCL low, eight data bits
  on bit 0 with an SCL pulse each, then releases SDA and raises SCL for the
  acknowledge; the caller tests `BTST #0,(A0)`.
- Busy check, $6DE78: START with $01 (word address 0, read, no device
  address). No acknowledge: STOP, return -1. Acknowledge: reads one byte,
  no acknowledge, STOP, return 0.
- Read word, $6DEB6: repeats the busy check until it returns 0, then START
  with `(word << 2) | 1` (byte address `word * 2`, read), reads two bytes
  with a master acknowledge between them ($6DE0C), no acknowledge, STOP.
  First byte is the high byte.
- Write word, $6DF10: repeats the busy check until 0, reads the other word
  of the aligned pair (`word ^ 1`), then START with
  `(word << 2) & $F8` (byte address of the 4-byte aligned page, write) and
  sends four bytes, checking the acknowledge after each, then STOP. A
  missing acknowledge returns -1.
- Findings: word address only form; byte addresses $00-$7F; every write is
  a 4-byte aligned page; completion found by acknowledge polling (the next
  operation's busy check), with no fixed wait.

3-wire driver (bit 2 select, bit 1 clock, bit 0 data out and in):

- Select and start, $6DD44: sets bit 2, clocks, sets bit 0 (start bit),
  clocks.
- Send 8 bits, $6DCEE; send 16 bits, $6DD04; receive 16 bits, $6DD1A
  (data read from bit 0 after the clock rises). End, $6DD2E: clears all
  lines and gives 80 more clocks.
- Commands are a 2-bit opcode and a 6-bit address after the start bit,
  with 16-bit data: $3F (opcode 00, address 11xxxx: write enable, $6DD6A),
  `$80 | word` (read, $6DDAA), `$C0 | word` (erase, $6DD8A) and
  `$40 | word` (write, $6DDDA, after an erase).
- Busy check, $6DCC0: select, then up to eight clocks reading bit 0 until
  it is 1.
- This command set is the 64 x 16 organization of the 93C46 3-wire
  EEPROM. No datasheet for that part is in the sources, so the reading
  above is from the code only.

Mega Man - The Wily Wars (USA) (Retro-Bit) declares SRAM ($F820,
$200001-$203FFF) and keeps the serial routines as dead code: the detect
call is replaced by NOPs ($6DAB0), and read all ($6DABA) and write all
($6DAEA) call new routines at $6DB28 and $6DB48 that read and write each
word as two bytes at the odd addresses from $200101 (`MOVE.B (A2),D2`,
`MOVE.B $2(A2),D2`, four bytes per word). It needs SRAM, not an EEPROM.

Which driver a cartridge uses depends on what it returns in bit 1 of a
read of $200001. That value cannot be found from the code. The header
declares only $200001 ($1B4-$1BB = $00200001-$00200001), which does not
separate the two.

### 7.7 NBA Jam

The same routine block in all three releases: (USA, Europe) at
$14276C-$14296F, (USA, Europe) (Rev 1) and (Japan) (En) at $13F9CA.
Addresses below are for (USA, Europe). Wiring B: every line change is a
word write to $200000 of the whole state (bit 0 SDA, bit 1 SCL); SDA is
bit 1 of a word read of $200000. Delays are runs of `MOVEQ #0,D4`.

- START and device address, $14282A: writes 1, 3, 2, 0 (SDA high, SCL
  high, SDA low, SCL low), then sends `$A0 | D0` ($142864).
- Send byte, $142864: eight bits, MSB first, each written with SCL low then
  raised; then SCL low, a write of 1 (SDA released, SCL low), a word read
  of $200000 into D2 ($1428BE), and a write of 3 (SCL high). Callers test
  `ANDI.B #2,D2`.
- Receive byte, $142918: eight times: write 1 (SDA released, SCL low),
  word read of $200000, write 3 (SCL high); bit 1 of the read is shifted
  into the result. Master acknowledge $14294C.
- Both the acknowledge and the data bits are read while SCL is low, after
  the falling edge that ends the previous clock and before the rising edge
  of the clock the bit belongs to. The delay from the falling edge to the
  read is a `MOVE.W #imm,(abs).L` plus four `MOVEQ`, about 36 68K cycles.
  This relies on the output timing in section 4.1: the bit is valid t_AA
  (at most 0.9 us) after SCL falls.
- STOP, $1428E4: writes 0, 2, 3.
- Read, $1427A4: START + $A0 until acknowledged (STOP and retry
  otherwise), word address 0, START + $A1, 256 bytes sequential, no
  acknowledge on the last, STOP.
- Write, $14276C: 64 times: START + $A0 until acknowledged, word address
  (0, 4, 8, ...), four data bytes ($1428CE), STOP. The wait for the write
  cycle is the acknowledge polling before the next page.
- Findings: wiring B; device address with one address byte; addresses
  $00-$FF used; longest write 4 bytes, page aligned; acknowledge polling
  with no limit.

### 7.8 NBA Jam - Tournament Edition / Blockbuster World Video Game Championship II

NBA Jam - Tournament Edition (World), 3 MB ROM, header does not declare
EEPROM. Wiring C: A0 = $200000 (SCL), A1 = $200001 (SDA), D0 = 0, D1 = 1,
D7 = 2 for the delay loops.

- Setup, $AC4: word write of 0 to $200000, byte write of 0 to $200000,
  SDA 1, then two STOP conditions ($CB2).
- START $C96 (SDA 1, SCL 1, SDA 0, SCL 0); STOP $CB2 (SDA 0, SCL 1,
  SDA 1, SCL 0); send byte $C3A (bit 7 first: SDA, then SCL 1, SCL 0);
  acknowledge $C56 (SDA 1, SCL 1, `MOVE.B (A1),D5`, bit 0, SCL 0);
  receive byte $C70; master acknowledge $CCE.
- Device address: `$A0 | ((address >> 7) & $0E)`, so address bits 10-8
  go into the device address and the next byte is address bits 7-0.
- Read, $AF6: START, device address, address byte, START, device address
  | 1, sequential read of the count, STOP.
- Write, $B66: splits the range on 4-byte boundaries; each part ($BCE) is
  START, device address, address byte, the data bytes, STOP, then up to
  80 polls of START + device address until it is acknowledged ($C14-$C30).
  If all 80 fail it carries on.
- Wrappers: read $A38, write $A7E; each masks interrupts, retries up to
  16 times on failure, and ends with a word write of 1 to $200000.
  Vectors $72A (read) and $72E (write).
- Save calls: read and write 256 bytes from address 0 at $FF1A74
  ($2A5342, $2A5318).
- Boot SDA check $78A (section 5); a test path at $7EC runs a ROM checksum
  and the self-test $9CA (256 bytes from address 0, three patterns) when
  a test device is found on controller port 2.
- Findings: wiring C; device address with one address byte; addresses
  $00-$FF used; longest write 4 bytes, page aligned; acknowledge polling,
  up to 80.

Blockbuster World Video Game Championship II (USA), 4 MB ROM, header does
not declare EEPROM: the routine block from setup to the end of the master
acknowledge ($AF8-$D15) is byte for byte the NBA Jam TE block, and the
code before it (self-test) is the same. Vectors $75E (read) and $762
(write); boot SDA check at $7CC. No call of the vectors or the wrappers
from game code was found, so the save area is not determined.

### 7.9 NFL Quarterback Club

NFL Quarterback Club (World), 4 MB ROM. The NBA Jam TE driver (section
7.8) with one change: when all 80 acknowledge polls fail it executes
`ILLEGAL` ($14454). Setup $142E4, read $14258 (vector $13F4A), write
$1429E (vector $13F4E).

- Save calls: read 256 bytes from address 0 ($13EE8), checked by a word
  sum of $DEAD over words 1-$7E; write 256 bytes from address 0 ($13F20)
  after setting that sum.
- Boot SDA check at $13FB8.
- Findings: wiring C; device address with one address byte; addresses
  $00-$FF used; longest write 4 bytes, page aligned; acknowledge polling,
  up to 80.

### 7.10 NFL Quarterback Club 96

NFL Quarterback Club 96 (USA, Europe), 4 MB ROM. The NFL Quarterback Club
driver; setup $46EA, read $465E (vector $4350), write $46A4 (vector
$4354).

- Read area, $41AC, and write area, $422A: D1 = start address, D0 = data
  length; one checksum byte follows the data. The area is moved in calls
  of 64 bytes.
- Save areas, five slots each: $005 + slot * $F8 ($F8 bytes), $4DD +
  slot * $5D ($5D bytes), $6AE + slot * 5 (5 bytes), $6C7 + slot * $A
  ($A bytes), and one area at $6F9 (8 bytes). Callers $80B8-$8112,
  $8450-$84C0, $8524-$855A, $8614-$864A, $87EE-$885E.
- Addresses up to $700 need address bits 10-8, which go into the device
  address (`$A0 | ((address >> 7) & $0E)`).
- Boot SDA check at $43BE.
- Findings: wiring C; device address with block bits and one address
  byte; addresses $005-$700 used; longest write 4 bytes, page aligned;
  acknowledge polling, up to 80.

### 7.11 NHLPA Hockey 93

NHLPA Hockey 93 (USA, Europe), 512 KB ROM, header does not declare
EEPROM. Wiring D; delays are runs of NOP. Rev 1 has the block at $15FFE
and Rev 2 at $15F2A; they differ from the first release only in the RAM
addresses of the driver's variables. Addresses below are for the first
release.

- START $15FE6 (writes $C0, $40, $00); STOP $16028 ($00, $40, $C0, $80).
- Send bit, $1606C: data bit into bit 7, write with SCL low, SCL high, SCL
  low. Callers send a byte as eight calls.
- Receive bit, $160A0: writes $80 (SDA released, SCL low), $C0 (SCL high),
  word read of $200000, writes $80; bit 7 of the low byte is the data.
- Acknowledge read, $16148: $80, $C0, word read, $80. Master acknowledge
  $160D8 ($00, $40, $00); no acknowledge $16110 ($80, $C0, $80).
- Reset, $1617A: sets the retry limit to 10, waits about 91,000 68K
  cycles ($1964 iterations of NOP and DBF), then nine times SCL low with
  SDA released followed by a START, then STOP.
- Read, $161B6 (D0 = address, D1 = count, A0 = buffer): START, then
  `((address & $7F) << 1) | 1`, acknowledge test, then a sequential read
  with a master acknowledge after each byte but the last, no acknowledge,
  STOP. A missing acknowledge runs the reset and retries, up to 10 times.
- Write byte, $1627C (D0 = address, A0 = byte): START,
  `(address & $7F) << 1`, the byte, acknowledge tests after each, STOP,
  then a fixed wait of $1519 iterations of NOP and DBF (about 75,600 68K
  cycles, about 10 ms), then reads the byte back with $161B6 and compares
  it. A missing acknowledge or a mismatch runs the reset and retries, up
  to 10 times.
- Boot, $163A4: reset, then (unless the routine at $165C6 returns $E0)
  read 128 bytes from address 0 into $FFCAEE and check a byte sum over the
  first 126.
- Findings: wiring D; word address only form; addresses $00-$7F read;
  every write is one byte; fixed wait of about 10 ms followed by a read
  back.

### 7.12 Ninja Burai Densetsu (Japan)

1 MB ROM. The same protocol as Wonder Boy in Monster World (section 7.14),
written with `BSET` / `BCLR` on a state register and a byte write of the
whole state to $200001 for each change (bit 0 SDA, bit 1 SCL):

- Line routines: $6BEA set bit 0, $6BF8 clear bit 0, $6C06 set bit 1,
  $6C14 clear bit 1, delay $6C22. START $6BD2, receive byte $6C34 (reads
  `MOVE.B ($200001).L,D2`, bit 0), send byte $6C52 (acknowledge test
  `BTST #0,($200001).L`), STOP $6C9E.
- Read, $6BA8: START with `(address << 1) | 1`, then a sequential read.
- Write, $6B76: page writes of 4 bytes, each followed by STOP and a fixed
  wait of 154 calls to the delay routine.
- No header check; no SRAM path.
- Missing acknowledge ($6C8A): STOP, then a loop forever at $6C8E.
- Callers: read 128 bytes from address 0 into $FFC900 ($677E, $6822);
  write 128 bytes from $FFC900 ($6804) after a 16-bit checksum over the
  first 126 bytes is stored in the last two ($67DC).
- Findings: wiring A; word address only form; addresses $00-$7F used;
  longest write 4 bytes, page aligned; fixed wait of about 11 ms.

### 7.13 Rings of Power

Rings of Power (USA, Europe), 1 MB ROM, header does not declare EEPROM.
The NHLPA Hockey 93 driver (section 7.11): the line routines
$42E34-$42FC7 match it byte for byte; the transfer routines are the same
code with PC-relative calls, arguments on the stack and variables at
$FF014C.

- Reset $42FC8; read $43006; write byte $430EC (fixed wait of $1519
  iterations, read back, up to 10 retries).
- Boot, $4323C: reset, then (unless the routine at $DCE2 returns $E0)
  read 128 bytes from address 0 into $FF016A and check a byte sum and its
  complement in the last two bytes.
- Findings: as section 7.11 (wiring D, word address only form, $00-$7F,
  one-byte writes, fixed wait then read back).

### 7.14 Wonder Boy in Monster World / Monster World III / Turma da Monica

Wonder Boy in Monster World (USA, Europe), 1 MB:

- Header check, $1C482 and $1C49E: `CMPI.B #$20,($1B3)`. If the header's
  $1B3 is $20 (SRAM) the game reads and writes 64 bytes at the odd
  addresses from $200001 ($1C5DA, $1C5EE); otherwise it uses the serial
  routines below. The release's header has $40, so it uses the EEPROM.
- Line routines, each writing the line state to $200001 with
  `MOVE.B D0,($200001).L` and then calling a delay ($1C4DE): $1C4AC sets
  bit 0, $1C4B8 clears bit 0, $1C4C4 sets bit 1, $1C4D0 clears bit 1.
- Receive byte, $1C4F0: sets bit 0 (releases SDA), then eight times: bit 1
  set, `MOVE.B ($200001).L,D2`, bit 0 shifted into the result, bit 1
  cleared. So bit 1 is SCL and bit 0 read back is SDA.
- START, $1C55A: writes 3 (SDA and SCL high), clears bit 0 (SDA low while
  SCL high), clears bit 1, then sends a byte.
- Send byte, $1C51A: eight times: SCL low, data bit into bit 0, write,
  SCL high; then SCL low, SDA released, SCL high and
  `BTST #0,($200001).L` reads the acknowledge. On 0 it lowers SCL and
  returns; on 1 it sends STOP ($1C57E) and loops forever at $1C556.
- STOP, $1C57E: SDA low, SCL high, SDA high.
- Master acknowledge after a received byte, $1C50E: SDA low, SCL high,
  SCL low. No acknowledge on the last byte, $1C572: SDA high, SCL high,
  SCL low, then STOP.
- Read, entry $1C478 ($1C58A): address 0, 64 bytes into $FF3300. Sends
  START with `(address << 1) | 1`: the word address and R/W in one byte,
  no device address. Then 64 bytes as one sequential read.
- Write, entry $1C490 ($1C5A8): address 0, 64 bytes from $FF3300, as 16
  page writes of 4 bytes: START, `address << 1`, four data bytes, STOP,
  then a fixed wait of 154 calls to the delay routine (548 68K cycles per
  iteration from instruction timings, about 84,400 cycles, about 11 ms).
  No acknowledge polling.
- Findings: wiring A; word address only form; addresses $00-$3F used;
  longest write 4 bytes, page aligned; fixed wait longer than the X24C01's
  10 ms maximum write cycle. A missing acknowledge hangs the game.

Wonder Boy V - Monster World III (Japan, Korea) (Ja): the same routines,
byte for byte, at $1BD76-$1BEFF (the block $1C478-$1C601 above). Its 1991-07-25
beta has the same routines at $1BD52 and $1B3 = $20, so it takes the SRAM
path.

Turma da Monica na Terra dos Monstros (Brazil): the same routines at the
same addresses except the missing-acknowledge case: $1C552 is
`JMP $1C57E`, so it sends STOP and returns to the caller instead of
looping forever.

### 7.15 Micro Machines (J-Cart and Turbo Tournament)

Micro Machines 2 - Turbo Tournament (Europe), 1 MB ROM, header does not
declare EEPROM. Wiring E: A4 = $300000, A5 = $380001; D7 holds the line
state, changed with `BSET` / `BCLR` and written with `MOVE.B D7,(A4)`
(bit 0 SDA, bit 1 SCL); SDA is read with `BTST #7,(A5)`.

- START $1F6A; STOP $1F8A; master acknowledge $1FA4.
- Send byte, $1F06: SCL low, eight bits MSB first (SDA, SCL high, SCL
  low), then the acknowledge ($1FBE): SDA released with SCL low, then up
  to 500 reads of `BTST #7,(A5)` (with SCL still low) until it is 0; then
  an SCL pulse. Returns 1 if SDA never went low.
- Receive byte, $1F3E: eight times SDA released, SCL high, read bit 7 of
  $380001, SCL low.
- Device address: `$A0 | ((address >> 8) & 7) << 1`, so address bits 10-8
  go into the device address; then one address byte.
- Write, $1E40 (D5 = address, D4 = count, A2 = buffer): up to 51 tries of
  START + device address until acknowledged, the address byte, then data
  bytes until the address reaches a 16-byte boundary or the count ends;
  STOP and a fixed wait of $1194 iterations of DBF (about 45,000 68K
  cycles, about 6 ms) after each page.
- Read, $1EA4: up to 51 tries of START + device address, the address
  byte, START, device address | 1, then a sequential read of the count.
- Save, $1D52: a word sum over $FFF93A-$FFFD35 stored after it, then a
  write of $400 bytes from address 0. Self-test, $1D92: reads $400 bytes
  to $FFFF4000, writes and reads back a test pattern, compares, then
  writes the saved copy back.
- Findings: wiring E; device address with block bits and one address
  byte; addresses $000-$3FF used; longest write 16 bytes, page aligned;
  fixed wait of about 6 ms per page, then acknowledge polling of up to 51
  tries before the next.

Micro Machines - Military (Europe) (J-Cart), 1 MB ROM: the same driver
(setup $4CF6, write $4D48, read $4DAC), with a wait of $1964 iterations
(about 65,000 68K cycles, about 8.5 ms) after each page. Save of $400
bytes from address 0 at $4CF6.

Micro Machines - Turbo Tournament 96 (Europe) (J-Cart), 1 MB ROM: the
Military driver (setup $5336, write $5450, read $54B4, wait $1964). Save
and load of $800 bytes from address 0 ($5336, $542E). The Rev 1 release
has the same code moved by $30 (setup $5366).

The address range ($400 bytes needing address bits 9-8, $800 bytes
needing bits 10-8) and the 16-byte page size match the AT24C08A and
AT24C16A (section 4.3).

### 7.16 Pete Sampras Tennis and other games ruled out

Pete Sampras Tennis (USA, Europe) (J-Cart) and its Rev 1: no instruction
in either ROM uses $200000, $200001, $300000 or $380001 as an absolute
operand; the matches of those values are inside data tables. The ROM
accesses the J-Cart controller ports at $3FFFFE. No EEPROM access was
found.

Pete Sampras Tennis (Europe) (Rev 2) (MDSTEE13): the same result. Its
only cartridge I/O is $3FFFFE: a J-Cart check at $678 (bit 6 of a word
read must follow writes of $0000 and $FFFF) and the pad reads after it.
The `$00200001` matches in all three releases are the immediate and
displacement of `MOVE.B #$20,$1(A2)`.

Sampras Tennis 96 (Europe) (J-Cart): no instruction operand at $200000,
$200001, $300000 or $380001; its only cartridge write in the run scan is
to $3FFFFE.

Other games checked and ruled out:

- HardBall '94 (USA, Europe) and HardBall '95 (USA) declare SRAM ($F820,
  $200001-$20FFFF and $300001-$30FFFF). The run scan shows single byte
  writes spread over the range, which is SRAM use; there is no line
  toggling.
- NBA Jam (USA, Europe) (Beta) (1993-04-xx): no header declaration, none
  of the release's word writes to $200000, and no cartridge write in the
  run scan other than to the vector area.

### 7.17 John Madden Football '93 / Championship Edition / Bill Walsh College Football

1 MB ROMs; none declares EEPROM (Bill Walsh College Football declares SRAM,
$1B2-$1B3 = $F820). Each holds the NHLPA Hockey 93 line routines
(section 7.11) byte for byte: John Madden Football '93 at $1ED3E, its Rev
1 at $1F474, Championship Edition at $1ED20, Bill Walsh College Football
at $1A750. The transfer routines have the same fixed wait ($1518
iterations: '93 $1F096, Rev 1 $1F7CC, Championship Edition $1F078, Bill
Walsh $1AAA8) and the same 128-byte read from address 0 ('93 $1F1A4,
Championship Edition $1F186, Bill Walsh $1AC66). The run scan shows word
writes of $00-$C0 to $200000.

Findings: as section 7.11 (wiring D, word address only form, $00-$7F,
one-byte writes, fixed wait then read back).

### 7.18 Brian Lara Cricket / Brian Lara Cricket 96 / Shane Warne Cricket

All 1 MB ROMs with wiring E (A4 = $300000, A5 = $380001); none declares
EEPROM. The line routines are byte for byte those of Micro Machines 2
(section 7.15).

Brian Lara Cricket (Europe), and (Australia) with the same routines at
other addresses: the Micro Machines 2 driver (write $18ACE, read $18B32,
wait $1194 iterations after each 16-byte page). Save areas: $400 bytes
from address 0 ($18A28, $18A62, $18AA0), $3A8 bytes from 0 ($27CD2) and
$58 bytes from $3A8 ($27E0C, $27E4C).

- Findings: device address with block bits and one address byte;
  addresses $000-$3FF; 16-byte pages; fixed wait of about 6 ms per page,
  then acknowledge polling of up to 51 tries.

Brian Lara Cricket 96 (Europe): a different transfer layer on the same
line routines. Addresses below are for this release; Rev 1 has the block
at $D046 and Shane Warne Cricket (Australia) at $D126 ($132 later).

- Device address is always $A0, followed by two address bytes
  (`(address >> 8) & $1F`, then `address & $FF`).
- Read, $CFF4 (D0 = address, D1 = count, A0 = buffer): up to 51 tries of
  START + $A0, the two address bytes, START, $A1, sequential read.
- Write, $D068 / $D0CC: up to 51 tries of START + $A0, the two address
  bytes, then data bytes until the address reaches a 64-byte boundary
  (`ANDI.W #$3F`) or the count ends; STOP, then $D184: START + $A0
  repeated until it is acknowledged, with no limit.
- Write wrapper, $D026: for more than 16 bytes, writes $A5 over the first
  8 bytes of the area, writes the whole area, then writes the first 8
  bytes again with the real data.
- Clear, $D09A ($D128): writes zero over $1FF0 bytes from $0010 (called
  at $2D218).
- Save areas: $8C0 bytes at $420 ($B802, $B8A2); $568 bytes at $1A70
  ($2316C) and 16 bytes there ($2326A); $808 bytes at $1268 ($2CA9C,
  $2D00C) and 8 bytes there ($2CB62).
- Findings: device address with two address bytes; addresses
  $0000-$1FFF; writes of up to 64 bytes, aligned to 64-byte boundaries;
  acknowledge polling after each. A 64-byte write fits the 24C65's 64-byte
  cache (section 4.3); on a part with a 32-byte page (24C64) it would
  wrap within the page.
