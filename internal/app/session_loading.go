package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
)

type loadSessionsMsg struct{}

func loadSessions() tea.Cmd {
	return func() tea.Msg {
		return loadSessionsMsg{}
	}
}

func (m *model) reloadSessions() {
	records, err := m.sessionStore.Load()
	if err != nil {
		slog.Error("cant load sessions", "err", err)
	}

	m.sessions = records
	m.statsPage = newStatsPage(m.sessions, time.Now())
	m.totals = session.CalculateTotals(m.sessions)
}
