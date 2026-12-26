package app

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/timer"
)

const (
	maxProgressWidth   = 60
	progressLabelWidth = 4
	summaryLabelWidth  = 13
)

func summaryRow(label, value string) string {
	return fmt.Sprintf("%-*s : %s", summaryLabelWidth, label, value)
}

func timerContent(duration, remaining time.Duration, progress progress.Model) string {
	elapsed := duration - remaining
	elapsedAndTotal := fmt.Sprintf("%s / %s", layout.FormatDuration(elapsed), layout.FormatDuration(duration))

	return lipgloss.JoinVertical(
		lipgloss.Left,
		summaryRow("Focus Session", elapsedAndTotal),
		"",
		progress.View(),
		"",
		summaryRow("Remaining", layout.FormatDuration(remaining)),
	)
}

func dashboardFooter(status timer.Status, availableWidth int) string {
	controls := []string{"[q] Quit"}
	switch status {
	case timer.Running:
		controls = append(controls, "[Space] Pause")
	case timer.Paused:
		controls = append(controls, "[Space] Resume")
	}
	controls = append(controls, "[r] Reset", "[s] Sessions", "[p] Projects")
	return lipgloss.NewStyle().Foreground(layout.MutedColor()).Render(layout.WrapControls(controls, availableWidth))
}

func (m model) dashboardView() tea.View {
	panelWidth := layout.PanelWidth(m.width)
	content := timerContent(m.session.Duration(), m.session.Remaining(), m.progress)

	dashboard := lipgloss.JoinVertical(
		lipgloss.Left,
		layout.RenderPanel(content, panelWidth, timer.Focus),
		"",
		dashboardFooter(m.session.Status(), panelWidth),
	)

	if m.width > 0 {
		dashboard = lipgloss.PlaceHorizontal(m.width, lipgloss.Center, dashboard)
	}

	return tea.NewView(dashboard)
}
