package app

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/project"
)

func TestDashboardShowsProjectForCurrentSession(t *testing.T) {
	const focusDuration = 25 * time.Minute
	m := New(nil, nil, focusDuration, 5*time.Minute, false, nil)
	m.projects = []project.Project{
		{ID: "project-a", Name: "Project A", Active: true},
		{ID: "project-b", Name: "Project B"},
	}
	start := time.Unix(0, 0)
	m.startFocusSession(start)

	if !strings.Contains(m.View().Content, "Project A") {
		t.Error("dashboard should show Project A when its session starts")
	}

	updated, _ := m.Update(activeProjectSetMsg{projectID: "project-b"})
	if !strings.Contains(updated.View().Content, "Project A") {
		t.Error("dashboard should still show Project A after switching to Project B mid-session")
	}

	current := updated.(model)
	current.session.Tick(start.Add(focusDuration))
	updated, _ = current.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	if !strings.Contains(updated.View().Content, "Project B") {
		t.Error("dashboard should show Project B when the next session starts")
	}
}
