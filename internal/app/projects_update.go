package app

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type projectsPageModel struct {
	nameInput textinput.Model
}

func (m model) openProjects() (model, tea.Cmd) {
	input := textinput.New()
	input.Prompt = "Project name: "
	cmd := input.Focus()

	m.page = projectsPage
	m.projects = projectsPageModel{nameInput: input}
	return m, cmd
}

func (m model) updateProjects(msg tea.Msg) (model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "esc" {
		m.projects.nameInput.Blur()
		m.page = dashboardPage
		return m, nil
	}

	var cmd tea.Cmd
	m.projects.nameInput, cmd = m.projects.nameInput.Update(msg)
	return m, cmd
}
