package app

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
)

const sessionsListLimit = 20

func (m model) sessionsView() tea.View {
	panelWidth := layout.PanelWidth(m.width)

	title := lipgloss.NewStyle().Bold(true).Render("Sessions")
	rows := []string{title, ""}
	if len(m.sessions) == 0 {
		message := lipgloss.NewStyle().Foreground(layout.MutedColor()).Render("No saved sessions")
		rows = append(rows, message)
	}

	records := m.sessions[:min(len(m.sessions), sessionsListLimit)]
	for _, record := range records {
		date := record.CompletedAt.Format(time.DateOnly)
		duration := layout.FormatDuration(record.Duration)
		rows = append(rows, date+"  "+duration)
	}

	panel := layout.RenderPanel(strings.Join(rows, "\n"), panelWidth, m.session.Kind())
	if m.width > 0 {
		panel = lipgloss.PlaceHorizontal(m.width, lipgloss.Center, panel)
	}

	return tea.NewView(panel)
}
