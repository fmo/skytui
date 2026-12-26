package app

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app/layout"
)

const sessionsListLimit = 20

func (m model) sessionsView() tea.View {
	rows := []string{"Sessions", ""}
	if len(m.sessions) == 0 {
		rows = append(rows, "No saved sessions")
	}

	records := m.sessions[:min(len(m.sessions), sessionsListLimit)]
	for _, record := range records {
		date := record.CompletedAt.Format(time.DateOnly)
		duration := layout.FormatDuration(record.Duration)
		rows = append(rows, date+"  "+duration)
	}
	return tea.NewView(strings.Join(rows, "\n"))
}
