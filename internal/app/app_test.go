package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/session"
	"github.com/fmo/skytui/v2/internal/timer"
)

const (
	projectAID = "eac427f4-027a-4ab3-809a-e106680fbced"
	projectBID = "c5b3a9e6-b62e-4f51-9cf4-fb1dc4237a36"
)

func TestFirstFocusSessionUsesSavedActiveProject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "projects.csv")
	const savedProjects = projectAID + ",Project A,false\n" + projectBID + ",Project B,true\n"
	if err := os.WriteFile(path, []byte(savedProjects), 0o600); err != nil {
		t.Fatalf("write projects CSV: %v", err)
	}
	m := New(nil, project.NewStore(path), 25*time.Minute, 5*time.Minute, false, nil)

	startup := m.Init()
	if startup == nil {
		t.Fatal("the app should return a startup command")
	}
	updated, _ := m.Update(startup())

	if got := updated.(model).sessionProjectID; got != projectBID {
		t.Fatalf("first session project ID = %q, want %q", got, projectBID)
	}
}

func TestCompletedFocusSessionWithoutProjectIsNotSaved(t *testing.T) {
	dir := t.TempDir()
	sessionsStore := session.NewStore(filepath.Join(dir, "sessions.csv"))
	projectsStore := project.NewStore(filepath.Join(dir, "projects.csv"))

	const focusDuration = 25 * time.Minute
	m := New(sessionsStore, projectsStore, focusDuration, 5*time.Minute, false, nil)
	startup := m.Init()
	if startup == nil {
		t.Fatal("the app should return a startup command")
	}

	updated, _ := m.Update(startup())
	got := updated.(model)
	got.startFocusSession(time.Now().Add(-focusDuration))

	updated, finish := got.Update(tickMsg{})
	if updated.(model).session.Status() != timer.Completed {
		t.Fatal("timer should be completed")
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
