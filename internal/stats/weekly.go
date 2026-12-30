package stats

import (
	"time"

	"github.com/fmo/skytui/v2/internal/session"
)

const weeklyStatsLimit = 12

type Week struct {
	Year      int
	Week      int
	Sessions  int
	FocusTime time.Duration
}

func newWeeklyBuckets(now time.Time) ([]Week, map[[2]int]int) {
	weeklyStats := make([]Week, weeklyStatsLimit)
	weekStart := startOfISOWeek(now)
	indexByWeek := make(map[[2]int]int, weeklyStatsLimit)

	for index := range weeklyStats {
		year, week := weekStart.AddDate(0, 0, -7*index).ISOWeek()
		weeklyStats[index] = Week{Year: year, Week: week}
		indexByWeek[[2]int{year, week}] = index
	}

	return weeklyStats, indexByWeek
}

func Weekly(records []session.Record, now time.Time) []Week {
	weeklyStats, indexByWeek := newWeeklyBuckets(now)

	totals := aggregateByPeriod(records, indexByWeek, func(record session.Record) [2]int {
		year, week := record.CompletedAt.In(now.Location()).ISOWeek()

		return [2]int{year, week}
	})

	for index, total := range totals {
		weeklyStats[index].Sessions = total.sessions
		weeklyStats[index].FocusTime = total.focusTime
	}

	return weeklyStats
}

func startOfISOWeek(value time.Time) time.Time {
	day := time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, value.Location())
	weekday := int(day.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	return day.AddDate(0, 0, 1-weekday)
}
