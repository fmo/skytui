package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app/layout"
)

func (m model) sessionsView() tea.View {
	rows := []string{"Sessions", ""}
	if len(m.sessions) == 0 {
		rows = append(rows, "No saved sessions")
	}

	for _, session := range m.sessions {
		rows = append(rows, fmt.Sprintf("%s %s", session.CompletedAt.Format("2006-02-01"), layout.FormatDuration(session.Duration)))
	}
	return tea.NewView(strings.Join(rows, "\n"))
}
