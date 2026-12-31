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
	switch kind {
	case timer.ShortBreak:
		label = "Short Break"
	case timer.LongBreak:
		label = "Long Break"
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

func (m model) dashboardControls() []string {
	controls := []string{"[q] Quit"}
	if m.session == nil {
		if !m.projectPage.loading {
			controls = append(controls, "[Enter] Start")
		}
		controls = append(controls, "[d] Duration")
	} else {
		switch m.session.Status() {
		case timer.Running:
			controls = append(controls, "[Space] Pause")
		case timer.Paused:
			controls = append(controls, "[Space] Resume")
		}
		if m.session.Kind() == timer.Focus {
			controls = append(controls, "[x] Cancel")
		} else {
			controls = append(controls, "[k] Skip Break")
		}
		controls = append(controls, "[r] Reset")
	}
	return append(controls, "[s] Sessions", "[p] Projects", "[t] Stats")
}

func (m model) dashboardView() tea.View {
	controls := m.dashboardControls()
	pomodoros := summaryRow("Pomodoros", fmt.Sprintf("%d/%d", m.completedPomodoros, pomodorosPerCycle))
	if m.session == nil {
		content := summaryRow("Duration", layout.FormatDuration(m.focusDuration))
		if m.projectPage.loading {
			content += "\nLoading projects..."
		} else {
			name := m.activeProject().Name
			if name == "" {
				name = "None (timer only)"
			}
			content += "\n" + summaryRow("Project", name)
		}
		return tea.NewView(layout.RenderPage(content+"\n"+pomodoros, controls, m.width, timer.Focus))
	}

	kind := m.session.Kind()
	content := timerContent(kind, m.session.Duration(), m.session.Remaining(), m.progress)
	if kind == timer.Focus {
		content += "\n" + summaryRow("Project", m.sessionProjectName())
	}
	return tea.NewView(layout.RenderPage(content+"\n"+pomodoros, controls, m.width, kind))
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
