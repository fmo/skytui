package app

import (
	"fmt"
	"slices"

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

func (p projectPicker) awaitingSessionCount(projectID string) bool {
	return p.screen == deleteConfirm && p.sessionCountPending && p.deleteProject != nil &&
		p.deleteProject.ID == projectID
}

func (m *model) applyProjectSessionCount(result projectSessionCountResult) {
	picker := &m.projectPicker
	if !picker.awaitingSessionCount(result.projectID) {
		return
	}
	picker.sessionCountPending = false
	if result.err != nil {
		picker.screen = projectPickerHome
		picker.deleteProject = nil
		picker.err = fmt.Errorf("Load sessions before project deletion: %w", result.err)
		return
	}
	picker.sessionNumber = result.count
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

func (m *model) applyProjectDeletionResult(result projectDeletionResult) tea.Cmd {
	picker := &m.projectPicker
	if !picker.deletionPending || picker.deleteProject == nil || picker.deleteProject.ID != result.projectID {
		return nil
	}
	picker.deletionPending = false
	if result.err != nil {
		picker.err = fmt.Errorf("Project deletion failed: %w", result.err)
		if result.historyReassigned {
			picker.err = fmt.Errorf("Sessions are now Unassigned, but project deletion failed: %w", result.err)
			return func() tea.Msg { return loadSessionsMsg{refreshHistory: true} }
		}
		return nil
	}
	name := picker.deleteProject.Name
	projects, err := m.projectStore.Load()
	if err != nil {
		projects = slices.DeleteFunc(slices.Clone(m.projects), func(p project.Project) bool { return p.ID == result.projectID })
	}
	m.projects = projects
	m.projectPicker = newProjectPicker(m.projects, m.activeProject.ID)
	m.projectPicker.deletionMessage = fmt.Sprintf("Deleted %s. Saved sessions are Unassigned.", name)
	if err != nil {
		m.projectPicker.err = fmt.Errorf("reload projects after deletion: %w", err)
	}
	if m.projectFilter.Mode == session.OneProject && m.projectFilter.ProjectID == result.projectID {
		m.projectFilter = session.Filter{Mode: session.AllProjects}
	}
	m.projectFilterPicker = newProjectFilterPicker(m.projects, m.projectFilter, m.projectFilterPicker.returnScreen)
	return func() tea.Msg { return loadSessionsMsg{refreshHistory: true} }
}
