package main

import "testing"

func TestFallbackSnapshotNameStripsBothPrefixes(t *testing.T) {
	cases := map[string]string{
		"lolvault-20261213-120000-1.lvs": "20261213-120000-1",
		"loadout-20261213-120000-1.lvs":  "20261213-120000-1",
		"夜战-中单.lvs":                      "夜战-中单",
	}
	for path, want := range cases {
		if got := fallbackSnapshotName(path); got != want {
			t.Errorf("fallbackSnapshotName(%q) = %q, want %q", path, got, want)
		}
	}
}
