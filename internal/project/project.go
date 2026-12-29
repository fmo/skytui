package project

import (
	"fmt"
	"strings"
	"uuid"
)

type Project struct {
	ID     string
	Name   string
	Active bool
}

// ParseID validates a project ID and returns its canonical UUID string.
func ParseID(value string) (string, error) {
	id, err := uuid.Parse(strings.TrimSpace(value))
	if err != nil {
		return "", fmt.Errorf("invalid project ID %q: %w", value, err)
	}
	if id == uuid.Nil() {
		return "", fmt.Errorf("invalid project ID %q: nil UUID", value)
	}
	return id.String(), nil
}

func ProjectNameLookup(projects []Project) func(string) (string, bool) {
	projectNames := make(map[string]string, len(projects))
	for _, project := range projects {
		projectNames[project.ID] = project.Name
	}

	return func(projectID string) (string, bool) {
		name, ok := projectNames[projectID]
		return name, ok
	}
}
