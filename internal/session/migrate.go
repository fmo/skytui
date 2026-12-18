package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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

func migrate(path string, rows [][]string) error {
	clonedRows := slices.Clone(rows)

	migrated := false

	for ind, row := range rows {
		switch len(row) {
		case 2:
			rows[ind] = []string{row[0], row[1], "Unassigned", uuid.New().String()}
			migrated = true
		case 3:
			rows[ind] = []string{row[0], row[1], row[2], uuid.New().String()}
			migrated = true
		}
	}

	if !migrated {
		return nil
	}

	if err := validateBeforeMigrate(rows); err != nil {
		return err
	}

	sessionsDir := filepath.Dir(path)

	if _, err := csvio.CreateBackup("sessions-migration", sessionsDir, clonedRows); err != nil {
		return fmt.Errorf("cant create sessions backup: %w", err)
	}

	tmpFile, err := csvio.CreateTemp("migrate-tmp", sessionsDir, rows)
	if err != nil {
		return fmt.Errorf("cant create migration template file: %w", err)
	}

	if err := os.Rename(tmpFile.Name(), path); err != nil {
		csvio.CleanupFile(tmpFile)
		return fmt.Errorf("cant over write tmp file: %w", err)
	}

	return nil
}
