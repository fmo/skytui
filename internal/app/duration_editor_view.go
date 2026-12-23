package app

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/timer"
)

func (d durationEditorPage) View(terminalWidth int) string {
	panelWidth := layout.PanelWidth(terminalWidth)

	rows := []string{
		lipgloss.NewStyle().Bold(true).Render("Change Duration"),
		"",
		d.input.View(),
	}

	if d.err != nil {
		rows = append(rows, "", lipgloss.NewStyle().Foreground(errorColor).Render(d.err.Error()))
	}

	controls := []string{"[Enter] Change", "[Esc] Cancel"}

	rows = append(rows, "", lipgloss.NewStyle().Foreground(layout.MutedColor()).Render(layout.WrapControls(controls, panelWidth)))

	view := layout.RenderPanel(strings.Join(rows, "\n"), panelWidth, timer.Focus)

	if terminalWidth > 0 {
		view = lipgloss.PlaceHorizontal(terminalWidth, lipgloss.Center, view)
	}

	return view
}
