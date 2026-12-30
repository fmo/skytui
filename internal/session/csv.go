package session

import (
	"fmt"
	"time"
	"uuid"

	"github.com/fmo/skytui/v2/internal/project"
)

// CSV fields
const (
	completedAtIndex = iota
	durationIndex
	projectIDIndex
	recordIDIndex
)

func parseRecords(rows [][]string) ([]Record, error) {
	records := make([]Record, 0, len(rows))
	for index, row := range rows {
		if len(row) != 4 {
			return []Record{}, fmt.Errorf("read session row %d: expected 4 fields, got %d", index+1, len(row))
		}

		completedAt, err := time.Parse(time.RFC3339Nano, row[completedAtIndex])
		if err != nil {
			return []Record{}, fmt.Errorf("read session row %d completion time: %w", index+1, err)
		}

		duration, err := time.ParseDuration(row[durationIndex])
		if err != nil {
			return []Record{}, fmt.Errorf("read session row %d duration: %w", index+1, err)
		}

		projectID, err := project.ParseID(row[projectIDIndex])
		if err != nil {
			return []Record{}, fmt.Errorf("read session row %d: %w", index+1, err)
		}

		recordID, err := uuid.Parse(row[recordIDIndex])
		if err != nil {
			return []Record{}, fmt.Errorf("cant parse record id: %v", err)
		}

		records = append(records, Record{CompletedAt: completedAt, Duration: duration, ProjectID: projectID, RecordID: recordID})
	}

	return records, nil
}
