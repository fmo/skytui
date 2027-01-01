package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/timer"
)

func (m model) updateDashboard(msg tea.Msg) (model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}

	action := key.String()
	switch action {
	case "q":
		cmd := m.quitAfterSavingCycle()
		return m, cmd
	case "s":
		return m.openSessions()
	case "t":
		return m.openWeeklyStats()
	case "p":
		return m.openProjects()
	}
	if m.session == nil {
		if action == "enter" && m.canStartSession() {
			now := time.Now()
			if m.longBreakDue() {
				m.startLongBreak(now)
			} else {
				m.startFocusSession(now)
			}
			return m, tickTime(m.session)
		}
		return m, nil
	}

	switch action {
	case "x":
		if m.session.Kind() == timer.Focus {
			cmd := m.clearSession()
			return m, cmd
		}
	case "k":
		if m.session.Kind() != timer.Focus {
			cmd := m.endBreak()
			return m, cmd
		}
	case "space":
		now := time.Now()

		if m.session.Status() == timer.Paused {
			slog.Info("starting the session again", "remaining", m.session.Remaining().String())
			m.session.Resume(now)
		} else {
			slog.Info("pausing the session", "remaining", m.session.Remaining().String())
			m.session.Pause(now)
		}
	}
	return m, nil
}
