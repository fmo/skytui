package app

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/storage"
	"github.com/fmo/skytui/v2/internal/timer"
)

func TestEnterWaitsForCycleProgress(t *testing.T) {
	m := model{
		projectPage:      projectsPageModel{loading: false},
		cyclePersistence: cyclePersistence{ready: false},
	}

	updated, cmd := m.updateDashboard(tea.KeyPressMsg{Code: tea.KeyEnter})
	if updated.session != nil || cmd != nil {
		t.Fatal("Enter should leave the timer idle while cycle progress loads")
	}
}

func TestEnterStartsFocusAfterCycleProgressLoads(t *testing.T) {
	m := model{
		focusDuration:     25 * time.Minute,
		pomodorosPerCycle: 4,
		projectPage:       projectsPageModel{loading: false},
		cyclePersistence:  cyclePersistence{ready: false},
	}

	ready, _ := m.Update(cycleLoadedMsg{state: storage.TimerState{CompletedPomodoros: 2}})
	updated, tick := ready.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)
	if got.session == nil || got.session.Kind() != timer.Focus || tick == nil {
		t.Fatal("Enter should start a focus timer after cycle progress loads")
	}
	if got.completedPomodoros != 2 {
		t.Errorf("completed Pomodoros = %d, want 2", got.completedPomodoros)
	}
}

func TestNextFocusSessionUsesActiveProject(t *testing.T) {
	const breakDuration = 5 * time.Minute
	m := New(nil, nil, nil, 25*time.Minute, breakDuration, 15*time.Minute, 4, false, nil)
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
