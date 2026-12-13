package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateLegacyDataDirCopiesTree(t *testing.T) {
	base := t.TempDir()
	oldDir := filepath.Join(base, legacyAppDataDirName)
	writeFile(t, filepath.Join(oldDir, "snapshots", "a.lvs"), "snapshot")
	writeFile(t, filepath.Join(oldDir, "state.json"), `{"lastApplied":"a.lvs"}`)

	if err := migrateLegacyDataDir(base); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(base, appDataDirName, "snapshots", "a.lvs"))
	if err != nil || string(got) != "snapshot" {
		t.Fatalf("migrated snapshot = %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(oldDir, "state.json")); err != nil {
		t.Fatalf("legacy directory was removed: %v", err)
	}
}

func TestMigrateLegacyDataDirKeepsNewerData(t *testing.T) {
	base := t.TempDir()
	oldDir := filepath.Join(base, legacyAppDataDirName)
	newDir := filepath.Join(base, appDataDirName)
	writeFile(t, filepath.Join(oldDir, "state.json"), "old")
	writeFile(t, filepath.Join(newDir, "state.json"), "new")

	if err := migrateLegacyDataDir(base); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(newDir, "state.json"))
	if err != nil || string(got) != "new" {
		t.Fatalf("new state.json = %q, %v; want unchanged", got, err)
	}
}

func TestMigrateLegacyDataDirNoLegacy(t *testing.T) {
	base := t.TempDir()
	if err := migrateLegacyDataDir(base); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(base, appDataDirName)); !os.IsNotExist(err) {
		t.Fatalf("new directory created without legacy data: %v", err)
	}
}

func TestMigrateLegacyDataDirIdempotent(t *testing.T) {
	base := t.TempDir()
	oldDir := filepath.Join(base, legacyAppDataDirName)
	writeFile(t, filepath.Join(oldDir, "state.json"), "v1")

	if err := migrateLegacyDataDir(base); err != nil {
		t.Fatal(err)
	}
	// A later launch must not copy stale legacy data over the new directory.
	writeFile(t, filepath.Join(oldDir, "state.json"), "v2")
	if err := migrateLegacyDataDir(base); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(base, appDataDirName, "state.json"))
	if err != nil || string(got) != "v1" {
		t.Fatalf("second migration overwrote new state: %q, %v", got, err)
	}
}

func TestMigrateLegacyDataDirIntoEmptyNewDir(t *testing.T) {
	base := t.TempDir()
	writeFile(t, filepath.Join(base, legacyAppDataDirName, "shares.json"), "{}")
	if err := os.MkdirAll(filepath.Join(base, appDataDirName), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := migrateLegacyDataDir(base); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(base, appDataDirName, "shares.json")); err != nil {
		t.Fatalf("empty new directory was not migrated into: %v", err)
	}
}

func TestAppDataDirUsesLegacyPathOnMigrationFailure(t *testing.T) {
	t.Setenv("AppData", t.TempDir())

	app := &App{legacyDataDir: true}
	if got := filepath.Base(app.appDataDir()); got != legacyAppDataDirName {
		t.Fatalf("fallback appDataDir = %q, want %q", got, legacyAppDataDirName)
	}
	app.legacyDataDir = false
	if got := filepath.Base(app.appDataDir()); got != appDataDirName {
		t.Fatalf("appDataDir = %q, want %q", got, appDataDirName)
	}
}

func TestMigrateDataDirCopiesLegacyData(t *testing.T) {
	base := t.TempDir()
	t.Setenv("AppData", base)
	writeFile(t, filepath.Join(base, legacyAppDataDirName, "snapshots", "old.lvs"), "snapshot")

	app := &App{}
	app.migrateDataDir()

	if _, err := os.Stat(filepath.Join(base, appDataDirName, "snapshots", "old.lvs")); err != nil {
		t.Fatalf("migrateDataDir did not copy legacy data: %v", err)
	}
	if app.legacyDataDir {
		t.Fatal("migrateDataDir marked migration as failed")
	}
}

func TestMigrateDataDirFallsBackWhenCopyFails(t *testing.T) {
	base := t.TempDir()
	t.Setenv("AppData", base)
	locked := filepath.Join(base, legacyAppDataDirName, "locked.bin")
	writeFile(t, locked, "locked")

	// Open with no sharing so copyTree's os.ReadFile fails with a sharing
	// violation, the same failure mode as a client holding a file open.
	name, err := windows.UTF16PtrFromString(locked)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(handle)

	app := &App{}
	app.migrateDataDir()

	if !app.legacyDataDir {
		t.Fatal("want legacy fallback when a file cannot be copied")
	}
	if got := filepath.Base(app.appDataDir()); got != legacyAppDataDirName {
		t.Fatalf("appDataDir = %q, want %q", got, legacyAppDataDirName)
	}
	if _, err := os.Stat(filepath.Join(base, appDataDirName)); !os.IsNotExist(err) {
		t.Fatalf("new directory must not exist after a failed copy: %v", err)
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".lolvault-migrate-") {
			t.Fatalf("leftover temp directory %q", e.Name())
		}
	}
}

func TestMigrateLegacyDataDirRewritesStatePaths(t *testing.T) {
	base := t.TempDir()
	oldDir := filepath.Join(base, legacyAppDataDirName)
	newDir := filepath.Join(base, appDataDirName)
	oldSnapshot := filepath.Join(oldDir, "snapshots", "a.lvs")
	writeFile(t, oldSnapshot, "snapshot")
	writeFile(t, filepath.Join(oldDir, stateFileName), `{"lastApplied":`+strconv.Quote(oldSnapshot)+`}`)
	writeFile(t, filepath.Join(oldDir, sharesFileName),
		`{"shares":[{"id":"01abc","url":"https://example.test/s/01abc","token":"secret","snapshotPath":`+
			strconv.Quote(oldSnapshot)+`,"createdAt":"2026-12-13T00:00:00Z"}]}`)

	if err := migrateLegacyDataDir(base); err != nil {
		t.Fatal(err)
	}

	want := filepath.Join(newDir, "snapshots", "a.lvs")
	var st localState
	data, err := os.ReadFile(filepath.Join(newDir, stateFileName))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatal(err)
	}
	if st.LastApplied != want {
		t.Fatalf("lastApplied = %q, want %q", st.LastApplied, want)
	}

	var shares shareState
	data, err = os.ReadFile(filepath.Join(newDir, sharesFileName))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &shares); err != nil {
		t.Fatal(err)
	}
	if len(shares.Shares) != 1 || shares.Shares[0].SnapshotPath != want {
		t.Fatalf("shares = %+v, want snapshotPath %q", shares.Shares, want)
	}
}
