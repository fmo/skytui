package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/v2/internal/app/layout"
	"github.com/fmo/skytui/v2/internal/timer"
)

func (d durationEditorPageModel) View(terminalWidth int) tea.View {
	title := lipgloss.NewStyle().Bold(true).Render("Change Focus Duration")
	rows := []string{title, "", d.input.View()}
	if d.err != nil {
		rows = append(rows, "", d.err.Error())
	}
	controls := []string{"[Enter] Apply", "[Esc] Cancel"}
	return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), controls, terminalWidth, timer.Focus))
}
