package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"loadout-vault/internal/lolcfg"
)

type sanitizeNameCase struct {
	Name    string `json:"name"`
	Input   string `json:"input"`
	Account string `json:"account"`
	ID      string `json:"id"`
	Want    string `json:"want"`
}

// The same JSON drives the JS test (tests/sanitize-contract.test.mjs). A
// sanitization rule changed in only one implementation fails one of the two
// suites, so the desktop app and the gallery cannot silently diverge on what a
// shared snapshot looks like after identity is stripped.
func TestSnapshotSanitizeContract(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("tests", "contract", "snapshot-sanitize.json"))
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		SanitizeName []sanitizeNameCase `json:"sanitizeName"`
	}
	if err := json.Unmarshal(raw, &contract); err != nil {
		t.Fatal(err)
	}
	if len(contract.SanitizeName) == 0 {
		t.Fatal("contract has no sanitizeName cases")
	}
	for _, c := range contract.SanitizeName {
		snap := &lolcfg.Snapshot{
			Manifest: lolcfg.Manifest{Name: c.Input, AccountName: c.Account, AccountID: c.ID},
			Files:    map[string][]byte{},
		}
		if got := sanitizeForShare(snap).Manifest.Name; got != c.Want {
			t.Errorf("%s: sanitizeForShare(%q, %q, %q) = %q, want %q", c.Name, c.Input, c.Account, c.ID, got, c.Want)
		}
	}
}
