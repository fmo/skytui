package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMoveUnassignedSessionsBacksUpOriginalRecords(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sessions.csv")
	const original = "2026-08-14T20:49:16Z,10m0s,Unassigned,00000000-0000-4000-8000-000000000001\n" +
		"2026-08-15T10:10:07Z,25m0s,project-a,00000000-0000-4000-8000-000000000002\n" +
		"2026-08-15T10:25:05Z,15m0s,Unassigned,00000000-0000-4000-8000-000000000003\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatalf("write sessions CSV: %v", err)
	}

	store := NewStore(path)
	moved, err := store.MoveProjectSessions(UnassignedProjectID, "project-b")
	if err != nil {
		t.Fatalf("move unassigned sessions: %v", err)
	}
	if moved != 2 {
		t.Errorf("moved %d sessions, want 2", moved)
	}

	updated, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read updated sessions CSV: %v", err)
	}
	want := strings.ReplaceAll(original, ",Unassigned,", ",project-b,")
	if string(updated) != want {
		t.Errorf("updated sessions = %q, want %q", updated, want)
	}

	backups, err := filepath.Glob(filepath.Join(dir, "sessions-*.csv"))
	if err != nil {
		t.Fatalf("find session backups: %v", err)
	}
	if len(backups) != 1 {
		t.Fatalf("got %d backups, want 1", len(backups))
	}
	backup, err := os.ReadFile(backups[0])
	if err != nil {
		t.Fatalf("read session backup: %v", err)
	}
	if string(backup) != original {
		t.Errorf("backed-up sessions = %q, want %q", backup, original)
	}
}
