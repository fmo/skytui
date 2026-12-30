package app

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/session"
)

func TestSessionsPageShowsCompletedFocusSession(t *testing.T) {
	const focusDuration = 20 * time.Minute
	store := session.NewStore(filepath.Join(t.TempDir(), "sessions.csv"))
	m := New(store, nil, focusDuration, 5*time.Minute, false, nil)
	m.projects = []project.Project{{ID: projectAID, Name: "Project A", Active: true}}
	m.startFocusSession(time.Now().Add(-focusDuration))

	updated, finish := m.Update(tickMsg{})
	if finish == nil {
		t.Fatal("completing a session should return a command")
	}
	switch msg := finish().(type) {
	case tea.BatchMsg:
		for _, cmd := range msg {
			updated, _ = updated.Update(cmd())
		}
	default:
		updated, _ = updated.Update(msg)
	}

	updated, load := updated.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	if load == nil {
		t.Fatal("opening Sessions should return a load command")
	}
	updated, _ = updated.Update(load())

	if content := updated.View().Content; !strings.Contains(content, "20m") {
		t.Errorf("Sessions page should show the completed 20m session, got:\n%s", content)
	}
}
