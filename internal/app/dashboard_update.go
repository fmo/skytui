package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/timer"
)

func (m *model) updateDashboard(key tea.KeyPressMsg) tea.Cmd {
	switch key.String() {
	case "q":
		slog.Info("closing the application")
		return tea.Quit
	case "r":
		now := time.Now()
		if m.session.Status() == timer.Completed {
			m.session = timer.New(timer.Focus, m.session.Duration(), now)
			return tea.Batch(m.progress.SetPercent(0), tickTime())
		}

		m.session.Reset(now)
		return m.progress.SetPercent(0)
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
