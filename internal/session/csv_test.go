package session

import (
	"testing"
	"time"
)

func TestParseSessionCSVRow(t *testing.T) {
	const recordID = "a12f6c27-31f7-4a1a-9c31-41b7de3f4842"
	rows := [][]string{
		{"2026-08-19T12:00:00Z", "22m", "project-1", recordID},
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
	if record.ProjectID != "project-1" {
		t.Errorf("project ID = %q, want %q", record.ProjectID, "project-1")
	}
	if got := record.RecordID.String(); got != recordID {
		t.Errorf("record ID = %q, want %q", got, recordID)
	}
}
