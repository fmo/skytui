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
	db := openTestDatabase(t)
	store := session.NewStore(db)
	timerState := storage.NewTimerStateStore(db)
	m := New(store, nil, timerState, 25*time.Minute, 5*time.Minute, 15*time.Minute, 4, false, nil)
	m.applyCycleLoaded(cycleLoadedMsg{})
	m.projects = []project.Project{
		{ID: projectAID, Name: "Project A", Active: true},
		{ID: projectBID, Name: "Project B"},
	}
	m.startFocusSession(time.Unix(0, 0))
	updated, _ := m.Update(m.saveTimerState()())
	updated, _ = updated.Update(activeProjectSetMsg{projectID: projectBID})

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
	state, err := timerState.Load()
	if err != nil {
		t.Fatalf("load timer state: %v", err)
	}
	if state.CompletedPomodoros != 1 || state.Session.Kind != timer.ShortBreak || state.Session.Deadline.IsZero() {
		t.Errorf("saved timer state = %+v, want one completed Pomodoro and a running short break", state)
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

func TestStartSavesFocusDeadline(t *testing.T) {
	store := storage.NewTimerStateStore(openTestDatabase(t))
	m := New(nil, nil, store, 25*time.Minute, 5*time.Minute, 15*time.Minute, 4, false, nil)
	m = m.applyProjectsLoaded(projectsLoadedMsg{})
	m.applyCycleLoaded(cycleLoadedMsg{})

	updated, start := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	running := updated.(model).session
	if running == nil || start == nil {
		t.Fatal("Enter should start a focus timer and return commands")
	}
	commands, ok := start().(tea.BatchMsg)
	if !ok {
		t.Fatal("starting focus should schedule a save and a tick")
	}
	for _, cmd := range commands {
		if _, saved := cmd().(cycleSavedMsg); saved {
			break
		}
	}

	state, err := store.Load()
	if err != nil {
		t.Fatalf("load saved timer: %v", err)
	}
	if !state.Session.Deadline.Equal(running.Deadline()) {
		t.Errorf("saved deadline = %v, want %v", state.Session.Deadline, running.Deadline())
	}
}

func TestRunningFocusRestoresBeforeDeadline(t *testing.T) {
	const duration = 25 * time.Minute
	store := storage.NewTimerStateStore(openTestDatabase(t))
	deadline := time.Now().Add(8 * time.Minute).UTC()
	snapshot := storage.SessionSnapshot{Duration: duration, ProjectID: projectAID, Deadline: deadline}
	if err := store.Save(storage.TimerState{Session: snapshot}); err != nil {
		t.Fatalf("save running focus: %v", err)
	}

	reopened := New(nil, nil, store, 30*time.Minute, 5*time.Minute, 15*time.Minute, 4, false, nil)
	before := time.Now()
	restored, tick := reopened.Update(loadCycleProgress(store)())
	after := time.Now()
	got := restored.(model)
	if got.session == nil || got.session.Status() != timer.Running || tick == nil {
		t.Fatal("reopening before the deadline should resume the running timer")
	}
	if got.session.Duration() != duration || got.sessionProjectID != projectAID || !got.session.Deadline().Equal(deadline) {
		t.Fatal("the restored timer should keep its original duration, project, and deadline")
	}
	if remaining := got.session.Remaining(); remaining < deadline.Sub(after).Round(time.Second) || remaining > deadline.Sub(before).Round(time.Second) {
		t.Errorf("remaining time = %s, want the time until %v", remaining, deadline)
	}
}

func TestStartupRecordsExpiredFocusOnce(t *testing.T) {
	const duration = 25 * time.Minute
	db := openTestDatabase(t)
	store := storage.NewTimerStateStore(db)
	deadline := time.Now().Add(-time.Minute).UTC()
	snapshot := storage.SessionSnapshot{Duration: duration, ProjectID: projectAID, Deadline: deadline}
	if err := store.Save(storage.TimerState{CompletedPomodoros: 3, Session: snapshot}); err != nil {
		t.Fatalf("save running focus: %v", err)
	}

	reopen := func() model {
		m := New(session.NewStore(db), nil, store, duration, 5*time.Minute, 15*time.Minute, 4, false, nil)
		updated, _ := m.Update(loadCycleProgress(store)())
		return updated.(model)
	}
	first := reopen()
	if first.session != nil || first.completedPomodoros != 4 || !first.longBreakDue() {
		t.Fatal("reopening should count the expired session and leave a long break due")
	}
	if second := reopen(); second.completedPomodoros != 4 {
		t.Errorf("cycle count on second reopen = %d, want 4", second.completedPomodoros)
	}

	records, err := session.NewStore(db).Load()
	if err != nil {
		t.Fatalf("load session history: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("saved sessions = %d, want 1", len(records))
	}
	got := records[0]
	if got.Duration != duration || got.ProjectID != projectAID || !got.CompletedAt.Equal(deadline) {
		t.Errorf("saved session = %+v, want original duration, project, and deadline", got)
	}
}

func TestPausedFocusResumesAfterRestart(t *testing.T) {
	const focusDuration = 25 * time.Minute
	const remaining = 20 * time.Minute
	store := storage.NewTimerStateStore(openTestDatabase(t))
	m := New(nil, nil, store, focusDuration, 5*time.Minute, 15*time.Minute, 4, false, nil)
	m.projects = []project.Project{{ID: projectAID, Name: "Project A", Active: true}}
	m.applyCycleLoaded(cycleLoadedMsg{})

	now := time.Now()
	m.startFocusSession(now.Add(remaining - focusDuration))
	m.session.Tick(now)

	space := tea.KeyPressMsg{Code: tea.KeySpace}
	_, save := m.Update(space)
	if save == nil {
		t.Fatal("pausing focus should return a command to save the timer")
	}
	save()

	reopened := New(nil, nil, store, focusDuration, 5*time.Minute, 15*time.Minute, 4, false, nil)
	restored, _ := reopened.Update(loadCycleProgress(store)())
	got := restored.(model)
	if got.session == nil || got.session.Status() != timer.Paused {
		t.Fatal("reopening should restore the paused focus timer")
	}
	if got.session.Duration() != focusDuration || got.session.Remaining() != remaining || got.sessionProjectID != projectAID {
		t.Fatalf("restored duration, remaining, project = %s, %s, %q, want %s, %s, %q",
			got.session.Duration(), got.session.Remaining(), got.sessionProjectID, focusDuration, remaining, projectAID)
	}

	resumed, saveRunning := restored.Update(space)
	running := resumed.(model).session
	if running == nil || running.Status() != timer.Running || saveRunning == nil {
		t.Fatal("Space should resume the timer and schedule saving the new deadline")
	}
	saveRunning()

	state, err := store.Load()
	if err != nil {
		t.Fatalf("read timer state after resuming: %v", err)
	}
	if !state.Session.Deadline.Equal(running.Deadline()) {
		t.Errorf("saved deadline after resuming = %v, want %v", state.Session.Deadline, running.Deadline())
	}
}
