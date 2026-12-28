package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/timer"
)

func (p projectsPageModel) View(terminalWidth int, projects []project.Project) tea.View {
	if p.subpage == projectsMoveSource {
		return p.moveSourceView(terminalWidth, projects)
	}

	titleStyle := lipgloss.NewStyle().Bold(true)
	if p.subpage == projectsHome {
		rows := []string{titleStyle.Render("Projects")}
		if p.loading {
			rows = append(rows, "", "Loading projects...")
		}
		if p.loadErr != nil {
			rows = append(rows, "", "Could not load projects: "+p.loadErr.Error())
		}
		if len(projects) > 0 {
			rows = append(rows, "")
			for index, entry := range projects {
				name := entry.Name
				if entry.Active {
					name += " (active)"
				}
				rows = append(rows, projectListRow(name, index == p.cursor))
			}
		}
		if p.message != "" {
			rows = append(rows, "", p.message)
		}

		var controls []string
		if !p.saving {
			if len(projects) > 0 {
				controls = append(controls, "[↑/↓] Move")
				if !p.loading {
					controls = append(controls, "[Enter] Activate")
				}
			}
			controls = append(controls, "[a] Add")
			if !p.loading && len(projects) > 0 {
				controls = append(controls, "[m] Move Sessions")
			}
			controls = append(controls, "[Esc] Back")
		}
		return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), controls, terminalWidth, timer.Focus))
	}

	msgStyle := lipgloss.NewStyle().Foreground(lipgloss.Green)
	title := titleStyle.Render("Add Project")
	content := title + "\n\n" + p.nameInput.View()
	if p.loading {
		content += "\n\nLoading projects..."
	}
	if p.message != "" {
		content += "\n\n" + msgStyle.Render(p.message)
	}

	var controls []string
	if !p.saving {
		if !p.loading {
			controls = append(controls, "[Enter] Save")
		}
		controls = append(controls, "[Esc] Back")
	}
	return tea.NewView(layout.RenderPage(content, controls, terminalWidth, timer.Focus))
}

func (p projectsPageModel) moveSourceView(terminalWidth int, projects []project.Project) tea.View {
	title := lipgloss.NewStyle().Bold(true).Render("Choose Source Project")
	rows := []string{title, ""}
	for index, entry := range projects {
		rows = append(rows, projectListRow(entry.Name, index == p.moveCursor))
	}
	rows = append(rows, projectListRow("Unassigned", len(projects) == p.moveCursor))
	controls := []string{"[↑/↓] Move", "[Esc] Back"}
	return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), controls, terminalWidth, timer.Focus))
}

func projectListRow(name string, selected bool) string {
	if selected {
		return "> " + name
	}
	return "  " + name
}
