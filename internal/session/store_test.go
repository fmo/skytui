package session

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
	"uuid"

	"github.com/fmo/skytui/v2/internal/storage"
)

func TestSessionStoreSavesRecord(t *testing.T) {
	store := NewStore(openTestDatabase(t))
	const projectID = "eac427f4-027a-4ab3-809a-e106680fbced"
	completedAt := time.Date(2026, time.August, 19, 12, 0, 0, 123, time.FixedZone("", 3*60*60))
	if err := store.Append(completedAt, 22*time.Minute, "EAC427F4027A4AB3809AE106680FBCED"); err != nil {
		t.Fatalf("save session: %v", err)
	}

	records, err := store.Load()
	if err != nil {
		t.Fatalf("load sessions: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("got %d records, want 1", len(records))
	}

	record := records[0]
	if record.CompletedAt.Format(time.RFC3339Nano) != completedAt.Format(time.RFC3339Nano) {
		t.Errorf("completion time = %v, want %v", record.CompletedAt, completedAt)
	}
	if record.Duration != 22*time.Minute {
		t.Errorf("duration = %v, want 22m", record.Duration)
	}
	if record.ProjectID != projectID {
		t.Errorf("project ID = %q, want %q", record.ProjectID, projectID)
	}
	if record.RecordID == uuid.Nil() {
		t.Error("saved session should have a record ID")
	}
}

func TestSessionStoreSavesSessionWithoutProject(t *testing.T) {
	db := openTestDatabase(t)
	store := NewStore(db)
	if err := store.Append(time.Unix(0, 0), 22*time.Minute, ""); err != nil {
		t.Fatalf("save session without a project: %v", err)
	}

	records, err := store.Load()
	if err != nil {
		t.Fatalf("load sessions: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("got %d records, want 1", len(records))
	}
	if records[0].ProjectID != "" {
		t.Errorf("project ID = %q, want empty", records[0].ProjectID)
	}

	var projectIsNull bool
	if err := db.QueryRow("SELECT project_id IS NULL FROM sessions").Scan(&projectIsNull); err != nil {
		t.Fatalf("read saved project ID: %v", err)
	}
	if !projectIsNull {
		t.Error("saved project ID should be SQL NULL")
	}
}

func TestSessionStoreRejectsUnassignedProjectID(t *testing.T) {
	db := openTestDatabase(t)
	store := NewStore(db)
	if err := store.Append(time.Unix(0, 0), 22*time.Minute, "Unassigned"); err == nil {
		t.Error("appending an Unassigned session should fail")
	}

	if _, err := db.Exec(`
		INSERT INTO sessions (id, completed_at, duration_ns, project_id)
		VALUES (?, '2026-08-19T12:00:00Z', ?, 'Unassigned')
	`, uuid.New().String(), (22 * time.Minute).Nanoseconds()); err != nil {
		t.Fatalf("save invalid session: %v", err)
	}
	if _, err := store.Load(); err == nil {
		t.Error("loading an Unassigned session should fail")
	}
}

func openTestDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "skytui.db"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
