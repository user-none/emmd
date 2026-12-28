// Copyright 2026 The emmd Authors
// SPDX-License-Identifier: GPL-3.0-or-later

package gamedata

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
)

// buttonSet is a set of the buttons field of a cheat file: button codes a
// game itself accepts, and the builds they are for
type buttonSet struct {
	CRC32 []string `json:"crc32"`
	Codes []struct {
		Name  string `json:"name"`
		Input string `json:"input"`
	} `json:"codes"`
}

// passwordSet is a set of the passwords field of a cheat file: password
// lists, and the builds they are for
type passwordSet struct {
	CRC32 []string `json:"crc32"`
	Lists []struct {
		Name string `json:"name"`
		Rows []struct {
			Password string `json:"password"`
			Effect   string `json:"effect"`
		} `json:"rows"`
	} `json:"lists"`
}

// TestButtonsAndPasswords checks the buttons and passwords sets of the
// cheat files: each names its builds by CRC-32, has every required text,
// and gives a build no code or password list twice.
func TestButtonsAndPasswords(t *testing.T) {
	fsys, err := Cheats()
	if err != nil {
		t.Fatalf("open cheats: %v", err)
	}
	files, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatalf("read cheats: %v", err)
	}
	crc := regexp.MustCompile(`^[0-9a-f]{8}$`)
	for _, f := range files {
		data, err := fs.ReadFile(fsys, f.Name())
		if err != nil {
			t.Fatalf("read %s: %v", f.Name(), err)
		}
		var file struct {
			Buttons   []buttonSet   `json:"buttons"`
			Passwords []passwordSet `json:"passwords"`
		}
		if err := json.Unmarshal(data, &file); err != nil {
			t.Errorf("%s does not decode: %v", f.Name(), err)
			continue
		}
		seen := map[string]bool{}
		// checkSet checks what both kinds of set have: the builds, and
		// the entries, each named once for a build
		checkSet := func(set string, builds, entries []string) {
			if len(builds) == 0 {
				t.Errorf("%s: %s names no build", f.Name(), set)
			}
			if len(entries) == 0 {
				t.Errorf("%s: %s is empty", f.Name(), set)
			}
			for _, build := range builds {
				if !crc.MatchString(build) {
					t.Errorf("%s: %s: %q is not a lower case CRC-32", f.Name(), set, build)
				}
				for _, e := range entries {
					if key := build + " " + e; seen[key] {
						t.Errorf("%s: build %s has %s twice", f.Name(), build, e)
					} else {
						seen[key] = true
					}
				}
			}
		}
		for i, set := range file.Buttons {
			var entries []string
			for _, c := range set.Codes {
				if c.Name == "" || c.Input == "" {
					t.Errorf("%s: buttons set %d has a code with no name or input: %+v", f.Name(), i, c)
				}
				entries = append(entries, "code "+c.Name)
			}
			checkSet(fmt.Sprintf("buttons set %d", i), set.CRC32, entries)
		}
		for i, set := range file.Passwords {
			var entries []string
			for _, l := range set.Lists {
				if l.Name == "" || len(l.Rows) == 0 {
					t.Errorf("%s: passwords set %d has a list with no name or rows: %q", f.Name(), i, l.Name)
				}
				for _, r := range l.Rows {
					if r.Password == "" || r.Effect == "" {
						t.Errorf("%s: %s has a row with no password or effect: %+v", f.Name(), l.Name, r)
					}
				}
				entries = append(entries, "list "+l.Name)
			}
			checkSet(fmt.Sprintf("passwords set %d", i), set.CRC32, entries)
		}
		if len(file.Buttons)+len(file.Passwords) > 0 && bytes.ContainsFunc(data, func(r rune) bool { return r > 0x7e }) {
			t.Errorf("%s has characters that are not ASCII", f.Name())
		}
	}
}

// TestRumbleKeys checks that every embedded rumble file is named by the
// game key of a metadata file, since the running game's key is what looks
// it up.
func TestRumbleKeys(t *testing.T) {
	files, err := fs.ReadDir(Rumbles, "rumbles")
	if err != nil {
		t.Fatalf("read embedded rumbles: %v", err)
	}
	metadata, err := Metadata()
	if err != nil {
		t.Fatalf("open metadata: %v", err)
	}
	for _, f := range files {
		key := strings.TrimSuffix(f.Name(), ".erumble")
		if _, err := fs.Stat(metadata, key+".json"); err != nil {
			t.Errorf("rumble file %s has no metadata file: %v", f.Name(), err)
		}
	}
}

// TestEmbeddedSets checks that each embedded set holds exactly the files
// of its source directory, with the same bytes, each under its bare file
// name. With the compressed_embeds tag it checks the zip archives the
// Makefile built.
func TestEmbeddedSets(t *testing.T) {
	for _, set := range []struct {
		dir  string
		open func() (fs.FS, error)
	}{
		{"metadata", Metadata},
		{"cheats", Cheats},
	} {
		t.Run(set.dir, func(t *testing.T) {
			fsys, err := set.open()
			if err != nil {
				t.Fatalf("open: %v", err)
			}
			want, err := os.ReadDir(set.dir)
			if err != nil {
				t.Fatalf("read %s: %v", set.dir, err)
			}
			got, err := fs.ReadDir(fsys, ".")
			if err != nil {
				t.Fatalf("read embedded %s: %v", set.dir, err)
			}
			if len(got) != len(want) {
				t.Fatalf("embedded %s has %d entries, want %d", set.dir, len(got), len(want))
			}
			for i, e := range got {
				if e.IsDir() || e.Name() != want[i].Name() {
					t.Fatalf("embedded entry %d is %q (dir %v), want file %q", i, e.Name(), e.IsDir(), want[i].Name())
				}
				src, err := os.ReadFile(set.dir + "/" + e.Name())
				if err != nil {
					t.Fatalf("read source %s: %v", e.Name(), err)
				}
				data, err := fs.ReadFile(fsys, e.Name())
				if err != nil {
					t.Fatalf("read embedded %s: %v", e.Name(), err)
				}
				if !bytes.Equal(data, src) {
					t.Errorf("embedded %s differs from its source file", e.Name())
				}
			}
		})
	}
}
