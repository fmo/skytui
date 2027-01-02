package storage

import (
	"database/sql"
	"fmt"
	"time"
	"uuid"
)

type sqlExecutor interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func AppendSession(db sqlExecutor, completedAt time.Time, duration time.Duration, projectID string) error {
	_, err := db.Exec(`
		INSERT INTO sessions (id, completed_at, duration_ns, project_id)
		VALUES (?, ?, ?, NULLIF(?, ''))
	`, uuid.New().String(), completedAt.Format(time.RFC3339Nano), duration.Nanoseconds(), projectID)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}
