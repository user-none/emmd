// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Save state container layout (mirrors core/serialize.go):
//
//	header: magic[8] "EMMDSTAT" | version u32 | gameIDLen u8 | gameID |
//	        dataCRC u32 | body
//	chunk:  tag[16, zero-filled ASCII] | length u32 | payload[length]
//	field:  nameLen u8 | name | size u32 | data[size]
const (
	dumpStateMagic  = "EMMDSTAT"
	dumpStateTagLen = 16
)

// serviceDumpRequest runs between frames on the emulation goroutine.
// Key 8 serializes the machine and writes the state and its exploded
// fields to disk. Capturing between frames means every component's
// state is stable.
func (g *game) serviceDumpRequest() {
	if !g.dumpReq.CompareAndSwap(true, false) {
		return
	}
	state, err := g.emu.Serialize()
	if err != nil {
		fmt.Printf("[DUMP] serialize failed: %v\n", err)
		return
	}
	if err := writeStateDump(state, g.dumpDir); err != nil {
		fmt.Printf("[DUMP] failed: %v\n", err)
	}
}

// writeStateDump writes a serialized save state into a timestamped
// subdirectory of baseDir: the loadable state file save.state, plus the
// header.txt and per-field binaries explodeState produces. Millisecond
// resolution in the directory name lets dumps taken on consecutive
// frames coexist.
func writeStateDump(state []byte, baseDir string) error {
	stamp := strings.Replace(time.Now().Format("20060102-150405.000"), ".", "-", 1)
	dir := filepath.Join(baseDir, "dump-"+stamp)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	statePath := filepath.Join(dir, "save.state")
	if err := os.WriteFile(statePath, state, 0o644); err != nil {
		return err
	}

	chunks, fields, err := explodeState(state, dir)
	if err != nil {
		return fmt.Errorf("wrote %s but explode failed: %w", statePath, err)
	}

	fmt.Printf("[DUMP] wrote save.state + %d chunks (%d fields) to %s\n", chunks, fields, dir)
	return nil
}

// explodeState writes a state's decoded header to header.txt in dir and
// one <field>.bin per chunk field under a subdirectory named after the
// chunk tag, returning the chunk and field counts. dir must exist.
func explodeState(state []byte, dir string) (chunks, fields int, err error) {
	pos := len(dumpStateMagic)
	if len(state) < pos+4+1 {
		return 0, 0, fmt.Errorf("state too short (%d bytes)", len(state))
	}
	if string(state[:pos]) != dumpStateMagic {
		return 0, 0, fmt.Errorf("bad magic %q", state[:pos])
	}
	version := binary.BigEndian.Uint32(state[pos:])
	pos += 4
	idLen := int(state[pos])
	pos++
	if len(state)-pos < idLen+4 {
		return 0, 0, fmt.Errorf("header truncated")
	}
	gameID := string(state[pos : pos+idLen])
	pos += idLen
	dataCRC := binary.BigEndian.Uint32(state[pos:])
	pos += 4
	body := state[pos:]

	crcDesc := "ok"
	if got := crc32.ChecksumIEEE(body); got != dataCRC {
		crcDesc = fmt.Sprintf("MISMATCH (body %08x)", got)
	}
	hdr := fmt.Sprintf("version: %d\ngameID: %q\ndataCRC: %08x %s\nfileSize: %d\n",
		version, gameID, dataCRC, crcDesc, len(state))
	if err := os.WriteFile(filepath.Join(dir, "header.txt"), []byte(hdr), 0o644); err != nil {
		return 0, 0, err
	}

	bp := 0
	for bp < len(body) {
		if len(body)-bp < dumpStateTagLen+4 {
			return chunks, fields, fmt.Errorf("chunk header truncated at offset %d", bp)
		}
		rawTag := body[bp : bp+dumpStateTagLen]
		nameEnd := bytes.IndexByte(rawTag, 0)
		if nameEnd < 0 {
			nameEnd = dumpStateTagLen
		}
		tag := string(rawTag[:nameEnd])
		if !safeDumpName(tag) {
			return chunks, fields, fmt.Errorf("chunk tag %q at offset %d is not usable as a directory name", tag, bp)
		}
		bp += dumpStateTagLen
		clen := int(binary.BigEndian.Uint32(body[bp:]))
		bp += 4
		if clen > len(body)-bp {
			return chunks, fields, fmt.Errorf("chunk %s length %d overruns body", tag, clen)
		}

		chunkDir := filepath.Join(dir, tag)
		if err := os.MkdirAll(chunkDir, 0o755); err != nil {
			return chunks, fields, err
		}
		payload := body[bp : bp+clen]
		fp := 0
		for fp < len(payload) {
			nlen := int(payload[fp])
			fp++
			if nlen == 0 || len(payload)-fp < nlen+4 {
				return chunks, fields, fmt.Errorf("chunk %s: field header invalid at offset %d", tag, fp-1)
			}
			name := string(payload[fp : fp+nlen])
			if !safeDumpName(name) {
				return chunks, fields, fmt.Errorf("chunk %s: field name %q is not usable as a file name", tag, name)
			}
			fp += nlen
			fsize := int(binary.BigEndian.Uint32(payload[fp:]))
			fp += 4
			if fsize > len(payload)-fp {
				return chunks, fields, fmt.Errorf("chunk %s field %s size %d overruns chunk", tag, name, fsize)
			}
			if err := os.WriteFile(filepath.Join(chunkDir, name+".bin"), payload[fp:fp+fsize], 0o644); err != nil {
				return chunks, fields, err
			}
			fp += fsize
			fields++
		}
		bp += clen
		chunks++
	}

	return chunks, fields, nil
}

// safeDumpName reports whether a chunk tag or field name from a state can
// be used as a single path element: printable ASCII with no separators
// and not "." or "..", so a file always lands inside the dump directory.
func safeDumpName(s string) bool {
	if s == "" || s == "." || s == ".." {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c <= ' ' || c > '~' || c == '/' || c == '\\' || c == ':' {
			return false
		}
	}
	return true
}
