package app

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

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
