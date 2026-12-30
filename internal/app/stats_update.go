package app

import (
	"errors"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/session"
	"github.com/fmo/skytui/v2/internal/stats"
)

type weeklyStatsPageModel struct {
	weeks   []stats.Week
	loading bool
	err     error
}

type weeklyStatsLoadedMsg struct {
	weeks []stats.Week
	err   error
}

func (m model) openWeeklyStats() (model, tea.Cmd) {
	m.page = weeklyStatsPage
	if m.weeklyStatsPage.loading {
		return m, nil
	}
	m.weeklyStatsPage = weeklyStatsPageModel{loading: true}
	return m, loadWeeklyStats(m.sessionStore)
}

func (m model) updateWeeklyStats(msg tea.Msg) (model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "m":
			return m.openMonthlyStats()
		case "esc":
			m.page = dashboardPage
		}
	}
	return m, nil
}

func loadWeeklyStats(store *session.Store) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return weeklyStatsLoadedMsg{err: errors.New("session store is unavailable")}
		}
		records, err := store.Load()
		if err != nil {
			return weeklyStatsLoadedMsg{err: err}
		}
		return weeklyStatsLoadedMsg{weeks: stats.Weekly(records, time.Now())}
	}
}
