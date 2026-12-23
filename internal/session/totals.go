package session

import "time"

// Totals groups completed focus time by calendar period.
type Totals struct {
	Today     time.Duration
	ThisWeek  time.Duration
	ThisMonth time.Duration
	AllTime   time.Duration
}

func CalculateTotals(records []Record) Totals {
	return Totals{
		Today:     TodaysTotal(records),
		ThisWeek:  ThisWeek(records),
		ThisMonth: ThisMonth(records),
		AllTime:   AllTime(records),
	}
}

func TodaysTotal(records []Record) time.Duration {
	const todaysFormat = "2006-01-02"

	today := time.Now().Format(todaysFormat)

	return sumSessionDurations(records, func(record Record) bool {
		return record.CompletedAt.Format(todaysFormat) == today
	})
}

func ThisWeek(records []Record) time.Duration {
	currentYear, currentWeek := time.Now().ISOWeek()

	return sumSessionDurations(records, func(record Record) bool {
		completeAtYear, completeAtWeek := record.CompletedAt.ISOWeek()

		return currentYear == completeAtYear && currentWeek == completeAtWeek
	})
}

func ThisMonth(records []Record) time.Duration {
	const thisMonthsFormat = "2006-01"

	currentMonth := time.Now().Format(thisMonthsFormat)

	return sumSessionDurations(records, func(record Record) bool {
		return record.CompletedAt.Format(thisMonthsFormat) == currentMonth
	})
}

func AllTime(records []Record) time.Duration {
	return sumSessionDurations(records, func(record Record) bool { return true })
}

func sumSessionDurations(records []Record, shouldCount func(record Record) bool) time.Duration {
	total := time.Duration(0)
	for _, record := range records {
		if shouldCount(record) {
			total += record.Duration
		}
	}
	return total
}
