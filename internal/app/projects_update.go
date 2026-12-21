package app

import (
	"fmt"
	"slices"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/timer"
)

type projectPickerScreen int

const (
	projectPickerHome = iota
	deleteConfirm
	creating
)

type projectPicker struct {
	input               textinput.Model
	cursor              int
	err                 error
	screen              projectPickerScreen
	deleteProject       *project.Project
	sessionNumber       int
	selectedButton      buttons
	deletionPending     bool
	deletionMessage     string
	sessionCountPending bool
}

func newProjectPicker(projects []project.Project, selectedID string) projectPicker {
	input := textinput.New()
	input.Prompt = "Name: "
	input.Placeholder = "Project name"
	input.CharLimit = 60
	input.SetWidth(40)

	cursor := 0
	for index, project := range projects {
		if project.ID == selectedID {
			cursor = index
			break
		}
	}

	return projectPicker{
		input:  input,
		cursor: cursor,
	}
}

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

func (p projectPicker) Update(msg tea.Msg, projects []project.Project) (projectPicker, *project.Project, tea.Cmd) {
	if p.deletionPending {
		return p, nil, nil
	}
	if p.screen == creating {
		p, cmd := p.updateCreation(msg)
		return p, nil, cmd
	}

	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return p, nil, nil
	}

	if p.screen == deleteConfirm {
		switch key.String() {
		case "left":
			p.selectedButton = escButton
		case "right":
			p.selectedButton = deleteButton
		case "esc", "enter":
			if key.String() == "enter" && p.selectedButton != escButton {
				return p, nil, nil
			}
			p.screen = projectPickerHome
			p.deleteProject = nil
			p.sessionNumber = 0
			p.sessionCountPending = false
			p.selectedButton = escButton
		}
		return p, nil, nil
	}

	switch key.String() {
	case "q":
		return p, nil, tea.Quit
	case "d":
		if len(projects) == 0 {
			return p, nil, nil
		}

		selected := projects[p.cursor]
		p.screen = deleteConfirm
		p.deleteProject = &selected
		p.selectedButton = escButton
		p.err = nil
		p.deletionMessage = ""
		p.sessionNumber = 0
		p.sessionCountPending = true
		request := projectSessionCountRequested{projectID: p.deleteProject.ID}
		return p, nil, func() tea.Msg { return request }
	case "up", "k":
		p.cursor = max(0, p.cursor-1)
	case "down", "j":
		p.cursor = min(max(0, len(projects)-1), p.cursor+1)
	case "n":
		p.screen = creating
		p.err = nil
		p.input.Reset()
		return p, nil, p.input.Focus()
	case "enter":
		if len(projects) == 0 {
			return p, nil, nil
		}
		selected := projects[p.cursor]
		return p, &selected, nil
	}

	return p, nil, nil
}

func (p projectPicker) updateCreation(msg tea.Msg) (projectPicker, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		p.err = nil
		if key.String() == "esc" {
			p.screen = projectPickerHome
			p.input.Blur()
			return p, nil
		}
	}

	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	return p, cmd
}

func (p *projectPicker) finishCreation(cursor int) {
	p.cursor = cursor
	p.screen = projectPickerHome
	p.err = nil
	p.input.Blur()
}
