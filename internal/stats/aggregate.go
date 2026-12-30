package stats

import (
	"time"

	"github.com/fmo/skytui/v2/internal/session"
)

type bucketTotals struct {
	sessions  int
	focusTime time.Duration
}

func aggregateByPeriod(records []session.Record, indexByPeriod map[[2]int]int, periodKey func(record session.Record) [2]int) []bucketTotals {
	totals := make([]bucketTotals, len(indexByPeriod))

	for _, record := range records {
		periodKey := periodKey(record)
		index, ok := indexByPeriod[periodKey]
		if !ok {
			continue
		}
		totals[index].sessions++
		totals[index].focusTime += record.Duration
	}

	return totals
}
