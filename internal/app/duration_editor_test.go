package app

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestDurationEditorSavesNewFocusDuration(t *testing.T) {
	const originalDuration = 20 * time.Minute
	m := New(nil, originalDuration, 5*time.Minute, false, nil)
	m.session.Tick(time.Now().Add(originalDuration))

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	editing := updated.(model)
	editing.durationEditorPage.input.SetValue("12m")

	updated, _ = editing.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	saved := updated.(model)

	if saved.focusDuration != 12*time.Minute {
		t.Errorf("focus duration = %v, want 12m", saved.focusDuration)
	}
	if saved.screen != dashboardScreen {
		t.Error("saving the duration should return to the dashboard")
	}
}
