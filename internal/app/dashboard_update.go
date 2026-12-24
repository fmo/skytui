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
		m.historyPage = newHistoryPage(m.sessions, m.width, m.historyPage.historyBackup)
		m.screen = historyScreen
	case "d":
		if m.session.Status() != timer.Completed {
			return nil
		}

		m.screen = durationEditorScreen
		m.durationEditorPage = newDurationEditorPage(m.focusDuration)

		return m.durationEditorPage.input.Focus()
	case "n":
		return m.startNextSession(time.Now())
	case "q":
		slog.Info("closing the application")
		return tea.Quit
	case "s":
		m.statsPage = newStatsPage(m.sessions, time.Now())
		m.screen = statsWeeklyScreen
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
