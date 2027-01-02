package app

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/session"
	"github.com/fmo/skytui/v2/internal/storage"
)

const (
	projectAID = "eac427f4-027a-4ab3-809a-e106680fbced"
	projectBID = "c5b3a9e6-b62e-4f51-9cf4-fb1dc4237a36"
)

func TestAppStartsWithoutSession(t *testing.T) {
	projects := project.NewStore(openTestDatabase(t))
	m := New(nil, projects, nil, 25*time.Minute, 5*time.Minute, 15*time.Minute, 4, false, nil)

	startup := m.Init()
	updated, _ := m.Update(startup())

	if updated.(model).session != nil {
		t.Fatal("the timer should stay idle after startup")
	}
}

func TestFirstFocusSessionUsesSavedActiveProject(t *testing.T) {
	db := openTestDatabase(t)
	if _, err := db.Exec("INSERT INTO projects (id, name, active) VALUES (?, 'Project A', 0), (?, 'Project B', 1)", projectAID, projectBID); err != nil {
		t.Fatalf("save projects: %v", err)
	}
	m := New(nil, project.NewStore(db), nil, 25*time.Minute, 5*time.Minute, 15*time.Minute, 4, false, nil)

	startup := m.Init()
	if startup == nil {
		t.Fatal("the app should return a startup command")
	}
	updated, _ := m.Update(startup())
	updated, _ = updated.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	if got := updated.(model).sessionProjectID; got != projectBID {
		t.Fatalf("first session project ID = %q, want %q", got, projectBID)
	}
}

func TestCompletedFocusSessionWithoutProjectIsSaved(t *testing.T) {
	db := openTestDatabase(t)
	sessionsStore := session.NewStore(db)
	timerStateStore := storage.NewTimerStateStore(db)

	const focusDuration = 25 * time.Minute
	m := New(sessionsStore, nil, timerStateStore, focusDuration, 5*time.Minute, 15*time.Minute, 4, false, nil)
	m.applyCycleLoaded(cycleLoadedMsg{})
	m.startFocusSession(time.Unix(0, 0))
	started, _ := m.Update(m.saveTimerState()())

	_, finish := started.Update(tickMsg{session: m.session})
	if finish == nil {
		t.Fatal("completing focus should return a save command")
	}
	batch, ok := finish().(tea.BatchMsg)
	if !ok {
		t.Fatal("completing focus should schedule saving along with the break timer")
	}
	for _, cmd := range batch {
		if saved, ok := cmd().(cycleSavedMsg); ok {
			if saved.err != nil {
				t.Fatalf("save completed focus: %v", saved.err)
			}
			break
		}
	}

	records, err := sessionsStore.Load()
	if err != nil {
		t.Fatalf("load saved sessions: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("got %d saved sessions, want 1", len(records))
	}
	if records[0].ProjectID != "" {
		t.Errorf("saved project ID = %q, want empty", records[0].ProjectID)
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
