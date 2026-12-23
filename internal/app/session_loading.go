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

	m.sessions = session.FilterRecords(records, m.projectFilter)
	filterLabel := projectFilterLabel(m.projectFilter, m.projects)
	m.statsPage = newStatsPage(filterLabel, m.sessions, time.Now())
	m.todaysTotal = session.TodaysTotal(m.sessions)
	m.thisWeek = session.ThisWeek(m.sessions)
	m.thisMonth = session.ThisMonth(m.sessions)
	m.allTime = session.AllTime(m.sessions)
}
