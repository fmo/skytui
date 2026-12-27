package app

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/timer"
)

func (p projectsPageModel) View(terminalWidth int) tea.View {
	msgStyle := lipgloss.NewStyle().Foreground(lipgloss.Green)
	title := lipgloss.NewStyle().Bold(true).Render("Projects")
	content := title + "\n\n" + p.nameInput.View()
	if p.message != "" {
		content += "\n\n" + msgStyle.Render(p.message)
	}
	panel := layout.RenderPanel(content, layout.PanelWidth(terminalWidth), timer.Focus)
	if terminalWidth > 0 {
		panel = lipgloss.PlaceHorizontal(terminalWidth, lipgloss.Center, panel)
	}
	return tea.NewView(panel)
}
