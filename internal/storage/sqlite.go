package storage

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS projects (
	sequence INTEGER PRIMARY KEY,
	id TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	active INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS sessions (
	sequence INTEGER PRIMARY KEY,
	id TEXT NOT NULL UNIQUE,
	completed_at TEXT NOT NULL,
	duration_ns INTEGER NOT NULL,
	project_id TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS timer_state (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	completed_pomodoros INTEGER NOT NULL CHECK (completed_pomodoros >= 0)
);
`

const pausedFocusMigration = `
ALTER TABLE timer_state ADD COLUMN session_duration_ns INTEGER NOT NULL DEFAULT 0;
ALTER TABLE timer_state ADD COLUMN session_remaining_ns INTEGER NOT NULL DEFAULT 0;
ALTER TABLE timer_state ADD COLUMN session_project_id TEXT NOT NULL DEFAULT '';
PRAGMA user_version = 1;
`

const focusDeadlineMigration = `
ALTER TABLE timer_state ADD COLUMN session_deadline TEXT NOT NULL DEFAULT '';
PRAGMA user_version = 2;
`

const sessionKindMigration = `
ALTER TABLE timer_state ADD COLUMN session_kind INTEGER NOT NULL DEFAULT 0 CHECK (session_kind IN (0, 1, 2));
PRAGMA user_version = 3;
`

const optionalSessionProjectMigration = `
ALTER TABLE sessions ALTER COLUMN project_id DROP NOT NULL;
PRAGMA user_version = 4;
`

func Open(path string) (*sql.DB, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open database file: %w", err)
	}
	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("close database file: %w", err)
	}

	location := url.URL{Path: filepath.ToSlash(path)}
	dsn := "file:" + location.EscapedPath() + "?_pragma=busy_timeout(5000)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open SQLite database: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := initializeSchema(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize SQLite database: %w", err)
	}

	return db, nil
}

func initializeSchema(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(schema); err != nil {
		return err
	}
	var version int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == 0 {
		if _, err := tx.Exec(pausedFocusMigration); err != nil {
			return err
		}
	}
	if version < 2 {
		if _, err := tx.Exec(focusDeadlineMigration); err != nil {
			return err
		}
	}
	if version < 3 {
		if _, err := tx.Exec(sessionKindMigration); err != nil {
			return err
		}
	}
	if version < 4 {
		if _, err := tx.Exec(optionalSessionProjectMigration); err != nil {
			return err
		}
	}
	return tx.Commit()
}
