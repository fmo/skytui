package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/stats"
)

type statsPage struct {
	filterLabel string
	weeks       []stats.Week
	months      []stats.Month
}

func newStatsPage(filterLabel string, records []session.Record, now time.Time) statsPage {
	return statsPage{
		filterLabel: filterLabel,
		weeks:       stats.Weekly(records, now),
		months:      stats.Monthly(records, now),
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
	case "f":
		m.projectFilterPicker = newProjectFilterPicker(m.projects, m.projectFilter, m.screen)
		m.screen = projectFilterScreen
	case "w":
		m.screen = statsScreenWeekly
	case "q":
		slog.Info("closing the application")
		return tea.Quit
	}
	return nil
}
