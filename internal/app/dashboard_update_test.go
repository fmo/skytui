package app

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/project"
)

func TestNextFocusSessionUsesActiveProject(t *testing.T) {
	const focusDuration = 25 * time.Minute
	m := New(nil, nil, focusDuration, 5*time.Minute, false, nil)
	start := time.Unix(0, 0)
	m.startFocusSession(start)
	m.sessionProjectID = "project-a"
	m.session.Tick(start.Add(focusDuration))
	m.projects = []project.Project{
		{ID: "project-a", Name: "Project A"},
		{ID: "project-b", Name: "Project B", Active: true},
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	if got := updated.(model).sessionProjectID; got != "project-b" {
		t.Fatalf("new session project ID = %q, want %q", got, "project-b")
	}
}
