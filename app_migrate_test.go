package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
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

func TestStartupMigratesLegacyData(t *testing.T) {
	base := t.TempDir()
	t.Setenv("AppData", base)
	writeFile(t, filepath.Join(base, legacyAppDataDirName, "snapshots", "old.lvs"), "snapshot")

	app := &App{}
	app.startup(context.Background())

	if _, err := os.Stat(filepath.Join(base, appDataDirName, "snapshots", "old.lvs")); err != nil {
		t.Fatalf("startup did not migrate legacy data: %v", err)
	}
	if app.legacyDataDir {
		t.Fatal("startup marked migration as failed")
	}
}
