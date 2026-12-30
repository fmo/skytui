package app

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestDurationEditorAppliesDurationToNextFocusSession(t *testing.T) {
	const initialDuration = 20 * time.Minute
	const wantDuration = 15 * time.Minute
	m := New(nil, nil, initialDuration, 10*time.Minute, false, nil)
	start := time.Unix(0, 0)
	m.startFocusSession(start)
	m.session.Tick(start.Add(initialDuration))

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	editing := updated.(model)
	if editing.page != durationEditorPage {
		t.Fatal("pressing d after completion should open the duration editor")
	}
	editing.durationEditorPage.input.SetValue("15m")

	updated, _ = editing.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if updated.(model).page != dashboardPage {
		t.Fatal("applying the duration should return to the dashboard")
	}

	updated, _ = updated.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	if got := updated.(model).session.Duration(); got != wantDuration {
		t.Errorf("next focus duration = %v, want %v", got, wantDuration)
	}
}
