// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package language

import "testing"

func TestCompactCoreInfo(t *testing.T) {
	tests := []struct {
		tag string
		ok  bool
	}{
		{"und", true},
		{"sv", true},
		{"sv-SE", true},
		{"sr-Latn-RS", true},
		{"sv-Zinh", true}, // the last script ID that fits
		{"sv-Zmth", false},
		{"ozm-Zzzz", false},
		{"en-Zmth-US", false},
	}
	for _, tt := range tests {
		tag := MustParse(tt.tag)
		cci, ok := GetCompactCore(tag)
		if ok != tt.ok {
			t.Errorf("GetCompactCore(%q): ok = %v; want %v", tt.tag, ok, tt.ok)
		}
		if !ok {
			continue
		}
		if got := cci.Tag(); got.LangID != tag.LangID || got.ScriptID != tag.ScriptID || got.RegionID != tag.RegionID {
			t.Errorf("GetCompactCore(%q).Tag() = %q; want %q", tt.tag, got, tag)
		}
	}
}
