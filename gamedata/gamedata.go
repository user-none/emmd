// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

// Package gamedata holds per-title data embedded into emmd.
//
// Metadata and Cheats return the metadata and cheat files. A build with
// the compressed_embeds tag embeds each set as a zip archive of its
// directory, built by the Makefile; other builds embed the files as
// stored.
package gamedata
