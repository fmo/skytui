package app

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/session"
	"github.com/fmo/skytui/v2/internal/storage"
	"github.com/fmo/skytui/v2/internal/timer"
)

func TestPomodoroCycle(t *testing.T) {
	const focusDuration = 25 * time.Minute
	const shortBreak = 5 * time.Minute
	const longBreak = 15 * time.Minute
	m := New(nil, nil, nil, focusDuration, shortBreak, longBreak, 4, false, nil)
	now := time.Unix(0, 0)

	breaks := []struct {
		kind          timer.Kind
		duration      time.Duration
		countAfterEnd int
	}{
		{timer.ShortBreak, shortBreak, 1},
		{timer.ShortBreak, shortBreak, 2},
		{timer.ShortBreak, shortBreak, 3},
		{timer.LongBreak, longBreak, 0},
	}

	for i, want := range breaks {
		m.startFocusSession(now)
		now = now.Add(focusDuration)
		m.session.Tick(now)
		m.completeSession(now)

		if m.session == nil || m.session.Kind() != want.kind || m.session.Duration() != want.duration {
			t.Fatalf("after focus %d, want a %s break of kind %v", i+1, want.duration, want.kind)
		}

		now = now.Add(want.duration)
		m.session.Tick(now)
		m.completeSession(now)

		if m.session != nil || m.completedPomodoros != want.countAfterEnd {
			t.Fatalf("after break %d, want an idle timer with %d completed Pomodoros", i+1, want.countAfterEnd)
		}
	}
}

func TestCompletedFocusSessionSavesOriginalProject(t *testing.T) {
	store := session.NewStore(openTestDatabase(t))
	m := New(store, nil, nil, 25*time.Minute, 5*time.Minute, 15*time.Minute, 4, false, nil)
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
	m := New(nil, nil, nil, 22*time.Minute, 2*time.Second, 15*time.Minute, 4, false, nil)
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

func TestPauseSavesFocusSession(t *testing.T) {
	const focusDuration = 25 * time.Minute
	db := openTestDatabase(t)
	m := New(nil, nil, storage.NewTimerStateStore(db), focusDuration, 5*time.Minute, 15*time.Minute, 4, false, nil)
	m.projects = []project.Project{{ID: projectAID, Name: "Project A", Active: true}}
	m.applyCycleLoaded(cycleLoadedMsg{})

	now := time.Now()
	m.startFocusSession(now.Add(-5 * time.Minute))
	m.session.Tick(now)

	updated, save := m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	if save == nil {
		t.Fatal("pausing focus should return a command to save the timer")
	}
	save()

	var duration, remaining time.Duration
	var projectID string
	err := db.QueryRow(`
		SELECT session_duration_ns, session_remaining_ns, session_project_id
		FROM timer_state WHERE id = 1
	`).Scan(&duration, &remaining, &projectID)
	if err != nil {
		t.Fatalf("read paused focus session: %v", err)
	}

	wantRemaining := updated.(model).session.Remaining()
	if duration != focusDuration || remaining != wantRemaining || projectID != projectAID {
		t.Errorf("saved duration, remaining, project = %s, %s, %q, want %s, %s, %q",
			duration, remaining, projectID, focusDuration, wantRemaining, projectAID)
	}
}
