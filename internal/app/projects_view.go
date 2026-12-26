package app

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/timer"
)

func (p projectsPageModel) View(terminalWidth int, kind timer.Kind) tea.View {
	title := lipgloss.NewStyle().Bold(true).Render("Projects")
	content := title + "\n\n" + p.nameInput.View()
	panel := layout.RenderPanel(content, layout.PanelWidth(terminalWidth), kind)
	if terminalWidth > 0 {
		panel = lipgloss.PlaceHorizontal(terminalWidth, lipgloss.Center, panel)
	}
	return tea.NewView(panel)
}
