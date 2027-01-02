package app

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/session"
)

func TestSessionsPageShowsCompletedFocusSession(t *testing.T) {
	const focusDuration = 20 * time.Minute
	store := session.NewStore(openTestDatabase(t))
	m := New(store, nil, nil, focusDuration, 5*time.Minute, 15*time.Minute, 4, false, nil)
	m.projects = []project.Project{{ID: projectAID, Name: "Project A", Active: true}}
	m.startFocusSession(time.Now().Add(-focusDuration))

	updated, finish := m.Update(tickMsg{session: m.session})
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

func TestSessionsPageLabelsSessionWithoutProjectAsUnassigned(t *testing.T) {
	m := model{
		page: sessionsPage,
		sessions: []session.Record{
			{CompletedAt: time.Now(), Duration: 25 * time.Minute},
		},
	}

	if content := m.View().Content; !strings.Contains(content, "Unassigned") {
		t.Errorf("session without a project should show Unassigned, got:\n%s", content)
	}
}
