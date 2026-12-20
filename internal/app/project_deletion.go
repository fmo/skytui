package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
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

func loadProjectSessionCount(store *session.Store, request projectSessionCountRequested) tea.Cmd {
	return func() tea.Msg {
		records, err := store.LoadForProject(request.projectID)
		return projectSessionCountResult{
			projectID: request.projectID,
			count:     len(records),
			err:       err,
		}
	}
}

func (m *model) confirmProjectDeletion() tea.Cmd {
	picker := &m.projectPicker
	if picker.deleteProject == nil || picker.sessionCountPending {
		return nil
	}
	projectID := picker.deleteProject.ID
	if m.session != nil && m.session.Status() != timer.Completed && m.sessionProjectID == projectID {
		picker.err = fmt.Errorf("Cannot delete the project of a running or paused session")
		return nil
	}
	configuredProject := m.settings != nil && m.settings.LoadActiveProjectID() == projectID
	if m.activeProject.ID == projectID || configuredProject {
		picker.err = fmt.Errorf("Select another project before deleting this one.")
		return nil
	}

	picker.deletionPending = true
	picker.err = nil
	return deleteProject(m.sessionStore, m.projectStore, projectID)
}

func deleteProject(sessions *session.Store, projects *project.Store, projectID string) tea.Cmd {
	return func() tea.Msg {
		result := projectDeletionResult{projectID: projectID}
		result.err = projects.DeleteAfterBackup(projectID, func() error {
			if err := sessions.UnassignProject(projectID); err != nil {
				return fmt.Errorf("reassign project sessions: %w", err)
			}
			result.historyReassigned = true
			return nil
		})
		return result
	}
}
