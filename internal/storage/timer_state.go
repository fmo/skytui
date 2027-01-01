package storage

import (
	"database/sql"
	"errors"
	"fmt"
)

type TimerStateStore struct {
	db *sql.DB
}

func NewTimerStateStore(db *sql.DB) *TimerStateStore {
	return &TimerStateStore{db: db}
}

func (s *TimerStateStore) LoadCompletedPomodoros() (int, error) {
	var count int
	err := s.db.QueryRow("SELECT completed_pomodoros FROM timer_state WHERE id = 1").Scan(&count)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("load cycle progress: %w", err)
	}
	return count, nil
}

func (s *TimerStateStore) SaveCompletedPomodoros(count int) error {
	_, err := s.db.Exec(`
		INSERT INTO timer_state (id, completed_pomodoros)
		VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET completed_pomodoros = excluded.completed_pomodoros
	`, count)
	if err != nil {
		return fmt.Errorf("save cycle progress: %w", err)
	}
	return nil
}
