package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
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

func (p projectFilterPicker) View(terminalWidth int, kind timer.Kind) string {
	width := layout.PanelWidth(terminalWidth)
	contentWidth := layout.ContentWidth(width)
	rows := []string{lipgloss.NewStyle().Bold(true).Render("Filter Project"), ""}
	for index, option := range p.options {
		prefix := "  "
		style := lipgloss.NewStyle()
		if index == p.cursor {
			prefix = "> "
			style = style.Bold(true).Foreground(layout.SessionColor(kind))
		}
		rows = append(rows, style.Render(prefix+layout.Truncate(option.label, max(1, contentWidth-2))))
	}
	rows = append(rows, "", lipgloss.NewStyle().Foreground(layout.MutedColor()).Render("[Enter] Apply   [Esc] Cancel   [q] Quit"))

	view := layout.RenderPanel(strings.Join(rows, "\n"), width, kind)
	if terminalWidth > 0 {
		view = lipgloss.PlaceHorizontal(terminalWidth, lipgloss.Center, view)
	}

	return view
}

func projectFilterLabel(filter session.Filter, projects []project.Project) string {
	switch filter.Mode {
	case session.OneProject:
		for _, project := range projects {
			if project.ID == filter.ProjectID {
				return project.Name
			}
		}
		return "Unknown project"
	case session.Unassigned:
		return "Unassigned"
	default:
		return "All Projects"
	}
}
