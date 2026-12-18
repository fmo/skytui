package app

import (
	"time"

	"github.com/fmo/skytui/internal/session"
)

const weeklyStatsLimit = 8

type weeklyStat struct {
	year      int
	week      int
	sessions  int
	focusTime time.Duration
}

func newWeeklyBuckets(now time.Time) ([]weeklyStat, map[[2]int]int) {
	weeklyStats := make([]weeklyStat, weeklyStatsLimit)
	weekStart := startOfISOWeek(now)
	indexByWeek := make(map[[2]int]int, weeklyStatsLimit)

	for index := range weeklyStats {
		year, week := weekStart.AddDate(0, 0, -7*index).ISOWeek()
		weeklyStats[index] = weeklyStat{year: year, week: week}
		indexByWeek[[2]int{year, week}] = index
	}

	return weeklyStats, indexByWeek
}

func weeklyFocusStats(records []session.Record, now time.Time) []weeklyStat {
	weeklyStats, indexByWeek := newWeeklyBuckets(now)

	totals := aggregateByPeriod(records, indexByWeek, func(record session.Record) [2]int {
		year, week := record.CompletedAt.In(now.Location()).ISOWeek()

		return [2]int{year, week}
	})

	for index, total := range totals {
		weeklyStats[index].sessions = total.sessions
		weeklyStats[index].focusTime = total.focusTime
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
