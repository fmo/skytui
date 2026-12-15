package history

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"uuid"
)

type Store struct {
	path string
	mu   sync.Mutex
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Append(completedAt time.Time, duration time.Duration, projectID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		return fmt.Errorf("project ID is required")
	}

	file, err := os.OpenFile(s.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()

	recordID := uuid.New()

	csvWriter := csv.NewWriter(file)
	if err := csvWriter.Write([]string{completedAt.Format(time.RFC3339Nano), duration.String(), projectID, recordID.String()}); err != nil {
		return err
	}
	csvWriter.Flush()

	if err := csvWriter.Error(); err != nil {
		return err
	}

	return file.Close()
}

func (s *Store) Load() ([]Record, error) {
	rows, err := readCSVRows(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Record{}, nil
		}
		return []Record{}, err
	}

	if err := migrate(s.path, rows); err != nil {
		return []Record{}, err
	}

	return parseRecords(rows)
}

func parseRecords(rows [][]string) ([]Record, error) {
	records := make([]Record, 0, len(rows))
	for index, row := range rows {
		if len(row) != 4 {
			return []Record{}, fmt.Errorf("read session row %d: expected 4 fields, got %d", index+1, len(row))
		}

		completedAt, err := time.Parse(time.RFC3339Nano, row[0])
		if err != nil {
			return []Record{}, fmt.Errorf("read session row %d completion time: %w", index+1, err)
		}

		duration, err := time.ParseDuration(row[1])
		if err != nil {
			return []Record{}, fmt.Errorf("read session row %d duration: %w", index+1, err)
		}

		projectID := ""
		projectID = strings.TrimSpace(row[2])
		if projectID == "" {
			return []Record{}, fmt.Errorf("read session row %d: project ID is required", index+1)
		}

		recordID, err := uuid.Parse(row[3])
		if err != nil {
			return []Record{}, fmt.Errorf("cant parse record id: %v", err)
		}

		records = append(records, Record{CompletedAt: completedAt, Duration: duration, ProjectID: projectID, RecordID: recordID})
	}

	return records, nil
}

// LoadForProject returns saved sessions belonging to the given project ID.
func (s *Store) LoadForProject(projectID string) ([]Record, error) {
	records, err := s.Load()
	if err != nil {
		return nil, err
	}
	return FilterRecords(records, Filter{Mode: OneProject, ProjectID: projectID}), nil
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

	for _, row := range rows {
		if len(row) != 4 {
			return errors.New("migration failed due to missing fields.")
		}

		if _, err := time.Parse(time.RFC3339Nano, row[0]); err != nil {
			return fmt.Errorf("created at parsing failed: %w", err)
		}

		if _, err := time.ParseDuration(row[1]); err != nil {
			return fmt.Errorf("duration cant be parsed: %w", err)
		}

		if strings.TrimSpace(row[2]) == "" {
			return errors.New("project should be set")
		}

		if _, err := uuid.Parse(row[3]); err != nil {
			return fmt.Errorf("uuid cant be parsed: %w", err)
		}
	}

	sessionsDir := filepath.Dir(path)

	if _, err := createBackup("sessions-migration", sessionsDir, clonedRows); err != nil {
		return fmt.Errorf("cant create sessions backup: %w", err)
	}

	tmpFile, err := createTemp("migrate-tmp", sessionsDir, rows)
	if err != nil {
		return fmt.Errorf("cant create migration template file: %w", err)
	}

	if err := os.Rename(tmpFile.Name(), path); err != nil {
		cleanupFile(tmpFile)
		return fmt.Errorf("cant over write tmp file: %w", err)
	}

	return nil
}

// Backup creates a recovery copy of the complete stored history and returns its path.
// Missing or empty history returns an empty path without creating a backup.
func (s *Store) Backup() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	records, err := readCSVRows(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", err
	}
	if len(records) == 0 {
		return "", nil
	}

	return createBackup("sessions-manual", filepath.Dir(s.path), records)
}

// UnassignProject backs up history before removing a project's session associations.
func (s *Store) UnassignProject(projectID string) error {
	const backupPrefix = "sessions-before-unassign"

	s.mu.Lock()
	defer s.mu.Unlock()

	if strings.TrimSpace(projectID) == "" {
		return errors.New("project ID is required")
	}

	return rewriteHistoryWithBackup(s.path, backupPrefix, true, func(sessions [][]string) ([][]string, error) {
		if _, err := parseRecords(sessions); err != nil {
			return nil, err
		}

		replacementRows := slices.Clone(sessions)
		changed := false
		for index, row := range sessions {
			if strings.TrimSpace(row[2]) == projectID {
				replacementRows[index] = slices.Clone(row)
				replacementRows[index][2] = "Unassigned"
				changed = true
			}
		}
		if !changed {
			return nil, nil
		}

		return replacementRows, nil
	})
}

func (s *Store) Delete(session string) error {
	const backupPrefix = "sessions-before-delete"

	s.mu.Lock()
	defer s.mu.Unlock()

	return rewriteHistoryWithBackup(s.path, backupPrefix, false, func(sessions [][]string) ([][]string, error) {
		return removeSessionRow(sessions, session)
	})
}

// A nil result from rewriteHistory leaves the original file in place.
func rewriteHistoryWithBackup(path, backupPrefix string, allowMissing bool, rewriteHistory func(sessions [][]string) ([][]string, error)) error {
	sessions, err := readCSVRows(path)
	if err != nil {
		if allowMissing && errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	replacementRows, err := rewriteHistory(sessions)
	if err != nil {
		return err
	}

	if replacementRows == nil {
		return nil
	}

	sessionsDir := filepath.Dir(path)

	if _, err := createBackup(backupPrefix, sessionsDir, sessions); err != nil {
		return fmt.Errorf("cant create sessions backup: %w", err)
	}

	tmpFile, err := createTemp("sessions-tmp", sessionsDir, replacementRows)
	if err != nil {
		return err
	}

	err = os.Rename(tmpFile.Name(), path)
	if err != nil {
		cleanupFile(tmpFile)
		return fmt.Errorf("cant do renaming: %w", err)
	}

	return nil
}

func removeSessionRow(rows [][]string, recordID string) ([][]string, error) {
	newRows := [][]string{}

	found := false

	// TODO: Reject CSV rows with fewer than four fields before accessing row[3].
	for _, row := range rows {
		if row[3] == recordID {
			found = true
			continue
		}

		newRows = append(newRows, row)
	}

	if !found {
		return nil, errors.New("delete record does not exist")
	}

	return newRows, nil
}
