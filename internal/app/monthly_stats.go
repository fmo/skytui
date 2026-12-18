package app

import (
	"time"

	"github.com/fmo/skytui/internal/session"
)

const monthlyStatsLimit = 12

type monthlyStat struct {
	year      int
	month     int
	sessions  int
	focusTime time.Duration
}

func newMonthlyBuckets(now time.Time) ([]monthlyStat, map[[2]int]int) {
	monthlyStats := make([]monthlyStat, monthlyStatsLimit)
	indexByMonth := make(map[[2]int]int, monthlyStatsLimit)
	current := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	for index := range monthlyStats {
		monthlyStats[index] = monthlyStat{year: current.Year(), month: int(current.Month())}
		indexByMonth[[2]int{current.Year(), int(current.Month())}] = index
		current = current.AddDate(0, -1, 0)
	}

	return monthlyStats, indexByMonth
}

func monthlyFocusStats(records []session.Record, now time.Time) []monthlyStat {
	monthlyStats, indexByMonth := newMonthlyBuckets(now)

	totals := aggregateByPeriod(records, indexByMonth, func(record session.Record) [2]int {
		if now.Compare(record.CompletedAt) < 0 {
			return [2]int{}
		}

		completedAt := record.CompletedAt.In(now.Location())

		return [2]int{completedAt.Year(), int(completedAt.Month())}
	})

	for index, total := range totals {
		monthlyStats[index].sessions = total.sessions
		monthlyStats[index].focusTime = total.focusTime
	}

	return monthlyStats
}
