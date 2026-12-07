// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !ios

package main

import (
	"slices"
	"testing"
)

func TestSplitKeys(t *testing.T) {
	if got := splitKeys(""); got != nil {
		t.Errorf("no keys stamped: %v, want nil", got)
	}
	if got := splitKeys("ed25519:AAA,ed25519:BBB"); !slices.Equal(got, []string{"ed25519:AAA", "ed25519:BBB"}) {
		t.Errorf("two keys: %v", got)
	}
}
