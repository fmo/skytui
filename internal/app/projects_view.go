package app

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/timer"
)

func (p projectsPageModel) View(terminalWidth int) tea.View {
	titleStyle := lipgloss.NewStyle().Bold(true)
	if p.subpage == projectsHome {
		controls := []string{"[a] Add", "[Esc] Back"}
		return tea.NewView(layout.RenderPage(titleStyle.Render("Projects"), controls, terminalWidth, timer.Focus))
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
