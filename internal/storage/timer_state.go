package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/fmo/skytui/v2/internal/timer"
)

type SessionSnapshot struct {
	Kind      timer.Kind
	Duration  time.Duration
	Remaining time.Duration
	ProjectID string
	Deadline  time.Time
}

type TimerState struct {
	CompletedPomodoros int
	Session            SessionSnapshot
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
	session := &state.Session
	var deadline string
	err := db.QueryRow(`
		SELECT completed_pomodoros, session_kind, session_duration_ns, session_remaining_ns, session_project_id, session_deadline
		FROM timer_state WHERE id = 1
	`).Scan(&state.CompletedPomodoros, &session.Kind, &session.Duration, &session.Remaining, &session.ProjectID, &deadline)
	if errors.Is(err, sql.ErrNoRows) {
		return TimerState{}, nil
	}
	if err != nil {
		return TimerState{}, fmt.Errorf("load timer state: %w", err)
	}
	if deadline != "" {
		session.Deadline, err = time.Parse(time.RFC3339Nano, deadline)
		if err != nil {
			return TimerState{}, fmt.Errorf("parse saved deadline: %w", err)
		}
	}
	return state, nil
}

func (s *TimerStateStore) Save(state TimerState) error {
	return saveTimerState(s.db, state)
}

func saveTimerState(db sqlExecutor, state TimerState) error {
	session := state.Session
	deadline := ""
	if !session.Deadline.IsZero() {
		deadline = session.Deadline.UTC().Format(time.RFC3339Nano)
	}
	_, err := db.Exec(`
		INSERT INTO timer_state (
			id, completed_pomodoros, session_kind, session_duration_ns, session_remaining_ns, session_project_id, session_deadline
		)
		VALUES (1, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			completed_pomodoros = excluded.completed_pomodoros,
			session_kind = excluded.session_kind,
			session_duration_ns = excluded.session_duration_ns,
			session_remaining_ns = excluded.session_remaining_ns,
			session_project_id = excluded.session_project_id,
			session_deadline = excluded.session_deadline
	`, state.CompletedPomodoros, session.Kind, session.Duration.Nanoseconds(), session.Remaining.Nanoseconds(), session.ProjectID, deadline)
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
	finished := state.Session
	if finished.Duration <= 0 || finished.Deadline.IsZero() || finished.Deadline.After(now) {
		return state, nil
	}

	switch finished.Kind {
	case timer.Focus:
		state.CompletedPomodoros++
	case timer.LongBreak:
		state.CompletedPomodoros = 0
	}
	state.Session = SessionSnapshot{}
	if err := saveCompletedSession(tx, state, finished); err != nil {
		return TimerState{}, err
	}
	if err := tx.Commit(); err != nil {
		return TimerState{}, err
	}
	return state, nil
}

func (s *TimerStateStore) SaveCompletedFocus(previous, state TimerState, focus SessionSnapshot) error {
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
	if err := saveCompletedSession(tx, state, focus); err != nil {
		return err
	}
	return tx.Commit()
}

func saveCompletedSession(tx *sql.Tx, state TimerState, finished SessionSnapshot) error {
	if finished.Kind == timer.Focus && finished.ProjectID != "" {
		if err := AppendSession(tx, finished.Deadline.Local(), finished.Duration, finished.ProjectID); err != nil {
			return err
		}
	}
	return saveTimerState(tx, state)
}
