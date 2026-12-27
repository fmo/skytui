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

type projectsLoadedMsg struct {
	projects []project.Project
	err      error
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
	loadErr   error
}

func (m model) openProjects() (model, tea.Cmd) {
	m.page = projectsPage
	m.projectPage = projectsPageModel{subpage: projectsHome}
	return m, loadProjects(m.projectStore)
}

func (m model) updateProjects(msg tea.Msg) (model, tea.Cmd) {
	if m.projectPage.subpage == projectsAdd {
		return m.updateAddProject(msg)
	}

	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "a":
			input := textinput.New()
			input.Prompt = "Project name: "
			cmd := input.Focus()
			m.projectPage.subpage = projectsAdd
			m.projectPage.nameInput = input
			return m, cmd
		case "esc":
			m.page = dashboardPage
		}
	}

	return m, nil
}

func (m model) updateAddProject(msg tea.Msg) (model, tea.Cmd) {
	if m.projectPage.saving {
		return m, nil
	}

	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			m.projectPage.nameInput.Blur()
			return m.openProjects()
		case "enter":
			name := m.projectPage.nameInput.Value()
			m.projectPage.nameInput.Blur()
			m.projectPage.saving = true
			m.projectPage.message = "Saving project..."
			return m, createProject(m.projectStore, name)
		}
	}

	var cmd tea.Cmd
	m.projectPage.nameInput, cmd = m.projectPage.nameInput.Update(msg)
	return m, cmd
}

func loadProjects(store *project.Store) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return projectsLoadedMsg{err: errors.New("project store is unavailable")}
		}
		projects, err := store.Load()
		return projectsLoadedMsg{projects: projects, err: err}
	}
}

func (m model) applyProjectsLoaded(msg projectsLoadedMsg) model {
	m.projectPage.loadErr = msg.err
	if msg.err == nil {
		m.projects = msg.projects
	}
	return m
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
	m.projectPage.saving = false
	if msg.err != nil {
		m.projectPage.message = msg.err.Error()
	} else {
		m.projectPage.nameInput.Reset()
		m.projectPage.message = "Created project: " + msg.project.Name
	}

	cmd := m.projectPage.nameInput.Focus()
	return m, cmd
}
