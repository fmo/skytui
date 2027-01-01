package app

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/session"
)

func TestCompletedFocusSessionSavesOriginalProject(t *testing.T) {
	store := session.NewStore(openTestDatabase(t))
	m := New(store, nil, 25*time.Minute, 5*time.Minute, 15*time.Minute, false, nil)
	m.projects = []project.Project{
		{ID: projectAID, Name: "Project A", Active: true},
		{ID: projectBID, Name: "Project B"},
	}
	m.startFocusSession(time.Unix(0, 0))
	updated, _ := m.Update(activeProjectSetMsg{projectID: projectBID})

	_, cmd := updated.Update(tickMsg{session: m.session})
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
	if got := records[0].ProjectID; got != projectAID {
		t.Errorf("saved project ID = %q, want %q", got, projectAID)
	}
}

func TestClearSession(t *testing.T) {
	m := New(nil, nil, 22*time.Minute, 2*time.Second, 15*time.Minute, false, nil)
	projects := []project.Project{
		{ID: projectBID, Name: "Project B", Active: true},
	}
	ready, _ := m.Update(projectsLoadedMsg{projects: projects})
	running, _ := ready.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if got := running.(model); got.session == nil || got.sessionProjectID != projectBID {
		t.Fatal("Enter should start a focus session for Project B")
	}

	updated, _ := running.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	got := updated.(model)
	if got.session != nil {
		t.Error("cancelling focus should return the timer to idle")
	}
	if got.sessionProjectID != "" {
		t.Errorf("session project ID after cancelling = %q, want empty", got.sessionProjectID)
	}
}
