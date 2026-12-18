package csvio

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/synctest"
)

func TestCreateBackupReturnsSavedPath(t *testing.T) {
	dir := t.TempDir()
	want := [][]string{
		{"2026-11-12T10:00:00Z", "25m0s", "project-1", "550e8400-e29b-41d4-a716-446655440000"},
		{"2026-11-12T11:00:00Z", "10m0s", "project-2", "550e8400-e29b-41d4-a716-446655440001"},
	}

	path, err := CreateBackup("sessions-manual", dir, want)
	if err != nil {
		t.Fatalf("create backup: %v", err)
	}
	if path == "" {
		t.Fatal("CreateBackup returned an empty path")
	}
	if filepath.Dir(path) != filepath.Clean(dir) {
		t.Fatalf("backup directory = %q, want %q", filepath.Dir(path), dir)
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open returned backup path %q: %v", path, err)
	}
	defer file.Close()

	got, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatalf("read backup: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("backup records = %#v, want %#v", got, want)
	}
}

func TestCreateBackupReturnsCreationError(t *testing.T) {
	dir := t.TempDir()
	missingDir := filepath.Join(dir, "missing")
	records := [][]string{
		{"2026-11-12T10:00:00Z", "25m0s", "project-1", "550e8400-e29b-41d4-a716-446655440000"},
	}

	backupPath, err := CreateBackup("sessions-manual", missingDir, records)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("CreateBackup error = %v, want missing-directory error", err)
	}
	if backupPath != "" {
		t.Errorf("backup path = %q, want empty on creation failure", backupPath)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("list parent directory: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("creation failure left files or directories behind: %v", entries)
	}
}

func TestCreateBackupDoesNotOverwriteExistingFile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir := t.TempDir()
		originalRecords := [][]string{
			{"2026-11-12T10:00:00Z", "25m0s", "project-1", "550e8400-e29b-41d4-a716-446655440000"},
			{"2026-11-12T11:00:00Z", "10m0s", "project-2", "550e8400-e29b-41d4-a716-446655440001"},
		}
		originalPath, err := CreateBackup("sessions-manual", dir, originalRecords)
		if err != nil {
			t.Fatalf("create original backup: %v", err)
		}
		original, err := os.ReadFile(originalPath)
		if err != nil {
			t.Fatalf("read original backup: %v", err)
		}

		// The bubble's clock stays fixed, so both requests use the same filename.
		replacementRecords := [][]string{
			{"2026-11-12T12:00:00Z", "5m0s", "project-3", "550e8400-e29b-41d4-a716-446655440002"},
		}
		backupPath, err := CreateBackup("sessions-manual", dir, replacementRecords)
		if !errors.Is(err, os.ErrExist) {
			t.Errorf("CreateBackup error = %v, want existing-file error", err)
		}
		if backupPath != "" {
			t.Errorf("backup path = %q, want empty on collision", backupPath)
		}

		contents, err := os.ReadFile(originalPath)
		if err != nil {
			t.Fatalf("read backup after collision: %v", err)
		}
		if string(contents) != string(original) {
			t.Errorf("collision changed existing backup: got %q, want %q", contents, original)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("list backup directory: %v", err)
		}
		if len(entries) != 1 || entries[0].Name() != filepath.Base(originalPath) {
			t.Errorf("collision changed directory contents: %v", entries)
		}
	})
}

func TestWriteCSVFail(t *testing.T) {
	tempDir := t.TempDir()
	filename := filepath.Join(tempDir, "sessions.csv")

	if err := os.WriteFile(filename, nil, 0o600); err != nil {
		t.Fatalf("create test file: %v", err)
	}

	// Open provides a read-only handle on every supported platform.
	file, err := os.Open(filename)
	if err != nil {
		t.Fatalf("open read-only test file: %v", err)
	}
	defer file.Close()

	err = writeCSV(file, [][]string{{"", "22m0s", "project", ""}})
	if err == nil {
		t.Error("writeCSV succeeded with a read-only file; want a write error")
	}
}
