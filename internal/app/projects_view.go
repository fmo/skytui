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

func (p projectsPageModel) View(terminalWidth int, projects []project.Project) tea.View {
	switch p.subpage {
	case projectsMoveSource:
		return p.moveSourceView(terminalWidth, projects)
	case projectsMoveTarget:
		return p.moveTargetView(terminalWidth, moveTargets(projects, p.moveSourceID))
	case projectsMoveConfirm:
		return p.moveConfirmView(terminalWidth, projects)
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
		rows = append(rows, projectListRow(entry.Name, index == p.moveSourceCursor))
	}
	rows = append(rows, projectListRow("Unassigned", len(projects) == p.moveSourceCursor))
	controls := []string{"[↑/↓] Move", "[Enter] Select", "[Esc] Back"}
	return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), controls, terminalWidth, timer.Focus))
}

func (p projectsPageModel) moveTargetView(terminalWidth int, targets []project.Project) tea.View {
	title := lipgloss.NewStyle().Bold(true).Render("Choose Destination Project")
	rows := []string{title, ""}
	controls := []string{"[Esc] Back"}
	if len(targets) == 0 {
		rows = append(rows, "No other projects")
	} else {
		for index, entry := range targets {
			rows = append(rows, projectListRow(entry.Name, index == p.moveTargetCursor))
		}
		controls = []string{"[↑/↓] Move", "[Enter] Select", "[Esc] Back"}
	}
	return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), controls, terminalWidth, timer.Focus))
}

func (p projectsPageModel) moveConfirmView(terminalWidth int, projects []project.Project) tea.View {
	nameFor := project.ProjectNameLookup(projects)
	source := "Unassigned"
	if p.moveSourceID != session.UnassignedProjectID {
		source, _ = nameFor(p.moveSourceID)
	}
	target, _ := nameFor(p.moveTargetID)

	title := lipgloss.NewStyle().Bold(true).Render("Move All Saved Sessions")
	rows := []string{title, "", "From: " + source, "To: " + target}
	if p.message != "" {
		rows = append(rows, "", p.message)
	}
	var controls []string
	if !p.saving {
		controls = []string{"[Enter] Move Sessions", "[Esc] Back"}
	}
	return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), controls, terminalWidth, timer.Focus))
}

func projectListRow(name string, selected bool) string {
	if selected {
		return "> " + name
	}
	return "  " + name
}
