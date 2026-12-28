package app

import (
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
)

func TestCompletedFocusSessionSavesOriginalProject(t *testing.T) {
	store := session.NewStore(filepath.Join(t.TempDir(), "sessions.csv"))
	m := New(store, nil, 25*time.Minute, 5*time.Minute, false, nil)
	m.projects = []project.Project{
		{ID: "project-a", Name: "Project A", Active: true},
		{ID: "project-b", Name: "Project B"},
	}
	m.startFocusSession(time.Unix(0, 0))
	updated, _ := m.Update(activeProjectSetMsg{projectID: "project-b"})

	_, cmd := updated.Update(tickMsg{})
	if cmd != nil {
		if batch, ok := cmd().(tea.BatchMsg); ok {
			for _, command := range batch {
				command()
			}
		}
	}

	records, err := store.Load()
	if err != nil {
		t.Fatalf("load saved sessions: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("got %d saved sessions, want 1", len(records))
	}
	if got := records[0].ProjectID; got != "project-a" {
		t.Errorf("saved project ID = %q, want %q", got, "project-a")
	}
}
