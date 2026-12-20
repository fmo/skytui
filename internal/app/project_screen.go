package app

import (
	"fmt"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/timer"
)

func (m *model) updateProjectScreen(msg tea.Msg) tea.Cmd {
	picker := &m.projectPicker
	if picker.deletionPending {
		return nil
	}

	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "enter":
			switch {
			case picker.screen == creating:
				return m.createProject()
			case picker.screen == deleteConfirm && picker.selectedButton == deleteButton:
				return m.confirmProjectDeletion()
			}
		case "esc":
			if picker.screen == projectPickerHome && m.session != nil && m.session.Status() == timer.Completed {
				m.screen = dashboardScreen
				return nil
			}
		}
	}

	updated, selected, cmd := picker.Update(msg, m.projects)
	m.projectPicker = updated
	if selected != nil {
		return m.selectProject(*selected)
	}
	return cmd
}

func (m *model) createProject() tea.Cmd {
	picker := &m.projectPicker
	if m.projectStore == nil {
		picker.err = fmt.Errorf("project store is unavailable")
		return nil
	}
	created, err := m.projectStore.Create(picker.input.Value())
	if err != nil {
		picker.err = err
		return nil
	}

	m.projects = append(slices.Clone(m.projects), created)
	picker.finishCreation(len(m.projects) - 1)
	return m.selectProject(created)
}

func (m *model) selectProject(selected project.Project) tea.Cmd {
	if m.settings != nil {
		if err := m.settings.SaveActiveProjectID(selected.ID); err != nil {
			m.projectPicker.err = err
			return nil
		}
	}

	if m.session != nil && m.session.Status() == timer.Completed {
		m.activeProject = selected
		m.screen = dashboardScreen
		return nil
	}

	return m.startFocusSession(selected, time.Now())
}
