package app

import (
	"strings"
	"testing"
	"time"

	"github.com/fmo/skytui/internal/session"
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
