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
	if action == "q" {
		return m, tea.Quit
	}
	if m.session == nil {
		return m, nil
	}

	switch action {
	case "s":
		m.page = sessionsPage
		return m, loadSessions(m.sessionStore)
	case "t":
		return m.openWeeklyStats()
	case "p":
		return m.openProjects()
	case "d":
		if m.session.Status() == timer.Completed {
			return m.openDurationEditor()
		}
	case "n":
		next := m.session.Next(m.focusDuration, m.shortBreakDuration, time.Now())
		if next != nil {
			m.setSession(next)
			return m, tea.Batch(m.progress.SetPercent(0), tickTime())
		}
	case "r":
		now := time.Now()
		if m.session.Status() == timer.Completed {
			kind := m.session.Kind()
			duration := m.focusDuration
			if kind == timer.ShortBreak {
				duration = m.shortBreakDuration
			}
			m.setSession(timer.New(kind, duration, now))
			return m, tea.Batch(m.progress.SetPercent(0), tickTime())
		}

		m.session.Reset(now)
		return m, m.progress.SetPercent(0)
	case "space":
		if m.session.Status() == timer.Completed {
			return m, nil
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
	return m, nil
}
