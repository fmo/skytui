package app

import (
	"fmt"
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
)

type loadSessionsMsg struct {
	refreshHistory bool
}

func loadSessions() tea.Cmd {
	return func() tea.Msg {
		return loadSessionsMsg{}
	}
}

func (m *model) reloadSessions(refreshHistory bool) {
	records, err := m.sessionStore.Load()
	if err != nil {
		slog.Error("cant load sessions", "err", err)
		if refreshHistory {
			if m.projectPicker.err != nil {
				m.projectPicker.err = fmt.Errorf("%w; reload sessions: %w", m.projectPicker.err, err)
			} else {
				m.projectPicker.err = fmt.Errorf("Reload sessions after project deletion: %w", err)
			}
			return
		}
	}

	m.sessions = session.FilterRecords(records, m.projectFilter)
	filterLabel := projectFilterLabel(m.projectFilter, m.projects)
	m.statsPage = newStatsPage(filterLabel, m.sessions, time.Now())
	m.todaysTotal = session.TodaysTotal(m.sessions)
	m.thisWeek = session.ThisWeek(m.sessions)
	m.thisMonth = session.ThisMonth(m.sessions)
	m.allTime = session.AllTime(m.sessions)
	if refreshHistory {
		m.historyPage = NewHistoryPage(m.sessions, m.width)
	}
}
