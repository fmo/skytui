package app

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/v2/internal/app/layout"
	"github.com/fmo/skytui/v2/internal/timer"
)

const (
	maxProgressWidth   = 60
	progressLabelWidth = 4
	summaryLabelWidth  = 13
)

func summaryRow(label, value string) string {
	return fmt.Sprintf("%-*s : %s", summaryLabelWidth, label, value)
}

func timerContent(kind timer.Kind, duration, remaining time.Duration, progress progress.Model) string {
	label := "Focus Session"
	if kind == timer.ShortBreak {
		label = "Short Break"
	}
	elapsed := duration - remaining
	elapsedAndTotal := fmt.Sprintf("%s / %s", layout.FormatDuration(elapsed), layout.FormatDuration(duration))

	return lipgloss.JoinVertical(
		lipgloss.Left,
		summaryRow(label, elapsedAndTotal),
		"",
		progress.View(),
		"",
		summaryRow("Remaining", layout.FormatDuration(remaining)),
	)
}

func dashboardControls(status timer.Status) []string {
	controls := []string{"[q] Quit"}
	switch status {
	case timer.Running:
		controls = append(controls, "[Space] Pause")
	case timer.Paused:
		controls = append(controls, "[Space] Resume")
	case timer.Completed:
		controls = append(controls, "[n] Next", "[d] Duration")
	}
	return append(controls, "[r] Reset", "[s] Sessions", "[p] Projects", "[t] Stats")
}

func (m model) dashboardView() tea.View {
	if m.session == nil {
		return tea.NewView(layout.RenderPage("Loading projects...", []string{"[q] Quit"}, m.width, timer.Focus))
	}

	kind := m.session.Kind()
	content := timerContent(kind, m.session.Duration(), m.session.Remaining(), m.progress)
	if kind == timer.Focus {
		content += "\n" + summaryRow("Project", m.sessionProjectName())
	}
	controls := dashboardControls(m.session.Status())
	return tea.NewView(layout.RenderPage(content, controls, m.width, kind))
}

func (m model) sessionProjectName() string {
	if m.sessionProjectID == "" {
		return "None (timer only)"
	}
	for _, project := range m.projects {
		if project.ID == m.sessionProjectID {
			return project.Name
		}
	}
	return "Unknown project"
}
