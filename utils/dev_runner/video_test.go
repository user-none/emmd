// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"testing"
)

func testFrame(width, height, seed int) (pixels []byte, stride int) {
	stride = width * 4
	pixels = make([]byte, stride*height)
	for i := range pixels {
		pixels[i] = byte(i*7 + seed)
	}
	return pixels, stride
}

func TestSharedFramebufferGrows(t *testing.T) {
	sf := newSharedFramebuffer(maxFBWidth, 224)
	small, smallStride := testFrame(256, 224, 1)
	sf.update(small, smallStride, 224)
	held, _, _ := sf.read()
	snapshot := append([]byte(nil), held[:smallStride*224]...)
	for _, f := range [][2]int{{320, 240}, {320, 480}, {256, 224}} {
		want, stride := testFrame(f[0], f[1], f[0]+f[1])
		sf.update(want, stride, f[1])
		got, gotStride, gotHeight := sf.read()
		if gotStride != stride || gotHeight != f[1] {
			t.Fatalf("%dx%d: stride %d height %d", f[0], f[1], gotStride, gotHeight)
		}
		if len(got) < stride*f[1] || !bytes.Equal(got[:stride*f[1]], want) {
			t.Fatalf("%dx%d: the frame did not read back whole", f[0], f[1])
		}
	}
	if !bytes.Equal(held[:len(snapshot)], snapshot) {
		t.Fatal("the earlier read's snapshot changed")
	}
}

func TestSharedFramebufferShortPixels(t *testing.T) {
	sf := newSharedFramebuffer(maxFBWidth, maxFBHeight)
	pixels, stride := testFrame(320, 10, 3)
	sf.update(pixels, stride, 224)
	got, _, _ := sf.read()
	if !bytes.Equal(got[:len(pixels)], pixels) {
		t.Fatal("short frame did not read back")
	}
}
