package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/stats"
)

type statsPage struct {
	weeks  []stats.Week
	months []stats.Month
}

func newStatsPage(records []session.Record, now time.Time) statsPage {
	return statsPage{
		weeks:  stats.Weekly(records, now),
		months: stats.Monthly(records, now),
	}
}

func (m *model) updateStats(msg tea.Msg) tea.Cmd {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	switch key.String() {
	case "esc":
		m.screen = dashboardScreen
	case "m":
		m.screen = statsScreenMonthly
	case "w":
		m.screen = statsScreenWeekly
	case "q":
		slog.Info("closing the application")
		return tea.Quit
	}
	return nil
}
