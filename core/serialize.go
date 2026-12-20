// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"math"

	"github.com/user-none/go-chip-m68k"
	"github.com/user-none/go-chip-sn76489"
	"github.com/user-none/go-chip-z80"
)

// Save state container. Two-level tagged, length-prefixed, all values
// big-endian:
//
//	header: magic[8] | version u32 | gameIDLen u8 | gameID | dataCRC u32 | body
//	chunk:  tag[16, zero-filled ASCII] | length u32 | payload[length]
//	field:  nameLen u8 | name | size u32 | data[size]
//
// A chunk payload is a sequence of field records; field names are scoped
// by their chunk. Signed integers are two's complement at the stated
// width; Go int fields are written as i64. dataCRC is the CRC32 (IEEE)
// of the body. The body is not compressed.
//
// State that emmd owns is stored as named fields. Components from
// external modules (the M68K, Z80 and PSG) are stored as one opaque
// "blob" field each, holding whatever that module's Serialize returns.
// The container does not interpret a blob or fix its length, so a module
// can change its own format without changing this one.
const (
	stateMagic = "EMMDSTAT"

	// stateVersion is written into every state header. Deserialize
	// rejects a file whose version is greater (written by a newer emmd).
	// Raised when fields are added; older files lack the new fields,
	// which read as zero values on load.
	stateVersion = uint32(3)

	// stateMinVersion is the oldest version Deserialize accepts. Raised
	// only when a format change drops compatibility with older files.
	stateMinVersion = uint32(3)

	// stateLegacyMagic starts the fixed-offset format used before
	// version 3, which is no longer supported.
	stateLegacyMagic = "eMMDSState"

	stateTagLen = 16

	// stateMaxFields bounds the field records in one chunk. The largest
	// chunk has well under 100; the bound keeps the duplicate check cheap
	// for a crafted file.
	stateMaxFields = 256

	// stateSRAMAllowance is the save memory size included in
	// SerializeSize. Most SRAM carts have 8-32 KB and serial EEPROMs at
	// most 8 KB; larger SRAM makes the state larger than the estimate.
	stateSRAMAllowance = 64 * 1024
)

// Chunk tags. Must be 1-15 ASCII characters (the 16-byte tag field is
// zero-filled past the name).
const (
	tagM68K   = "M68K"
	tagZ80    = "Z80"
	tagPSG    = "PSG"
	tagWRAM   = "WRAM"
	tagZ80RAM = "Z80_RAM"
	tagSRAM   = "SRAM"
	tagEEPROM = "EEPROM"
	tagBus    = "BUS"
	tagVDP    = "VDP"
	tagYM2612 = "YM2612"
	tagIO     = "IO"
	tagEmu    = "EMU"
)

// errNoGameID is returned when the loaded cartridge has no serial to
// identify its save states.
var errNoGameID = errors.New("savestate: the cartridge has no serial; save states are not supported for it")

// SerializeSize returns the per-state size figure front ends use to
// budget rewind buffers. It is an estimate: the real size depends on the
// cartridge's SRAM size. It covers the fixed state plus
// stateSRAMAllowance bytes of SRAM.
func SerializeSize() int {
	fixed := mainRAMSize + z80RAMSize +
		len(VDP{}.vram) + len(VDP{}.cram) + len(VDP{}.vsram) + len(VDP{}.regs) +
		m68k.SerializeSize + z80.SerializeSize + sn76489.SerializeSize
	// Headers, field records and the small component fields.
	const overhead = 8 * 1024
	return fixed + overhead + stateSRAMAllowance
}

// b2u8 serializes a bool as 1 (true) or 0 (false).
func b2u8(b bool) byte {
	if b {
		return 1
	}
	return 0
}

// fieldWriter accumulates tagged field records for one chunk payload.
type fieldWriter struct {
	b []byte
}

// hdr writes a field header (name length, name, data size). Field names
// are compile-time constants, each under 256 bytes.
func (w *fieldWriter) hdr(name string, size int) {
	w.b = append(w.b, uint8(len(name)))
	w.b = append(w.b, name...)
	w.b = binary.BigEndian.AppendUint32(w.b, uint32(size))
}

func (w *fieldWriter) raw(name string, data []byte) {
	w.hdr(name, len(data))
	w.b = append(w.b, data...)
}

func (w *fieldWriter) u8(name string, v uint8) {
	w.hdr(name, 1)
	w.b = append(w.b, v)
}

func (w *fieldWriter) flag(name string, v bool) {
	w.u8(name, b2u8(v))
}

func (w *fieldWriter) u16(name string, v uint16) {
	w.hdr(name, 2)
	w.b = binary.BigEndian.AppendUint16(w.b, v)
}

func (w *fieldWriter) u64(name string, v uint64) {
	w.hdr(name, 8)
	w.b = binary.BigEndian.AppendUint64(w.b, v)
}

func (w *fieldWriter) i64(name string, v int64) { w.u64(name, uint64(v)) }

func (w *fieldWriter) f64(name string, v float64) { w.u64(name, math.Float64bits(v)) }

func (w *fieldWriter) u16s(name string, vs []uint16) {
	w.hdr(name, len(vs)*2)
	for _, v := range vs {
		w.b = binary.BigEndian.AppendUint16(w.b, v)
	}
}

func (w *fieldWriter) u32s(name string, vs []uint32) {
	w.hdr(name, len(vs)*4)
	for _, v := range vs {
		w.b = binary.BigEndian.AppendUint32(w.b, v)
	}
}

func (w *fieldWriter) i16s(name string, vs []int16) {
	w.hdr(name, len(vs)*2)
	for _, v := range vs {
		w.b = binary.BigEndian.AppendUint16(w.b, uint16(v))
	}
}

func (w *fieldWriter) flags(name string, vs []bool) {
	w.hdr(name, len(vs))
	for _, v := range vs {
		w.b = append(w.b, b2u8(v))
	}
}

// chunkAssembler frames chunks into one shared buffer: a 16-byte
// zero-filled ASCII tag, a length placeholder backfilled after the
// builder runs, then the builder's field records.
type chunkAssembler struct {
	b   []byte
	err error
}

func (a *chunkAssembler) chunk(tag string, build func(*fieldWriter) error) {
	if a.err != nil {
		return
	}
	var t [stateTagLen]byte
	copy(t[:], tag)
	a.b = append(a.b, t[:]...)
	lenOff := len(a.b)
	a.b = append(a.b, 0, 0, 0, 0)
	w := fieldWriter{b: a.b}
	if err := build(&w); err != nil {
		a.err = fmt.Errorf("savestate: chunk %s: %w", tag, err)
	}
	a.b = w.b
	binary.BigEndian.PutUint32(a.b[lenOff:], uint32(len(a.b)-lenOff-4))
}

// stateField is one parsed field record.
type stateField struct {
	name string
	data []byte
}

// fieldReader reads tagged field records out of one parsed chunk. A size
// mismatch, an invalid value, or a leftover unread field is an error; a
// missing field is not - it reads as the zero value, so a file from an
// older version that predates the field loads cleanly. The first error
// wins; all getters return zero values after it so decoders can read
// straight through.
type fieldReader struct {
	chunk  string
	fields []stateField
	read   []bool
	err    error
}

func newFieldReader(chunk string, fields []stateField) *fieldReader {
	return &fieldReader{chunk: chunk, fields: fields, read: make([]bool, len(fields))}
}

func (r *fieldReader) fail(format string, args ...any) {
	if r.err == nil {
		r.err = fmt.Errorf("savestate: chunk %s: "+format, append([]any{r.chunk}, args...)...)
	}
}

// blob returns an external module's state field without a size check:
// the module checks its own blob. A missing field returns nil.
func (r *fieldReader) blob(name string) []byte {
	return r.take(name, -1)
}

// take returns a field's data, requiring exactly want bytes (want < 0
// accepts any size). A missing field returns nil.
func (r *fieldReader) take(name string, want int) []byte {
	if r.err != nil {
		return nil
	}
	for i := range r.fields {
		if r.fields[i].name != name {
			continue
		}
		r.read[i] = true
		d := r.fields[i].data
		if want >= 0 && len(d) != want {
			r.fail("field %s is %d bytes, want %d", name, len(d), want)
			return nil
		}
		return d
	}
	return nil
}

func (r *fieldReader) u8(name string) uint8 {
	if d := r.take(name, 1); d != nil {
		return d[0]
	}
	return 0
}

// u8max reads a u8 and fails when it is greater than max.
func (r *fieldReader) u8max(name string, max uint8) uint8 {
	v := r.u8(name)
	if v > max {
		r.fail("field %s is %d, max %d", name, v, max)
		return 0
	}
	return v
}

func (r *fieldReader) flag(name string) bool {
	return r.u8max(name, 1) != 0
}

func (r *fieldReader) u16(name string) uint16 {
	if d := r.take(name, 2); d != nil {
		return binary.BigEndian.Uint16(d)
	}
	return 0
}

// u16max reads a u16 and fails when it is greater than max.
func (r *fieldReader) u16max(name string, max uint16) uint16 {
	v := r.u16(name)
	if v > max {
		r.fail("field %s is %d, max %d", name, v, max)
		return 0
	}
	return v
}

func (r *fieldReader) u64(name string) uint64 {
	if d := r.take(name, 8); d != nil {
		return binary.BigEndian.Uint64(d)
	}
	return 0
}

// i64range reads an i64 and fails unless min <= v <= max. The result is
// returned as an int.
func (r *fieldReader) i64range(name string, min, max int64) int {
	v := int64(r.u64(name))
	if v < min || v > max {
		r.fail("field %s is %d, want %d to %d", name, v, min, max)
		return 0
	}
	return int(v)
}

// f64 reads a float64 and fails when it is not finite.
func (r *fieldReader) f64(name string) float64 {
	v := math.Float64frombits(r.u64(name))
	if math.IsNaN(v) || math.IsInf(v, 0) {
		r.fail("field %s is not a finite number", name)
		return 0
	}
	return v
}

// u8s reads n bytes, each at most max, into a new slice.
func (r *fieldReader) u8s(name string, n int, max uint8) []uint8 {
	out := make([]uint8, n)
	d := r.take(name, n)
	for i := range d {
		if d[i] > max {
			r.fail("field %s[%d] is %d, max %d", name, i, d[i], max)
			return out
		}
		out[i] = d[i]
	}
	return out
}

func (r *fieldReader) flagsN(name string, n int) []bool {
	out := make([]bool, n)
	for i, v := range r.u8s(name, n, 1) {
		out[i] = v != 0
	}
	return out
}

// u16s reads n u16 values, each at most max.
func (r *fieldReader) u16s(name string, n int, max uint16) []uint16 {
	out := make([]uint16, n)
	d := r.take(name, n*2)
	for i := 0; i < len(d)/2; i++ {
		v := binary.BigEndian.Uint16(d[i*2:])
		if v > max {
			r.fail("field %s[%d] is %d, max %d", name, i, v, max)
			return out
		}
		out[i] = v
	}
	return out
}

// u32s reads n u32 values, each at most max.
func (r *fieldReader) u32s(name string, n int, max uint32) []uint32 {
	out := make([]uint32, n)
	d := r.take(name, n*4)
	for i := 0; i < len(d)/4; i++ {
		v := binary.BigEndian.Uint32(d[i*4:])
		if v > max {
			r.fail("field %s[%d] is %d, max %d", name, i, v, max)
			return out
		}
		out[i] = v
	}
	return out
}

func (r *fieldReader) i16s(name string, n int) []int16 {
	out := make([]int16, n)
	d := r.take(name, n*2)
	for i := 0; i < len(d)/2; i++ {
		out[i] = int16(binary.BigEndian.Uint16(d[i*2:]))
	}
	return out
}

// finish reports the first decode error, or an error for any field the
// decoder did not read (written by a newer emmd or corrupt).
func (r *fieldReader) finish() error {
	if r.err != nil {
		return r.err
	}
	for i, ok := range r.read {
		if !ok {
			return fmt.Errorf("savestate: chunk %s: unknown field %s", r.chunk, r.fields[i].name)
		}
	}
	return nil
}

// copyOrZero copies src into dst, or zeroes dst when src is nil (the
// field was missing).
func copyOrZero(dst, src []byte) {
	if src == nil {
		clear(dst)
		return
	}
	copy(dst, src)
}

// parseStateChunks splits a body into chunks and their field records.
// Every length is checked against the remaining data, and duplicate
// chunks or fields are rejected.
func parseStateChunks(body []byte) (map[string][]stateField, error) {
	chunks := make(map[string][]stateField)
	pos := 0
	for pos < len(body) {
		if len(body)-pos < stateTagLen+4 {
			return nil, errors.New("savestate: truncated chunk header")
		}
		tag, err := parseTag(body[pos : pos+stateTagLen])
		if err != nil {
			return nil, err
		}
		pos += stateTagLen
		n := int(binary.BigEndian.Uint32(body[pos:]))
		pos += 4
		if n > len(body)-pos {
			return nil, fmt.Errorf("savestate: chunk %s length %d exceeds the file", tag, n)
		}
		if _, dup := chunks[tag]; dup {
			return nil, fmt.Errorf("savestate: duplicate chunk %s", tag)
		}
		fields, err := parseStateFields(tag, body[pos:pos+n])
		if err != nil {
			return nil, err
		}
		chunks[tag] = fields
		pos += n
	}
	return chunks, nil
}

// parseTag decodes a 16-byte zero-filled ASCII tag.
func parseTag(b []byte) (string, error) {
	end := 0
	for end < len(b) && b[end] != 0 {
		c := b[end]
		if c < 0x21 || c > 0x7E {
			return "", errors.New("savestate: invalid chunk tag")
		}
		end++
	}
	if end == 0 || end == len(b) {
		return "", errors.New("savestate: invalid chunk tag")
	}
	for _, c := range b[end:] {
		if c != 0 {
			return "", errors.New("savestate: invalid chunk tag")
		}
	}
	return string(b[:end]), nil
}

// parseStateFields splits one chunk payload into field records.
func parseStateFields(tag string, p []byte) ([]stateField, error) {
	var fields []stateField
	pos := 0
	for pos < len(p) {
		nameLen := int(p[pos])
		pos++
		if nameLen == 0 || nameLen+4 > len(p)-pos {
			return nil, fmt.Errorf("savestate: chunk %s: truncated field header", tag)
		}
		name := string(p[pos : pos+nameLen])
		pos += nameLen
		size := int(binary.BigEndian.Uint32(p[pos:]))
		pos += 4
		if size > len(p)-pos {
			return nil, fmt.Errorf("savestate: chunk %s: field %s size %d exceeds the chunk", tag, name, size)
		}
		if len(fields) == stateMaxFields {
			return nil, fmt.Errorf("savestate: chunk %s: more than %d fields", tag, stateMaxFields)
		}
		for _, f := range fields {
			if f.name == name {
				return nil, fmt.Errorf("savestate: chunk %s: duplicate field %s", tag, name)
			}
		}
		fields = append(fields, stateField{name: name, data: p[pos : pos+size]})
		pos += size
	}
	return fields, nil
}

// buildStateBody assembles every chunk into e.stateBuf, reusing its
// storage across calls.
func (e *Emulator) buildStateBody() ([]byte, error) {
	a := chunkAssembler{b: e.stateBuf[:0]}
	a.chunk(tagM68K, func(w *fieldWriter) error {
		w.raw("blob", e.m68k.Serialize())
		return nil
	})
	a.chunk(tagZ80, func(w *fieldWriter) error {
		w.raw("blob", e.z80.Serialize())
		return nil
	})
	a.chunk(tagPSG, func(w *fieldWriter) error {
		w.raw("blob", e.psg.Serialize())
		return nil
	})
	a.chunk(tagWRAM, func(w *fieldWriter) error { w.raw("data", e.bus.ram[:]); return nil })
	a.chunk(tagZ80RAM, func(w *fieldWriter) error { w.raw("data", e.bus.z80RAM[:]); return nil })
	a.chunk(tagSRAM, func(w *fieldWriter) error { w.raw("data", e.bus.sram); return nil })
	a.chunk(tagEEPROM, func(w *fieldWriter) error { e.buildEEPROMState(w); return nil })
	a.chunk(tagBus, func(w *fieldWriter) error { e.buildBusState(w); return nil })
	a.chunk(tagVDP, func(w *fieldWriter) error { e.vdp.buildState(w); return nil })
	a.chunk(tagYM2612, func(w *fieldWriter) error { e.ym2612.buildState(w); return nil })
	a.chunk(tagIO, func(w *fieldWriter) error { e.io.buildState(w); return nil })
	a.chunk(tagEmu, func(w *fieldWriter) error { e.buildEmuState(w); return nil })
	e.stateBuf = a.b
	return a.b, a.err
}

// Serialize captures the emulator state and returns it in the save state
// file format. Must be called between RunFrame calls. The returned slice
// is newly allocated; the caller may keep it.
func (e *Emulator) Serialize() ([]byte, error) {
	if e.gameID == "" {
		return nil, errNoGameID
	}
	body, err := e.buildStateBody()
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(stateMagic)+4+1+len(e.gameID)+4+len(body))
	out = append(out, stateMagic...)
	out = binary.BigEndian.AppendUint32(out, stateVersion)
	out = append(out, uint8(len(e.gameID)))
	out = append(out, e.gameID...)
	out = binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(body))
	return append(out, body...), nil
}

// Deserialize restores emulator state from data produced by Serialize.
// Must be called between RunFrame calls, with the same cartridge loaded
// (checked through the game ID in the header).
//
// The whole file is decoded and checked before any state changes: the
// header, framing, the exact chunk set, unknown fields and the range of
// every value. The external module blobs are applied first; if one is
// rejected, the modules already applied are restored and nothing else
// has changed. On error the emulator is left as it was.
//
// The video standard, the console region, the controller type and
// connection, and the ROM are not part of a state; the current settings
// stay in effect.
func (e *Emulator) Deserialize(data []byte) error {
	if e.gameID == "" {
		return errNoGameID
	}
	if bytes.HasPrefix(data, []byte(stateLegacyMagic)) {
		return errors.New("savestate: the state is from an older emmd format that is no longer supported")
	}
	if len(data) < len(stateMagic)+4+1 {
		return errors.New("savestate: file too short")
	}
	if string(data[:len(stateMagic)]) != stateMagic {
		return errors.New("savestate: not an emmd save state")
	}
	pos := len(stateMagic)
	version := binary.BigEndian.Uint32(data[pos:])
	pos += 4
	if version > stateVersion {
		return fmt.Errorf("savestate: state version %d is from a newer emmd (max supported %d)", version, stateVersion)
	}
	if version < stateMinVersion {
		return fmt.Errorf("savestate: state version %d is too old (minimum supported %d)", version, stateMinVersion)
	}
	idLen := int(data[pos])
	pos++
	if idLen+4 > len(data)-pos {
		return errors.New("savestate: header truncated")
	}
	gameID := string(data[pos : pos+idLen])
	pos += idLen
	dataCRC := binary.BigEndian.Uint32(data[pos:])
	pos += 4

	if gameID != e.gameID {
		return fmt.Errorf("savestate: state is for %q, loaded cartridge is %q", gameID, e.gameID)
	}
	body := data[pos:]
	if crc32.ChecksumIEEE(body) != dataCRC {
		return errors.New("savestate: data CRC mismatch (file corrupt)")
	}
	chunks, err := parseStateChunks(body)
	if err != nil {
		return err
	}

	var m68kBlob, z80Blob, psgBlob []byte
	decoders := []struct {
		tag string
		dec func(*fieldReader) func()
	}{
		{tagM68K, func(r *fieldReader) func() { m68kBlob = decodeM68K(r); return nil }},
		{tagZ80, func(r *fieldReader) func() { z80Blob = decodeZ80(r); return nil }},
		{tagPSG, func(r *fieldReader) func() { psgBlob = e.decodePSG(r); return nil }},
		{tagWRAM, func(r *fieldReader) func() { return decodeMem(r, e.bus.ram[:]) }},
		{tagZ80RAM, func(r *fieldReader) func() { return decodeMem(r, e.bus.z80RAM[:]) }},
		{tagSRAM, func(r *fieldReader) func() { return decodeMem(r, e.bus.sram) }},
		{tagEEPROM, e.decodeEEPROMState},
		{tagBus, e.decodeBusState},
		{tagVDP, e.vdp.decodeState},
		{tagYM2612, e.ym2612.decodeState},
		{tagIO, e.io.decodeState},
		{tagEmu, e.decodeEmuState},
	}

	appliers := make([]func(), 0, len(decoders))
	for _, d := range decoders {
		fields, ok := chunks[d.tag]
		if !ok {
			return fmt.Errorf("savestate: missing chunk %s", d.tag)
		}
		r := newFieldReader(d.tag, fields)
		apply := d.dec(r)
		if err := r.finish(); err != nil {
			return err
		}
		if apply != nil {
			appliers = append(appliers, apply)
		}
		delete(chunks, d.tag)
	}
	for tag := range chunks {
		return fmt.Errorf("savestate: unknown chunk %s", tag)
	}

	if err := e.applyModuleBlobs(m68kBlob, z80Blob, psgBlob); err != nil {
		return err
	}
	for _, apply := range appliers {
		apply()
	}
	return nil
}

// decodeM68K reads the M68K blob and has the chip check it, so a bad
// blob is rejected before anything is applied.
func decodeM68K(r *fieldReader) []byte {
	blob := r.blob("blob")
	if r.err == nil {
		if err := m68k.ValidateState(blob); err != nil {
			r.fail("%v", err)
		}
	}
	return blob
}

// decodeZ80 reads the Z80 blob and has the chip check it, so a bad blob
// is rejected before anything is applied.
func decodeZ80(r *fieldReader) []byte {
	blob := r.blob("blob")
	if r.err == nil {
		if err := z80.ValidateState(blob); err != nil {
			r.fail("%v", err)
		}
	}
	return blob
}

// decodePSG reads the PSG blob and has the chip check it, so a bad blob
// is rejected before anything is applied. The check is a method because
// the PSG state is tied to the chip's config, clock and sample rate.
func (e *Emulator) decodePSG(r *fieldReader) []byte {
	blob := r.blob("blob")
	if r.err == nil {
		if err := e.psg.ValidateState(blob); err != nil {
			r.fail("%v", err)
		}
	}
	return blob
}

// applyModuleBlobs restores the external modules. A module checks its
// blob before changing its state, so a rejected blob leaves that module
// unchanged; the modules restored before it are put back from a copy
// taken first.
func (e *Emulator) applyModuleBlobs(m68kBlob, z80Blob, psgBlob []byte) error {
	m68kPrev := e.m68k.Serialize()
	z80Prev := e.z80.Serialize()
	if err := e.m68k.Deserialize(m68kBlob); err != nil {
		return fmt.Errorf("savestate: chunk %s: %w", tagM68K, err)
	}
	if err := e.z80.Deserialize(z80Blob); err != nil {
		_ = e.m68k.Deserialize(m68kPrev)
		return fmt.Errorf("savestate: chunk %s: %w", tagZ80, err)
	}
	if err := e.psg.Deserialize(psgBlob); err != nil {
		_ = e.m68k.Deserialize(m68kPrev)
		_ = e.z80.Deserialize(z80Prev)
		return fmt.Errorf("savestate: chunk %s: %w", tagPSG, err)
	}
	return nil
}

// decodeMem reads a memory chunk's single "data" field, which must match
// the size of dst.
func decodeMem(r *fieldReader, dst []byte) func() {
	src := r.take("data", len(dst))
	return func() { copyOrZero(dst, src) }
}

// buildEEPROMState writes the serial EEPROM state. The chunk is always
// present and empty when the cartridge has no EEPROM, as the SRAM chunk
// is when it has no SRAM.
func (e *Emulator) buildEEPROMState(w *fieldWriter) {
	if e.bus.eeprom != nil {
		e.bus.eeprom.buildState(w)
	}
}

// decodeEEPROMState reads the serial EEPROM state. Without an EEPROM the
// chunk must be empty: any field is reported as unknown.
func (e *Emulator) decodeEEPROMState(r *fieldReader) func() {
	if e.bus.eeprom == nil {
		return nil
	}
	return e.bus.eeprom.decodeState(r)
}

// buildBusState writes the bus and Z80 bank state and the cartridge bank
// registers. The SRAM control register is stored as the value the game
// wrote, not the flags derived from it. The bank registers are stored for
// every game; reads use them only on a cartridge with the bank registers.
func (e *Emulator) buildBusState(w *fieldWriter) {
	w.u8("sramCtrl", e.bus.sramControl())
	w.flag("z80BusRequested", e.bus.z80BusRequested)
	w.flag("z80Reset", e.bus.z80Reset)
	w.u64("grantTime", e.bus.grantTime)
	w.u16("z80Bank", e.z80Mem.bankRegister)
	for area := 1; area < bankAreas; area++ {
		w.u8(bankFieldNames[area], e.bus.bankReg[area])
	}
}

// bankFieldNames are the save state field names of the bank registers of
// areas 1-7 (area 0 is fixed and not stored).
var bankFieldNames = [bankAreas]string{"", "bank1", "bank2", "bank3", "bank4", "bank5", "bank6", "bank7"}

func (e *Emulator) decodeBusState(r *fieldReader) func() {
	sramCtrl := r.u8max("sramCtrl", 0x03)
	busReq := r.flag("z80BusRequested")
	reset := r.flag("z80Reset")
	grantTime := r.u64("grantTime")
	bank := r.u16max("z80Bank", 0x1FF)
	var banks [bankAreas]uint8
	for area := 1; area < bankAreas; area++ {
		banks[area] = r.u8max(bankFieldNames[area], bankNumberMask)
	}
	return func() {
		e.bus.setSRAMControl(sramCtrl)
		e.bus.z80BusRequested = busReq
		e.bus.z80Reset = reset
		e.bus.grantTime = grantTime
		e.z80Mem.bankRegister = bank
		for area := 1; area < bankAreas; area++ {
			e.bus.setBank(area, banks[area])
		}
	}
}

// Bounds on the restored times in system cycles. stateMaxSystemCycles
// keeps the loop far from overflow; stateMaxOvershoot bounds how far a CPU
// position can be past the loop time at a frame end (the last instruction
// plus a DMA stall or wait), so a crafted state cannot make the loop run a
// CPU for an unbounded time.
const (
	stateMaxSystemCycles = 1 << 62
	stateMaxOvershoot    = 1 << 28
)

// buildEmuState writes the emulator loop state. The Z80 INT pulse and the
// audio sample positions are not stored: INT always ends within the frame,
// and the YM2612 and PSG sample times follow from systemCycles.
func (e *Emulator) buildEmuState(w *fieldWriter) {
	w.f64("filterPrevL", e.filterPrevL)
	w.f64("filterPrevR", e.filterPrevR)
	w.u64("systemCycles", e.systemCycles)
	w.u64("m68kPos", e.m68kPos)
	w.u64("z80Pos", e.z80Pos)
	w.i64("lineAccum", int64(e.lineDisp.accum))
	w.i64("bankWaitAccum", int64(e.bankWaitAccum))
}

func (e *Emulator) decodeEmuState(r *fieldReader) func() {
	prevL := r.f64("filterPrevL")
	prevR := r.f64("filterPrevR")
	now := r.u64("systemCycles")
	m68kPos := r.u64("m68kPos")
	z80Pos := r.u64("z80Pos")
	lineAccum := r.i64range("lineAccum", 0, int64(e.lineDisp.divisor)-1)
	bankWaitAccum := r.i64range("bankWaitAccum", 0, 9)
	if r.err == nil {
		switch {
		case now > stateMaxSystemCycles:
			r.fail("field systemCycles is %d, want at most %d", now, uint64(stateMaxSystemCycles))
		case m68kPos < now || m68kPos-now > stateMaxOvershoot:
			r.fail("field m68kPos is %d, want %d to %d", m68kPos, now, now+stateMaxOvershoot)
		case z80Pos < now || z80Pos-now > stateMaxOvershoot:
			r.fail("field z80Pos is %d, want %d to %d", z80Pos, now, now+stateMaxOvershoot)
		}
	}
	return func() {
		e.filterPrevL = prevL
		e.filterPrevR = prevR
		e.systemCycles = now
		e.m68kPos = m68kPos
		e.z80Pos = z80Pos
		e.sliceEnd = now
		e.lineDisp.accum = lineAccum
		e.bankWaitAccum = bankWaitAccum
		e.z80IntEnd = 0
		e.m68kExecuting = false
		e.z80Executing = false
	}
}
