// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

const (
	ScreenWidth     = 320
	MaxScreenHeight = 480

	// Plane line buffer size: a cell drawn at the last pixel of the line
	// writes up to 7 pixels past it.
	lineBufSize = ScreenWidth + 8
)

// Pixel aspect ratios of the two widths (the H40 value is derived in the
// adapter's SystemInfo)
const (
	parH40 = 32.0 / 35.0
	parH32 = parH40 * 320 / 256 // 8/7
)

// Scanline timing in system cycles (vdp_reference.md sections 1 and 16).
// A scanline is taken to start at H counter $00, the first displayed
// pixel; Sega's sources do not give the line start, so this and the pixel
// clocks behind displayEndSystemCycles need hardware validation.
const (
	// displayEndSystemCycles is the end of the display area, where H-int occurs:
	// 256 pixels of 10 system cycles in H32, 320 pixels of 8 in H40.
	displayEndSystemCycles = 2560
)

// BusReader provides word-level read access to the 68K bus for DMA transfers.
type BusReader interface {
	ReadWord(addr uint32) uint16
}

// cramChange records a CRAM write that occurred during active display.
type cramChange struct {
	pixelX int   // pixel position, the width after the display end
	addr   uint8 // CRAM byte address (always even, 0-126)
	hi     uint8 // high byte
	lo     uint8 // low byte
}

// vsramChange records a VSRAM write that occurred during active display.
type vsramChange struct {
	pixelX int   // pixel position, the width after the display end
	addr   int   // VSRAM byte address (even, 0-78)
	hi     uint8 // high byte (bits 9:8)
	lo     uint8 // low byte (bits 7:0)
}

// VDP is the Genesis Video Display Processor.
type VDP struct {
	vram  [0x10000]uint8 // 64KB VRAM
	cram  [128]uint8     // 64 color entries x 2 bytes (9-bit color)
	vsram [80]uint8      // 40 scroll entries x 2 bytes

	regs [24]uint8 // VDP registers

	// Control port state machine
	writePending bool
	code         uint8     // CD5-CD0 (6 bits)
	address      uint16    // 16-bit VRAM/CRAM/VSRAM address
	readBuffer   uint16    // Pre-fetch buffer for data reads
	lastWrites   [4]uint16 // Last data words written, oldest first

	// Write FIFO: the time in system cycles at which each entry is free
	fifo     [fifoSize]uint64
	fifoNext int // Oldest entry, used by the next write

	// Status
	vIntPending          bool   // V-int request latch, cleared when the 68K acknowledges it
	hIntPending          bool   // H-int request latch, cleared when the 68K acknowledges it
	vipStatus            bool   // Status bit 7: set at VBlank start (EndDisplay), cleared by a status read
	spriteOverflow       bool   // Bit 6: too many sprites on a scanline
	spriteCollision      bool   // Bit 5: two sprite pixels overlap
	spriteDotLimit       bool   // The last line drawn used all of its sprite pixels (not saved)
	vBlank               bool   // Bit 3: in VBlank
	dmaEndCycle          uint64 // time in system cycles at which the current DMA completes (0 = idle)
	dma68KEnd            uint64 // time in system cycles at which the last 68K memory to VDP DMA completes
	dmaStallSystemCycles int    // System cycles the 68K is stalled by a 68K->VDP DMA (0 = none)

	// Counters
	vCounter     uint16 // V counter from the display end of the current line on
	vCounterPrev uint16 // V counter before it, from the previous line (not saved)
	currentLine  int    // Linear scanline index within the frame (set by StartScanline)
	hvLatched    bool   // HV counter latch active
	hvLatchValue uint16 // Latched HV counter value

	// Interrupt tracking
	hIntCounter    int  // Lines to the next H-int, reloaded from reg 10
	dmaFillPending bool // Waiting for data port write to trigger fill

	// Interlace
	oddField bool // Toggles each frame for interlace modes

	// Video standard
	isPAL bool

	// Bus reference for DMA 68K transfers
	bus BusReader

	// Framebuffer
	framebuffer []byte // RGBA rows of frameWidth pixels

	// Size of the current frame, taken from the registers at line 0
	frameWidth  int  // 256 or 320
	frameHeight int  // 224 or 240, one field in interlace 2
	frameDouble bool // Interlace 2: two rows per line
	frameMixed  bool // A displayed line was in another mode

	// Output colors by composited pixel (CRAM index and level), derived from
	// CRAM. The size covers every pixel value.
	colors [256]uint32

	// Line buffers, reused each scanline
	lineBufA   [lineBufSize]uint8 // Plane A and window
	lineBufB   [lineBufSize]uint8 // Plane B
	lineBufSpr [ScreenWidth]uint8 // Sprites, 0 where transparent
	lineBufOut [ScreenWidth]uint8 // Composited pixels: CRAM index and level

	// Mid-scanline CRAM change tracking
	cramSnapshot        [128]uint8   // CRAM state at start of scanline (before M68K)
	cramChanges         []cramChange // CRAM writes during this scanline
	scanlineStartCycle  uint64       // time in system cycles of the start of the current scanline
	scanlineTotalCycles int          // System cycles in the current scanline

	// Mid-scanline VSRAM change tracking
	vsramSnapshot [80]uint8     // VSRAM state at start of scanline (before M68K)
	vsramChanges  []vsramChange // VSRAM writes during this scanline
}

// NewVDP creates a new VDP.
func NewVDP(isPAL bool) *VDP {
	v := &VDP{
		isPAL:       isPAL,
		framebuffer: make([]byte, ScreenWidth*MaxScreenHeight*4),
		frameWidth:  ScreenWidth,
		frameHeight: 224,
	}
	v.updateColors()
	return v
}

// SetBus sets the bus reader for DMA transfers.
// Called after GenesisBus is created due to circular construction dependency.
func (v *VDP) SetBus(bus BusReader) {
	v.bus = bus
}

// DMAStallSystemCycles returns and clears the system cycles the 68K is stalled by
// a 68K->VDP DMA. Called by the emulator loop after each 68K step.
func (v *VDP) DMAStallSystemCycles() int {
	n := v.dmaStallSystemCycles
	v.dmaStallSystemCycles = 0
	return n
}

// DMA68KEnd returns the time in system cycles at which the last 68K memory to VDP DMA
// completes. While it runs the 68K memory bus is not available to the Z80.
func (v *VDP) DMA68KEnd() uint64 {
	return v.dma68KEnd
}

// RaiseVInt latches the V-int request when IE0 is set at the V-int point.
// A V-blank that passes with IE0 clear leaves no request, so setting IE0
// later does not raise one (vdp_reference.md, "V-int enable and pending
// interaction").
func (v *VDP) RaiseVInt() {
	if v.vIntEnabled() {
		v.vIntPending = true
	}
}

// EndDisplay runs the events at the end of the display area of the current
// line: V-blank starts on the first line after the picture, together with the
// V counter advance to that line, and the H-int counter steps.
func (v *VDP) EndDisplay() {
	v.startVBlank()
	v.StepHIntCounter()
}

// startVBlank starts V-blank when the current line is the one it starts on and
// it has not started yet. A status read placed after the display end can come
// before EndDisplay, in an instruction that runs past that point.
func (v *VDP) startVBlank() {
	if v.currentLine != v.frameHeight || v.vBlank {
		return
	}
	v.vBlank = true
	v.vipStatus = true
	v.oddField = !v.oddField
}

// undisplayedLine reports whether the current line is below the picture. It
// includes the part of the first such line before V-blank starts.
func (v *VDP) undisplayedLine() bool {
	return v.vBlank || v.currentLine >= v.frameHeight
}

// StepHIntCounter runs the H-int counter at the display end of the current
// line. The counter runs on the displayed lines and on the first V-blank
// line; when it expires it reloads from register $0A and latches the H-int
// request. The request is latched whatever IE1 is; the 68K sees it while IE1
// is set.
//
// On hardware the acknowledge of the H-int on the first V-blank line can also
// cancel the V-int that follows (vdp_reference.md section 16). That is not
// emulated: each acknowledge clears only its own request.
func (v *VDP) StepHIntCounter() {
	if v.currentLine > v.frameHeight {
		return
	}
	v.hIntCounter--
	if v.hIntCounter < 0 {
		v.hIntCounter = int(v.regs[10])
		v.hIntPending = true
	}
}

// IPL returns the interrupt level the VDP drives on the 68K: a latched
// request counts while its enable bit is set (vdp_reference.md register
// $01, "V-int enable and pending interaction"). V-int (6) has priority
// over H-int (4).
func (v *VDP) IPL() uint8 {
	if v.vIntPending && v.vIntEnabled() {
		return 6
	}
	if v.hIntPending && v.hIntEnabled() {
		return 4
	}
	return 0
}

// AcknowledgeInterrupt clears the request latch of the level the 68K
// took, at its interrupt acknowledge cycle.
func (v *VDP) AcknowledgeInterrupt(level uint8) {
	switch level {
	case 6:
		v.vIntPending = false
	case 4:
		v.hIntPending = false
	}
}

// --- Register helpers ---

func (v *VDP) displayEnabled() bool {
	return v.regs[1]&0x40 != 0
}

func (v *VDP) vIntEnabled() bool {
	return v.regs[1]&0x20 != 0
}

func (v *VDP) dmaEnabled() bool {
	return v.regs[1]&0x10 != 0
}

func (v *VDP) v30Mode() bool {
	return v.regs[1]&0x08 != 0
}

func (v *VDP) hIntEnabled() bool {
	return v.regs[0]&0x10 != 0
}

func (v *VDP) h40Mode() bool {
	return v.regs[12]&0x01 != 0
}

func (v *VDP) autoIncrement() uint16 {
	return uint16(v.regs[15])
}

// ActiveHeight returns the current active display height based on V30 mode.
func (v *VDP) ActiveHeight() int {
	if v.v30Mode() {
		return 240
	}
	return 224
}

func (v *VDP) leftColumnBlank() bool {
	return v.regs[0]&0x20 != 0
}

func (v *VDP) activeWidth() int {
	if v.h40Mode() {
		return 320
	}
	return 256
}

// BeginScanline snapshots CRAM/VSRAM and resets change tracking for
// mid-scanline writes. Called at the start of each scanline with the line's
// start time and width in system cycles.
func (v *VDP) BeginScanline(startCycle uint64, totalCycles int) {
	v.cramSnapshot = v.cram
	v.cramChanges = v.cramChanges[:0]
	v.vsramSnapshot = v.vsram
	v.vsramChanges = v.vsramChanges[:0]
	v.scanlineStartCycle = startCycle
	v.scanlineTotalCycles = totalCycles
}

// linePosition returns the position in the line, in system cycles, of a read
// at time cycle. A CPU can finish its instruction past the end of the line,
// and its reads there are at the start of the next line.
func (v *VDP) linePosition(cycle uint64) int {
	if v.scanlineTotalCycles == 0 || cycle < v.scanlineStartCycle {
		return 0
	}
	return int((cycle - v.scanlineStartCycle) % uint64(v.scanlineTotalCycles))
}

// cycleToPixel returns the pixel of the current line displayed at time cycle.
// From the display end on it is the width, so a write there changes no pixel
// of the line.
func (v *VDP) cycleToPixel(cycle uint64) int {
	if cycle <= v.scanlineStartCycle {
		return 0
	}
	width := v.activeWidth()
	relative := cycle - v.scanlineStartCycle
	if relative >= displayEndSystemCycles {
		return width
	}
	return int(relative) * width / displayEndSystemCycles
}

// isHBlankAtCycle reports whether time cycle is in H-blank, from the display
// end to the line end.
func (v *VDP) isHBlankAtCycle(cycle uint64) bool {
	return v.linePosition(cycle) >= displayEndSystemCycles
}

func (v *VDP) hvCounterLatchEnabled() bool {
	return v.regs[0]&0x02 != 0
}

func (v *VDP) shadowHighlightMode() bool {
	return v.regs[12]&0x08 != 0
}

// interlaceMode returns the interlace mode from reg 12 bits 2:1.
// 0 = no interlace, 1 = interlace normal, 2 = invalid, 3 = interlace double-res.
func (v *VDP) interlaceMode() int {
	return int((v.regs[12] >> 1) & 0x03)
}

// interlaceDoubleRes returns true if interlace mode 2 (double resolution) is active.
func (v *VDP) interlaceDoubleRes() bool {
	return v.interlaceMode() == 3
}

// tileSize returns the tile size in bytes (32 for normal, 64 for interlace double-res).
func (v *VDP) tileSize() uint16 {
	if v.interlaceDoubleRes() {
		return 64
	}
	return 32
}

// tileRows returns the number of pixel rows per tile (8 for normal, 16 for interlace double-res).
func (v *VDP) tileRows() int {
	if v.interlaceDoubleRes() {
		return 16
	}
	return 8
}

// RenderHeight returns the height of the current frame in rows, doubled in
// interlace mode 2.
func (v *VDP) RenderHeight() int {
	if v.frameDouble {
		return v.frameHeight * 2
	}
	return v.frameHeight
}

// PixelAspectRatio returns the pixel aspect ratio of the current frame. The
// displayed area has the same shape in every mode: 256 and 320 pixels span the
// same time, and interlace 2 puts two rows in the height of one.
func (v *VDP) PixelAspectRatio() float64 {
	par := parH40
	if v.frameWidth != ScreenWidth {
		par = parH32
	}
	if v.frameDouble {
		par *= 2
	}
	return par
}

// --- Control port ---

// WriteControl writes to the VDP control port.
func (v *VDP) WriteControl(cycle uint64, val uint16) {
	// Register writes (bits 15:14 = 10) are ALWAYS detected, even when
	// writePending is true. Per Genesis hardware, a register write cancels
	// any pending two-word command.
	if val&0xC000 == 0x8000 {
		reg := (val >> 8) & 0x1F
		data := uint8(val & 0xFF)
		v.writeRegister(uint8(reg), data)
		v.code = (v.code & 0x3C) | (uint8(val>>14) & 0x03)
		v.writePending = false
		return
	}

	if !v.writePending {
		// First word of two-word command
		v.writePending = true
		v.code = (v.code & 0x3C) | (uint8(val>>14) & 0x03)
		v.address = (v.address & 0xC000) | (val & 0x3FFF)
		return
	}

	// Second word of two-word command
	v.writePending = false
	v.code = (v.code & 0x03) | (uint8(val>>2) & 0x3C)
	v.address = (v.address & 0x3FFF) | ((val & 0x03) << 14)

	// Check for DMA trigger: CD5=1 and DMA enabled
	if v.code&0x20 != 0 && v.dmaEnabled() {
		v.executeDMA(cycle)
		return
	}

	// If this sets up a read command, pre-fetch
	if v.code&0x01 == 0 {
		v.prefetch()
	}
}

// ReadControl returns the VDP status register at time cycle, in system
// cycles. The VDP does not drive bits 15-10: they are 0 here, and the bus
// fills them in for the CPU that reads.
// Reading the status register clears writePending, VIP and the sprite flags.
func (v *VDP) ReadControl(cycle uint64) uint16 {
	if cycle >= v.scanlineStartCycle+displayEndSystemCycles {
		v.startVBlank()
	}

	var status uint16

	// Bit 9: FIFO empty
	if v.fifoLast() <= cycle {
		status |= 1 << 9
	}

	// Bit 8: FIFO full
	if v.fifo[v.fifoNext] > cycle {
		status |= 1 << 8
	}

	// Bit 7: V-int occurred
	if v.vipStatus {
		status |= 1 << 7
	}

	// Bit 6: Sprite overflow (too many sprites on a scanline)
	if v.spriteOverflow {
		status |= 1 << 6
	}

	// Bit 5: Sprite collision (two non-transparent sprite pixels overlap)
	if v.spriteCollision {
		status |= 1 << 5
	}

	// Bit 4: Odd frame (interlace modes only)
	if v.oddField && v.interlaceMode() != 0 {
		status |= 1 << 4
	}

	// Bit 3: VBlank
	if v.vBlank {
		status |= 1 << 3
	}

	// Bit 2: HBlank
	if v.isHBlankAtCycle(cycle) {
		status |= 1 << 2
	}

	// Bit 1: DMA busy (active until dmaEndCycle, and from a fill command to
	// the data write that starts the fill)
	if cycle < v.dmaEndCycle || v.dmaFillPending {
		status |= 1 << 1
	}

	// Bit 0: PAL flag
	if v.isPAL {
		status |= 1
	}

	// Reading status clears writePending, VIP and the sprite flags. The V-int
	// request toward the 68K stays.
	v.writePending = false
	v.vipStatus = false
	v.spriteOverflow = false
	v.spriteCollision = false

	return status
}

// writeRegister writes a value to a VDP register with bounds checking.
func (v *VDP) writeRegister(reg uint8, data uint8) {
	if reg >= 24 {
		return
	}
	// Registers 11-23 cannot be written unless reg 1 bit 2 (Mega Drive
	// mode) is set.
	if reg >= 11 && v.regs[1]&0x04 == 0 {
		return
	}
	oldVal := v.regs[reg]

	// When reg 0 bit 1 transitions from set to clear, release HV latch
	if reg == 0 && oldVal&0x02 != 0 && data&0x02 == 0 {
		v.hvLatched = false
	}
	v.regs[reg] = data
}

// --- Data port ---

// writeCRAM writes a word to the CRAM entry at the current address at time
// cycle, updates its output colors, and logs the write for the line renderer.
func (v *VDP) writeCRAM(val uint16, cycle uint64) {
	addr := uint8(v.address & 0x7E) // 128 bytes, word aligned
	hi := uint8(val>>8) & 0x0E
	lo := uint8(val) & 0xEE
	v.cram[addr] = hi
	v.cram[addr+1] = lo
	v.updateColor(addr>>1, hi, lo)
	v.cramChanges = append(v.cramChanges, cramChange{
		pixelX: v.cycleToPixel(cycle),
		addr:   addr,
		hi:     hi,
		lo:     lo,
	})
}

// WriteData writes to the VDP data port. The caller holds the CPU for
// fifoWait first.
func (v *VDP) WriteData(cycle uint64, val uint16) {
	v.writePending = false
	v.recordWrite(val)
	v.fifoPush(cycle)

	// If a DMA fill is pending, the initial write goes through normal
	// routing below, then the fill loop runs afterward.
	startFill := v.dmaFillPending

	target := v.code & 0x0F
	switch {
	case target == 0x01: // VRAM write
		addr := v.address & 0xFFFF
		if addr&1 == 0 {
			// Even address: normal write
			v.vram[addr] = uint8(val >> 8)
			v.vram[(addr+1)&0xFFFF] = uint8(val)
		} else {
			// Odd address: byte-swap, write to word-aligned address
			wordAddr := addr & 0xFFFE
			v.vram[wordAddr] = uint8(val)
			v.vram[(wordAddr+1)&0xFFFF] = uint8(val >> 8)
		}
	case target == 0x03: // CRAM write
		v.writeCRAM(val, cycle)
	case target == 0x05: // VSRAM write
		addr := v.address & 0x7F // 80 bytes
		if addr < 80 {
			hi := uint8(val>>8) & 0x07
			lo := uint8(val)
			v.vsram[addr&0x7E] = hi
			if (addr&0x7E)+1 < 80 {
				v.vsram[(addr&0x7E)+1] = lo
			}
			v.vsramChanges = append(v.vsramChanges, vsramChange{
				pixelX: v.cycleToPixel(cycle),
				addr:   int(addr & 0x7E),
				hi:     hi,
				lo:     lo,
			})
		}
	default:
	}

	v.address += v.autoIncrement()

	if startFill {
		v.executeDMAFill(cycle, val)
	}
}

// ReadData reads from the VDP data port.
// Returns the pre-fetched value, then fetches the next value.
func (v *VDP) ReadData() uint16 {
	v.writePending = false

	result := v.readBuffer
	v.prefetch()
	return result
}

// recordWrite keeps a data word written by the 68K or by DMA for unusedBits.
func (v *VDP) recordWrite(val uint16) {
	v.lastWrites = [4]uint16{v.lastWrites[1], v.lastWrites[2], v.lastWrites[3], val}
}

// unusedBits returns the bits read where the target only has the bits in used.
// They come from the oldest of the last four data words written
// (vdp_reference.md section 3).
func (v *VDP) unusedBits(used uint16) uint16 {
	return v.lastWrites[0] &^ used
}

// prefetch reads the next value into readBuffer based on current code and address.
func (v *VDP) prefetch() {
	target := v.code & 0x0F
	switch {
	case target == 0x00: // VRAM read
		// Address bit 0 is ignored and the bytes are not swapped.
		addr := v.address &^ 1
		v.readBuffer = uint16(v.vram[addr])<<8 | uint16(v.vram[addr+1])
	case target == 0x04: // VSRAM read
		addr := v.address & 0x7F
		if addr < 80 {
			v.readBuffer = uint16(v.vsram[addr&0x7E])<<8 | uint16(v.vsram[(addr&0x7E)+1]) | v.unusedBits(0x07FF)
		} else {
			v.readBuffer = 0
		}
	case target == 0x08: // CRAM read
		addr := v.address & 0x7F
		v.readBuffer = uint16(v.cram[addr&0x7E])<<8 | uint16(v.cram[(addr&0x7E)+1]) | v.unusedBits(0x0EEE)
	case target == 0x0C: // VRAM 8-bit read
		addr := v.address & 0xFFFF
		v.readBuffer = uint16(v.vram[addr^1]) | v.unusedBits(0x00FF)
	default:
		v.readBuffer = 0
	}

	v.address += v.autoIncrement()
}

// --- HV Counter ---

// formatHVCounter formats the V and H counter values into the 16-bit HV counter
// readout, applying interlace mode bit rearrangement.
//
// Non-interlace:    V[7:0] | H[7:0]
// Interlace normal: V[7:1]:V[8] | H[7:0]  (9-bit V = vc | oddField<<8)
// Interlace double: V[7:1]:V[8] | H[7:0]  (9-bit V = vc*2 + oddField)
func (v *VDP) formatHVCounter(vc uint16, h uint8) uint16 {
	vc &= 0xFF
	switch v.interlaceMode() {
	case 1:
		if v.oddField {
			vc |= 0x100
		}
		vc = (vc & 0xFE) | (vc >> 8)
	case 3:
		vc *= 2
		if v.oddField {
			vc |= 1
		}
		vc = (vc & 0xFE) | (vc >> 8)
	}
	return vc<<8 | uint16(h)
}

// hvCounterAtCycle returns the live HV counter at time cycle. The V counter
// advances at the display end, where the H-int occurs, so before it in a
// line it still has the previous line's value (vdp_reference.md section 15).
func (v *VDP) hvCounterAtCycle(cycle uint64) uint16 {
	vc := v.vCounterPrev
	if cycle >= v.scanlineStartCycle+displayEndSystemCycles {
		vc = v.vCounter
	}
	return v.formatHVCounter(vc, v.hCounterFromCycle(cycle))
}

// ReadHVCounterAtCycle returns the HV counter at time cycle, or the latched
// value while the counter is latched.
func (v *VDP) ReadHVCounterAtCycle(cycle uint64) uint16 {
	if v.hvLatched {
		return v.hvLatchValue
	}
	return v.hvCounterAtCycle(cycle)
}

// hCounterFromCycle returns the H counter at time cycle. It counts once per 2
// pixels from the line start and skips part of its range in H-blank:
//
//	H32: $00-$93, $E9-$FF, 20 system cycles per count
//	H40: $00-$B6, $E4-$FF, 16 system cycles per count
//
// The line length comes from the frame rate and is a few system cycles short
// of the hardware's 3420, and the H40 counts here are all the same length. The
// counter follows the line: the line end cuts off the last counts in H32, and
// $FF is held up to the line end in H40.
func (v *VDP) hCounterFromCycle(cycle uint64) uint8 {
	cyclesPerCount, jumpFrom, jumpTo := 20, 0x93, 0xE9
	if v.h40Mode() {
		cyclesPerCount, jumpFrom, jumpTo = 16, 0xB6, 0xE4
	}
	count := v.linePosition(cycle) / cyclesPerCount
	if count > jumpFrom {
		count += jumpTo - (jumpFrom + 1)
	}
	return uint8(min(count, 0xFF))
}

// LatchHVCounter captures the HV counter at time cycle (system cycles) if latch
// mode is enabled.
func (v *VDP) LatchHVCounter(cycle uint64) {
	if v.hvCounterLatchEnabled() {
		v.hvLatchValue = v.hvCounterAtCycle(cycle)
		v.hvLatched = true
	}
}

// vCounterValue maps a scanline number to the V counter value.
func (v *VDP) vCounterValue(line int) uint16 {
	if v.isPAL {
		if line <= 255 {
			return uint16(line)
		}
		if v.v30Mode() {
			// PAL V30 (240-line): lines 256-266 wrap, then jump to 0xD2 at line 267
			if line < 267 {
				return uint16(line & 0xFF)
			}
			return uint16(0xD2 + (line - 267))
		}
		// PAL V28 (224-line): lines 256-258 wrap, then jump to 0xCA at line 259
		if line < 259 {
			return uint16(line & 0xFF)
		}
		return uint16(0xCA + (line - 259))
	}

	// NTSC 224-line mode
	if line <= 234 {
		return uint16(line)
	}
	// Lines 235-261: V counter jumps to 0xE5-0xFF
	return uint16(0xE5 + (line - 235))
}

// --- Scanline hooks ---

// StartScanline updates VDP state for the start of a scanline. vInt
// reports that the V-int point is on this line (RaiseVInt checks IE0 when
// it is reached).
func (v *VDP) StartScanline(line int) (vInt bool) {
	v.currentLine = line
	v.vCounterPrev, v.vCounter = v.vCounter, v.vCounterValue(line)

	if line == 0 {
		// The height is fixed for the frame with the rest of its size, so
		// every frame enters V-blank once.
		v.startFrame()

		// Start of active display. A V-int request not taken during
		// V-blank is dropped (vdp_reference.md, "V-int enable and pending
		// interaction").
		v.vBlank = false
		v.vIntPending = false
	}

	if line == v.frameHeight {
		// The line V-blank starts on, at its display end (EndDisplay)
		v.finishFrame()
		vInt = true
	}

	// The H-int counter is held at register $0A in V-blank after the first
	// line, and loaded for the new frame at line 0. StepHIntCounter runs it.
	if line == 0 || line > v.frameHeight {
		v.hIntCounter = int(v.regs[10])
	}

	return vInt
}

// GetFramebuffer returns the raw RGBA pixel data.
func (v *VDP) GetFramebuffer() []byte {
	return v.framebuffer
}

// GetStride returns the stride (bytes per row) of the current frame, 4 bytes
// per pixel.
func (v *VDP) GetStride() int {
	return v.frameWidth * 4
}
