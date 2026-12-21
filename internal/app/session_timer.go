package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/timer"
)

type tickType struct{}

func (m *model) startFocusSession(selected project.Project, now time.Time) tea.Cmd {
	m.activeProject = selected
	m.sessionProjectID = selected.ID
	m.session = timer.New(timer.Focus, m.focusDuration, now)
	m.progress.FullColor = layout.SessionColor(timer.Focus)
	m.screen = dashboardScreen
	slog.Info("countdown starts", "session duration", m.session.Duration().String(), "project", selected.Name)

	return tea.Batch(m.progress.SetPercent(0), tickTime(), loadSessions())
}

func (m *model) startNextSession(now time.Time) tea.Cmd {
	kind := timer.ShortBreak
	duration := m.shortBreakDuration

	if m.session.Kind() == timer.ShortBreak {
		kind = timer.Focus
		duration = m.focusDuration
	}

	m.session = timer.New(kind, duration, now)
	if kind == timer.Focus {
		m.sessionProjectID = m.activeProject.ID
	} else {
		m.sessionProjectID = ""
	}
	m.progress.FullColor = layout.SessionColor(kind)
	return tea.Batch(m.progress.SetPercent(0), tickTime())
}

func tickTime() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickType{}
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
			if err := m.sessionStore.Append(time.Now(), m.session.Duration(), m.sessionProjectID); err != nil {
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
