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
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize SQLite database: %w", err)
	}

	return db, nil
}
