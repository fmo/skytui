package app

import (
	"errors"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/session"
	"github.com/fmo/skytui/v2/internal/stats"
)

type monthlyStatsPageModel struct {
	months  []stats.Month
	loading bool
	err     error
}

type monthlyStatsLoadedMsg struct {
	months []stats.Month
	err    error
}

func (m model) openMonthlyStats() (model, tea.Cmd) {
	m.page = monthlyStatsPage
	if m.monthlyStatsPage.loading {
		return m, nil
	}
	m.monthlyStatsPage = monthlyStatsPageModel{loading: true}
	return m, loadMonthlyStats(m.sessionStore)
}

func (m model) updateMonthlyStats(msg tea.Msg) (model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "w":
			return m.openWeeklyStats()
		case "esc":
			m.page = dashboardPage
		}
	}
	return m, nil
}

func loadMonthlyStats(store *session.Store) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return monthlyStatsLoadedMsg{err: errors.New("session store is unavailable")}
		}
		records, err := store.Load()
		if err != nil {
			return monthlyStatsLoadedMsg{err: err}
		}
		return monthlyStatsLoadedMsg{months: stats.Monthly(records, time.Now())}
	}
}
