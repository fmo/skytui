package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/timer"
)

type tickMsg struct{}

func (m *model) startNextSession(now time.Time) tea.Cmd {
	next := m.session.Next(m.focusDuration, m.shortBreakDuration, now)
	if next == nil {
		return nil
	}

	m.session = next
	m.progress.FullColor = layout.SessionColor(next.Kind())
	return tea.Batch(m.progress.SetPercent(0), tickTime())
}

func tickTime() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg{}
	})
}

func (m *model) updateTimer() tea.Cmd {
	if m.session == nil || m.session.Status() == timer.Completed {
		return nil
	}

	if m.session.Status() == timer.Paused {
		return tickTime()
	}

	m.session.Tick(time.Now())

	if m.session.Status() == timer.Completed {
		slog.Info("countdown ends")
		cmd := m.progress.SetPercent(1)
		if m.session.Kind() == timer.Focus {
			if err := m.sessionStore.Append(time.Now(), m.session.Duration(), "Unassigned"); err != nil {
				slog.Error("cant append the session", "err", err)
			}
		}

		commands := []tea.Cmd{cmd, loadSessions()}
		if m.notificationsEnabled {
			commands = append(commands, notifySessionCompletion(m.notifier, m.session.Kind()))
		}

		return tea.Batch(commands...)
	}

	cmd := m.progress.SetPercent(m.session.Progress())

	return tea.Batch(cmd, tickTime())
}
