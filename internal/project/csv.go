package project

import (
	"fmt"
	"strconv"
	"strings"
)

func parseProjectRows(rows [][]string) ([]Project, error) {
	projects := make([]Project, 0, len(rows))
	ids := make(map[string]struct{}, len(rows))
	for index, row := range rows {
		if len(row) != 3 {
			return nil, fmt.Errorf("read project row %d: expected 3 fields (id, name, active), got %d", index+1, len(row))
		}

		id, err := ParseID(row[0])
		if err != nil {
			return nil, fmt.Errorf("read project row %d: %w", index+1, err)
		}
		project := Project{ID: id, Name: strings.TrimSpace(row[1])}
		if project.Name == "" {
			return nil, fmt.Errorf("read project row %d: %w", index+1, ErrNameRequired)
		}

		active, err := strconv.ParseBool(strings.TrimSpace(row[2]))
		if err != nil {
			return nil, fmt.Errorf("read project row %d active flag: %w", index+1, err)
		}
		project.Active = active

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
	return []string{project.ID, project.Name, strconv.FormatBool(project.Active)}
}
