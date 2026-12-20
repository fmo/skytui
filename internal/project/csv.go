package project

import (
	"fmt"
	"strings"
)

func parseProjectRows(rows [][]string) ([]Project, error) {
	projects := make([]Project, 0, len(rows))
	ids := make(map[string]struct{}, len(rows))
	for index, row := range rows {
		if len(row) != 2 {
			return nil, fmt.Errorf("read project row %d: expected 2 fields, got %d", index+1, len(row))
		}

		project := Project{ID: row[0], Name: strings.TrimSpace(row[1])}
		if project.ID == "" {
			return nil, fmt.Errorf("read project row %d: project ID is required", index+1)
		}
		if project.Name == "" {
			return nil, fmt.Errorf("read project row %d: %w", index+1, ErrNameRequired)
		}
		if _, exists := ids[project.ID]; exists {
			return nil, fmt.Errorf("read project row %d: duplicate project ID %q", index+1, project.ID)
		}
		if !isUniqueName(projects, project.Name) {
			return nil, fmt.Errorf("read project row %d: %w", index+1, ErrNameExists)
		}

		ids[project.ID] = struct{}{}
		projects = append(projects, project)
	}

	return projects, nil
}

func projectCSVRow(project Project) []string {
	return []string{project.ID, project.Name}
}
