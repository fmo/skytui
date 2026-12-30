package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/v2/internal/app/layout"
	"github.com/fmo/skytui/v2/internal/timer"
)

func (p addSessionPageModel) View(terminalWidth int) tea.View {
	title := lipgloss.NewStyle().Bold(true).Render("Add Session")
	rows := []string{title, ""}
	controls := []string{"[Esc] Back"}

	if p.project.ID == "" {
		rows = append(rows, "Activate a project before adding a session.")
	} else {
		rows = append(rows, "Project: "+p.project.Name, p.input.View())
		controls = []string{"[Enter] Save", "[Esc] Back"}
		if p.saving {
			rows = append(rows, "", "Saving session...")
			controls = nil
		}
		if p.err != nil {
			rows = append(rows, "", p.err.Error())
		}
	}

	return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), controls, terminalWidth, timer.Focus))
}
