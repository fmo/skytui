package project

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/fmo/skytui/internal/csvio"
)

var (
	ErrNameRequired = errors.New("project name is required")
	ErrNameExists   = errors.New("project name already exists")
	ErrNotFound     = errors.New("project not found")
)

type Store struct {
	mu       sync.RWMutex
	path     string
	projects []Project
}

func NewStore(path string) (*Store, error) {
	projects, _, err := load(path)
	if err != nil {
		return nil, err
	}

	return &Store{path: path, projects: projects}, nil
}

func (s *Store) Create(name string) (Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name = strings.TrimSpace(name)
	if name == "" {
		return Project{}, ErrNameRequired
	}
	if !isUniqueName(s.projects, name) {
		return Project{}, ErrNameExists
	}

	id, err := newID()
	if err != nil {
		return Project{}, fmt.Errorf("generate project ID: %w", err)
	}
	project := Project{ID: id, Name: name}

	if err := csvio.Append(s.path, projectCSVRow(project)); err != nil {
		return Project{}, fmt.Errorf("cant create the project: %w", err)
	}

	s.projects = append(s.projects, project)
	return project, nil
}

func (s *Store) Delete(projectID string) error {
	return s.DeleteAfterBackup(projectID, nil)
}

// DeleteAfterBackup runs prepare after backing up projects, but before removing
// the project. If prepare fails, the project file and list remain unchanged.
// The callback runs with the store locked and must not call this store's methods.
func (s *Store) DeleteAfterBackup(projectID string, prepare func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	projects, originalRows, err := load(s.path)
	if err != nil {
		return err
	}

	index := slices.IndexFunc(projects, func(p Project) bool { return p.ID == projectID })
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

	s.projects = remaining

	return nil
}

func (s *Store) List() []Project {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return slices.Clone(s.projects)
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

func newID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}
