package session

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/fmo/skytui/internal/csvio"
)

func validateRow(row []string) error {
	if len(row) != 4 {
		return errors.New("migration failed due to missing fields.")
	}

	if _, err := time.Parse(time.RFC3339Nano, row[completedAtIndex]); err != nil {
		return fmt.Errorf("created at parsing failed: %w", err)
	}

	if _, err := time.ParseDuration(row[durationIndex]); err != nil {
		return fmt.Errorf("duration cant be parsed: %w", err)
	}

	if strings.TrimSpace(row[projectIDIndex]) == "" {
		return errors.New("project should be set")
	}

	if _, err := uuid.Parse(row[recordIDIndex]); err != nil {
		return fmt.Errorf("uuid cant be parsed: %w", err)
	}

	return nil
}

func validateBeforeMigrate(rows [][]string) error {
	for _, row := range rows {
		if err := validateRow(row); err != nil {
			return err
		}
	}

	return nil
}

func migrate(path string, rows [][]string) ([][]string, error) {
	migrated := csvio.Migrate(rows, func(row []string) []string {
		switch len(row) {
		case 2:
			return []string{row[completedAtIndex], row[durationIndex], "Unassigned", uuid.New().String()}
		case 3:
			return []string{row[completedAtIndex], row[durationIndex], row[projectIDIndex], uuid.New().String()}
		default:
			return nil
		}
	})
	if migrated == nil {
		return rows, nil
	}

	if err := validateBeforeMigrate(migrated); err != nil {
		return nil, err
	}
	if err := csvio.ReplaceWithBackup(path, "sessions-migration", "migrate-tmp", rows, migrated, nil); err != nil {
		return nil, fmt.Errorf("migrate sessions: %w", err)
	}

	return migrated, nil
}
