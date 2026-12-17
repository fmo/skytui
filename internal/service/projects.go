package service

import (
	"fmt"

	"github.com/fmo/skytui/internal/history"
	"github.com/fmo/skytui/internal/project"
)

func DeleteProject(sessions *history.Store, projects *project.Store, projectID string) (bool, error) {
	reassigned := false

	err := projects.DeleteAfterBackup(projectID, func() error {
		if err := sessions.UnassignProject(projectID); err != nil {
			return fmt.Errorf("reassign project sessions: %w", err)
		}

		reassigned = true
		return nil
	})

	return reassigned, err
}
