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

	return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), []string{"[Esc] Back"}, m.width, m.session.Kind()))
}
