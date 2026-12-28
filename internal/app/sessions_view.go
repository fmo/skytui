package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/session"
)

const sessionsListLimit = 20

func (m model) sessionsView() tea.View {
	title := lipgloss.NewStyle().Bold(true).Render("Sessions")
	rows := []string{title, ""}
	if len(m.sessions) == 0 {
		message := lipgloss.NewStyle().Foreground(layout.MutedColor()).Render("No saved sessions")
		rows = append(rows, message)
	}

	for _, record := range session.Recent(m.sessions, sessionsListLimit) {
		completedAt := record.CompletedAt.Format("02/01/2006 15:04")
		duration := layout.FormatDuration(record.Duration)
		rows = append(rows, completedAt+"  "+duration)
	}

	return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), []string{"[Esc] Back"}, m.width, m.session.Kind()))
}
