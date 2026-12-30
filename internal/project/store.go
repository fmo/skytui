package project

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"uuid"
)

var (
	ErrNameRequired = errors.New("project name is required")
	ErrNameExists   = errors.New("project name already exists")
	ErrNotFound     = errors.New("project not found")
)

const selectProjects = "SELECT id, name, active FROM projects ORDER BY sequence"

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(name string) (Project, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Project{}, ErrNameRequired
	}

	tx, err := s.db.Begin()
	if err != nil {
		return Project{}, fmt.Errorf("begin project creation: %w", err)
	}
	defer tx.Rollback()

	projects, err := readProjects(tx.Query(selectProjects))
	if err != nil {
		return Project{}, err
	}
	for _, project := range projects {
		if strings.EqualFold(project.Name, name) {
			return Project{}, ErrNameExists
		}
	}

	created := Project{ID: uuid.New().String(), Name: name}
	if _, err := tx.Exec("INSERT INTO projects (id, name) VALUES (?, ?)", created.ID, created.Name); err != nil {
		return Project{}, fmt.Errorf("insert project: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Project{}, fmt.Errorf("commit project creation: %w", err)
	}
	return created, nil
}

// SetActive makes the given project the only active project.
func (s *Store) SetActive(projectID string) error {
	id, err := ParseID(projectID)
	if err != nil {
		return err
	}

	result, err := s.db.Exec(`
		UPDATE projects SET active = (id = ?)
		WHERE EXISTS (SELECT 1 FROM projects WHERE id = ?)
	`, id, id)
	if err != nil {
		return fmt.Errorf("set active project: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) Load() ([]Project, error) {
	return readProjects(s.db.Query(selectProjects))
}

func readProjects(rows *sql.Rows, err error) ([]Project, error) {
	if err != nil {
		return nil, fmt.Errorf("load projects: %w", err)
	}
	defer rows.Close()

	projects := []Project{}
	for rows.Next() {
		var project Project
		if err := rows.Scan(&project.ID, &project.Name, &project.Active); err != nil {
			return nil, fmt.Errorf("read project: %w", err)
		}
		project.ID, err = ParseID(project.ID)
		if err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}
