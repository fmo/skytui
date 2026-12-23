package app

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

func TestDashboardShowsRecentSessionAndTotal(t *testing.T) {
	const focusTime = 22 * time.Minute
	m := New(nil, 25*time.Minute, 5*time.Minute, false, nil)
	m.sessions = []session.Record{
		{CompletedAt: time.Date(2026, time.August, 19, 12, 0, 0, 0, time.UTC), Duration: focusTime},
	}
	m.totals = session.Totals{AllTime: focusTime}

	content := m.View().Content
	for _, want := range []string{"Wed Aug 19  22m", "Total         : 22m"} {
		if !strings.Contains(content, want) {
			t.Errorf("dashboard does not show %q", want)
		}
	}
}

func TestDashboardSpacePausesAndResumesTimer(t *testing.T) {
	m := New(nil, 10*time.Minute, 5*time.Minute, false, nil)
	space := tea.KeyPressMsg{Code: tea.KeySpace}

	updated, _ := m.Update(space)
	paused := updated.(model)
	if status := paused.session.Status(); status != timer.Paused {
		t.Fatalf("after first Space, session status = %v, want %v", status, timer.Paused)
	}

	updated, _ = paused.Update(space)
	resumed := updated.(model)
	if status := resumed.session.Status(); status != timer.Running {
		t.Errorf("after second Space, session status = %v, want %v", status, timer.Running)
	}
}
