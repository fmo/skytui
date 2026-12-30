package app

import (
	"errors"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/session"
	"github.com/fmo/skytui/v2/internal/stats"
)

type statsPageModel struct {
	weeks   []stats.Week
	loading bool
	err     error
}

type weeklyStatsLoadedMsg struct {
	weeks []stats.Week
	err   error
}

func (m model) openStats() (model, tea.Cmd) {
	m.page = statsPage
	if m.statsPage.loading {
		return m, nil
	}
	m.statsPage = statsPageModel{loading: true}
	return m, loadWeeklyStats(m.sessionStore)
}

func (m model) updateStats(msg tea.Msg) (model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "esc" {
		m.page = dashboardPage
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
