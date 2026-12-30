package stats

import (
	"time"

	"github.com/fmo/skytui/v2/internal/session"
)

const monthlyStatsLimit = 12

type Month struct {
	Year      int
	Month     int
	Sessions  int
	FocusTime time.Duration
}

func newMonthlyBuckets(now time.Time) ([]Month, map[[2]int]int) {
	monthlyStats := make([]Month, monthlyStatsLimit)
	indexByMonth := make(map[[2]int]int, monthlyStatsLimit)
	current := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	for index := range monthlyStats {
		monthlyStats[index] = Month{Year: current.Year(), Month: int(current.Month())}
		indexByMonth[[2]int{current.Year(), int(current.Month())}] = index
		current = current.AddDate(0, -1, 0)
	}

	return monthlyStats, indexByMonth
}

func Monthly(records []session.Record, now time.Time) []Month {
	monthlyStats, indexByMonth := newMonthlyBuckets(now)

	totals := aggregateByPeriod(records, indexByMonth, func(record session.Record) [2]int {
		if now.Compare(record.CompletedAt) < 0 {
			return [2]int{}
		}

		completedAt := record.CompletedAt.In(now.Location())

		return [2]int{completedAt.Year(), int(completedAt.Month())}
	})

	for index, total := range totals {
		monthlyStats[index].Sessions = total.sessions
		monthlyStats[index].FocusTime = total.focusTime
	}

	return monthlyStats
}
