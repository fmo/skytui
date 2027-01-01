package app

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/timer"
)

func TestNextFocusSessionUsesActiveProject(t *testing.T) {
	const breakDuration = 5 * time.Minute
	m := New(nil, nil, 25*time.Minute, breakDuration, 15*time.Minute, 4, false, nil)
	projects := []project.Project{
		{ID: projectAID, Name: "Project A", Active: true},
		{ID: projectBID, Name: "Project B"},
	}
	m = m.applyProjectsLoaded(projectsLoadedMsg{projects: projects})
	m.setSession(timer.New(timer.ShortBreak, breakDuration, time.Unix(0, 0)))

	updated, _ := m.Update(activeProjectSetMsg{projectID: projectBID})
	updated, _ = updated.Update(tickMsg{session: m.session})
	if updated.(model).session != nil {
		t.Fatal("the timer should return to idle when the break ends")
	}

	updated, _ = updated.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if got := updated.(model).sessionProjectID; got != projectBID {
		t.Fatalf("new session project ID = %q, want %q", got, projectBID)
	}
}
