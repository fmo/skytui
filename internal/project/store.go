package project

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"uuid"

	"github.com/fmo/skytui/v2/internal/csvio"
)

var (
	ErrNameRequired = errors.New("project name is required")
	ErrNameExists   = errors.New("project name already exists")
	ErrNotFound     = errors.New("project not found")
)

type Store struct {
	mu   sync.RWMutex
	path string
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Create(name string) (Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name = strings.TrimSpace(name)
	if name == "" {
		return Project{}, ErrNameRequired
	}

	projects, _, err := load(s.path)
	if err != nil {
		return Project{}, err
	}

	if !isUniqueName(projects, name) {
		return Project{}, ErrNameExists
	}

	project := Project{ID: uuid.New().String(), Name: name}

	if err := csvio.Append(s.path, projectCSVRow(project)); err != nil {
		return Project{}, fmt.Errorf("cant create the project: %w", err)
	}

	return project, nil
}

// SetActive makes the given project the only active project.
func (s *Store) SetActive(projectID string) error {
	id, err := ParseID(projectID)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	projects, _, err := load(s.path)
	if err != nil {
		return err
	}

	selected := slices.IndexFunc(projects, func(p Project) bool { return p.ID == id })
	if selected < 0 {
		return ErrNotFound
	}

	rows := make([][]string, 0, len(projects))
	for index, p := range projects {
		p.Active = index == selected
		rows = append(rows, projectCSVRow(p))
	}

	return csvio.ReplaceRows(s.path, "projects-tmp", rows)
}

func (s *Store) Delete(projectID string) error {
	return s.DeleteAfterBackup(projectID, nil)
}

// DeleteAfterBackup runs prepare after backing up projects, but before removing
// the project. If prepare fails, the project file remains unchanged.
// The callback runs with the store locked and must not call this store's methods.
func (s *Store) DeleteAfterBackup(projectID string, prepare func() error) error {
	id, err := ParseID(projectID)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	projects, originalRows, err := load(s.path)
	if err != nil {
		return err
	}

	index := slices.IndexFunc(projects, func(p Project) bool { return p.ID == id })
	if index < 0 {
		return ErrNotFound
	}

	remaining := slices.Delete(projects, index, index+1)

	rows := make([][]string, 0, len(remaining))
	for _, p := range remaining {
		rows = append(rows, projectCSVRow(p))
	}

	if err := csvio.ReplaceWithBackup(s.path, "projects-delete", "projects-tmp", originalRows, rows, prepare); err != nil {
		return fmt.Errorf("cant replace: %w", err)
	}

	return nil
}

// Load reads the current projects from disk.
func (s *Store) Load() ([]Project, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	projects, _, err := load(s.path)
	return projects, err
}

func load(path string) ([]Project, [][]string, error) {
	rows, err := csvio.ReadRows(path)
	if errors.Is(err, os.ErrNotExist) {
		return []Project{}, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("read project store: %w", err)
	}

	projects, err := parseProjectRows(rows)
	if err != nil {
		return nil, nil, err
	}

	return projects, rows, nil
}

func isUniqueName(projects []Project, name string) bool {
	for _, project := range projects {
		if strings.EqualFold(project.Name, name) {
			return false
		}
	}

	return true
}
