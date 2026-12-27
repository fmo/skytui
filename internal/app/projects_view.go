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
	titleStyle := lipgloss.NewStyle().Bold(true)
	if p.subpage == projectsHome {
		rows := []string{titleStyle.Render("Projects")}
		if p.loadErr != nil {
			rows = append(rows, "", "Could not load projects: "+p.loadErr.Error())
		}
		if len(projects) > 0 {
			rows = append(rows, "")
			for _, entry := range projects {
				rows = append(rows, entry.Name)
			}
		}
		controls := []string{"[a] Add", "[Esc] Back"}
		return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), controls, terminalWidth, timer.Focus))
	}

	msgStyle := lipgloss.NewStyle().Foreground(lipgloss.Green)
	title := titleStyle.Render("Add Project")
	content := title + "\n\n" + p.nameInput.View()
	if p.message != "" {
		content += "\n\n" + msgStyle.Render(p.message)
	}

	var controls []string
	if !p.saving {
		controls = []string{"[Enter] Save", "[Esc] Back"}
	}
	return tea.NewView(layout.RenderPage(content, controls, terminalWidth, timer.Focus))
}
