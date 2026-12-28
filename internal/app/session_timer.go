package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/timer"
)

type tickMsg struct{}

func tickTime() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		return tickMsg{}
	})
}

func (m *model) startFocusSession(now time.Time) {
	m.session = timer.New(timer.Focus, m.focusDuration, now)
	m.sessionProjectID = m.activeProjectID()
}

func (m *model) updateTimer() tea.Cmd {
	if m.session == nil || m.session.Status() == timer.Completed {
		return nil
	}

	if m.session.Status() == timer.Paused {
		return tickTime()
	}

	m.session.Tick(time.Now())
	cmd := m.progress.SetPercent(m.session.Progress())
	if m.session.Status() == timer.Completed {
		slog.Info("countdown ends")
		return cmd
	}

	return tea.Batch(cmd, tickTime())
}
