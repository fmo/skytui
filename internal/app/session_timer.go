package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/timer"
)

type tickMsg struct{}

func tickTime() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		return tickMsg{}
	})
}

func (m *model) startFocusSession(now time.Time) {
	m.setSession(timer.New(timer.Focus, m.focusDuration, now))
}

func (m *model) setSession(session *timer.Session) {
	m.session = session
	m.sessionProjectID = ""
	if session.Kind() == timer.Focus {
		m.sessionProjectID = m.activeProjectID()
	}
	m.progress.FullColor = layout.SessionColor(session.Kind())
}

func (m *model) updateTimer() tea.Cmd {
	if m.session == nil || m.session.Status() == timer.Completed {
		return nil
	}

	if m.session.Status() == timer.Paused {
		return tickTime()
	}

	now := time.Now()
	m.session.Tick(now)
	cmd := m.progress.SetPercent(m.session.Progress())
	if m.session.Status() == timer.Completed {
		slog.Info("countdown ends")
		if m.session.Kind() == timer.ShortBreak {
			return cmd
		}
		return tea.Batch(cmd, saveSession(m.sessionStore, now, m.session.Duration(), m.sessionProjectID))
	}

	return tea.Batch(cmd, tickTime())
}
