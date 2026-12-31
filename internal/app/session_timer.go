package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/app/layout"
	"github.com/fmo/skytui/v2/internal/timer"
)

const (
	pomodorosPerCycle = 4
	longBreakDuration = 15 * time.Minute
)

type tickMsg struct {
	session *timer.Session
}

func tickTime(session *timer.Session) tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		return tickMsg{session: session}
	})
}

func (m *model) startFocusSession(now time.Time) {
	m.setSession(timer.New(timer.Focus, m.focusDuration, now))
}

func (m *model) setSession(session *timer.Session) {
	m.session = session
	m.sessionProjectID = ""
	if session.Kind() == timer.Focus {
		m.sessionProjectID = m.activeProject().ID
	}
	m.progress.FullColor = layout.SessionColor(session.Kind())
}

func (m *model) updateTimer(tick tickMsg) tea.Cmd {
	if m.session == nil || tick.session != m.session || m.session.Status() == timer.Completed {
		return nil
	}

	if m.session.Status() == timer.Paused {
		return tickTime(m.session)
	}

	now := time.Now()
	m.session.Tick(now)
	if m.session.Status() == timer.Completed {
		return m.completeSession(now)
	}

	cmd := m.progress.SetPercent(m.session.Progress())
	return tea.Batch(cmd, tickTime(m.session))
}

func (m *model) completeSession(now time.Time) tea.Cmd {
	slog.Info("countdown ends")
	kind := m.session.Kind()
	if kind == timer.Focus {
		return m.completeFocusSession(now)
	}
	return tea.Batch(m.endBreak(), notifySessionCompletion(m.notifier, kind))
}

func (m *model) endBreak() tea.Cmd {
	if m.session.Kind() == timer.LongBreak {
		m.completedPomodoros = 0
	}
	return m.clearSession()
}

func (m *model) clearSession() tea.Cmd {
	m.session = nil
	m.sessionProjectID = ""
	return m.progress.SetPercent(0)
}

func (m *model) completeFocusSession(now time.Time) tea.Cmd {
	m.completedPomodoros++
	save := saveSession(m.sessionStore, now, m.session.Duration(), m.sessionProjectID)

	kind := timer.ShortBreak
	duration := m.shortBreakDuration
	if m.completedPomodoros == pomodorosPerCycle {
		kind = timer.LongBreak
		duration = longBreakDuration
	}
	m.setSession(timer.New(kind, duration, now))

	notify := notifySessionCompletion(m.notifier, timer.Focus)
	return tea.Batch(m.progress.SetPercent(0), save, notify, tickTime(m.session))
}
