package stats

import (
	"testing"
	"time"

	"github.com/fmo/skytui/internal/session"
)

func TestMonthlyFocusStatsGroupsMonths(t *testing.T) {
	now := time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)
	records := []session.Record{
		{CompletedAt: time.Date(2026, time.January, 2, 9, 0, 0, 0, time.UTC), Duration: 25 * time.Minute, ProjectID: "active"},
		{CompletedAt: time.Date(2026, time.January, 14, 9, 0, 0, 0, time.UTC), Duration: 50 * time.Minute, ProjectID: "active"},
		{CompletedAt: time.Date(2025, time.December, 20, 9, 0, 0, 0, time.UTC), Duration: 30 * time.Minute, ProjectID: "active"},
		{CompletedAt: time.Date(2025, time.January, 31, 9, 0, 0, 0, time.UTC), Duration: time.Hour, ProjectID: "active"},
		{CompletedAt: time.Date(2026, time.February, 1, 9, 0, 0, 0, time.UTC), Duration: time.Hour, ProjectID: "active"},
	}

	months := Monthly(records, now)
	if len(months) != monthlyStatsLimit {
		t.Fatalf("got %d months, want %d", len(months), monthlyStatsLimit)
	}

	current := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	for index, month := range months {
		expected := current.AddDate(0, -index, 0)
		if month.Year != expected.Year() || month.Month != int(expected.Month()) {
			t.Fatalf("month %d is %04d-%02d, want %04d-%02d", index, month.Year, month.Month, expected.Year(), expected.Month())
		}
	}

	if months[0].Sessions != 2 || months[0].FocusTime != 75*time.Minute {
		t.Fatalf("got current month %#v, want 2 sessions totaling 75m", months[0])
	}
	if months[1].Sessions != 1 || months[1].FocusTime != 30*time.Minute {
		t.Fatalf("got previous month %#v, want 1 session totaling 30m", months[1])
	}
	for _, month := range months[2:] {
		if month.Sessions != 0 || month.FocusTime != 0 {
			t.Fatalf("empty month has sessions or focus time: %#v", month)
		}
	}
}

func TestMonthlyFocusStatsUsesCurrentLocation(t *testing.T) {
	location := time.FixedZone("UTC+3", 3*60*60)
	now := time.Date(2026, time.October, 1, 2, 0, 0, 0, location)
	records := []session.Record{
		{
			CompletedAt: time.Date(2026, time.September, 30, 22, 30, 0, 0, time.UTC),
			Duration:    25 * time.Minute,
			ProjectID:   "active",
		},
	}

	months := Monthly(records, now)
	if months[0].Year != 2026 || months[0].Month != int(time.October) {
		t.Fatalf("got latest month %04d-%02d, want 2026-10", months[0].Year, months[0].Month)
	}
	if months[0].Sessions != 1 || months[0].FocusTime != 25*time.Minute {
		t.Fatalf("got latest month %#v, want 1 session totaling 25m", months[0])
	}
	if months[1].Sessions != 0 || months[1].FocusTime != 0 {
		t.Fatalf("UTC month received local October session: %#v", months[1])
	}
}
