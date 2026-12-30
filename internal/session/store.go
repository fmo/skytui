package session

import (
	"database/sql"
	"fmt"
	"time"
	"uuid"

	"github.com/fmo/skytui/v2/internal/project"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Append(completedAt time.Time, duration time.Duration, projectID string) error {
	id, err := project.ParseID(projectID)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(`
		INSERT INTO sessions (id, completed_at, duration_ns, project_id)
		VALUES (?, ?, ?, ?)
	`, uuid.New().String(), completedAt.Format(time.RFC3339Nano), duration.Nanoseconds(), id)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

func (s *Store) Load() ([]Record, error) {
	rows, err := s.db.Query("SELECT id, completed_at, duration_ns, project_id FROM sessions ORDER BY sequence")
	if err != nil {
		return nil, fmt.Errorf("load sessions: %w", err)
	}
	defer rows.Close()

	records := []Record{}
	for rows.Next() {
		var id, completedAt, projectID string
		var duration time.Duration
		if err := rows.Scan(&id, &completedAt, &duration, &projectID); err != nil {
			return nil, fmt.Errorf("read session: %w", err)
		}
		recordID, err := uuid.Parse(id)
		if err != nil {
			return nil, fmt.Errorf("read session ID: %w", err)
		}
		finished, err := time.Parse(time.RFC3339Nano, completedAt)
		if err != nil {
			return nil, fmt.Errorf("read session completion time: %w", err)
		}
		projectID, err = project.ParseID(projectID)
		if err != nil {
			return nil, err
		}
		records = append(records, Record{
			RecordID:    recordID,
			CompletedAt: finished,
			Duration:    duration,
			ProjectID:   projectID,
		})
	}
	return records, rows.Err()
}
