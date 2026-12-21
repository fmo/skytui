package stats

import (
	"testing"
	"time"

	"github.com/fmo/skytui/internal/session"
)

func TestWeeklyFocusStatsGroupsISOWeeks(t *testing.T) {
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	records := []session.Record{
		{CompletedAt: time.Date(2025, time.December, 29, 9, 0, 0, 0, time.UTC), Duration: 25 * time.Minute},
		{CompletedAt: time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC), Duration: 50 * time.Minute},
		{CompletedAt: time.Date(2025, time.December, 25, 9, 0, 0, 0, time.UTC), Duration: 30 * time.Minute},
		{CompletedAt: time.Date(2025, time.October, 1, 9, 0, 0, 0, time.UTC), Duration: time.Hour},
	}

	weeks := Weekly(records, now)
	if len(weeks) != weeklyStatsLimit {
		t.Fatalf("got %d weeks, want %d", len(weeks), weeklyStatsLimit)
	}
	if weeks[0].Year != 2026 || weeks[0].Week != 1 {
		t.Fatalf("got latest week %d-W%02d, want 2026-W01", weeks[0].Year, weeks[0].Week)
	}
	if weeks[0].Sessions != 2 || weeks[0].FocusTime != 75*time.Minute {
		t.Fatalf("got latest week %#v, want 2 sessions totaling 75m", weeks[0])
	}
	if weeks[1].Year != 2025 || weeks[1].Week != 52 {
		t.Fatalf("got previous week %d-W%02d, want 2025-W52", weeks[1].Year, weeks[1].Week)
	}
	if weeks[1].Sessions != 1 || weeks[1].FocusTime != 30*time.Minute {
		t.Fatalf("got previous week %#v, want 1 session totaling 30m", weeks[1])
	}
	for _, week := range weeks[2:] {
		if week.Sessions != 0 || week.FocusTime != 0 {
			t.Fatalf("empty week has sessions or focus time: %#v", week)
		}
	}
}
