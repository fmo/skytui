package session

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseSessionCSVRow(t *testing.T) {
	const recordID = "a12f6c27-31f7-4a1a-9c31-41b7de3f4842"
	const projectID = "eac427f4-027a-4ab3-809a-e106680fbced"
	rows := [][]string{
		{"2026-08-19T12:00:00Z", "22m", "EAC427F4027A4AB3809AE106680FBCED", recordID},
	}

	records, err := parseRecords(rows)
	if err != nil {
		t.Fatalf("parse session row: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("got %d records, want 1", len(records))
	}

	record := records[0]
	completedAt := time.Date(2026, time.August, 19, 12, 0, 0, 0, time.UTC)
	if !record.CompletedAt.Equal(completedAt) {
		t.Errorf("completion time = %v, want %v", record.CompletedAt, completedAt)
	}
	if record.Duration != 22*time.Minute {
		t.Errorf("duration = %v, want 22m", record.Duration)
	}
	if record.ProjectID != projectID {
		t.Errorf("project ID = %q, want %q", record.ProjectID, projectID)
	}
	if got := record.RecordID.String(); got != recordID {
		t.Errorf("record ID = %q, want %q", got, recordID)
	}
}

func TestSessionStoreRejectsUnassignedProjectID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions.csv")
	store := NewStore(path)
	if err := store.Append(time.Unix(0, 0), 22*time.Minute, "Unassigned"); err == nil {
		t.Error("appending an Unassigned session should fail")
	}

	const row = "2026-08-19T12:00:00Z,22m,Unassigned,a12f6c27-31f7-4a1a-9c31-41b7de3f4842\n"
	if err := os.WriteFile(path, []byte(row), 0o600); err != nil {
		t.Fatalf("write sessions CSV: %v", err)
	}
	if _, err := store.Load(); err == nil {
		t.Error("loading an Unassigned session should fail")
	}
}
