package session

import (
	"slices"
	"time"
	"uuid"
)

const UnassignedProjectID = "Unassigned"

type Record struct {
	CompletedAt time.Time
	Duration    time.Duration
	ProjectID   string
	RecordID    uuid.UUID
}

// Recent returns up to limit records in reverse insertion order.
func Recent(records []Record, limit int) []Record {
	if limit <= 0 {
		return nil
	}

	start := max(0, len(records)-limit)
	recent := slices.Clone(records[start:])
	slices.Reverse(recent)
	return recent
}
