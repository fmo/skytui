package app

import (
	"log/slog"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
)

type projectFilterOption struct {
	label  string
	filter session.Filter
}

type projectFilterPicker struct {
	options      []projectFilterOption
	cursor       int
	returnScreen screen
}

func newProjectFilterPicker(projects []project.Project, selected session.Filter, projectFilterReturnScreen screen) projectFilterPicker {
	options := make([]projectFilterOption, 0, len(projects)+2)
	options = append(options, projectFilterOption{
		label:  "All Projects",
		filter: session.Filter{Mode: session.AllProjects},
	})
	for _, project := range projects {
		options = append(options, projectFilterOption{
			label: project.Name,
			filter: session.Filter{
				Mode:      session.OneProject,
				ProjectID: project.ID,
			},
		})
	}
	options = append(options, projectFilterOption{
		label:  "Unassigned",
		filter: session.Filter{Mode: session.Unassigned},
	})

	cursor := 0
	for index, option := range options {
		if option.filter == selected {
			cursor = index
			break
		}
	}

	return projectFilterPicker{options: options, cursor: cursor, returnScreen: projectFilterReturnScreen}
}

func (m *model) updateProjectFilter(msg tea.Msg) tea.Cmd {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	switch key.String() {
	case "esc":
		m.screen = m.projectFilterPicker.returnScreen
		return nil
	case "q":
		slog.Info("closing the application")
		return tea.Quit
	}

	picker, selected := m.projectFilterPicker.Update(key)
	m.projectFilterPicker = picker
	if selected == nil {
		return nil
	}
	m.projectFilter = *selected
	m.screen = picker.returnScreen
	return loadSessions()
}

func (p projectFilterPicker) Update(msg tea.Msg) (projectFilterPicker, *session.Filter) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return p, nil
	}

	switch key.String() {
	case "up", "k":
		p.cursor = max(0, p.cursor-1)
	case "down", "j":
		p.cursor = min(len(p.options)-1, p.cursor+1)
	case "enter":
		selected := p.options[p.cursor].filter
		return p, &selected
	}

	return p, nil
}
