package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/history"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/service"
)

type projectDeletionResult struct {
	projectID         string
	historyReassigned bool
	err               error
}

type projectSessionCountRequested struct {
	projectID string
}

type projectSessionCountResult struct {
	projectID string
	count     int
	err       error
}

func loadProjectSessionCount(store *history.Store, request projectSessionCountRequested) tea.Cmd {
	return func() tea.Msg {
		records, err := store.LoadForProject(request.projectID)
		return projectSessionCountResult{
			projectID: request.projectID,
			count:     len(records),
			err:       err,
		}
	}
}

func deleteProject(sessions *history.Store, projects *project.Store, projectID string) tea.Cmd {
	return func() tea.Msg {
		reassigned, err := service.DeleteProject(sessions, projects, projectID)
		return projectDeletionResult{
			projectID:         projectID,
			historyReassigned: reassigned,
			err:               err,
		}
	}
}
