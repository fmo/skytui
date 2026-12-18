package project

import (
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

	if err := csvio.Append(s.path, []string{project.ID, project.Name}); err != nil {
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
		rows = append(rows, []string{p.ID, p.Name})
	}

	if _, err := csvio.CreateBackup("projects-delete", filepath.Dir(s.path), originalRows); err != nil {
		return fmt.Errorf("back up projects before deletion: %w", err)
	}
	if prepare != nil {
		if err := prepare(); err != nil {
			return err
		}
	}

	tmp, err := os.CreateTemp(filepath.Dir(s.path), "projects-tmp-*.csv")
	if err != nil {
		return fmt.Errorf("create project replacement: %w", err)
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	if err := csv.NewWriter(tmp).WriteAll(rows); err != nil {
		return fmt.Errorf("write project replacement: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close project replacement: %w", err)
	}
	if err := os.Rename(tmp.Name(), s.path); err != nil {
		return fmt.Errorf("replace project store: %w", err)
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

	projects := make([]Project, 0, len(rows))
	ids := make(map[string]struct{}, len(rows))
	for index, row := range rows {
		if len(row) != 2 {
			return nil, nil, fmt.Errorf("read project row %d: expected 2 fields, got %d", index+1, len(row))
		}

		project := Project{ID: row[0], Name: strings.TrimSpace(row[1])}
		if project.ID == "" {
			return nil, nil, fmt.Errorf("read project row %d: project ID is required", index+1)
		}
		if project.Name == "" {
			return nil, nil, fmt.Errorf("read project row %d: %w", index+1, ErrNameRequired)
		}
		if _, exists := ids[project.ID]; exists {
			return nil, nil, fmt.Errorf("read project row %d: duplicate project ID %q", index+1, project.ID)
		}
		if !isUniqueName(projects, project.Name) {
			return nil, nil, fmt.Errorf("read project row %d: %w", index+1, ErrNameExists)
		}

		ids[project.ID] = struct{}{}
		projects = append(projects, project)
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
