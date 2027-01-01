package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type FocusSnapshot struct {
	Duration  time.Duration
	Remaining time.Duration
	ProjectID string
	Deadline  time.Time
}

type TimerState struct {
	CompletedPomodoros int
	Focus              FocusSnapshot
}

type TimerStateStore struct {
	db *sql.DB
}

func NewTimerStateStore(db *sql.DB) *TimerStateStore {
	return &TimerStateStore{db: db}
}

func (s *TimerStateStore) Load() (TimerState, error) {
	return loadTimerState(s.db)
}

func loadTimerState(db interface {
	QueryRow(query string, args ...any) *sql.Row
}) (TimerState, error) {
	var state TimerState
	var deadline string
	err := db.QueryRow(`
		SELECT completed_pomodoros, session_duration_ns, session_remaining_ns, session_project_id, session_deadline
		FROM timer_state WHERE id = 1
	`).Scan(&state.CompletedPomodoros, &state.Focus.Duration, &state.Focus.Remaining, &state.Focus.ProjectID, &deadline)
	if errors.Is(err, sql.ErrNoRows) {
		return TimerState{}, nil
	}
	if err != nil {
		return TimerState{}, fmt.Errorf("load timer state: %w", err)
	}
	if deadline != "" {
		state.Focus.Deadline, err = time.Parse(time.RFC3339Nano, deadline)
		if err != nil {
			return TimerState{}, fmt.Errorf("parse saved focus deadline: %w", err)
		}
	}
	return state, nil
}

func (s *TimerStateStore) Save(state TimerState) error {
	return saveTimerState(s.db, state)
}

func saveTimerState(db sqlExecutor, state TimerState) error {
	focus := state.Focus
	deadline := ""
	if !focus.Deadline.IsZero() {
		deadline = focus.Deadline.UTC().Format(time.RFC3339Nano)
	}
	_, err := db.Exec(`
		INSERT INTO timer_state (id, completed_pomodoros, session_duration_ns, session_remaining_ns, session_project_id, session_deadline)
		VALUES (1, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			completed_pomodoros = excluded.completed_pomodoros,
			session_duration_ns = excluded.session_duration_ns,
			session_remaining_ns = excluded.session_remaining_ns,
			session_project_id = excluded.session_project_id,
			session_deadline = excluded.session_deadline
	`, state.CompletedPomodoros, focus.Duration.Nanoseconds(), focus.Remaining.Nanoseconds(), focus.ProjectID, deadline)
	if err != nil {
		return fmt.Errorf("save timer state: %w", err)
	}
	return nil
}

func (s *TimerStateStore) LoadForStartup(now time.Time) (TimerState, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return TimerState{}, err
	}
	defer tx.Rollback()

	state, err := loadTimerState(tx)
	if err != nil {
		return TimerState{}, err
	}
	focus := state.Focus
	if focus.Duration <= 0 || focus.Deadline.IsZero() || focus.Deadline.After(now) {
		return state, nil
	}

	state.CompletedPomodoros++
	state.Focus = FocusSnapshot{}
	if err := saveCompletedFocus(tx, state, focus); err != nil {
		return TimerState{}, err
	}
	if err := tx.Commit(); err != nil {
		return TimerState{}, err
	}
	return state, nil
}

func (s *TimerStateStore) SaveCompletedFocus(previous, state TimerState, focus FocusSnapshot) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stored, err := loadTimerState(tx)
	if err != nil {
		return err
	}
	if stored != previous {
		return errors.New("timer state changed before the completed focus session could be saved")
	}
	if err := saveCompletedFocus(tx, state, focus); err != nil {
		return err
	}
	return tx.Commit()
}

func saveCompletedFocus(tx *sql.Tx, state TimerState, focus FocusSnapshot) error {
	if focus.ProjectID != "" {
		if err := AppendSession(tx, focus.Deadline.Local(), focus.Duration, focus.ProjectID); err != nil {
			return err
		}
	}
	return saveTimerState(tx, state)
}
