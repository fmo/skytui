package app

import (
	"errors"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/project"
)

type projectCreateResultMsg struct {
	project project.Project
	err     error
}

type projectsSubpage int

const (
	projectsHome projectsSubpage = iota
	projectsAdd
)

type projectsPageModel struct {
	subpage   projectsSubpage
	nameInput textinput.Model
	saving    bool
	message   string
}

func (m model) openProjects() (model, tea.Cmd) {
	m.page = projectsPage
	m.projects = projectsPageModel{subpage: projectsHome}
	return m, nil
}

func (m model) updateProjects(msg tea.Msg) (model, tea.Cmd) {
	if m.projects.subpage == projectsAdd {
		return m.updateAddProject(msg)
	}

	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "a":
			input := textinput.New()
			input.Prompt = "Project name: "
			cmd := input.Focus()
			m.projects = projectsPageModel{subpage: projectsAdd, nameInput: input}
			return m, cmd
		case "esc":
			m.page = dashboardPage
		}
	}

	return m, nil
}

func (m model) updateAddProject(msg tea.Msg) (model, tea.Cmd) {
	if m.projects.saving {
		return m, nil
	}

	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			m.projects.nameInput.Blur()
			return m.openProjects()
		case "enter":
			name := m.projects.nameInput.Value()
			m.projects.nameInput.Blur()
			m.projects.saving = true
			m.projects.message = "Saving project..."
			return m, createProject(m.projectsStore, name)
		}
	}

	var cmd tea.Cmd
	m.projects.nameInput, cmd = m.projects.nameInput.Update(msg)
	return m, cmd
}

func createProject(store *project.Store, name string) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return projectCreateResultMsg{err: errors.New("project store is unavailable")}
		}
		created, err := store.Create(name)
		return projectCreateResultMsg{project: created, err: err}
	}
}

func (m model) applyProjectCreateResult(msg projectCreateResultMsg) (model, tea.Cmd) {
	m.projects.saving = false
	if msg.err != nil {
		m.projects.message = msg.err.Error()
	} else {
		m.projects.nameInput.Reset()
		m.projects.message = "Created project: " + msg.project.Name
	}

	cmd := m.projects.nameInput.Focus()
	return m, cmd
}
