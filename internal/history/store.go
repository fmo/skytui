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
	rows, err := readAllCsv(s.path)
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

	records, err := readAllCsv(s.path)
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
	s.mu.Lock()
	defer s.mu.Unlock()

	if strings.TrimSpace(projectID) == "" {
		return errors.New("project ID is required")
	}
	rows, err := readAllCsv(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	if _, err := parseRecords(rows); err != nil {
		return err
	}
	updatedRows := slices.Clone(rows)
	changed := false
	for index, row := range rows {
		if strings.TrimSpace(row[2]) == projectID {
			updatedRows[index] = slices.Clone(row)
			updatedRows[index][2] = "Unassigned"
			changed = true
		}
	}
	if !changed {
		return nil
	}

	dir := filepath.Dir(s.path)
	if _, err := createBackup("sessions-project-delete", dir, rows); err != nil {
		return fmt.Errorf("back up history before unassigning project: %w", err)
	}
	tmpFile, err := createTemp("sessions-tmp", dir, updatedRows)
	if err != nil {
		return err
	}
	if err := os.Rename(tmpFile.Name(), s.path); err != nil {
		cleanupFile(tmpFile)
		return fmt.Errorf("replace history after unassigning project: %w", err)
	}
	return nil
}

func (s *Store) Delete(record string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	records, err := readAllCsv(s.path)
	if err != nil {
		return err
	}

	newRecords, err := deleteRecord(records, record)
	if err != nil {
		return err
	}

	sessionsDir := filepath.Dir(s.path)

	if _, err := createBackup("sessions-delete", sessionsDir, records); err != nil {
		return fmt.Errorf("cant create sessions backup: %w", err)
	}

	var tmpFile *os.File
	if tmpFile, err = createTemp("sessions-tmp", sessionsDir, newRecords); err != nil {
		return err
	}

	err = os.Rename(tmpFile.Name(), s.path)
	if err != nil {
		cleanupFile(tmpFile)
		return fmt.Errorf("cant do renaming: %w", err)
	}

	return nil
}

func deleteRecord(records [][]string, deleteRecord string) ([][]string, error) {
	clonedRecords := slices.Clone(records)

	newRecords := [][]string{}
	deleteRecordExists := false
	for _, r := range clonedRecords {
		if r[3] == deleteRecord {
			deleteRecordExists = true
			continue
		}

		newRecords = append(newRecords, r)
	}

	if !deleteRecordExists {
		return nil, errors.New("delete record does not exist")
	}

	return newRecords, nil
}

func (s *Store) TodaysTotal(records []Record) time.Duration {
	const todaysFormat = "2006-01-02"

	today := time.Now().Format(todaysFormat)

	return sumSessionDurations(records, func(record Record) bool {
		return record.CompletedAt.Format(todaysFormat) == today
	})
}

func (s *Store) ThisWeek(records []Record) time.Duration {
	currentYear, currentWeek := time.Now().ISOWeek()

	return sumSessionDurations(records, func(record Record) bool {
		completeAtYear, completeAtWeek := record.CompletedAt.ISOWeek()

		return currentYear == completeAtYear && currentWeek == completeAtWeek
	})
}

func (s *Store) ThisMonth(records []Record) time.Duration {
	const thisMonthsFormat = "2006-01"

	currentMonth := time.Now().Format(thisMonthsFormat)

	return sumSessionDurations(records, func(record Record) bool {
		return record.CompletedAt.Format(thisMonthsFormat) == currentMonth
	})
}

func (s *Store) AllTime(records []Record) time.Duration {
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
