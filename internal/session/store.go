package session

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
	"uuid"

	"github.com/fmo/skytui/v2/internal/csvio"
	"github.com/fmo/skytui/v2/internal/project"
)

type Store struct {
	path string
	mu   sync.Mutex
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Append(completedAt time.Time, duration time.Duration, projectID string) error {
	id, err := project.ParseID(projectID)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	return csvio.Append(s.path, []string{completedAt.Format(time.RFC3339Nano), duration.String(), id, uuid.New().String()})
}

func (s *Store) Load() ([]Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rows, err := csvio.ReadRows(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Record{}, nil
		}
		return []Record{}, err
	}

	return parseRecords(rows)
}

// Backup creates a recovery copy of the complete stored history and returns its path.
// Missing or empty history returns an empty path without creating a backup.
func (s *Store) Backup() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	records, err := csvio.ReadRows(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", err
	}
	if len(records) == 0 {
		return "", nil
	}

	return csvio.CreateBackup("sessions-manual", filepath.Dir(s.path), records)
}

func (s *Store) Delete(recordID string) error {
	const backupPrefix = "sessions-before-delete"

	s.mu.Lock()
	defer s.mu.Unlock()

	return rewriteHistoryWithBackup(s.path, backupPrefix, func(rows [][]string) ([][]string, error) {
		remaining, err := csvio.RemoveRowsByValue(rows, recordIDIndex, recordID)
		if err != nil {
			return nil, err
		}
		if len(remaining) == len(rows) {
			return nil, errors.New("delete record does not exist")
		}
		return remaining, nil
	})
}

// A nil result from rewriteHistory leaves the original file in place.
func rewriteHistoryWithBackup(path, backupPrefix string, rewriteHistory func(sessions [][]string) ([][]string, error)) error {
	originalRows, err := csvio.ReadRows(path)
	if err != nil {
		return err
	}

	replacementRows, err := rewriteHistory(originalRows)
	if err != nil {
		return err
	}

	if replacementRows == nil {
		return nil
	}

	return csvio.ReplaceWithBackup(path, backupPrefix, "sessions-tmp", originalRows, replacementRows, nil)
}
