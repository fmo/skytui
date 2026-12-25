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
		message := lipgloss.NewStyle().Foreground(errorColor).Render(d.err.Error())
		rows = append(rows, "", message)
	}

	controls := []string{"[Enter] Change", "[Esc] Cancel"}
	wrappedControls := layout.WrapControls(controls, layout.ContentWidth(panelWidth))
	footer := lipgloss.NewStyle().Foreground(layout.MutedColor()).Render(wrappedControls)
	rows = append(rows, "", footer)

	view := layout.RenderPanel(strings.Join(rows, "\n"), panelWidth, timer.Focus)

	if terminalWidth > 0 {
		view = lipgloss.PlaceHorizontal(terminalWidth, lipgloss.Center, view)
	}

	return view
}
