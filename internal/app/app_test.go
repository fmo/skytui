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
	"github.com/fmo/skytui/v2/internal/timer"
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

func TestCompletedFocusSessionWithoutProjectIsNotSaved(t *testing.T) {
	db := openTestDatabase(t)
	sessionsStore := session.NewStore(db)
	projectsStore := project.NewStore(db)

	const focusDuration = 25 * time.Minute
	m := New(sessionsStore, projectsStore, nil, focusDuration, 5*time.Minute, 15*time.Minute, 4, false, nil)
	startup := m.Init()
	if startup == nil {
		t.Fatal("the app should return a startup command")
	}

	updated, _ := m.Update(startup())
	got := updated.(model)
	got.startFocusSession(time.Now().Add(-focusDuration))

	updated, finish := got.Update(tickMsg{session: got.session})
	shortBreak := updated.(model).session
	if shortBreak.Kind() != timer.ShortBreak || shortBreak.Status() != timer.Running {
		t.Fatal("completing focus should start a short break")
	}

	if finish != nil {
		if batch, ok := finish().(tea.BatchMsg); ok {
			for _, cmd := range batch {
				cmd()
			}
		}
	}

	records, err := sessionsStore.Load()
	if err != nil {
		t.Fatalf("load saved sessions: %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("saved %d sessions without an active project, want 0", len(records))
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
