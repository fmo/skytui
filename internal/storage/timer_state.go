package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type PausedFocus struct {
	Duration  time.Duration
	Remaining time.Duration
	ProjectID string
}

type TimerState struct {
	CompletedPomodoros int
	PausedFocus        PausedFocus
}

type TimerStateStore struct {
	db *sql.DB
}

func NewTimerStateStore(db *sql.DB) *TimerStateStore {
	return &TimerStateStore{db: db}
}

func (s *TimerStateStore) Load() (TimerState, error) {
	var state TimerState
	err := s.db.QueryRow(`
		SELECT completed_pomodoros, session_duration_ns, session_remaining_ns, session_project_id
		FROM timer_state WHERE id = 1
	`).Scan(&state.CompletedPomodoros, &state.PausedFocus.Duration, &state.PausedFocus.Remaining, &state.PausedFocus.ProjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return TimerState{}, nil
	}
	if err != nil {
		return TimerState{}, fmt.Errorf("load timer state: %w", err)
	}
	return state, nil
}

func (s *TimerStateStore) Save(state TimerState) error {
	paused := state.PausedFocus
	_, err := s.db.Exec(`
		INSERT INTO timer_state (id, completed_pomodoros, session_duration_ns, session_remaining_ns, session_project_id)
		VALUES (1, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			completed_pomodoros = excluded.completed_pomodoros,
			session_duration_ns = excluded.session_duration_ns,
			session_remaining_ns = excluded.session_remaining_ns,
			session_project_id = excluded.session_project_id
	`, state.CompletedPomodoros, paused.Duration.Nanoseconds(), paused.Remaining.Nanoseconds(), paused.ProjectID)
	if err != nil {
		return fmt.Errorf("save timer state: %w", err)
	}
	return nil
}
