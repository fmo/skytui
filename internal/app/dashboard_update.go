package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/timer"
)

func (m *model) updateDashboard(msg tea.Msg) tea.Cmd {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}

	switch key.String() {
	case "h":
		m.screen = historyScreen
		m.historyPage = NewHistoryPage(m.sessions, m.width)
	case "d":
		if m.session.Status() != timer.Completed {
			return nil
		}

		m.screen = durationEditorScreen
		m.durationEditor = newDurationEditor(m.focusDuration)

		return m.durationEditor.input.Focus()
	case "f":
		m.projectFilterPicker = newProjectFilterPicker(m.projects, m.projectFilter, m.screen)
		m.screen = projectFilterScreen
		return nil
	case "n":
		if m.session.Status() != timer.Completed {
			return nil
		}

		return m.startNextSession(time.Now())
	case "p":
		if m.session.Status() != timer.Completed {
			return nil
		}

		m.screen = projectScreen
	case "q":
		slog.Info("closing the application")
		return tea.Quit
	case "s":
		filterLabel := projectFilterLabel(m.projectFilter, m.projects)
		m.statsPage = newStatsPage(filterLabel, m.sessions, time.Now())
		m.screen = statsScreenWeekly
		return nil
	case "r":
		m.session.Reset(time.Now())
		return m.progress.SetPercent(0.0)
	case "space":
		if m.session.Status() == timer.Completed {
			return nil
		}

		now := time.Now()

		if m.session.Status() == timer.Paused {
			slog.Info("starting the session again", "remaining", m.session.Remaining().String())
			m.session.Resume(now)
		} else {
			slog.Info("pausing the session", "remaining", m.session.Remaining().String())
			m.session.Pause(now)
		}
	}
	return nil
}
